package main

import (
	"log"
	"net/http"

	"github.com/higzi/arch-journal-backend/internal/handlers"
	"github.com/higzi/arch-journal-backend/internal/storage"
)

func main() {
	log.Println("Starting application")

	store, err := storage.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}

	handler := handlers.New(store)

	http.HandleFunc("/api/entry", handler.CreateEntry)
	http.HandleFunc("/api/entries", handler.GetEntries)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}


