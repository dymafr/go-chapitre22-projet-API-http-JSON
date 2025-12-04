package main

import (
	"encoding/json"
	"net/http"
)

func CreateRouter() http.Handler {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /todos/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("DELETE /todos/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(globalMetrics)
	})

	return applyMiddlewares(mux, logMiddleware, recoverMiddleware, metricsMiddleware)
}
