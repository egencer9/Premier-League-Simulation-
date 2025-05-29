package services

import (
	"league-simulator/internal/models"
	"math/rand"
	"time"
)

type MatchSimulator struct{}

func NewMatchSimulator() *MatchSimulator {
	return &MatchSimulator{}
}

func (s *MatchSimulator) SimulateMatch(homeTeam, awayTeam *models.Team) (int, int) {
	rand.Seed(time.Now().UnixNano())

	// Base goals are influenced by team strength
	homeBaseGoals := int(homeTeam.Strength * 3.0) // Maximum of 3 base goals
	awayBaseGoals := int(awayTeam.Strength * 2.5) // Slightly lower for away team

	// Add some randomness
	homeGoals := homeBaseGoals + rand.Intn(2)
	awayGoals := awayBaseGoals + rand.Intn(2)

	return homeGoals, awayGoals
}
