package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// Описываем структуру ответа (как это будет выглядеть в JSON)
type Response struct {
	Status    string `json:"status"`
	Candidate string `json:"candidate"`
	Timestamp string `json:"timestamp"`
	System    string `json:"system_node"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()

	// Создаем объект с данными
	data := Response{
		Status:    "OK",
		Candidate: "Andrew (Arch Linux User)",
		Timestamp: time.Now().Format(time.RFC3339),
		System:    hostname,
	}

	// Самое важное: говорим браузеру, что это JSON, а не просто текст
	w.Header().Set("Content-Type", "application/json")
	
	// Превращаем структуру Go в JSON и отправляем
	json.NewEncoder(w).Encode(data)

	log.Printf("API Request processed from %s", r.RemoteAddr)
}

func main() {
	http.HandleFunc("/api/status", homeHandler) // Поменяли путь на /api/status

	port := ":8080"
	log.Printf("Backend API starting on port %s...", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
