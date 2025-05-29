package interfaces

import "league-simulator/internal/models"

type MatchSimulator interface {
	SimulateMatch(homeTeam, awayTeam *models.Team) (int, int)
}
