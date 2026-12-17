package controllers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type Authenticator interface {
	Login(ctx context.Context, email, password *string) (models.Session, error)
	Authorize(ctx context.Context, token string) (models.User, error)
}

type AuthController struct {
	svc Authenticator
	log *slog.Logger
}

func NewAuthController(svc Authenticator, log *slog.Logger) *AuthController {
	return &AuthController{svc: svc, log: log}
}

// Login atiende POST /api/v1/auth/login (público). EF2-AC01 a EF2-AC03.
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var in dto.LoginRequest
	if err := decodeJSON(w, r, &in); err != nil {
		logEvent(c.log, r, "auth.login", "invalid_request")
		writeError(w, r, err)
		return
	}
	s, err := c.svc.Login(r.Context(), in.Email, in.Password)
	var ve *models.ValidationError
	switch {
	case err == nil:
		logEvent(c.log, r, "auth.login", "success", "user_id", s.UserID)
		writeJSON(w, http.StatusOK, dto.LoginResponse{AccessToken: s.AccessToken, TokenType: "Bearer", ExpiresAt: s.ExpiresAt})
	case errors.Is(err, models.ErrInvalidCredentials):
		logEvent(c.log, r, "auth.login", "invalid_credentials")
		writeJSON(w, http.StatusUnauthorized, dto.Error{Error: "INVALID_CREDENTIALS", Message: "Correo o contraseña incorrectos."})
	case errors.As(err, &ve):
		logEvent(c.log, r, "auth.login", "invalid_request")
		writeError(w, r, err)
	default:
		logEvent(c.log, r, "auth.login", "error")
		writeError(w, r, err)
	}
}

type adminKey struct{}

// AdminID devuelve el id del ADMIN autenticado por RequireAdmin.
func AdminID(ctx context.Context) string {
	id, _ := ctx.Value(adminKey{}).(string)
	return id
}

// RequireAdmin protege las rutas administrativas: token Bearer válido de un
// usuario activo con rol ADMIN (EF2-AC04, EF2-AC05, D-EF-13).
func (c *AuthController) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := c.svc.Authorize(r.Context(), bearerToken(r))
		var denied *models.AccessDenied
		switch {
		case err == nil:
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), adminKey{}, user.ID)))
		case errors.As(err, &denied):
			result := "unauthenticated"
			if denied.Forbidden() {
				result = "forbidden"
			}
			attrs := []any{"reason", denied.Reason, "method", r.Method, "path", r.URL.Path}
			if denied.UserID != "" {
				attrs = append(attrs, "user_id", denied.UserID)
			}
			logEvent(c.log, r, "auth.denied", result, attrs...)
			if denied.Forbidden() {
				writeJSON(w, http.StatusForbidden, dto.Error{Error: "FORBIDDEN", Message: "No tienes permisos para gestionar solicitudes."})
				return
			}
			w.Header().Set("WWW-Authenticate", `Bearer realm="descubre-barquisimeto"`)
			writeJSON(w, http.StatusUnauthorized, dto.Error{Error: "AUTHENTICATION_REQUIRED", Message: "Debes iniciar sesión para realizar esta operación."})
		default:
			writeError(w, r, err)
		}
	})
}

// bearerToken extrae el token de "Authorization: Bearer <token>". Un esquema
// distinto se trata como token inválido; la cabecera ausente, como token ausente.
func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	scheme, token, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "\x00invalid" // no vacío: se rechaza como invalid_token
	}
	return strings.TrimSpace(token)
}
