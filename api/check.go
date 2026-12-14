// Vercel Go function: mỗi file trong api/ = 1 endpoint (/api/check).
// Vercel yêu cầu export 1 hàm có chữ ký func(http.ResponseWriter, *http.Request).
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func CheckHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Check(w, r)
}
