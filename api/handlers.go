package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"pomojka/storage/postgres"
	"strconv"
)

type Handlers struct {
	storage *postgres.Storage
}

func NewHandlers(store *postgres.Storage) *Handlers {
	return &Handlers{storage: store}
}

func (h *Handlers) FindFilesByMinSize(w http.ResponseWriter, r *http.Request) {
	sizeStr := r.URL.Query().Get("min_size")
	if sizeStr == "" {
		http.Error(w, "missing min_size parameter", http.StatusBadRequest)
		return
	}

	size, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid min_size format: %v", err), http.StatusBadRequest)
		return
	}

	files, err := h.storage.FindFilesByMinSize(size)
	if err != nil {
		http.Error(w, fmt.Sprintf("database error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}
