// uploadService/internal/handler/internal_handler.go (New File)
package handler

import (
	"encoding/json"
	"net/http"
	"uploadService/internal/database"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type InternalHandler struct {
    Repo database.FileRepository
}

func NewInternalHandler(repo database.FileRepository) *InternalHandler {
    return &InternalHandler{Repo: repo}
}

// GetUserStorageUsage handles requests for a user's total storage usage.
func (h *InternalHandler) GetUserStorageUsage(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    userIDStr, ok := vars["userID"]
    if !ok {
        http.Error(w, `{"error": "user ID is required"}`, http.StatusBadRequest)
        return
    }

    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        http.Error(w, `{"error": "invalid user ID format"}`, http.StatusBadRequest)
        return
    }

    totalSize, err := h.Repo.GetUserStorageUsage(r.Context(), userID)
    if err != nil {
        http.Error(w, `{"error": "failed to calculate storage"}`, http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]int64{
        "total_storage_used": totalSize,
    })
}