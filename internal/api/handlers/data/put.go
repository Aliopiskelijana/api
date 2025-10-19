package data

import (
	"context"
	"encoding/json"
	"goapi/internal/api/service/data"
	"goapi/internal/api/repository/models"
	"log"
	"net/http"
	"time"
)

// PutHandler updates an existing record
func PutHandler(w http.ResponseWriter, r *http.Request, logger *log.Logger, ds data.DataService) {
	var d models.Data
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, `{"error":"Invalid JSON body."}`, http.StatusBadRequest)
		return
	}

	// Validate data including ID presence
	if d.ID == 0 {
		http.Error(w, `{"error":"Missing id for update."}`, http.StatusBadRequest)
		return
	}
	if err := ds.ValidateData(&d); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	aff, err := ds.Update(&d, ctx)
	if err != nil {
		logger.Println("Error updating data:", err, d)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
	if aff == 0 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"Resource not found."}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(d); err != nil {
		logger.Println("Error encoding data:", err, d)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
}
