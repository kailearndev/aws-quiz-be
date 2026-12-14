// Server chạy local: go run ./cmd/server
// Dùng chung handler với Vercel nên local thế nào thì lên Vercel y vậy.
package main

import (
	"log"
	"net/http"
	"os"

	"aws-saa-quiz/pkg/quiz"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/random", quiz.Random)
	mux.HandleFunc("/api/check", quiz.Check)
	mux.HandleFunc("/api/search", quiz.Search)
	mux.HandleFunc("/api/register", quiz.Register)
	mux.HandleFunc("/api/login", quiz.Login)
	mux.HandleFunc("/api/logout", quiz.Logout)
	mux.HandleFunc("/api/me", quiz.Me)
	mux.HandleFunc("/api/progress", quiz.Progress)
	mux.HandleFunc("/api/doc", quiz.Doc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("API chạy tại http://localhost:%s/api", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
