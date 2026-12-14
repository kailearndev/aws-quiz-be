// Vercel Go function: /api/progress
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func ProgressHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Progress(w, r)
}
