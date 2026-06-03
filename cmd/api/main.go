package main

import (
	"log"
	"os"

	"go-auth-service/internal/config"
	"go-auth-service/internal/handlers"
	"go-auth-service/internal/middleware"
	"go-auth-service/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// Initialize Database connection
	config.ConnectDB()

	// Auto-migrate models
	err := config.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Failed to auto-migrate Database: ", err)
	}

	// Initialize Router
	r := gin.Default()

	// Public Routes
	api := r.Group("/api/auth")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)
	}

	// Protected Routes
	protected := r.Group("/api/auth")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/logout", handlers.Logout)
		protected.DELETE("/account", handlers.DeleteAccount)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	r.Run(":" + port)
}
