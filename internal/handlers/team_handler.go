package handlers

import (
	"league-simulator/internal/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	leagueService interfaces.LeagueManager
}

func NewTeamHandler(leagueService interfaces.LeagueManager) *TeamHandler {
	return &TeamHandler{leagueService: leagueService}
}

func (h *TeamHandler) GetTeams(c *gin.Context) {
	teams, err := h.leagueService.GetTeams()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, teams)
}
