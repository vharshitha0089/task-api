package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	//"github.com/gorilla/mux"
	"github.com/vharshitha0089/task-api/models"
	"github.com/vharshitha0089/task-api/store"
)

// GET ALL TASKS
func GetTasks(c *gin.Context) {
	c.JSON(200, store.GetAll())
}

// get task by id
func GetTaskByID(c *gin.Context) {
	id := c.Param("id")

	task, found := store.GetByID(id)

	if !found {
		c.JSON(404, gin.H{
			"error": "Task not found",
		})
		return
	}

	c.JSON(200, task)
}

func CreateTask(c *gin.Context) {
	var task models.Task
	err := c.BindJSON(&task)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid JSON",
		})
		return
	}
	task.CreatedAt = time.Now().Format(time.RFC3339)
	newTask := store.Add(task)
	c.JSON(201, newTask)
}
func UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var updated models.Task
	if err := c.BindJSON(&updated); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid JSON",
		})
		return
	}
	task, found := store.Update(id, updated)
	if !found {
		c.JSON(404, gin.H{
			"error": "Task not found",
		})
		return
	}
	task.UpdatedAt = time.Now().Format(time.RFC3339)
	c.JSON(200, task)
}
func DeleteTask(c *gin.Context) {
	id := c.Param("id")

	deleted := store.Delete(id)

	if !deleted {
		c.JSON(404, gin.H{
			"error": "Task not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "Task deleted successfully",
	})
}

//func GetTasks(w http.ResponseWriter, r *http.Request) {
//	w.Header().Set("Content-Type", "application/json")
//	json.NewEncoder(w).Encode(store.GetAll())
//}

//func GetTaskByID(w http.ResponseWriter, r *http.Request) {
//	vars := mux.Vars(r)
//	id := vars["id"]

//	task, found := store.GetByID(id)
//	if !found {
//		http.Error(w, "Task not found", http.StatusNotFound)
//		return
//	}
//	w.Header().Set("Content-Type", "application/json")
//	json.NewEncoder(w).Encode(task)
//}

//GET TASK BY ID

/*func CreateTask(w http.ResponseWriter, r *http.Request) {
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
	vars := mux.Vars(r)
	id := vars["id"]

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
	vars := mux.Vars(r)
	id := vars["id"]
	if !store.Delete(id) {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Write([]byte("Task deleted successfully"))
}*/
