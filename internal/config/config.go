package config

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
}

func NewConfig() *Config {
	return &Config{
		DBUser:     "root",
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBHost:     "127.0.0.1",
		DBPort:     "3306",
		DBName:     "premier_league",
	}
}

func (c *Config) GetDSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName
}

func InitDB(config *Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", config.GetDSN())
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
