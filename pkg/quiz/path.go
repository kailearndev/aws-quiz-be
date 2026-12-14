package quiz

import (
	"encoding/json"
	"net/http"
)

type PathStep struct {
	ID            int    `json:"id"`
	Week          int    `json:"week"`
	Title         string `json:"title"`
	DocumentSlug  string `json:"document_slug"`
	DocumentTitle string `json:"document_title"`
	EstHours      *int   `json:"est_hours"`
	Done          bool   `json:"done"`
}

type Stats struct {
	Attempts int `json:"attempts"`
	Correct  int `json:"correct"`
}

type MeResponse struct {
	User  *User      `json:"user"`
	Stats Stats      `json:"stats"`
	Path  []PathStep `json:"path"`
}

// Me: GET /api/me → thông tin user + lộ trình (kèm đã xong chưa) + thống kê quiz.
func Me(w http.ResponseWriter, r *http.Request) {
	u := requireUser(w, r)
	if u == nil {
		return
	}
	db, _ := DB(r.Context())
	res := MeResponse{User: u, Path: []PathStep{}}

	rows, err := db.Query(r.Context(), `
		SELECT s.id, s.week, s.title, s.document_slug, coalesce(d.title, s.document_slug), s.est_hours,
		       (p.user_id IS NOT NULL) AS done
		FROM learning_path_steps s
		LEFT JOIN documents d ON d.slug = s.document_slug
		LEFT JOIN user_progress p ON p.step_id = s.id AND p.user_id = $1
		ORDER BY s.week, s.sort_order`, u.ID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var s PathStep
		if err := rows.Scan(&s.ID, &s.Week, &s.Title, &s.DocumentSlug, &s.DocumentTitle, &s.EstHours, &s.Done); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		res.Path = append(res.Path, s)
	}

	_ = db.QueryRow(r.Context(), `
		SELECT count(*), count(*) FILTER (WHERE is_correct) FROM quiz_attempts WHERE user_id = $1`, u.ID).
		Scan(&res.Stats.Attempts, &res.Stats.Correct)

	writeJSON(w, 200, res)
}

// Progress: POST /api/progress {"step_id": 3, "done": true}
func Progress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, 405, "dùng POST")
		return
	}
	u := requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		StepID int  `json:"step_id"`
		Done   bool `json:"done"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "body JSON không hợp lệ")
		return
	}
	db, _ := DB(r.Context())
	var err error
	if in.Done {
		_, err = db.Exec(r.Context(), `
			INSERT INTO user_progress (user_id, step_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, u.ID, in.StepID)
	} else {
		_, err = db.Exec(r.Context(), `DELETE FROM user_progress WHERE user_id = $1 AND step_id = $2`, u.ID, in.StepID)
	}
	if err != nil {
		writeErr(w, 400, "step không hợp lệ")
		return
	}
	writeJSON(w, 200, map[string]bool{"done": in.Done})
}

// Doc: GET /api/doc?slug=A-nen-tang-kien-truc → nội dung markdown của 1 tài liệu.
func Doc(w http.ResponseWriter, r *http.Request) {
	if requireUser(w, r) == nil {
		return
	}
	db, _ := DB(r.Context())
	var title, content string
	err := db.QueryRow(r.Context(), `SELECT title, content_md FROM documents WHERE slug = $1`,
		r.URL.Query().Get("slug")).Scan(&title, &content)
	if err != nil {
		writeErr(w, 404, "không tìm thấy tài liệu")
		return
	}
	writeJSON(w, 200, map[string]string{"title": title, "content": content})
}
