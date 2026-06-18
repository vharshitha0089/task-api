package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	//"github.com/gorilla/mux"

	"github.com/vharshitha0089/task-api/handlers"
	"github.com/vharshitha0089/task-api/middleware"
	"github.com/vharshitha0089/task-api/store"
)

func main() {
	//	r := mux.NewRouter()
	store.InitDB()
	r := gin.Default() //it adds two middlewares also logger and recover if i want only one use gin.new
	r.Use(middleware.Logger())

	r.Use(middleware.Auth())
	r.GET("/tasks", handlers.GetTasks)
	r.GET("/tasks/:id", handlers.GetTaskByID)
	r.POST("/tasks", handlers.CreateTask)
	r.PUT("/tasks/:id", handlers.UpdateTask)
	r.DELETE("/tasks/:id", handlers.DeleteTask)

	fmt.Println("Server running on port 8080")

	r.Run(":8080")
}
