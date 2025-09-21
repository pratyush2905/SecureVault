package main

import (
	"adminService/internal/database"
	"adminService/internal/handler"
	"adminService/internal/middleware"
	"adminService/internal/utils"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	db, err := database.NewDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Create auth client
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}

	authClient := utils.NewAuthClient(authServiceURL)

	adminRepo := database.NewAdminRepository(db)
	adminHandler := handler.NewAdminHandler(adminRepo)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check (no auth required)
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"service":   "admin-service",
			"timestamp": "2025-09-18T10:00:00Z",
		})
	})

	// Admin routes with authentication
	admin := r.Group("/api/admin")
	admin.Use(middleware.AdminAuthMiddleware(authClient))
	{
		// System statistics
		admin.GET("/stats", adminHandler.GetSystemStats)

		// User management
		admin.GET("/users", adminHandler.GetAllUsers)
		admin.GET("/users/:id", adminHandler.GetUser)
		admin.POST("/users", adminHandler.CreateUser)
		admin.PUT("/users/:id", adminHandler.UpdateUser)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)

		// File management
		admin.GET("/files", adminHandler.GetAllFiles)
		admin.DELETE("/files/:id", adminHandler.DeleteFile)

		// Quota management
		admin.GET("/users/:id/quota", adminHandler.GetUserQuota)
		admin.PUT("/users/:id/quota", adminHandler.UpdateUserQuota)
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8084"
	}

	log.Printf("Admin service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
