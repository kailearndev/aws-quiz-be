// Vercel Go function: /api/register
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Register(w, r)
}
