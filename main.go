package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

//go:embed static/index.html
var static embed.FS

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Store - где хранятся задачи: в JSON-файле (store_file.go) или в PostgreSQL (store_pg.go)
type Store interface {
	List() ([]Todo, error)
	Add(title string) (Todo, error)
	Toggle(id int) error
	Delete(id int) error
	Ping() error
	Kind() string
}

var title = env("APP_TITLE", "Todo API")

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func main() {
	// "todo-api health" - самопроверка для HEALTHCHECK: в scratch нет curl
	if len(os.Args) > 1 && os.Args[1] == "health" {
		resp, err := http.Get("http://localhost:8080/healthz")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}

	// DATABASE_URL задан - работаем с PostgreSQL, иначе - с файлом DATA_FILE
	var store Store
	if url := os.Getenv("DATABASE_URL"); url != "" {
		store = newPgStore(url)
	} else {
		store = newFileStore(env("DATA_FILE", "/data/todos.json"))
	}

	fail := func(w http.ResponseWriter, err error) {
		log.Printf("storage error: %v", err)
		http.Error(w, "storage error", 500)
	}

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page, _ := static.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	http.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := store.Ping(); err != nil {
			http.Error(w, "storage unavailable", 503)
			return
		}
		w.Write([]byte("ok"))
	})
	http.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		host, _ := os.Hostname()
		writeJSON(w, 200, map[string]string{"title": title, "host": host, "storage": store.Kind()})
	})
	http.HandleFunc("GET /api/todos", func(w http.ResponseWriter, r *http.Request) {
		todos, err := store.List()
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, todos)
	})
	http.HandleFunc("POST /api/todos", func(w http.ResponseWriter, r *http.Request) {
		var in Todo
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Title == "" {
			http.Error(w, "title is required", 400)
			return
		}
		todo, err := store.Add(in.Title)
		if err != nil {
			fail(w, err)
			return
		}
		log.Printf("added todo %d: %s", todo.ID, todo.Title)
		writeJSON(w, 201, todo)
	})
	http.HandleFunc("PATCH /api/todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		if err := store.Toggle(id); err != nil {
			fail(w, err)
			return
		}
		todos, _ := store.List()
		writeJSON(w, 200, todos)
	})
	http.HandleFunc("DELETE /api/todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		if err := store.Delete(id); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(204)
	})

	// docker stop шлёт SIGTERM: аккуратно останавливаем сервер
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	srv := &http.Server{Addr: ":8080"}
	go func() {
		<-ctx.Done()
		log.Println("SIGTERM received, shutting down")
		srv.Shutdown(context.Background())
	}()
	log.Printf("todo-api listening on :8080, storage: %s", store.Kind())
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
