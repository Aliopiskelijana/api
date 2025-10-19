package data

import (
	"context"
	"encoding/json"
	"goapi/internal/api/service/data"
	"goapi/internal/api/repository/models"
	"log"
	"net/http"
	"strconv"
	"time"
)

// GetHandler returns a paginated list of data
func GetHandler(w http.ResponseWriter, r *http.Request, logger *log.Logger, ds data.DataService) {
	page := 0
	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil {
			http.Error(w, `{"error":"Invalid page specified."}`, http.StatusBadRequest)
			return
		}
		page = p
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := ds.ReadMany(page, 10, ctx)
	if err != nil {
		logger.Println("Could not get data:", err)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
	if len(rows) == 0 {
        // return empty JSON array instead of 404
        rows = rows[:0]
        w.WriteHeader(http.StatusOK)
        if err := json.NewEncoder(w).Encode(rows); err != nil {
            http.Error(w, "Internal Server error.", http.StatusInternalServerError)
        }
        return
    }`))
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rows); err != nil {
		logger.Println("Error encoding data:", err)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
}
