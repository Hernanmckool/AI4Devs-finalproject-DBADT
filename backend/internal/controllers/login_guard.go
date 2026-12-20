package controllers

import (
	"crypto/subtle"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
)

// Cabeceras que el frontend (Server Action de login) envía a la API en el
// despliegue público. El navegador nunca las ve.
const (
	LoginProxyTokenHeader = "X-Login-Proxy-Token"
	LoginClientIPHeader   = "X-Login-Client-IP"
)

// LoginGuard protege POST /auth/login en el despliegue público (deploy/vercel-demo):
//   - solo acepta peticiones con el token compartido LOGIN_PROXY_TOKEN, de modo que
//     el login no puede atacarse directamente contra la URL pública de la API;
//   - limita los intentos fallidos por IP de cliente (la que reenvía el frontend).
//
// Sin token configurado (instalación local) no hace nada: el comportamiento del MVP
// no cambia. El límite vive en memoria de cada instancia; en Vercel lo complementa
// la regla de rate limiting del firewall sobre /admin/login.
type LoginGuard struct {
	token  []byte
	max    int
	window time.Duration
	now    func() time.Time

	mu    sync.Mutex
	fails map[string][]time.Time
}

// NewLoginGuard devuelve nil si token está vacío (guardián desactivado).
func NewLoginGuard(token string, maxFails int, window time.Duration) *LoginGuard {
	if token == "" {
		return nil
	}
	return &LoginGuard{token: []byte(token), max: maxFails, window: window, now: time.Now, fails: map[string][]time.Time{}}
}

// WithClock sustituye el reloj (pruebas).
func (g *LoginGuard) WithClock(now func() time.Time) *LoginGuard { g.now = now; return g }

// Wrap aplica el guardián a un handler. Con g == nil devuelve el handler tal cual.
func (g *LoginGuard) Wrap(next http.HandlerFunc) http.HandlerFunc {
	if g == nil {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(LoginProxyTokenHeader)), g.token) != 1 {
			writeJSON(w, http.StatusForbidden, dto.Error{Error: "FORBIDDEN", Message: "Inicia sesión desde el panel de administración."})
			return
		}
		key := r.Header.Get(LoginClientIPHeader)
		if key == "" {
			key = "desconocida"
		}
		if wait := g.retryAfter(key); wait > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			writeJSON(w, http.StatusTooManyRequests, dto.Error{Error: "TOO_MANY_ATTEMPTS", Message: "Demasiados intentos fallidos. Espera unos minutos."})
			return
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next(rec, r)
		if rec.status == http.StatusUnauthorized {
			g.recordFailure(key)
		}
	}
}

// retryAfter devuelve cuánto falta para volver a intentar, o 0 si se permite.
func (g *LoginGuard) retryAfter(key string) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	recent := g.prune(key, now)
	if len(recent) < g.max {
		return 0
	}
	return recent[0].Add(g.window).Sub(now)
}

func (g *LoginGuard) recordFailure(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	g.fails[key] = append(g.prune(key, now), now)
}

// prune descarta los fallos fuera de la ventana (y las claves vacías).
func (g *LoginGuard) prune(key string, now time.Time) []time.Time {
	kept := g.fails[key][:0]
	for _, t := range g.fails[key] {
		if now.Sub(t) < g.window {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(g.fails, key)
		return nil
	}
	g.fails[key] = kept
	return kept
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
