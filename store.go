package main

import (
	"context"
	"sync"
	"time"
)

type TodoStore struct {
	mu     sync.RWMutex
	data   map[int]*Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		data:   make(map[int]*Todo),
		nextID: 1,
	}
}

func (s *TodoStore) Create(ctx context.Context, todoInput TodoInput) (*Todo, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	nextID := s.nextID
	s.nextID++

	todo := &Todo{
		Id:        nextID,
		Title:     todoInput.Title,
		Done:      todoInput.Done,
		CreatedAt: time.Now(),
	}

	s.data[nextID] = todo

	return todo, nil
}
