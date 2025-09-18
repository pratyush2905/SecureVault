package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthStatus string

const (
	Healthy   HealthStatus = "healthy"
	Unhealthy HealthStatus = "unhealthy"
	Degraded  HealthStatus = "degraded"
)

type HealthCheck struct {
	Service     string                 `json:"service"`
	Status      HealthStatus           `json:"status"`
	Timestamp   time.Time              `json:"timestamp"`
	Version     string                 `json:"version"`
	Uptime      string                 `json:"uptime"`
	Checks      map[string]CheckResult `json:"checks"`
	Environment string                 `json:"environment"`
}

type CheckResult struct {
	Status    HealthStatus `json:"status"`
	Message   string       `json:"message,omitempty"`
	Duration  string       `json:"duration,omitempty"`
	Timestamp time.Time    `json:"timestamp"`
}

type HealthChecker struct {
	service   string
	version   string
	startTime time.Time
	db        *pgxpool.Pool
	searchURL string
	authURL   string
}

var (
	healthChecker *HealthChecker
)

func InitHealthChecker(service, version string, db *pgxpool.Pool, searchURL, authURL string) {
	healthChecker = &HealthChecker{
		service:   service,
		version:   version,
		startTime: time.Now(),
		db:        db,
		searchURL: searchURL,
		authURL:   authURL,
	}
}

func GetHealthStatus() *HealthCheck {
	if healthChecker == nil {
		return &HealthCheck{
			Service:     "upload-service",
			Status:      Unhealthy,
			Timestamp:   time.Now(),
			Version:     "unknown",
			Uptime:      "0s",
			Checks:      map[string]CheckResult{},
			Environment: "unknown",
		}
	}

	checks := make(map[string]CheckResult)
	overallStatus := Healthy

	// Database check
	dbCheck := checkDatabase()
	checks["database"] = dbCheck
	if dbCheck.Status != Healthy {
		overallStatus = Unhealthy
	}

	// Search service check
	searchCheck := checkSearchService()
	checks["search_service"] = searchCheck
	if searchCheck.Status != Healthy {
		if overallStatus == Healthy {
			overallStatus = Degraded
		}
	}

	// Auth service check
	authCheck := checkAuthService()
	checks["auth_service"] = authCheck
	if authCheck.Status != Healthy {
		if overallStatus == Healthy {
			overallStatus = Degraded
		}
	}

	// Storage check
	storageCheck := checkStorage()
	checks["storage"] = storageCheck
	if storageCheck.Status != Healthy {
		overallStatus = Unhealthy
	}

	return &HealthCheck{
		Service:     healthChecker.service,
		Status:      overallStatus,
		Timestamp:   time.Now(),
		Version:     healthChecker.version,
		Uptime:      time.Since(healthChecker.startTime).String(),
		Checks:      checks,
		Environment: getEnvironment(),
	}
}

func checkDatabase() CheckResult {
	start := time.Now()

	if healthChecker.db == nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   "Database connection not initialized",
			Timestamp: time.Now(),
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := healthChecker.db.Ping(ctx)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Database ping failed: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	return CheckResult{
		Status:    Healthy,
		Message:   "Database connection healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

func checkSearchService() CheckResult {
	start := time.Now()

	if healthChecker.searchURL == "" {
		return CheckResult{
			Status:    Unhealthy,
			Message:   "Search service URL not configured",
			Timestamp: time.Now(),
		}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(healthChecker.searchURL + "/api/health")
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Search service unreachable: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Search service returned status %d", resp.StatusCode),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	return CheckResult{
		Status:    Healthy,
		Message:   "Search service healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

func checkAuthService() CheckResult {
	start := time.Now()

	if healthChecker.authURL == "" {
		return CheckResult{
			Status:    Unhealthy,
			Message:   "Auth service URL not configured",
			Timestamp: time.Now(),
		}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(healthChecker.authURL + "/api/health")
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Auth service unreachable: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Auth service returned status %d", resp.StatusCode),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	return CheckResult{
		Status:    Healthy,
		Message:   "Auth service healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

func checkStorage() CheckResult {
	start := time.Now()

	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./uploads"
	}

	// Check if storage directory exists and is writable
	err := os.MkdirAll(storagePath, 0755)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Storage directory not accessible: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	// Test write permissions
	testFile := fmt.Sprintf("%s/.health_check_%d", storagePath, time.Now().Unix())
	err = os.WriteFile(testFile, []byte("health check"), 0644)
	if err != nil {
		return CheckResult{
			Status:    Unhealthy,
			Message:   fmt.Sprintf("Storage directory not writable: %v", err),
			Duration:  duration.String(),
			Timestamp: time.Now(),
		}
	}

	// Clean up test file
	os.Remove(testFile)

	return CheckResult{
		Status:    Healthy,
		Message:   "Storage directory healthy",
		Duration:  duration.String(),
		Timestamp: time.Now(),
	}
}

func getEnvironment() string {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development"
	}
	return env
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	health := GetHealthStatus()

	w.Header().Set("Content-Type", "application/json")

	statusCode := http.StatusOK
	if health.Status == Unhealthy {
		statusCode = http.StatusServiceUnavailable
	} else if health.Status == Degraded {
		statusCode = http.StatusOK // Still operational but with issues
	}

	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(health)
}
