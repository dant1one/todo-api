package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq" // драйвер PostgreSQL
)

// pgStore хранит задачи в таблице todos базы PostgreSQL
type pgStore struct{ db *sql.DB }

func newPgStore(url string) *pgStore {
	db, err := sql.Open("postgres", url)
	if err != nil {
		log.Fatal(err)
	}
	// база может стартовать дольше приложения: ждём до 30 секунд
	for i := 1; ; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		if i == 30 {
			log.Fatalf("database unavailable: %v", err)
		}
		log.Printf("waiting for database (%d/30): %v", i, err)
		time.Sleep(time.Second)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS todos (
		id    SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		done  BOOLEAN NOT NULL DEFAULT false)`)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("connected to PostgreSQL")
	return &pgStore{db: db}
}

func (s *pgStore) Kind() string { return "postgres" }

func (s *pgStore) Ping() error { return s.db.Ping() }

func (s *pgStore) List() ([]Todo, error) {
	rows, err := s.db.Query(`SELECT id, title, done FROM todos ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	todos := []Todo{}
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

func (s *pgStore) Add(title string) (Todo, error) {
	t := Todo{Title: title}
	err := s.db.QueryRow(`INSERT INTO todos (title) VALUES ($1) RETURNING id`, title).Scan(&t.ID)
	return t, err
}

func (s *pgStore) Toggle(id int) error {
	_, err := s.db.Exec(`UPDATE todos SET done = NOT done WHERE id = $1`, id)
	return err
}

func (s *pgStore) Delete(id int) error {
	_, err := s.db.Exec(`DELETE FROM todos WHERE id = $1`, id)
	return err
}
