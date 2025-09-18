// searchService/internal/utils/es_client.go
package utils

import (
    "log"
    "os"
	"fmt"
    "github.com/elastic/go-elasticsearch/v8"
)

func NewElasticsearchClient() (*elasticsearch.Client, error) {
    cfg := elasticsearch.Config{
        Addresses: []string{os.Getenv("ELASTICSEARCH_URL")},
        Username:  os.Getenv("ELASTICSEARCH_USERNAME"),
        Password:  os.Getenv("ELASTICSEARCH_PASSWORD"),
    }

    client, err := elasticsearch.NewClient(cfg)
    if err != nil {
        return nil, err
    }

    // Test connection
    res, err := client.Info()
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

    if res.IsError() {
        return nil, fmt.Errorf("elasticsearch error: %s", res.String())
    }

    log.Println("Connected to Elasticsearch successfully")
    return client, nil
}