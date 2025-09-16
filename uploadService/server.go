package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"uploadService/internal/database"
	"uploadService/internal/handler"
	"uploadService/internal/middleware"

	"encoding/json"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize database
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	log.Println("Database connected successfully")

	// Create repository and handler
	db := database.GetDB()
	repo := database.NewPGFileRepository(db)
	fileHandler := handler.NewFileHandler(repo)

	// Create router
	router := mux.NewRouter()

	// Apply middleware
	router.Use(middleware.LoggingMiddleware)
	router.Use(middleware.AuthMiddleware)

	// Define API routes
	api := router.PathPrefix("/api").Subrouter()

	// Health check
	api.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	}).Methods("GET")

	// File operations
	api.HandleFunc("/files", fileHandler.UploadFile).Methods("POST")
	api.HandleFunc("/files", fileHandler.ListFiles).Methods("GET")
	api.HandleFunc("/files/{id}", fileHandler.GetFile).Methods("GET")
	api.HandleFunc("/files/{id}/download", fileHandler.DownloadFile).Methods("GET")
	api.HandleFunc("/files/{id}", fileHandler.DeleteFile).Methods("DELETE")
	api.HandleFunc("/stats", fileHandler.GetStats).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("-----REST API server started at http://localhost:%s-----", port)
	log.Printf("📁 File storage path: %s", os.Getenv("STORAGE_PATH"))
	log.Fatal(server.ListenAndServe())
}
