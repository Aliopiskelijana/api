package data

import (
	"context"
	"goapi/internal/api/service/data"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DeleteHandler deletes a record specified by ID in the path
func DeleteHandler(w http.ResponseWriter, r *http.Request, logger *log.Logger, ds data.DataService) {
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

	d := &models.Data{ID: id}
	aff, err := ds.Delete(d, ctx)
	if err != nil {
		logger.Println("Error deleting data:", err)
		http.Error(w, "Internal Server error", http.StatusInternalServerError)
		return
	}
	if aff == 0 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"Resource not found."}`))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
