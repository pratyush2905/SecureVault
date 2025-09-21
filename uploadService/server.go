package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"uploadService/internal/database"
	"uploadService/internal/handler"
	"uploadService/internal/middleware"
	"uploadService/internal/utils"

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
    internalHandler := handler.NewInternalHandler(repo) 

    router := mux.NewRouter()

    // --- INTERNAL SERVICE-TO-SERVICE ROUTE ---
    internalRouter := router.PathPrefix("/internal").Subrouter()
    internalRouter.HandleFunc("/users/{userID}/storage", internalHandler.GetUserStorageUsage).Methods("GET")
	internalRouter.HandleFunc("/files/public", fileHandler.ListPublicFiles).Methods("GET")

	// --- PUBLIC ENDPOINTS (NO AUTH MIDDLEWARE) ---
	// These routes will NOT have the AuthMiddleware but will have CORS and Logging.
	public := router.PathPrefix("/public").Subrouter()
	public.Use(middleware.CORSMiddleware, middleware.LoggingMiddleware)
	public.HandleFunc("/files/{id}", fileHandler.GetPublicFile).Methods("GET", "OPTIONS")
	public.HandleFunc("/download/{id}", fileHandler.DownloadPublicFile).Methods("GET")
	// public.HandleFunc("/files", fileHandler.ListPublicFiles).Methods("GET", "OPTIONS")

	// --- PROTECTED API ENDPOINTS (REQUIRE AUTH) ---
	api := router.PathPrefix("/api").Subrouter()

	// Apply middleware to all protected routes in the correct order.
	// CORS must come first to handle preflight OPTIONS requests.
	api.Use(middleware.CORSMiddleware)
	api.Use(middleware.LoggingMiddleware)
	api.Use(middleware.RateLimitMiddleware(middleware.UploadRateLimit))
	api.Use(middleware.AuthMiddleware)

	// Health check
	api.HandleFunc("/health", utils.HealthHandler).Methods("GET", "OPTIONS")

	// File operations (protected)
	// "OPTIONS" is added to the Methods() list for all endpoints that will be called from the browser.
	api.HandleFunc("/files", fileHandler.ListFiles).Methods("GET", "OPTIONS")
	api.HandleFunc("/files", fileHandler.HandleUploads).Methods("POST", "OPTIONS")
	api.HandleFunc("/files/{id}", fileHandler.GetFile).Methods("GET", "OPTIONS")
	api.HandleFunc("/files/{id}/download", fileHandler.DownloadFile).Methods("GET", "OPTIONS")
	api.HandleFunc("/files/{id}", fileHandler.DeleteFile).Methods("DELETE", "OPTIONS")
	api.HandleFunc("/stats", fileHandler.GetStats).Methods("GET", "OPTIONS")
	
	// Share toggle (owner only)
    // NOTE: For better organization, this inline function could be moved into your `handler` package.
	api.HandleFunc("/files/{id}/share", func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := uuid.Parse(vars["id"])
		if err != nil {
			http.Error(w, `{"error":"invalid file id"}`, http.StatusBadRequest)
			return
		}
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
			return
		}
		var body struct {
			IsPublic bool `json:"is_public"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
			return
		}
		if err := repo.UpdateSharing(r.Context(), id, userID, body.IsPublic); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"updated"}`))
	}).Methods("PATCH", "OPTIONS")


	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // The frontend seems to be calling 8080, changed from 8083 for consistency
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("-----REST API server started at http://localhost:%s-----", port)
	log.Printf("📁 File storage path: %s", os.Getenv("STORAGE_PATH"))
	log.Fatal(server.ListenAndServe())
}