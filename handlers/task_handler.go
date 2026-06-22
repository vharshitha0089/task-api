package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vharshitha0089/task-api/models"
	"github.com/vharshitha0089/task-api/store"
)

type TaskHandler struct {
	store *store.Store
}

func New(store *store.Store) *TaskHandler {
	return &TaskHandler{
		store: store,
	}
}

func (h *TaskHandler) GetTasks(c *gin.Context) {
	tasks := h.store.GetAll()
	c.JSON(200, tasks)
}

func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id := c.Param("id")

	task, found := h.store.GetByID(id)
	if !found {
		c.JSON(404, gin.H{
			"error": "task not found",
		})
		return
	}

	c.JSON(200, task)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var task models.Task

	if err := c.BindJSON(&task); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid JSON",
		})
		return
	}

	if task.Title == "" {
		c.JSON(400, gin.H{
			"error": "title is required",
		})
		return
	}

	if task.Status == "" {
		task.Status = "pending"
	}

	task.CreatedAt = time.Now().Format(time.RFC3339)

	newTask := h.store.Add(task)

	c.JSON(201, newTask)
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var updated models.Task

	if err := c.BindJSON(&updated); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid JSON",
		})
		return
	}

	updated.UpdatedAt = time.Now().Format(time.RFC3339)

	task, found := h.store.Update(id, updated)
	if !found {
		c.JSON(404, gin.H{
			"error": "task not found",
		})
		return
	}

	c.JSON(200, task)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")

	if !h.store.Delete(id) {
		c.JSON(404, gin.H{
			"error": "task not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "task deleted successfully",
	})
}
