package main

import (
	"league-simulator/internal/config"
	"league-simulator/internal/handlers"
	"league-simulator/internal/services"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize configuration
	cfg := config.NewConfig()

	// Initialize database connection
	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize database schema and data
	err = config.InitializeDatabase(db)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Create league service
	leagueService := services.NewLeague(db)

	// Initialize Gin router
	r := gin.Default()

	// Initialize handlers
	teamHandler := handlers.NewTeamHandler(leagueService)
	matchHandler := handlers.NewMatchHandler(leagueService)
	standingsHandler := handlers.NewStandingsHandler(leagueService)
	estimationHandler := handlers.NewEstimationHandler(leagueService)
	initHandler := handlers.NewInitHandler(leagueService)

	// Define routes
	r.POST("/init", initHandler.InitializeLeague)
	r.GET("/teams", teamHandler.GetTeams)
	r.GET("/matches/week/:week", matchHandler.GetMatchesByWeek)
	r.POST("/play/week/:week", matchHandler.PlayWeek)
	r.POST("/play/all", matchHandler.PlayAllLeague)
	r.PUT("/matches/:id", matchHandler.EditMatchResult)
	r.GET("/standings/week/:week", standingsHandler.GetStandings)
	r.GET("/estimations", estimationHandler.GetEstimations)
	r.POST("/calculate-estimations", estimationHandler.CalculateEstimations)

	// Start server
	log.Printf("Starting server on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
