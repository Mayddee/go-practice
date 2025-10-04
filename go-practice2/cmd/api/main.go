package main

import (
	"log"
	"net/http"
	"practice/internal/handlers"
	"practice/internal/middleware"
)

func main() {
	mux := http.NewServeMux()

	mux.Handle("/user", middleware.Auth(http.HandlerFunc(handlers.UserHandler)))

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
