package handlers

import (
	"league-simulator/internal/interfaces"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type StandingsHandler struct {
	leagueService interfaces.LeagueManager
}

func NewStandingsHandler(leagueService interfaces.LeagueManager) *StandingsHandler {
	return &StandingsHandler{leagueService: leagueService}
}

func (h *StandingsHandler) GetStandings(c *gin.Context) {
	weekStr := c.Param("week")
	week, err := strconv.Atoi(weekStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid week number"})
		return
	}

	standings, err := h.leagueService.GetStandingsByWeek(week)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, standings)
}
