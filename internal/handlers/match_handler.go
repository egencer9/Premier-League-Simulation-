package handlers

import (
	"league-simulator/internal/interfaces"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	leagueService interfaces.LeagueManager
}

func NewMatchHandler(leagueService interfaces.LeagueManager) *MatchHandler {
	return &MatchHandler{leagueService: leagueService}
}

func (h *MatchHandler) GetMatchesByWeek(c *gin.Context) {
	weekStr := c.Param("week")
	week, err := strconv.Atoi(weekStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid week number"})
		return
	}

	matches, err := h.leagueService.GetMatchesByWeek(week)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, matches)
}

func (h *MatchHandler) PlayWeek(c *gin.Context) {
	weekStr := c.Param("week")
	week, err := strconv.Atoi(weekStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid week number"})
		return
	}

	err = h.leagueService.PlayWeek(week)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Week played successfully"})
}

func (h *MatchHandler) PlayAllLeague(c *gin.Context) {
	err := h.leagueService.PlayAllLeague()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "All league matches played successfully"})
}

func (h *MatchHandler) EditMatchResult(c *gin.Context) {
	matchIDStr := c.Param("id")
	matchID, err := strconv.Atoi(matchIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID"})
		return
	}

	var request struct {
		HomeGoals int `json:"home_goals"`
		AwayGoals int `json:"away_goals"`
	}

	if err := c.BindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	err = h.leagueService.EditMatchResult(matchID, request.HomeGoals, request.AwayGoals)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Match result updated successfully"})
}
