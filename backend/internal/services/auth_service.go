package services

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

// Reglas de autenticación (SPEC-EF-02 §3, ADR-P01, D-EF-13, D-EF-15).
const (
	TokenIssuer       = "descubre-barquisimeto-api"
	TokenTTL          = 8 * time.Hour
	BcryptCost        = 12
	MinSecretBytes    = 32
	MinPasswordLength = 12
	maxPasswordBytes  = 72 // límite de bcrypt
)

// UserRepository accede a la tabla users.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (models.User, error)
	FindByID(ctx context.Context, id string) (models.User, error)
	Create(ctx context.Context, u models.NewUser) (models.User, error)
}

type AuthService struct {
	repo   UserRepository
	secret []byte
	now    func() time.Time
	// dummyHash iguala el tiempo de respuesta cuando el correo no existe, para
	// no revelar qué cuentas existen (EF2-AC02).
	dummyHash []byte
}

// NewAuthService exige un secreto de al menos 32 bytes (D-EF-15).
func NewAuthService(repo UserRepository, secret []byte) (*AuthService, error) {
	if len(secret) < MinSecretBytes {
		return nil, fmt.Errorf("AUTH_SECRET debe tener al menos %d bytes", MinSecretBytes)
	}
	dummy, err := bcrypt.GenerateFromPassword([]byte("descubre-barquisimeto-dummy"), BcryptCost)
	if err != nil {
		return nil, err
	}
	return &AuthService{repo: repo, secret: secret, now: time.Now, dummyHash: dummy}, nil
}

// WithClock sustituye el reloj (pruebas de expiración).
func (s *AuthService) WithClock(now func() time.Time) *AuthService {
	s.now = now
	return s
}

type adminClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// NormalizeEmail aplica la regla de SPEC-EF-02 §3: minúsculas y sin espacios.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Login valida las credenciales de un ADMIN activo y emite un JWT HS256 de 8 h.
// Correo inexistente, contraseña incorrecta, cuenta inactiva o sin rol ADMIN
// devuelven el mismo ErrInvalidCredentials.
func (s *AuthService) Login(ctx context.Context, email, password *string) (models.Session, error) {
	fields := map[string]string{}
	if email == nil || strings.TrimSpace(*email) == "" {
		fields["email"] = "El correo electrónico es obligatorio."
	} else if !isText(*email) {
		fields["email"] = invalidText
	}
	if password == nil || *password == "" {
		fields["password"] = "La contraseña es obligatoria."
	}
	if len(fields) > 0 {
		return models.Session{}, &models.ValidationError{Message: "Revisa los datos de acceso.", Fields: fields}
	}

	u, err := s.repo.FindByEmail(ctx, NormalizeEmail(*email))
	if errors.Is(err, models.ErrUserNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(*password))
		return models.Session{}, models.ErrInvalidCredentials
	}
	if err != nil {
		return models.Session{}, err
	}
	if len(*password) > maxPasswordBytes || u.PasswordHash == "" ||
		bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(*password)) != nil ||
		!u.IsActive || u.Role != models.RoleAdmin {
		return models.Session{}, models.ErrInvalidCredentials
	}

	now := s.now()
	exp := now.Add(TokenTTL)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, adminClaims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			Issuer:    TokenIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}).SignedString(s.secret)
	if err != nil {
		return models.Session{}, fmt.Errorf("sign token: %w", err)
	}
	return models.Session{UserID: u.ID, AccessToken: token, ExpiresAt: exp.UTC().Truncate(time.Second)}, nil
}

// Authorize verifica el token (firma HS256, iss, exp) y, en la base, que el
// usuario existe, está activo y es ADMIN (D-EF-13). Devuelve *models.AccessDenied
// si se rechaza.
func (s *AuthService) Authorize(ctx context.Context, token string) (models.User, error) {
	if token == "" {
		return models.User{}, &models.AccessDenied{Reason: models.ReasonMissingToken}
	}
	var claims adminClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(TokenIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.now),
	)
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return models.User{}, &models.AccessDenied{Reason: models.ReasonExpiredToken}
	case err != nil:
		return models.User{}, &models.AccessDenied{Reason: models.ReasonInvalidToken}
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return models.User{}, &models.AccessDenied{Reason: models.ReasonInvalidToken}
	}

	u, err := s.repo.FindByID(ctx, claims.Subject)
	if errors.Is(err, models.ErrUserNotFound) {
		return models.User{}, &models.AccessDenied{Reason: models.ReasonInactiveUser, UserID: claims.Subject}
	}
	if err != nil {
		return models.User{}, err
	}
	if !u.IsActive {
		return models.User{}, &models.AccessDenied{Reason: models.ReasonInactiveUser, UserID: u.ID}
	}
	if u.Role != models.RoleAdmin {
		return models.User{}, &models.AccessDenied{Reason: models.ReasonNotAdmin, UserID: u.ID}
	}
	return u, nil
}

// AccountService da de alta cuentas ADMIN desde la línea de comandos (sin registro público).
type AccountService struct {
	repo UserRepository
	cost int
}

func NewAccountService(repo UserRepository) *AccountService {
	return &AccountService{repo: repo, cost: BcryptCost}
}

// CreateAdmin valida los datos, cifra la contraseña con bcrypt y crea la cuenta.
// Si el correo ya existe devuelve ErrEmailTaken sin modificar la cuenta existente.
func (s *AccountService) CreateAdmin(ctx context.Context, name, email, password string) (models.User, error) {
	fields := map[string]string{}
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		fields["ADMIN_NAME"] = "Es obligatorio."
	case !isText(name) || utf8.RuneCountInString(name) > 200:
		fields["ADMIN_NAME"] = "Debe ser texto de como máximo 200 caracteres."
	}
	email = NormalizeEmail(email)
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		fields["ADMIN_EMAIL"] = "Debe ser un correo electrónico válido."
	}
	switch {
	case utf8.RuneCountInString(password) < MinPasswordLength:
		fields["ADMIN_PASSWORD"] = fmt.Sprintf("Debe tener al menos %d caracteres.", MinPasswordLength)
	case len(password) > maxPasswordBytes:
		fields["ADMIN_PASSWORD"] = fmt.Sprintf("Debe ocupar como máximo %d bytes.", maxPasswordBytes)
	}
	if len(fields) > 0 {
		return models.User{}, &models.ValidationError{Message: "Datos de la cuenta no válidos.", Fields: fields}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return models.User{}, err
	}
	return s.repo.Create(ctx, models.NewUser{Name: name, Email: email, PasswordHash: string(hash), Role: models.RoleAdmin})
}
