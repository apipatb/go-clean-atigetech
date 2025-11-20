package main

import (
	"fmt"
	"log"

	"github.com/apipatb/go-clean-atigetech/internal/interfaces"
	"github.com/apipatb/go-clean-atigetech/internal/repository"
	"github.com/apipatb/go-clean-atigetech/internal/usecase"
	"github.com/apipatb/go-clean-atigetech/pkg/config"
	"github.com/apipatb/go-clean-atigetech/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.NewConfig()

	// Initialize dependencies
	userRepo := repository.NewInMemoryUserRepository()
	userUseCase := usecase.NewUserUseCase(userRepo)
	userHandler := interfaces.NewUserHandler(userUseCase)

	// Initialize Gin router
	router := gin.Default()

	// Apply middleware
	router.Use(middleware.CORSMiddleware())

	// Health check endpoint
	router.GET("/health", interfaces.HealthCheck)

	// User endpoints
	usersGroup := router.Group("/users")
	{
		usersGroup.POST("", userHandler.CreateUser)           // Create user
		usersGroup.GET("", userHandler.ListUsers)            // List all users
		usersGroup.GET("/:id", userHandler.GetUser)          // Get user by ID
		usersGroup.DELETE("/:id", userHandler.DeleteUser)    // Delete user
	}

	// Start server
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s (Environment: %s)", serverAddr, cfg.App.Env)

	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
