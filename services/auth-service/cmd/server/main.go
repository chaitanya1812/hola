package main

import (
	"fmt"
	"hola/pkg/db"
	"hola/services/auth-service/internal/handler"
	"hola/services/auth-service/internal/repository"
	"hola/services/auth-service/internal/service"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

const defaultPort = "8585"

func main() {
	// Initialize database connection
	database, err := db.NewConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Initialize repository
	authRepo := repository.NewAuthRepository(database)

	// Get user-service URL from environment
	userServiceURL := os.Getenv("USER_SERVICE_URL")
	if userServiceURL == "" {
		userServiceURL = "http://localhost:8586"
	}

	// Initialize user client
	userClient := service.NewUserClient(userServiceURL)

	// Initialize service
	authService := service.NewAuthService(authRepo, userClient)

	// Initialize handler
	authHandler := handler.NewHandler(authService)

	// Setup router
	r := gin.Default()

	// Routes
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	r.GET("/hello/:name", authHandler.HelloHandler)
	r.POST("/signup", authHandler.Signup)
	r.POST("/login", authHandler.Login)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Auth service starting on port %s", port)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
