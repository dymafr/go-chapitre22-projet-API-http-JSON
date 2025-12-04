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

func (s *TodoStore) Delete(ctx context.Context, todoId int) bool {
	if ctx.Err() != nil {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[todoId]; ok == false {
		return false
	}

	delete(s.data, todoId)
	return true
}

func (s *TodoStore) Get(ctx context.Context, todoId int) (*Todo, bool) {
	if ctx.Err() != nil {
		return nil, false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, ok := s.data[todoId]
	if ok == false {
		return nil, false
	} else {
		return todo, true
	}
}

func (s *TodoStore) List(ctx context.Context) []*Todo {
	if ctx.Err() != nil {
		return nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	todos := make([]*Todo, 0, len(s.data))
	for _, todo := range s.data {
		todos = append(todos, todo)
	}

	return todos

}
