package main

import (
	"log"
	"os"

	"task-manager-api/database"
	"task-manager-api/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	database.ConnectDatabase()

	router := gin.Default()

	router.GET("/health", handlers.HealthCheck)

	router.POST("/tasks", handlers.CreateTask)
	router.GET("/tasks", handlers.GetTasks)
	router.GET("/tasks/:id", handlers.GetTask)
	router.PUT("/tasks/:id", handlers.UpdateTask)
	router.DELETE("/tasks/:id", handlers.DeleteTask)
	router.PATCH("/tasks/:id/complete", handlers.CompleteTask)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router.Run(":" + port)
}