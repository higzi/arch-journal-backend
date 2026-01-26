package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

// Структура для записи в журнал
type JournalEntry struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	DB      string `json:"db_connection"`
}

// --- НОВАЯ ФУНКЦИЯ: Создание таблиц ---
func initStorage() {
	query := `
    CREATE TABLE IF NOT EXISTS journal_entries (
        id SERIAL PRIMARY KEY,
        content TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table: ", err)
	}
	log.Println("SUCCESS: Database storage initialized (Table 'journal_entries' is ready)")
}

func connectDB() {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	var err error
	db, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Failed to load driver: ", err)
	}

	for i := 0; i < 5; i++ {
		err = db.Ping()
		if err == nil {
			log.Println("SUCCESS: Connected to PostgreSQL!")
			return
		}
		log.Println("Waiting for Database...", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatal("Could not connect to Database: ", err)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dbStatus := "OK"
	if err := db.Ping(); err != nil {
		dbStatus = "ERROR: " + err.Error()
	}
	resp := Response{
		Status:  "200",
		Message: "Arch Backend is running",
		DB:      dbStatus,
	}
	json.NewEncoder(w).Encode(resp)
}

// --- Хендлер для СОЗДАНИЯ записи (POST) ---
func createEntryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method allowed", http.StatusMethodNotAllowed)
		return
	}

	var entry JournalEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var id int
	query := `INSERT INTO journal_entries (content) VALUES ($1) RETURNING id`
	err := db.QueryRow(query, entry.Content).Scan(&id)
	if err != nil {
		http.Error(w, "Failed to write to DB: "+err.Error(), http.StatusInternalServerError)
		return
	}

	entry.ID = id
	entry.CreatedAt = time.Now()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entry)
}

// --- Хендлер для ЧТЕНИЯ записей (GET) ---
func getEntriesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Выбираем все записи, новые сверху
	rows, err := db.Query("SELECT id, content, created_at FROM journal_entries ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Создаем слайс для результатов
	var entries []JournalEntry

	// Бежим по строкам
	for rows.Next() {
		var e JournalEntry
		if err := rows.Scan(&e.ID, &e.Content, &e.CreatedAt); err != nil {
			log.Println("Error scanning row:", err)
			continue
		}
		entries = append(entries, e)
	}

	// Если записей нет, возвращаем пустой массив [], а не null
	if entries == nil {
		entries = []JournalEntry{}
	}

	json.NewEncoder(w).Encode(entries)
}

func main() {
	log.Println("Starting application...")
	
	connectDB()
	
	// ВАЖНО: Создаем таблицу
	initStorage()

	// ВАЖНО: Регистрируем маршруты
	http.HandleFunc("/api/status", homeHandler)
	http.HandleFunc("/api/entry", createEntryHandler) 
        http.HandleFunc("/api/entries", getEntriesHandler)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
