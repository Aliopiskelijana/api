package data

import (
	"context"
	"encoding/json"
	"goapi/internal/api/service/data"
	"goapi/internal/api/repository/models"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// GetByIDHandler returns a single data record by ID
func GetByIDHandler(w http.ResponseWriter, r *http.Request, logger *log.Logger, ds data.DataService) {
	// Expect URL like /data/{id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, `{"error":"Invalid ID in path."}`, http.StatusBadRequest)
		return
	}
	idStr := parts[len(parts)-1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error":"Invalid ID specified."}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rec, err := ds.ReadOne(id, ctx)
	if err != nil {
		logger.Println("Error reading data:", err)
		http.Error(w, "Internal Server error", http.StatusInternalServerError)
		return
	}
	if rec == nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"Resource not found."}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rec); err != nil {
		logger.Println("Error encoding data:", err, rec)
		http.Error(w, "Internal Server error", http.StatusInternalServerError)
		return
	}
}
