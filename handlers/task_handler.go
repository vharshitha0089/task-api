package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/vharshitha0089/task-api/models"
	"github.com/vharshitha0089/task-api/store"
)

func GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.GetAll())
}

func GetTaskByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	task, found := store.GetByID(id)
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func CreateTask(w http.ResponseWriter, r *http.Request) {
	var task models.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	task.CreatedAt = time.Now().Format(time.RFC3339)

	newTask := store.Add(task)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

func UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var updated models.Task

	err := json.NewDecoder(r.Body).Decode(&updated)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	task, found := store.Update(id, updated)
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if !store.Delete(id) {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Write([]byte("Task deleted successfully"))
}
