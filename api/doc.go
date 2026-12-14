// Vercel Go function: /api/doc
package handler

import (
	"net/http"

	"aws-saa-quiz/pkg/quiz"
)

func DocHandler(w http.ResponseWriter, r *http.Request) {
	quiz.Doc(w, r)
}
