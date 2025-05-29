package services

import (
	"database/sql"
	"errors"
	"league-simulator/internal/interfaces"
	"league-simulator/internal/models"
	"log"
	"sort"
)

// Compile-time check to ensure League implements LeagueManager
var _ interfaces.LeagueManager = (*League)(nil)

type League struct {
	db        *sql.DB
	simulator interfaces.MatchSimulator
}

func NewLeague(db *sql.DB) *League {
	return &League{
		db:        db,
		simulator: NewMatchSimulator(),
	}
}

func (l *League) PlayWeek(week int) error {
	matches, err := l.getUnplayedMatchesByWeek(week)
	if err != nil {
		return err
	}

	for _, match := range matches {
		homeTeam, err := l.getTeamByID(match.HomeTeamID)
		if err != nil {
			return err
		}

		awayTeam, err := l.getTeamByID(match.AwayTeamID)
		if err != nil {
			return err
		}

		homeGoals, awayGoals := l.simulator.SimulateMatch(homeTeam, awayTeam)
		err = l.updateMatchResult(match.ID, homeGoals, awayGoals)
		if err != nil {
			return err
		}
	}

	return l.UpdateStandings(week)
}

func (l *League) UpdateStandings(week int) error {
	// Get all matches for the week
	matches, err := l.getPlayedMatchesByWeek(week)
	if err != nil {
		return err
	}

	// Update standings for each team
	for _, match := range matches {
		err = l.updateTeamStandings(match)
		if err != nil {
			return err
		}
	}

	return nil
}

const SIMULATION_RUNS = 1000 // Minimum number of Monte Carlo simulations

type TeamStanding struct {
	TeamID         int
	Points         int
	GoalDifference int
	GoalsFor       int
}

func (l *League) EstimateFinalTable(week int) error {
	if week < 4 {
		return errors.New("cannot estimate final table before week 4")
	}

	log.Printf("Starting Monte Carlo simulation with %d runs...", SIMULATION_RUNS)

	// Get current standings
	currentStandings, err := l.GetStandingsByWeek(week)
	if err != nil {
		return err
	}

	// Get remaining matches
	remainingMatches, err := l.getRemainingMatches(week)
	if err != nil {
		return err
	}

	log.Printf("Found %d remaining matches to simulate", len(remainingMatches))

	// Initialize position counters for each team
	positionCounts := make(map[int]map[int]int) // teamID -> position -> count
	for _, standing := range currentStandings {
		positionCounts[standing.TeamID] = make(map[int]int)
		for pos := 1; pos <= 4; pos++ {
			positionCounts[standing.TeamID][pos] = 0
		}
	}

	// Run Monte Carlo simulation
	for i := 0; i < SIMULATION_RUNS; i++ {
		if i > 0 && i%100 == 0 {
			log.Printf("Completed %d simulations...", i)
		}

		finalStandings := l.simulateRemainingMatches(currentStandings, remainingMatches)

		// Record positions
		for pos, standing := range finalStandings {
			positionCounts[standing.TeamID][pos+1]++
		}
	}

	log.Printf("Monte Carlo simulation completed. Calculating probabilities...")

	// Calculate and store probabilities
	err = l.storeEstimations(positionCounts)
	if err != nil {
		return err
	}

	log.Printf("Final estimations stored successfully")
	return nil
}

func (l *League) getRemainingMatches(week int) ([]*models.Match, error) {
	rows, err := l.db.Query("SELECT id, week, home_team_id, away_team_id FROM matches WHERE week > ? AND played = false", week)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []*models.Match
	for rows.Next() {
		match := &models.Match{}
		err := rows.Scan(&match.ID, &match.Week, &match.HomeTeamID, &match.AwayTeamID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, nil
}

func (l *League) simulateRemainingMatches(currentStandings []*models.Standing, remainingMatches []*models.Match) []TeamStanding {
	// Create a map of current standings for easy access
	standingsMap := make(map[int]TeamStanding)
	for _, s := range currentStandings {
		standingsMap[s.TeamID] = TeamStanding{
			TeamID:         s.TeamID,
			Points:         s.Points,
			GoalDifference: s.GoalDifference,
			GoalsFor:       s.GoalsFor,
		}
	}

	// Simulate each remaining match
	for _, match := range remainingMatches {
		homeTeam, err := l.getTeamByID(match.HomeTeamID)
		if err != nil {
			continue // Skip this match if we can't get team info
		}
		awayTeam, err := l.getTeamByID(match.AwayTeamID)
		if err != nil {
			continue // Skip this match if we can't get team info
		}

		homeGoals, awayGoals := l.simulator.SimulateMatch(homeTeam, awayTeam)

		// Update standings
		homeStanding := standingsMap[match.HomeTeamID]
		awayStanding := standingsMap[match.AwayTeamID]

		// Update goals
		homeStanding.GoalsFor += homeGoals
		homeStanding.GoalDifference += homeGoals - awayGoals
		awayStanding.GoalsFor += awayGoals
		awayStanding.GoalDifference += awayGoals - homeGoals

		// Update points
		if homeGoals > awayGoals {
			homeStanding.Points += 3
		} else if homeGoals < awayGoals {
			awayStanding.Points += 3
		} else {
			homeStanding.Points += 1
			awayStanding.Points += 1
		}

		standingsMap[match.HomeTeamID] = homeStanding
		standingsMap[match.AwayTeamID] = awayStanding
	}

	// Convert map to slice and sort
	var finalStandings []TeamStanding
	for _, standing := range standingsMap {
		finalStandings = append(finalStandings, standing)
	}

	// Sort by points, then goal difference, then goals for
	sort.Slice(finalStandings, func(i, j int) bool {
		if finalStandings[i].Points != finalStandings[j].Points {
			return finalStandings[i].Points > finalStandings[j].Points
		}
		if finalStandings[i].GoalDifference != finalStandings[j].GoalDifference {
			return finalStandings[i].GoalDifference > finalStandings[j].GoalDifference
		}
		return finalStandings[i].GoalsFor > finalStandings[j].GoalsFor
	})

	return finalStandings
}

func (l *League) storeEstimations(positionCounts map[int]map[int]int) error {
	// Clear existing estimations
	_, err := l.db.Exec("DELETE FROM estimations")
	if err != nil {
		return err
	}

	// Store new estimations
	for teamID, positions := range positionCounts {
		for position, count := range positions {
			probability := float64(count) / float64(SIMULATION_RUNS) * 100
			_, err := l.db.Exec(
				"INSERT INTO estimations (team_id, position, probability) VALUES (?, ?, ?)",
				teamID, position, probability,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (l *League) PlayAllLeague() error {
	currentWeek := 1
	maxWeeks := 6 // For 4 teams, each team plays against others twice

	for currentWeek <= maxWeeks {
		err := l.PlayWeek(currentWeek)
		if err != nil {
			return err
		}
		currentWeek++
	}

	return nil
}

func (l *League) EditMatchResult(matchID, homeGoals, awayGoals int) error {
	err := l.updateMatchResult(matchID, homeGoals, awayGoals)
	if err != nil {
		return err
	}

	match, err := l.getMatchByID(matchID)
	if err != nil {
		return err
	}

	return l.UpdateStandings(match.Week)
}

// Helper functions for database operations

func (l *League) getUnplayedMatchesByWeek(week int) ([]*models.Match, error) {
	rows, err := l.db.Query("SELECT id, week, home_team_id, away_team_id, home_goals, away_goals, played FROM matches WHERE week = ? AND played = false", week)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []*models.Match
	for rows.Next() {
		match := &models.Match{}
		err := rows.Scan(&match.ID, &match.Week, &match.HomeTeamID, &match.AwayTeamID, &match.HomeGoals, &match.AwayGoals, &match.Played)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, nil
}

func (l *League) getPlayedMatchesByWeek(week int) ([]*models.Match, error) {
	rows, err := l.db.Query("SELECT id, week, home_team_id, away_team_id, home_goals, away_goals, played FROM matches WHERE week = ? AND played = true", week)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []*models.Match
	for rows.Next() {
		match := &models.Match{}
		err := rows.Scan(&match.ID, &match.Week, &match.HomeTeamID, &match.AwayTeamID, &match.HomeGoals, &match.AwayGoals, &match.Played)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, nil
}

func (l *League) getTeamByID(id int) (*models.Team, error) {
	team := &models.Team{}
	err := l.db.QueryRow("SELECT id, name, strength FROM teams WHERE id = ?", id).Scan(&team.ID, &team.Name, &team.Strength)
	if err != nil {
		return nil, err
	}
	return team, nil
}

func (l *League) getMatchByID(id int) (*models.Match, error) {
	match := &models.Match{}
	err := l.db.QueryRow("SELECT id, week, home_team_id, away_team_id, home_goals, away_goals, played FROM matches WHERE id = ?", id).Scan(
		&match.ID, &match.Week, &match.HomeTeamID, &match.AwayTeamID, &match.HomeGoals, &match.AwayGoals, &match.Played)
	if err != nil {
		return nil, err
	}
	return match, nil
}

func (l *League) updateMatchResult(matchID, homeGoals, awayGoals int) error {
	_, err := l.db.Exec("UPDATE matches SET home_goals = ?, away_goals = ?, played = true WHERE id = ?",
		homeGoals, awayGoals, matchID)
	return err
}

func (l *League) updateTeamStandings(match *models.Match) error {
	// Update home team standings
	err := l.updateSingleTeamStanding(match.HomeTeamID, match.Week, match.HomeGoals, match.AwayGoals, true)
	if err != nil {
		return err
	}

	// Update away team standings
	return l.updateSingleTeamStanding(match.AwayTeamID, match.Week, match.AwayGoals, match.HomeGoals, false)
}

func (l *League) updateSingleTeamStanding(teamID, week, goalsFor, goalsAgainst int, isHome bool) error {
	var wins, draws, losses int
	if goalsFor > goalsAgainst {
		wins = 1
	} else if goalsFor == goalsAgainst {
		draws = 1
	} else {
		losses = 1
	}

	points := wins*3 + draws
	goalDiff := goalsFor - goalsAgainst

	_, err := l.db.Exec(`
        INSERT INTO standings (team_id, week, played, wins, draws, losses, goals_for, goals_against, points, goal_difference)
        VALUES (?, ?, 1, ?, ?, ?, ?, ?, ?, ?)
        ON DUPLICATE KEY UPDATE
        played = played + 1,
        wins = wins + ?,
        draws = draws + ?,
        losses = losses + ?,
        goals_for = goals_for + ?,
        goals_against = goals_against + ?,
        points = points + ?,
        goal_difference = goal_difference + ?`,
		teamID, week, wins, draws, losses, goalsFor, goalsAgainst, points, goalDiff,
		wins, draws, losses, goalsFor, goalsAgainst, points, goalDiff)

	return err
}

// GetTeams returns all teams in the league
func (l *League) GetTeams() ([]*models.Team, error) {
	rows, err := l.db.Query("SELECT id, name, strength FROM teams")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []*models.Team
	for rows.Next() {
		team := &models.Team{}
		err := rows.Scan(&team.ID, &team.Name, &team.Strength)
		if err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}
	return teams, nil
}

// GetMatchesByWeek returns all matches for a specific week
func (l *League) GetMatchesByWeek(week int) ([]*models.Match, error) {
	rows, err := l.db.Query("SELECT id, week, home_team_id, away_team_id, home_goals, away_goals, played FROM matches WHERE week = ?", week)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []*models.Match
	for rows.Next() {
		match := &models.Match{}
		err := rows.Scan(&match.ID, &match.Week, &match.HomeTeamID, &match.AwayTeamID, &match.HomeGoals, &match.AwayGoals, &match.Played)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, nil
}

// GetStandingsByWeek returns the league standings for a specific week
func (l *League) GetStandingsByWeek(week int) ([]*models.Standing, error) {
	rows, err := l.db.Query(`
        SELECT s.team_id, s.week, s.played, s.wins, s.draws, s.losses, 
               s.goals_for, s.goals_against, s.points, s.goal_difference,
               t.name as team_name
        FROM standings s
        JOIN teams t ON s.team_id = t.id
        WHERE s.week <= ?
        ORDER BY s.points DESC, s.goal_difference DESC, s.goals_for DESC`, week)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var standings []*models.Standing
	for rows.Next() {
		standing := &models.Standing{}
		err := rows.Scan(
			&standing.TeamID, &standing.Week, &standing.Played,
			&standing.Wins, &standing.Draws, &standing.Losses,
			&standing.GoalsFor, &standing.GoalsAgainst,
			&standing.Points, &standing.GoalDifference,
			&standing.TeamName)
		if err != nil {
			return nil, err
		}
		standings = append(standings, standing)
	}
	return standings, nil
}

// GetEstimations returns the final table estimations
func (l *League) GetEstimations() ([]*models.Estimation, error) {
	rows, err := l.db.Query("SELECT team_id, position, probability FROM estimations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var estimations []*models.Estimation
	for rows.Next() {
		estimation := &models.Estimation{}
		err := rows.Scan(&estimation.TeamID, &estimation.Position, &estimation.Probability)
		if err != nil {
			return nil, err
		}
		estimations = append(estimations, estimation)
	}
	return estimations, nil
}

func (l *League) ResetLeague() error {
	// Reset matches to unplayed state
	_, err := l.db.Exec(`
		UPDATE matches 
		SET played = false, 
			home_goals = 0, 
			away_goals = 0
	`)
	if err != nil {
		return err
	}

	// Reset standings to initial state (week 0)
	_, err = l.db.Exec(`
		UPDATE standings 
		SET played = 0,
			wins = 0,
			draws = 0,
			losses = 0,
			goals_for = 0,
			goals_against = 0,
			points = 0,
			goal_difference = 0
		WHERE week = 0
	`)
	if err != nil {
		return err
	}

	// Delete standings for all other weeks
	_, err = l.db.Exec(`
		DELETE FROM standings 
		WHERE week > 0
	`)
	if err != nil {
		return err
	}

	// Clear estimations
	_, err = l.db.Exec(`DELETE FROM estimations`)
	if err != nil {
		return err
	}

	return nil
}
