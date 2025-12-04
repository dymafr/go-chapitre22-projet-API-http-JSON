package main

import "net/http"

type TodoHandlers struct {
	todoStore *TodoStore
}

func NewTodoHandlers(todoStore *TodoStore) *TodoHandlers {
	return &TodoHandlers{
		todoStore: todoStore,
	}
}

func (t *TodoHandlers) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var inputTodo TodoInput
	if err := ParseJson(w, r, &inputTodo); err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}

	if err := ValidateTodoInput(inputTodo); err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}

	todo, err := t.todoStore.Create(r.Context(), inputTodo)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}
	WriteJson(w, 200, ApiResponse{Status: "ok", Data: todo})

	logger.Info("test input", "value", inputTodo)

}
