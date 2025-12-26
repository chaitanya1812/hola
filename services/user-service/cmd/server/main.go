package main

import (
	"fmt"
	"hola/pkg/db"
	"hola/services/user-service/internal/handler"
	"hola/services/user-service/internal/repository"
	"hola/services/user-service/internal/service"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

const defaultPort = "8586"

func main() {
	// Initialize database connection
	database, err := db.NewConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Initialize repository
	userRepo := repository.NewUserRepository(database)

	// Initialize service
	userService := service.NewUserService(userRepo)

	// Initialize handler
	userHandler := handler.NewHandler(userService)

	// Setup router
	r := gin.Default()

	// Routes
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	
	r.POST("/users", userHandler.CreateUser)
	r.GET("/users/email/:email", userHandler.GetUserByEmail)
	r.GET("/users/:id", userHandler.GetUserByID)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("User service starting on port %s", port)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
