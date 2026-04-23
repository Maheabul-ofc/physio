package handler

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	DB *pgxpool.Pool
}

func NewHealthHandler(db *pgxpool.Pool) *HealthHandler {
	if db == nil {
		log.Println("NewHealthHandler received nil db")
	}
	return &HealthHandler{DB: db}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, H{"status": "ok"})
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil {
		log.Println("h.DB is nil in Check")
		writeJSON(w, http.StatusInternalServerError, H{"error": "db is nil"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := h.DB.Ping(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"status": "database not reachable"})
		return
	}

	writeJSON(w, http.StatusOK, H{"status": "ok"})
}
