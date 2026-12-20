package config_test

import (
	"strings"
	"testing"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/config"
)

// D-EF-15: sin AUTH_SECRET de al menos 32 bytes la API no arranca. Tampoco hay
// puerto por defecto: podría ser el de otro proyecto.
func TestLoad_RequiresSecretAndPort(t *testing.T) {
	cases := map[string]struct{ db, port, secret, want string }{
		"sin DATABASE_URL":  {"", "8081", strings.Repeat("s", 32), "DATABASE_URL"},
		"sin API_PORT":      {"postgres://x", "", strings.Repeat("s", 32), "API_PORT"},
		"sin AUTH_SECRET":   {"postgres://x", "8081", "", "AUTH_SECRET"},
		"AUTH_SECRET corta": {"postgres://x", "8081", strings.Repeat("s", 31), "AUTH_SECRET"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tc.db)
			t.Setenv("API_PORT", tc.port)
			t.Setenv("AUTH_SECRET", tc.secret)
			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, se esperaba mención a %s", err, tc.want)
			}
			if tc.secret != "" && strings.Contains(err.Error(), tc.secret) {
				t.Errorf("el error no debe incluir el secreto")
			}
		})
	}
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("API_PORT", "8081")
	t.Setenv("AUTH_SECRET", strings.Repeat("s", 32))
	if cfg, err := config.Load(); err != nil || len(cfg.AuthSecret) != 32 {
		t.Fatalf("configuración válida rechazada: %v", err)
	}
}

func TestLoad_PortFallbackAndLoginToken(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("AUTH_SECRET", strings.Repeat("s", 32))
	t.Setenv("API_PORT", "")
	t.Setenv("PORT", "3000")
	t.Setenv("LOGIN_PROXY_TOKEN", "")
	cfg, err := config.Load()
	if err != nil || cfg.Port != "3000" || cfg.LoginProxyToken != "" {
		t.Fatalf("PORT de Vercel no aceptado: %+v %v", cfg.Port, err)
	}
	t.Setenv("API_PORT", "8081")
	t.Setenv("LOGIN_PROXY_TOKEN", "tok")
	if cfg, _ := config.Load(); cfg.Port != "8081" || cfg.LoginProxyToken != "tok" {
		t.Fatalf("API_PORT debe tener prioridad y el token leerse: %+v", cfg)
	}
}
