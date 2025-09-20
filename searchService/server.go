// searchService/server.go
package main

import (
	"log"
	// "os"
	"time"

	"searchService/internal/database"

	"github.com/gin-contrib/cors" 
	"github.com/gin-gonic/gin"
)

func main() {
    // ... (database.LoadConfig(), esClient, repos, and handlers remain the same)

    r := gin.Default()

    // === ADD THE CORS MIDDLEWARE CONFIGURATION HERE ===
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173"},
        AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    }))

    // ... (Auth middleware and the rest of your routes remain the same)

    port := database.GetEnv("SERVER_PORT", "8083")
    log.Printf("Search service running on port %s", port)
    if err := r.Run(":" + port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}