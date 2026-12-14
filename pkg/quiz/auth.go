package quiz

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const cookieName = "saa_token"
const tokenTTL = 7 * 24 * time.Hour

type User struct {
	ID       int     `json:"id"`
	Email    string  `json:"email"`
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	Goal     *string `json:"goal"`
	ExamDate *string `json:"exam_date"`
}

type registerInput struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Goal     string `json:"goal"`
	ExamDate string `json:"exam_date"` // "YYYY-MM-DD" hoặc ""
}

// ---------- JWT trong cookie HttpOnly ----------

func secret() ([]byte, error) {
	s := os.Getenv("AUTH_SECRET")
	if len(s) < 32 {
		return nil, errors.New("AUTH_SECRET chưa set hoặc ngắn hơn 32 ký tự")
	}
	return []byte(s), nil
}

func setSession(w http.ResponseWriter, r *http.Request, userID int) error {
	key, err := secret()
	if err != nil {
		return err
	}
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID), // user id nằm trong token
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true, // JS không đọc được -> chống XSS lấy token
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(tokenTTL.Seconds()),
	})
	return nil
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

// CurrentUser đọc cookie, verify JWT, rồi lấy user từ DB.
// Check DB mỗi request để nếu bro đổi status (vd thu hồi quyền) thì có hiệu lực ngay.
func CurrentUser(r *http.Request) (*User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, errors.New("chưa đăng nhập")
	}
	key, err := secret()
	if err != nil {
		return nil, err
	}
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(c.Value, &claims, func(t *jwt.Token) (any, error) { return key, nil },
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, errors.New("phiên đăng nhập hết hạn")
	}

	db, err := DB(r.Context())
	if err != nil {
		return nil, err
	}
	var u User
	err = db.QueryRow(r.Context(), `
		SELECT id, email, name, status, goal, to_char(exam_date, 'YYYY-MM-DD')
		FROM users WHERE id = $1`, claims.Subject).
		Scan(&u.ID, &u.Email, &u.Name, &u.Status, &u.Goal, &u.ExamDate)
	if err != nil || u.Status != "approved" {
		return nil, errors.New("tài khoản không hợp lệ hoặc chưa được duyệt")
	}
	return &u, nil
}

// requireUser: dùng ở đầu các handler cần đăng nhập. Trả nil nếu đã ghi lỗi 401.
func requireUser(w http.ResponseWriter, r *http.Request) *User {
	u, err := CurrentUser(r)
	if err != nil {
		writeErr(w, 401, err.Error())
		return nil
	}
	return u
}

// ---------- Handlers ----------

// Register: POST /api/register
func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, 405, "dùng POST")
		return
	}
	var in registerInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&in); err != nil {
		writeErr(w, 400, "body JSON không hợp lệ")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	in.Goal = strings.TrimSpace(in.Goal)

	if _, err := mail.ParseAddress(in.Email); err != nil {
		writeErr(w, 400, "email không hợp lệ")
		return
	}
	if in.Name == "" || len(in.Name) > 100 {
		writeErr(w, 400, "tên không hợp lệ")
		return
	}
	if len(in.Password) < 8 || len(in.Password) > 72 { // bcrypt chỉ dùng 72 byte đầu
		writeErr(w, 400, "mật khẩu 8-72 ký tự")
		return
	}
	var examDate *string
	if in.ExamDate != "" {
		if _, err := time.Parse("2006-01-02", in.ExamDate); err != nil {
			writeErr(w, 400, "ngày thi không hợp lệ")
			return
		}
		examDate = &in.ExamDate
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	db, err := DB(r.Context())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}

	var id int
	err = db.QueryRow(r.Context(), `
		INSERT INTO users (email, name, password_hash, goal, exam_date)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5::date)
		RETURNING id`, in.Email, in.Name, string(hash), in.Goal, examDate).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			writeErr(w, 409, "email đã được đăng ký")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}

	// Gửi mail lỗi thì vẫn cho đăng ký thành công, chỉ ghi log.
	if err := notifyAdmin(r.Context(), in, id); err != nil {
		log.Printf("[mail] gửi thất bại: %v", err)
	}
	writeJSON(w, 201, map[string]string{"message": "Đăng ký thành công! Vui lòng chờ admin duyệt."})
}

// Login: POST /api/login {"email","password"}
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, 405, "dùng POST")
		return
	}
	var in struct{ Email, Password string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&in); err != nil {
		writeErr(w, 400, "body JSON không hợp lệ")
		return
	}
	db, err := DB(r.Context())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}

	var id int
	var hash, status string
	err = db.QueryRow(r.Context(), `SELECT id, password_hash, status FROM users WHERE email = $1`,
		strings.ToLower(strings.TrimSpace(in.Email))).Scan(&id, &hash, &status)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil) {
		writeErr(w, 401, "sai email hoặc mật khẩu")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	switch status {
	case "pending":
		writeErr(w, 403, "tài khoản đang chờ admin duyệt")
		return
	case "rejected":
		writeErr(w, 403, "tài khoản đã bị từ chối")
		return
	}
	if err := setSession(w, r, id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"message": "ok"})
}

// Logout: POST /api/logout
func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteLaxMode})
	writeJSON(w, 200, map[string]string{"message": "ok"})
}
