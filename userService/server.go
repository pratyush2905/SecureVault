package main

import (
	"log"
	"os"
	"time"
	"userService/internal/database"
	"userService/internal/handler"
	"userService/internal/middleware"
	"userService/internal/utils"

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

	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}
	authClient := utils.NewAuthClient(authServiceURL)

	userRepo := database.NewUserRepository(db)
	userHandler := handler.NewUserHandler(userRepo)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))


	// Group for INTERNAL, service-to-service routes
	internal := r.Group("/internal")
	{
		userGroup := internal.Group("/users")
		// Handles POST /internal/users/profile
		userGroup.POST("/profile", userHandler.CreateUserProfileInternal)
		// Handles GET /internal/users/batch
		userGroup.GET("/batch", userHandler.GetUsersBatch)
	}

	// Group for API, frontend-facing routes
	api := r.Group("/api")
	{
		userGroup := api.Group("/users")
		userGroup.Use(middleware.AuthMiddleware(authClient))
		{
			userGroup.GET("/profile", userHandler.GetProfile)
			userGroup.PUT("/profile", userHandler.UpdateProfile)
			userGroup.GET("/quota", userHandler.GetQuota)
			userGroup.GET("/quota/validate", userHandler.ValidateQuota)
			userGroup.GET("/stats", userHandler.GetStorageStats)
			userGroup.PUT("/settings", userHandler.UpdateSettings)
		}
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