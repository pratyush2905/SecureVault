package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"uploadService/internal/database"
	"uploadService/internal/handler"
	"uploadService/internal/middleware"
	"uploadService/internal/utils"

	"encoding/json"
	"fmt"

	"github.com/google/uuid"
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
	router.Use(middleware.RateLimitMiddleware(middleware.UploadRateLimit))
	router.Use(middleware.AuthMiddleware)

	// Define API routes
	api := router.PathPrefix("/api").Subrouter()

	// Initialize health checker
	utils.InitHealthChecker("upload-service", "1.0.0", db,
		os.Getenv("SEARCH_SERVICE_URL"), os.Getenv("AUTH_SERVICE_URL"))

	// Health check
	api.HandleFunc("/health", utils.HealthHandler).Methods("GET")

	// File operations
	api.HandleFunc("/files", fileHandler.UploadFile).Methods("POST")
	api.HandleFunc("/files/multiple", fileHandler.UploadMultipleFiles).Methods("POST")
	api.HandleFunc("/files", fileHandler.ListFiles).Methods("GET")
	api.HandleFunc("/files/{id}", fileHandler.GetFile).Methods("GET")
	api.HandleFunc("/files/{id}/download", fileHandler.DownloadFile).Methods("GET")
	api.HandleFunc("/files/{id}", fileHandler.DeleteFile).Methods("DELETE")
	// Share toggle (owner only): body: {"is_public": true|false}
	api.HandleFunc("/files/{id}/share", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := uuid.Parse(vars["id"])
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid file id"}`))
			return
		}
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid user id"}`))
			return
		}
		var body struct {
			IsPublic bool `json:"is_public"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid body"}`))
			return
		}
		if err := repo.UpdateSharing(r.Context(), id, userID, body.IsPublic); err != nil {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(fmt.Sprintf(`{"error":"%s"}`, err.Error())))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"updated"}`))
	}).Methods("PATCH")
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
