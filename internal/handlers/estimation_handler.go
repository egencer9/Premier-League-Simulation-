package handlers

import (
	"league-simulator/internal/interfaces"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EstimationHandler struct {
	leagueService interfaces.LeagueManager
}

func NewEstimationHandler(leagueService interfaces.LeagueManager) *EstimationHandler {
	return &EstimationHandler{leagueService: leagueService}
}

func (h *EstimationHandler) GetEstimations(c *gin.Context) {
	estimations, err := h.leagueService.GetEstimations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, estimations)
}

func (h *EstimationHandler) CalculateEstimations(c *gin.Context) {
	weekStr := c.DefaultQuery("week", "4")
	week, err := strconv.Atoi(weekStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid week number"})
		return
	}

	err = h.leagueService.EstimateFinalTable(week)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Estimations calculated successfully"})
}
