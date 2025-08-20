package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/iklougman/go-url-classifier/internal/ai"
	"github.com/iklougman/go-url-classifier/internal/model"
)

func classifyHandler(w http.ResponseWriter, r *http.Request) {
	var req model.ClassifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	result, err := ai.ClassifyURL(req.URL)
	if err != nil {
		http.Error(w, "classification failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/classify", classifyHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 starting classifier on :%s...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
