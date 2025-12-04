package main

import "net/http"

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var inputTodo TodoInput
	if err := ParseJson(w, r, &inputTodo); err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}

	if err := ValidateTodoInput(inputTodo); err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}

	logger.Info("test input", "value", inputTodo)

}
