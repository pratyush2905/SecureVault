// searchService/server.go
package main

import (
    "log"
    "os"

    "searchService/internal/database"
    "searchService/internal/handler"
    "searchService/internal/middleware"
    "searchService/internal/utils"
    "github.com/gin-gonic/gin"
)

func main() {
    database.LoadConfig()

    // Create Elasticsearch client
    esClient, err := utils.NewElasticsearchClient()
    if err != nil {
        log.Fatal("Failed to connect to Elasticsearch:", err)
    }

    searchRepo := database.NewSearchRepository(esClient)
    searchHandler := handler.NewSearchHandler(searchRepo)

    r := gin.Default()

    // Auth middleware
    authServiceURL := os.Getenv("AUTH_SERVICE_URL")
    if authServiceURL == "" {
        authServiceURL = "http://localhost:8081"
    }
    authClient := utils.NewAuthClient(authServiceURL)
    
    // Search routes with authentication
    search := r.Group("/api/search")
    search.Use(middleware.AuthMiddleware(authClient))
    {
        search.GET("", searchHandler.SearchFiles)
        search.GET("/filters", searchHandler.GetFilterOptions)
    }
    
    r.GET("/api/health", searchHandler.HealthCheck)
    
    // Internal endpoints for indexing
    r.POST("/api/search/internal/index", searchHandler.IndexFile)

    port := database.GetEnv("SERVER_PORT", "8083")
    log.Printf("Search service running on port %s", port)
    if err := r.Run(":" + port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}