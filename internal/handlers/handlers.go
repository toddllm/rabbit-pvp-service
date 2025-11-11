package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/toddllm/rabbit-pvp-service/internal/matchmaking"
)

type Handler struct {
	matchmaker *matchmaking.Matchmaker
	logger     *zap.SugaredLogger
}

func New(mm *matchmaking.Matchmaker, logger *zap.SugaredLogger) *Handler {
	return &Handler{matchmaker: mm, logger: logger}
}

func (h *Handler) JoinQueue(c *gin.Context) {
	var req struct {
		PlayerID string `json:"player_id"`
		Rating   int    `json:"rating"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.matchmaker.JoinQueue(c.Request.Context(), req.PlayerID, req.Rating); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to join queue"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "queued"})
}

func (h *Handler) LeaveQueue(c *gin.Context) {
	var req struct {
		PlayerID string `json:"player_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.matchmaker.LeaveQueue(c.Request.Context(), req.PlayerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to leave queue"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "left queue"})
}

func (h *Handler) GetMatches(c *gin.Context) {
	matches, err := h.matchmaker.GetMatches(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get matches"})
		return
	}
	c.JSON(http.StatusOK, matches)
}

func (h *Handler) GetMatch(c *gin.Context) {
	matchID := c.Param("match_id")
	match, err := h.matchmaker.GetMatch(c.Request.Context(), matchID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Match not found"})
		return
	}
	c.JSON(http.StatusOK, match)
}

func (h *Handler) GetRankings(c *gin.Context) {
	c.JSON(http.StatusOK, []gin.H{})
}

func (h *Handler) GetPlayerRanking(c *gin.Context) {
	playerID := c.Param("player_id")
	rating, err := h.matchmaker.GetRanking(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get ranking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"player_id": playerID,
		"rating":    rating,
	})
}
