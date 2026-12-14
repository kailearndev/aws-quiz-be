// Vercel Go function: /api/me
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func MeHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Me(w, r)
}
