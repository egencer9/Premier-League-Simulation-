package handlers

import (
	"league-simulator/internal/interfaces"

	"github.com/gin-gonic/gin"
)

type InitHandler struct {
	leagueService interfaces.LeagueManager
}

func NewInitHandler(leagueService interfaces.LeagueManager) *InitHandler {
	return &InitHandler{
		leagueService: leagueService,
	}
}

func (h *InitHandler) InitializeLeague(c *gin.Context) {
	// Reset standings to week 0
	err := h.leagueService.ResetLeague()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to initialize league: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "League initialized successfully"})
}
