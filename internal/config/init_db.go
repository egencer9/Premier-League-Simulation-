package config

import (
	"database/sql"
	"log"
)

func InitializeDatabase(db *sql.DB) error {
	// Create teams table
	_, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS teams (
            id INT AUTO_INCREMENT PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            strength FLOAT NOT NULL CHECK (strength >= 0 AND strength <= 1)
        )
    `)
	if err != nil {
		return err
	}

	// Create matches table
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS matches (
            id INT AUTO_INCREMENT PRIMARY KEY,
            week INT NOT NULL,
            home_team_id INT NOT NULL,
            away_team_id INT NOT NULL,
            home_goals INT DEFAULT 0,
            away_goals INT DEFAULT 0,
            played BOOLEAN DEFAULT FALSE,
            FOREIGN KEY (home_team_id) REFERENCES teams(id),
            FOREIGN KEY (away_team_id) REFERENCES teams(id)
        )
    `)
	if err != nil {
		return err
	}

	// Create standings table
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS standings (
            team_id INT NOT NULL,
            week INT NOT NULL,
            played INT DEFAULT 0,
            wins INT DEFAULT 0,
            draws INT DEFAULT 0,
            losses INT DEFAULT 0,
            goals_for INT DEFAULT 0,
            goals_against INT DEFAULT 0,
            points INT DEFAULT 0,
            goal_difference INT DEFAULT 0,
            PRIMARY KEY (team_id, week),
            FOREIGN KEY (team_id) REFERENCES teams(id)
        )
    `)
	if err != nil {
		return err
	}

	// Create estimations table
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS estimations (
            team_id INT NOT NULL,
            position INT NOT NULL CHECK (position >= 1 AND position <= 4),
            probability FLOAT NOT NULL CHECK (probability >= 0 AND probability <= 100),
            PRIMARY KEY (team_id, position),
            FOREIGN KEY (team_id) REFERENCES teams(id)
        )
    `)
	if err != nil {
		return err
	}

	// Insert initial teams if they don't exist
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM teams").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		log.Println("Inserting initial teams...")
		_, err = db.Exec(`
            INSERT INTO teams (name, strength) VALUES
                ('Manchester United', 0.85),
                ('Liverpool', 0.90),
                ('Chelsea', 0.80),
                ('Arsenal', 0.75)
        `)
		if err != nil {
			return err
		}

		// Generate initial matches
		_, err = db.Exec(`
            INSERT INTO matches (week, home_team_id, away_team_id) VALUES
                -- Week 1
                (1, 1, 2), -- Manchester United vs Liverpool
                (1, 3, 4), -- Chelsea vs Arsenal
                -- Week 2
                (2, 1, 3), -- Manchester United vs Chelsea
                (2, 2, 4), -- Liverpool vs Arsenal
                -- Week 3
                (3, 1, 4), -- Manchester United vs Arsenal
                (3, 2, 3), -- Liverpool vs Chelsea
                -- Week 4
                (4, 4, 1), -- Arsenal vs Manchester United
                (4, 3, 2), -- Chelsea vs Liverpool
                -- Week 5
                (5, 2, 1), -- Liverpool vs Manchester United
                (5, 4, 3), -- Arsenal vs Chelsea
                -- Week 6
                (6, 3, 1), -- Chelsea vs Manchester United
                (6, 4, 2)  -- Arsenal vs Liverpool
        `)
		if err != nil {
			return err
		}

		// Initialize standings for all teams at week 0
		_, err = db.Exec(`
            INSERT INTO standings (team_id, week) VALUES
                (1, 0), (2, 0), (3, 0), (4, 0)
        `)
		if err != nil {
			return err
		}
	}

	return nil
}
