package interfaces

import "league-simulator/internal/models"

type LeagueManager interface {
	// League management
	PlayWeek(week int) error
	PlayAllLeague() error
	EditMatchResult(matchID, homeGoals, awayGoals int) error
	UpdateStandings(week int) error
	ResetLeague() error

	// Data retrieval
	GetTeams() ([]*models.Team, error)
	GetMatchesByWeek(week int) ([]*models.Match, error)
	GetStandingsByWeek(week int) ([]*models.Standing, error)
	GetEstimations() ([]*models.Estimation, error)

	// Estimation
	EstimateFinalTable(week int) error
}
