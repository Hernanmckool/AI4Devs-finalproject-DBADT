// Package config lee la configuración desde variables de entorno (.env.example).
package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("API_PORT"),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL es obligatoria (ver .env.example)")
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg, nil
}
