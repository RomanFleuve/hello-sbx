package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type messageResponse struct {
	Message string `json:"message"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", helloHandler)

	log.Println("listening on http://localhost:5050")
	if err := http.ListenAndServe(":5050", mux); err != nil {
		log.Fatal(err)
	}
}

func helloHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(messageResponse{Message: "Hello, World!"}); err != nil {
		log.Printf("encode response: %v", err)
	}
}
