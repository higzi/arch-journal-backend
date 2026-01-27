package storage

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/higzi/arch-journal-backend/internal/models"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func (p *Postgres) GetEntries(
	ctx context.Context,
) ([]models.JournalEntry, error) {

	rows, err := p.db.QueryContext(
		ctx,
		`SELECT id, content, created_at
		 FROM journal_entries
		 ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.JournalEntry

	for rows.Next() {
		var e models.JournalEntry
		if err := rows.Scan(&e.ID, &e.Content, &e.CreatedAt); err != nil {
			continue
		}
		entries = append(entries, e)
	}

	if entries == nil {
		entries = []models.JournalEntry{}
	}

	return entries, nil
}

type Postgres struct {
	db *sql.DB
}

func NewPostgres() (*Postgres, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5; i++ {
		if err = db.Ping(); err == nil {
			log.Println("SUCCESS: Connected to PostgreSQL")
			break
		}
		log.Println("Waiting for database...", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, err
	}

	p := &Postgres{db: db}

	if err := p.init(); err != nil {
		return nil, err
	}

	return p, nil
}

func (p *Postgres) init() error {
	query := `
	CREATE TABLE IF NOT EXISTS journal_entries (
		id SERIAL PRIMARY KEY,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := p.db.Exec(query)
	return err
}

func (p *Postgres) CreateEntry(
	ctx context.Context,
	content string,
) (models.JournalEntry, error) {

	var entry models.JournalEntry

	query := `
	INSERT INTO journal_entries (content)
	VALUES ($1)
	RETURNING id, created_at
	`

	err := p.db.
		QueryRowContext(ctx, query, content).
		Scan(&entry.ID, &entry.CreatedAt)

	entry.Content = content
	return entry, err
}


