// Vercel Go function: /api/logout
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Logout(w, r)
}
