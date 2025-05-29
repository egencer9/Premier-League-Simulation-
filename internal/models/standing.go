package models

type Standing struct {
	TeamID         int    `json:"team_id"`
	TeamName       string `json:"team_name"`
	Week           int    `json:"week"`
	Played         int    `json:"played"`
	Wins           int    `json:"wins"`
	Draws          int    `json:"draws"`
	Losses         int    `json:"losses"`
	GoalsFor       int    `json:"goals_for"`
	GoalsAgainst   int    `json:"goals_against"`
	Points         int    `json:"points"`
	GoalDifference int    `json:"goal_difference"`
}
