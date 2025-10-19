package data

import (
	"context"
	"encoding/json"
	"goapi/internal/api/repository/models"
	svc "goapi/internal/api/service/data"
	"log"
	"net/http"
	"time"
)

// PostHandler creates a new data record
func PostHandler(w http.ResponseWriter, r *http.Request, logger *log.Logger, ds svc.DataService) {
	var d models.Data
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, `{"error":"Invalid JSON body."}`, http.StatusBadRequest)
		return
	}

	// validate
	if err := ds.ValidateData(&d); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := ds.Create(&d, ctx); err != nil {
		logger.Println("Error creating data:", err)
		http.Error(w, "Internal server error.", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(d); err != nil {
		logger.Println("Error encoding data:", err, d)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
}
