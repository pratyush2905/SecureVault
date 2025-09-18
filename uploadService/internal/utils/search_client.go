package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type SearchClient struct {
	baseURL    string
	httpClient *http.Client
}

type FileDocument struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	MIMEType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	UploadedAt   time.Time `json:"uploaded_at"`
	IsPublic     bool      `json:"is_public"`
	UploaderName string    `json:"uploader_name,omitempty"`
	Tags         []string  `json:"tags,omitempty"`
	Content      string    `json:"content,omitempty"`
}

func NewSearchClient(baseURL string) *SearchClient {
	if baseURL == "" {
		baseURL = "http://localhost:8083"
	}

	return &SearchClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *SearchClient) IndexFile(file FileDocument) error {
	url := fmt.Sprintf("%s/api/search/internal/index", c.baseURL)

	data, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("failed to marshal file data: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Request", "true")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("search service returned status %d", resp.StatusCode)
	}

	return nil
}

func (c *SearchClient) DeleteFile(fileID string) error {
	url := fmt.Sprintf("%s/api/search/internal/%s", c.baseURL, fileID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Internal-Request", "true")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("search service delete returned status %d", resp.StatusCode)
	}
	return nil
}
