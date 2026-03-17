package handler

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h *HealthHandler) Check(c *gin.Context) {
	if h.DB == nil {
		log.Println("h.DB is nil in Check")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db is nil"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := h.DB.Ping(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "database not reachable",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
