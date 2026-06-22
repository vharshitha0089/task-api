package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/vharshitha0089/task-api/db"
	"github.com/vharshitha0089/task-api/handlers"
	"github.com/vharshitha0089/task-api/middleware"
	"github.com/vharshitha0089/task-api/store"
)

func main() {
	database, err := db.InitDB("tasks.db")
	if err != nil {
		log.Fatal(err)
	}

	taskStore := store.New(database)
	taskHandler := handlers.New(taskStore)

	r := gin.Default()

	r.Use(middleware.Logger())
	r.Use(middleware.Auth())

	r.GET("/tasks", taskHandler.GetTasks)
	r.GET("/tasks/:id", taskHandler.GetTaskByID)
	r.POST("/tasks", taskHandler.CreateTask)
	r.PUT("/tasks/:id", taskHandler.UpdateTask)
	r.DELETE("/tasks/:id", taskHandler.DeleteTask)

	fmt.Println("Server running on port 8080")

	r.Run(":8080")
}
