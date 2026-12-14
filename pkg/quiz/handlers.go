package quiz

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// ---------- Kiểu dữ liệu trả về (JSON) ----------

type Option struct {
	Label   string `json:"label"`
	Content string `json:"content"`
}

type Question struct {
	ID      int      `json:"id"`
	Source  string   `json:"source"`
	Number  int      `json:"number"`
	Domain  *string  `json:"domain"` // con trỏ vì cột có thể NULL
	Title   *string  `json:"title"`
	Text    string   `json:"question"`
	Options []Option `json:"options"`
}

type CheckRequest struct {
	QuestionID int    `json:"question_id"`
	Answer     string `json:"answer"`
}

type OptionResult struct {
	Label       string  `json:"label"`
	IsCorrect   bool    `json:"is_correct"`
	Explanation *string `json:"explanation"`
}

type CheckResult struct {
	Correct        bool           `json:"correct"`
	CorrectAnswers []string       `json:"correct_answers"`
	Keywords       *string        `json:"keywords"`
	Options        []OptionResult `json:"options"`
}

type SearchHit struct {
	Document string `json:"document"`
	Heading  string `json:"heading"`
	Snippet  string `json:"snippet"`
}

// ---------- Helpers ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---------- Handlers ----------

// Random: GET /api/random?n=10&source=practice_exam&domain=DOMAIN%201
// Bốc ngẫu nhiên n câu hỏi (KHÔNG kèm đáp án).
func Random(w http.ResponseWriter, r *http.Request) {
	if requireUser(w, r) == nil {
		return
	}
	db, err := DB(r.Context())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}

	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n <= 0 || n > 65 {
		n = 10
	}
	source := r.URL.Query().Get("source") // "" = tất cả
	domain := r.URL.Query().Get("domain") // lọc theo prefix, vd "DOMAIN 1"

	// json_agg gom các option thành 1 mảng JSON ngay trong SQL -> 1 query là đủ.
	rows, err := db.Query(r.Context(), `
		SELECT q.id, q.source, q.number, q.domain, q.title, q.question_text,
		       (SELECT json_agg(json_build_object('label', o.label, 'content', o.content) ORDER BY o.label)
		          FROM question_options o WHERE o.question_id = q.id) AS options
		FROM questions q
		WHERE ($1 = '' OR q.source = $1)
		  AND ($2 = '' OR q.domain ILIKE $2 || '%')
		ORDER BY random()
		LIMIT $3`, source, domain, n)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	out := []Question{}
	for rows.Next() {
		var q Question
		var opts []byte
		if err := rows.Scan(&q.ID, &q.Source, &q.Number, &q.Domain, &q.Title, &q.Text, &opts); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		_ = json.Unmarshal(opts, &q.Options)
		out = append(out, q)
	}
	writeJSON(w, 200, out)
}

// Check: POST /api/check  body: {"question_id": 1, "answer": "B"}
// Chấm 1 câu và trả về giải thích từng đáp án.
func Check(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, 405, "dùng POST")
		return
	}
	u := requireUser(w, r)
	if u == nil {
		return
	}
	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "body JSON không hợp lệ")
		return
	}
	db, err := DB(r.Context())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}

	var res CheckResult
	err = db.QueryRow(r.Context(),
		`SELECT correct_answers, keywords FROM questions WHERE id = $1`, req.QuestionID,
	).Scan(&res.CorrectAnswers, &res.Keywords)
	if err != nil {
		writeErr(w, 404, "không tìm thấy câu hỏi")
		return
	}

	rows, err := db.Query(r.Context(), `
		SELECT label, is_correct, explanation
		FROM question_options WHERE question_id = $1 ORDER BY label`, req.QuestionID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var o OptionResult
		if err := rows.Scan(&o.Label, &o.IsCorrect, &o.Explanation); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		res.Options = append(res.Options, o)
	}

	ans := strings.ToUpper(strings.TrimSpace(req.Answer))
	for _, c := range res.CorrectAnswers {
		if c == ans {
			res.Correct = true
		}
	}
	// Lưu lịch sử làm bài để thống kê
	_, _ = db.Exec(r.Context(), `
		INSERT INTO quiz_attempts (user_id, question_id, answer, is_correct) VALUES ($1, $2, $3, $4)`,
		u.ID, req.QuestionID, ans, res.Correct)
	writeJSON(w, 200, res)
}

// Search: GET /api/search?q=multi-az
// Tìm trong nội dung tài liệu (full-text search của Postgres).
func Search(w http.ResponseWriter, r *http.Request) {
	if requireUser(w, r) == nil {
		return
	}
	term := strings.TrimSpace(r.URL.Query().Get("q"))
	if term == "" {
		writeErr(w, 400, "thiếu tham số q")
		return
	}
	db, err := DB(r.Context())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	rows, err := db.Query(r.Context(), `
		SELECT d.title, s.heading, left(s.content_md, 400)
		FROM sections s JOIN documents d ON d.id = s.document_id
		WHERE to_tsvector('simple', s.heading || ' ' || s.content_md) @@ plainto_tsquery('simple', $1)
		ORDER BY ts_rank(to_tsvector('simple', s.heading || ' ' || s.content_md), plainto_tsquery('simple', $1)) DESC
		LIMIT 20`, term)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	out := []SearchHit{}
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.Document, &h.Heading, &h.Snippet); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		out = append(out, h)
	}
	writeJSON(w, 200, out)
}
