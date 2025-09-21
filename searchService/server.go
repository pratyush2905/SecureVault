package main

import (
	"log"
	"os"
	"time"

	"searchService/internal/database"
	"searchService/internal/handler"
	"searchService/internal/middleware"
	"searchService/internal/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	database.LoadConfig()

	esClient, err := utils.NewElasticsearchClient()
	if err != nil {
		log.Fatal("Failed to connect to Elasticsearch:", err)
	}

	searchRepo := database.NewSearchRepository(esClient)
	searchHandler := handler.NewSearchHandler(searchRepo)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}
	authClient := utils.NewAuthClient(authServiceURL)

	// Public health check
	r.GET("/health", searchHandler.HealthCheck)

	// Group for PUBLIC-FACING, authenticated routes
	api := r.Group("/api")
	{
		searchGroup := api.Group("/search")
		searchGroup.Use(middleware.AuthMiddleware(authClient))
		searchGroup.GET("", searchHandler.SearchFiles)
		searchGroup.GET("/filters", searchHandler.GetFilterOptions)
	}

	// Group for INTERNAL, service-to-service routes
	internal := r.Group("/internal")
	{
		searchGroup := internal.Group("/search")
		searchGroup.POST("/index", searchHandler.IndexFile)
		searchGroup.DELETE("/:id", searchHandler.DeleteFile)
	}

	port := database.GetEnv("SERVER_PORT", "8083")
	log.Printf("Search service running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}