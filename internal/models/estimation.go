package models

type Estimation struct {
	TeamID      int     `json:"team_id"`
	Position    int     `json:"position"`
	Probability float64 `json:"probability"`
}
