package models

import (
	"errors"
	"time"
)

// Roles de usuario (DC-02). En el MVP solo se crean cuentas ADMIN.
const (
	RoleAdmin   = "ADMIN"
	RoleTourist = "TOURIST"
)

// User es una cuenta de la tabla users. PasswordHash nunca sale de la API.
type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Role         string
	IsActive     bool
}

// NewUser es una cuenta ya validada, con la contraseña cifrada con bcrypt.
type NewUser struct {
	Name         string
	Email        string
	PasswordHash string
	Role         string
}

// Session es el resultado de un login correcto (schema LoginResponse).
type Session struct {
	UserID      string
	AccessToken string
	ExpiresAt   time.Time
}

var (
	// ErrUserNotFound: no existe un usuario con ese correo o id.
	ErrUserNotFound = errors.New("user not found")
	// ErrEmailTaken: el correo ya pertenece a otra cuenta (alta de ADMIN).
	ErrEmailTaken = errors.New("email already registered")
	// ErrInvalidCredentials: correo o contraseña incorrectos, usuario inexistente,
	// inactivo o sin rol ADMIN. Siempre la misma respuesta (EF2-AC02).
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Motivos de un acceso denegado (SPEC-EF-02 §3.1, campo reason del log).
const (
	ReasonMissingToken = "missing_token"
	ReasonInvalidToken = "invalid_token"
	ReasonExpiredToken = "expired_token"
	ReasonInactiveUser = "inactive_user"
	ReasonNotAdmin     = "not_admin"
)

// AccessDenied describe por qué se rechaza una petición administrativa:
// 401 si falta una identidad válida y activa, 403 si no tiene rol ADMIN.
type AccessDenied struct {
	Reason string
	UserID string // solo si el token era válido
}

func (e *AccessDenied) Error() string { return "access denied: " + e.Reason }

// Forbidden indica si la respuesta es 403 (identidad válida, rol insuficiente).
func (e *AccessDenied) Forbidden() bool { return e.Reason == ReasonNotAdmin }
