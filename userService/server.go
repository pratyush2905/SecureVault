// userService/server.go
package main

import (
	"userService/internal/database"
	"userService/internal/handler"
	"userService/internal/middleware"
	"userService/internal/utils"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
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

	userRepo := database.NewUserRepository(db)
	userHandler := handler.NewUserHandler(userRepo)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173"}, // frontend origin
        AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    }))

	r.POST("/api/users/internal/profile", userHandler.CreateUserProfileInternal)
	
	// User routes with authentication
	user := r.Group("/api/users")
	user.Use(middleware.AuthMiddleware(authClient)) // Pass auth client to middleware
	{
		user.GET("/profile", userHandler.GetProfile)
		user.PUT("/profile", userHandler.UpdateProfile)
		user.GET("/quota", userHandler.GetQuota)
		user.GET("/quota/validate", userHandler.ValidateQuota)
		user.GET("/stats", userHandler.GetStorageStats)
		user.PUT("/settings", userHandler.UpdateSettings)
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("User service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}