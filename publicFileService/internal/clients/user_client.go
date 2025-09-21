// publicFileService/internal/clients/user_client.go
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
	"log"
	"io"

	"github.com/google/uuid"
)

// UserProfile matches the struct from your userService
type UserProfile struct {
	UserID   uuid.UUID `json:"user_id"`
	Email    string `json:"email"`
	FullName string    `json:"full_name"`
}
type UserResponse struct {
	ID       string `json:"user_id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}
type UserServiceClient struct {
	BaseURL string
	Client  *http.Client
}

func NewUserServiceClient() *UserServiceClient {
	baseURL := os.Getenv("USER_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8082"
	}
	return &UserServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 5 * time.Second},
	}
}

// GetUsersBatch fetches user profiles from the userService's internal endpoint
func (c *UserServiceClient) GetUsersBatch(ctx context.Context, userIDs []string) (map[string]UserResponse, error) {
	// Build the request URL with the correct query parameter format
	url := fmt.Sprintf("%s/internal/users/batch", c.BaseURL)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	// Add the internal request header
	req.Header.Set("X-Internal-Request", "true")
	
	// Join all user IDs into a comma-separated string for the "ids" parameter
	// Don't use URL encoding - let the HTTP client handle it properly
	q := req.URL.Query()
	q.Add("ids", strings.Join(userIDs, ","))
	req.URL.RawQuery = q.Encode()
	
	log.Printf("DEBUG: Making request to: %s", req.URL.String())
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("ERROR: Failed to make request to user service: %v", err)
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		log.Printf("ERROR: User service returned status: %d", resp.StatusCode)
		// Read response body for more error details
		body, _ := io.ReadAll(resp.Body)
		log.Printf("ERROR: Response body: %s", string(body))
		return nil, fmt.Errorf("user service returned status: %d", resp.StatusCode)
	}
	
	var users []UserResponse
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("ERROR: Failed to read response body: %v", err)
		return nil, err
	}
	
	log.Printf("DEBUG: Raw response body: %s", string(body))
	
	if err := json.Unmarshal(body, &users); err != nil {
		log.Printf("ERROR: Failed to decode user service response: %v", err)
		return nil, err
	}
	
	log.Printf("DEBUG: Received %d users from user service", len(users))
	for i, user := range users {
		log.Printf("DEBUG: User %d: ID=%s, FullName='%s', Email='%s'", i, user.ID, user.FullName, user.Email)
	}
	
	// Convert slice to map for easier lookup
	userMap := make(map[string]UserResponse)
	for _, user := range users {
		userMap[user.ID] = user
	}
	
	log.Printf("DEBUG: Processed %d users into map", len(userMap))
	return userMap, nil
}