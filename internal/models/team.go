package models

type Team struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Strength float64 `json:"strength"`
}
