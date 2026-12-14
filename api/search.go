// Vercel Go function: mỗi file trong api/ = 1 endpoint (/api/search).
// Vercel yêu cầu export 1 hàm có chữ ký func(http.ResponseWriter, *http.Request).
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Search(w, r)
}
