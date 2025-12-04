package main

import (
	"net/http"
)

func CreateRouter(todoHandlers *TodoHandlers) http.Handler {

	mux := http.NewServeMux()

	mux.HandleFunc("POST /todos", todoHandlers.CreateTodo)
	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /todos/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("DELETE /todos/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		WriteJson(w, 200, ApiResponse{Status: "ok", Data: globalMetrics})
	})

	return applyMiddlewares(mux, logMiddleware, recoverMiddleware, metricsMiddleware)
}
