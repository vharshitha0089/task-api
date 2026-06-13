package main

import (
	"net/http"

	"github.com/vharshitha0089/task-api/handlers"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", handlers.GetTasks)
	mux.HandleFunc("GET /tasks/{id}", handlers.GetTaskByID)
	mux.HandleFunc("POST /tasks", handlers.CreateTask)
	mux.HandleFunc("PUT /tasks/{id}", handlers.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", handlers.DeleteTask)

	http.ListenAndServe(":8080", mux)
}
