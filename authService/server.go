// server.go
package main

import (
    "authService/internal/database"
    "authService/internal/handler"
    "authService/internal/middleware"
    "log"
    "os"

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

    authRepo := database.NewAuthRepository(db)
    authHandler := handler.NewAuthHandler(authRepo)

    r := gin.Default()

    // Auth routes
    r.POST("/api/auth/register", authHandler.Register)
    r.POST("/api/auth/login", authHandler.Login)
    
    // Protected routes
    auth := r.Group("/api/auth")
    auth.Use(middleware.AuthMiddleware())
    {
        auth.GET("/profile", authHandler.Profile)
		auth.GET("/validate", authHandler.ValidateToken)
    }

    port := os.Getenv("SERVER_PORT")
    if port == "" {
        port = "8081"
    }

    log.Printf("Auth service running on port %s", port)
    if err := r.Run(":" + port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}