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

	// Initialize dependencies - User
	userRepo := repository.NewInMemoryUserRepository()
	userUseCase := usecase.NewUserUseCase(userRepo)
	userHandler := interfaces.NewUserHandler(userUseCase)

	// Initialize dependencies - Product
	productRepo := repository.NewInMemoryProductRepository()
	productUseCase := usecase.NewProductUseCase(productRepo)
	productHandler := interfaces.NewProductHandler(productUseCase)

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

	// Product endpoints
	productsGroup := router.Group("/products")
	{
		productsGroup.POST("", productHandler.CreateProduct)           // Create product
		productsGroup.GET("", productHandler.ListProducts)            // List all products
		productsGroup.GET("/:id", productHandler.GetProduct)          // Get product by ID
		productsGroup.PUT("/:id", productHandler.UpdateProduct)       // Update product
		productsGroup.DELETE("/:id", productHandler.DeleteProduct)    // Delete product
	}

	// Start server
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s (Environment: %s)", serverAddr, cfg.App.Env)

	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
