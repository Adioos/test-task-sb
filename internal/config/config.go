package config

import (
	"errors"
	"os"
)

type Config struct {
	DBURL   string
	AppPort string
}

func Load() (*Config, error) {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, errors.New("DB_URL is not set")
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8080"
	}

	return &Config{
		DBURL:   dbURL,
		AppPort: appPort,
	}, nil
}
