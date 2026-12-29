package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// fileStore хранит задачи в одном JSON-файле, например /data/todos.json
type fileStore struct {
	mu   sync.Mutex
	path string
}

func newFileStore(path string) *fileStore { return &fileStore{path: path} }

func (s *fileStore) Kind() string { return "file " + s.path }

func (s *fileStore) load() []Todo {
	todos := []Todo{}
	if b, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(b, &todos)
	}
	return todos
}

func (s *fileStore) save(todos []Todo) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(todos)
	return os.WriteFile(s.path, b, 0o644)
}

func (s *fileStore) List() ([]Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(), nil
}

func (s *fileStore) Add(title string) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	todos := s.load()
	t := Todo{ID: 1, Title: title}
	for _, x := range todos {
		if x.ID >= t.ID {
			t.ID = x.ID + 1
		}
	}
	return t, s.save(append(todos, t))
}

func (s *fileStore) Toggle(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	todos := s.load()
	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = !todos[i].Done
		}
	}
	return s.save(todos)
}

func (s *fileStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Todo{}
	for _, x := range s.load() {
		if x.ID != id {
			out = append(out, x)
		}
	}
	return s.save(out)
}

func (s *fileStore) Ping() error { return nil }
