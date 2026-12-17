package dto

import "time"

// LoginRequest corresponde al schema LoginRequest. Punteros: ausente ≠ vacío.
type LoginRequest struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

// LoginResponse corresponde al schema LoginResponse.
type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}
