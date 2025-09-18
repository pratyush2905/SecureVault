// searchService/internal/database/repository.go
package database

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    // "strconv"
    "strings"
    "time"

    "searchService/internal/models"
    "github.com/elastic/go-elasticsearch/v8"
    "github.com/elastic/go-elasticsearch/v8/esapi"
    "github.com/google/uuid"
)

type SearchRepository struct {
    es *elasticsearch.Client
}

func NewSearchRepository(es *elasticsearch.Client) *SearchRepository {
    return &SearchRepository{es: es}
}

func (r *SearchRepository) IndexFile(file models.FileDocument) error {
    data, err := json.Marshal(file)
    if err != nil {
        return err
    }

    req := esapi.IndexRequest{
        Index:      "files",
        DocumentID: file.ID.String(),
        Body:       strings.NewReader(string(data)),
        Refresh:    "true",
    }

    res, err := req.Do(context.Background(), r.es)
    if err != nil {
        return err
    }
    defer res.Body.Close()

    if res.IsError() {
        return fmt.Errorf("elasticsearch error: %s", res.String())
    }

    return nil
}

func (r *SearchRepository) SearchFiles(req models.SearchRequest, userID uuid.UUID) (*models.SearchResponse, error) {
    query := r.buildSearchQuery(req, userID)
    
    var buf strings.Builder
    if err := json.NewEncoder(&buf).Encode(query); err != nil {
        return nil, err
    }

    searchReq := esapi.SearchRequest{
        Index: []string{"files"},
        Body:  strings.NewReader(buf.String()),
        From:  func() *int { v := (req.Page - 1) * req.PageSize; return &v }(),
        Size:  func() *int { v := req.PageSize; return &v }(),
    }

    res, err := searchReq.Do(context.Background(), r.es)
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

    if res.IsError() {
        return nil, fmt.Errorf("elasticsearch error: %s", res.String())
    }

    return r.parseSearchResponse(res, req.Page, req.PageSize)
}

func (r *SearchRepository) buildSearchQuery(req models.SearchRequest, userID uuid.UUID) map[string]interface{} {
    mustClauses := []map[string]interface{}{}
    filterClauses := []map[string]interface{}{}

    // Text search
    if req.Query != "" {
        mustClauses = append(mustClauses, map[string]interface{}{
            "multi_match": map[string]interface{}{
                "query":  req.Query,
                "fields": []string{"filename", "original_name", "tags"},
                "type":   "best_fields",
            },
        })
    }

    // MIME type filter
    if req.MIMEType != "" {
        mustClauses = append(mustClauses, map[string]interface{}{
            "term": map[string]interface{}{
                "mime_type": req.MIMEType,
            },
        })
    }

    // Size range filter
    if req.MinSize > 0 || req.MaxSize > 0 {
        sizeRange := map[string]interface{}{}
        if req.MinSize > 0 {
            sizeRange["gte"] = req.MinSize
        }
        if req.MaxSize > 0 {
            sizeRange["lte"] = req.MaxSize
        }
        mustClauses = append(mustClauses, map[string]interface{}{
            "range": map[string]interface{}{
                "size": sizeRange,
            },
        })
    }

    // Date range filter
    if !req.StartDate.IsZero() || !req.EndDate.IsZero() {
        dateRange := map[string]interface{}{}
        if !req.StartDate.IsZero() {
            dateRange["gte"] = req.StartDate.Format(time.RFC3339)
        }
        if !req.EndDate.IsZero() {
            dateRange["lte"] = req.EndDate.Format(time.RFC3339)
        }
        mustClauses = append(mustClauses, map[string]interface{}{
            "range": map[string]interface{}{
                "uploaded_at": dateRange,
            },
        })
    }

    // Uploader filter
    if req.Uploader != "" {
        mustClauses = append(mustClauses, map[string]interface{}{
            "term": map[string]interface{}{
                "uploader_name": req.Uploader,
            },
        })
    }

    // Security filter - user can only see their files or public files
    filterClauses = append(filterClauses, map[string]interface{}{
        "bool": map[string]interface{}{
            "should": []map[string]interface{}{
                {"term": map[string]interface{}{"user_id": userID.String()}},
                {"term": map[string]interface{}{"is_public": true}},
            },
        },
    })

    query := map[string]interface{}{
        "query": map[string]interface{}{
            "bool": map[string]interface{}{
                "must":   mustClauses,
                "filter": filterClauses,
            },
        },
    }

    return query
}

func (r *SearchRepository) parseSearchResponse(res *esapi.Response, page, pageSize int) (*models.SearchResponse, error) {
    var searchResult map[string]interface{}
    if err := json.NewDecoder(res.Body).Decode(&searchResult); err != nil {
        return nil, err
    }

    hits := searchResult["hits"].(map[string]interface{})
    total := int64(hits["total"].(map[string]interface{})["value"].(float64))
    hitsArray := hits["hits"].([]interface{})

    var results []models.FileDocument
    for _, hit := range hitsArray {
        hitMap := hit.(map[string]interface{})
        source := hitMap["_source"].(map[string]interface{})
        
        var file models.FileDocument
        jsonData, _ := json.Marshal(source)
        if err := json.Unmarshal(jsonData, &file); err != nil {
            log.Printf("Error unmarshaling hit: %v", err)
            continue
        }
        results = append(results, file)
    }

    took := int64(searchResult["took"].(float64))

    return &models.SearchResponse{
        Results:    results,
        Total:      total,
        Page:       page,
        PageSize:   pageSize,
        TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
        Took:       took,
    }, nil
}

func (r *SearchRepository) GetFilterOptions(userID uuid.UUID) (*models.FilterOptions, error) {
    // Return empty options for now - implement aggregations later
    return &models.FilterOptions{
        MIMETypes:  []string{"text/plain", "application/pdf", "image/jpeg", "image/png"},
        Uploaders:  []string{"pratyush2025@gmail.com"},
        SizeRanges: []string{"0-1MB", "1MB-10MB", "10MB-100MB", "100MB+"},
    }, nil
}

func (r *SearchRepository) DeleteFile(fileID uuid.UUID) error {
    req := esapi.DeleteRequest{
        Index:      "files",
        DocumentID: fileID.String(),
    }

    res, err := req.Do(context.Background(), r.es)
    if err != nil {
        return err
    }
    defer res.Body.Close()

    if res.IsError() && res.StatusCode != 404 {
        return fmt.Errorf("elasticsearch error: %s", res.String())
    }

    return nil
}