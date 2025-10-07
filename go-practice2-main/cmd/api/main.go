package main

import (
	"fmt"
	"log"
	"net/http"

	"go-practice2/internal/handlers"
	"go-practice2/internal/middleware"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/user", handlers.UserHandler)

	handler := middleware.APIKeyMiddleware(mux)

	fmt.Println("Server running on port :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
