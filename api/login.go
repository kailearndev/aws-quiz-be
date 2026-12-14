// Vercel Go function: /api/login
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Login(w, r)
}
