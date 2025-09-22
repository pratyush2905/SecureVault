package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type UserServiceClient struct {
	BaseURL string
	Client  *http.Client
}

func NewUserServiceClient() *UserServiceClient {
	baseURL := os.Getenv("USER_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://user-service:8082" // Default for Docker
	}
	return &UserServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

func (c *UserServiceClient) CreateUserProfile(ctx context.Context, userID, fullName string) error {
	url := c.BaseURL + "/internal/users/profile"
	
	requestBody, err := json.Marshal(map[string]string{
		"user_id":   userID,
		"full_name": fullName,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Request", "true")

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("userService returned status %d when creating profile", resp.StatusCode)
	}
	return nil
}