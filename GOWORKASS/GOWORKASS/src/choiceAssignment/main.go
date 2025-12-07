package main

import (
	"github.com/gin-gonic/gin"
	"choiceAssignment/handlers"
)

func main() {
	r := gin.Default()

	// Routes
	r.POST("/upload", handlers.UploadFile)
	r.GET("/data", handlers.ViewData)

	// Start the server
	r.Run("localhost:8080")
}
