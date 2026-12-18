// Package dto define las estructuras JSON del contrato docs/api/openapi.yaml.
package dto

import "time"

// BookingRequestCreate corresponde al schema BookingRequestCreate.
// Los punteros permiten distinguir "ausente/null" de "vacío".
type BookingRequestCreate struct {
	AccommodationID *string `json:"accommodation_id"`
	TourID          *string `json:"tour_id"`
	ContactName     *string `json:"contact_name"`
	ContactEmail    *string `json:"contact_email"`
	ContactPhone    *string `json:"contact_phone"`
	StartDate       *string `json:"start_date"`
	EndDate         *string `json:"end_date"`
	PeopleCount     *int    `json:"people_count"`
	Observations    *string `json:"observations"`
}

// BookingCreated corresponde al schema BookingCreated (respuesta 201).
type BookingCreated struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// Accommodation es un elemento de GET /accommodations (D-E2-01, SPEC-EF-04 §4.1).
// No incluye slug, booking_authorization_ref, contacto, coordenadas ni is_active.
type Accommodation struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	AccommodationType  string  `json:"accommodation_type"`
	Address            *string `json:"address"`
	Description        *string `json:"description"`
	ListingMode        string  `json:"listing_mode"`
	IsDemo             bool    `json:"is_demo"`
	Locality           *string `json:"locality"`
	Zone               *string `json:"zone"`
	OfficialURL        *string `json:"official_url"`
	VerifiedAt         *string `json:"verified_at"` // YYYY-MM-DD
	VerificationMethod *string `json:"verification_method"`
}

// AccommodationList es la respuesta de GET /accommodations.
type AccommodationList struct {
	Data []Accommodation `json:"data"`
}

// Error corresponde al schema Error.
type Error struct {
	Error   string            `json:"error"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// BookingService es el servicio de una solicitud en BookingRequestAdmin.
type BookingService struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

// BookingRequestAdmin corresponde al schema BookingRequestAdmin (D-EF-02).
type BookingRequestAdmin struct {
	ID           string         `json:"id"`
	Status       string         `json:"status"`
	Service      BookingService `json:"service"`
	ContactName  string         `json:"contact_name"`
	ContactEmail string         `json:"contact_email"`
	ContactPhone *string        `json:"contact_phone"`
	StartDate    string         `json:"start_date"`
	EndDate      *string        `json:"end_date"`
	PeopleCount  int            `json:"people_count"`
	Observations *string        `json:"observations"`
	CreatedAt    time.Time      `json:"created_at"`
}

// BookingAdminList es la respuesta de GET /booking-requests.
type BookingAdminList struct {
	Data       []BookingRequestAdmin `json:"data"`
	Pagination Pagination            `json:"pagination"`
}

// BookingStatusUpdate corresponde al schema BookingStatusUpdate (additionalProperties: false).
type BookingStatusUpdate struct {
	Status *string `json:"status"`
}

// BookingStatusResponse corresponde al schema BookingStatusResponse.
type BookingStatusResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
