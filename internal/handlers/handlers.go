package handlers

import (
	"net/http"
	"time"

	"stocky-backend/internal/model"
	"stocky-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{Svc: svc}
}

// POST /reward
func (h *Handler) PostReward(c *gin.Context) {
	var req model.Reward
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return
	}
	req.Timestamp = time.Now().UTC()
	if err := h.Svc.CreateReward(c, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Reward created successfully"})
}

// GET /today-stocks/:userId
func (h *Handler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")
	rewards, err := h.Svc.GetTodayRewards(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": userID, "rewards": rewards})
}

// GET /historical-inr/:userId
func (h *Handler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")
	data, err := h.Svc.GetHistoricalINR(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":    userID,
		"historical": data,
	})
}

// GET /stats/:userId
func (h *Handler) GetUserStats(c *gin.Context) {
	userID := c.Param("userId")
	stats, err := h.Svc.GetUserStats(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"stats":   stats,
	})
}
