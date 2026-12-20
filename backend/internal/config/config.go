// Package config lee la configuración desde variables de entorno (.env.example).
package config

import (
	"errors"
	"fmt"
	"os"
)

// MinAuthSecretBytes es la longitud mínima de AUTH_SECRET (D-EF-15).
const MinAuthSecretBytes = 32

type Config struct {
	DatabaseURL string
	Port        string
	AuthSecret  []byte
	// LoginProxyToken (opcional) solo se define en el despliegue público.
	LoginProxyToken string
}

// Load exige DATABASE_URL, API_PORT y AUTH_SECRET (≥ 32 bytes). Sin valores por
// defecto: un puerto supuesto podría ser el de otro proyecto, y un secreto
// supuesto sería un secreto versionado.
func Load() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("API_PORT"),
		AuthSecret:  []byte(os.Getenv("AUTH_SECRET")),

		LoginProxyToken: os.Getenv("LOGIN_PROXY_TOKEN"),
	}
	// Vercel (runtime Go) indica el puerto en PORT; en local se usa API_PORT.
	if cfg.Port == "" {
		cfg.Port = os.Getenv("PORT")
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL es obligatoria (ver .env.example)")
	}
	if cfg.Port == "" {
		return cfg, errors.New("API_PORT es obligatoria (ver .env.example); en Vercel se usa PORT")
	}
	if len(cfg.AuthSecret) < MinAuthSecretBytes {
		return cfg, fmt.Errorf("AUTH_SECRET es obligatoria y debe tener al menos %d bytes; genera una con: openssl rand -base64 48", MinAuthSecretBytes)
	}
	return cfg, nil
}
