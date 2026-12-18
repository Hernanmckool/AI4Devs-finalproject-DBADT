// Package models contiene las entidades de dominio y los errores compartidos
// entre las capas Controller → Service → Repository.
package models

import (
	"errors"
	"time"
)

// Estados de una solicitud de reserva (DC-13).
const (
	StatusPending   = "PENDING"
	StatusConfirmed = "CONFIRMED"
	StatusRejected  = "REJECTED"
)

// ServiceType indica a qué tipo de servicio se refiere una solicitud (DC-10).
type ServiceType int

const (
	ServiceAccommodation ServiceType = iota + 1
	ServiceTour
)

// NewBookingRequest es una solicitud ya validada por el Service, lista para persistir.
type NewBookingRequest struct {
	ServiceType  ServiceType
	ServiceID    string // UUID del alojamiento o del tour
	ContactName  string
	ContactEmail string
	ContactPhone *string
	StartDate    time.Time
	EndDate      *time.Time // solo alojamientos
	PeopleCount  int
	Observations *string
}

// BookingRequestCreated es el resultado persistido que se devuelve al visitante.
type BookingRequestCreated struct {
	ID        string
	Status    string
	CreatedAt time.Time
}

// Accommodation es la vista pública de un alojamiento activo (D-E2-01, SPEC-EF-04 §4.1).
type Accommodation struct {
	ID                 string
	Name               string
	AccommodationType  string
	Address            *string
	Description        *string
	ListingMode        string
	IsDemo             bool
	Locality           *string
	Zone               *string
	OfficialURL        *string
	VerifiedAt         *time.Time
	VerificationMethod *string
}

// Modalidades de un alojamiento (D-EF-17).
const (
	ListingDirectory      = "DIRECTORIO"
	ListingBookingEnabled = "SOLICITUD_HABILITADA"
)

// AccommodationTypes es el dominio de accommodation_type (000004).
var AccommodationTypes = []string{"HOTEL", "POSADA", "APARTAHOTEL", "APARTAMENTO", "CASA_VACACIONAL", "ALQUILER_TEMPORAL", "OTRO"}

// AccommodationQuery son los filtros crudos de GET /accommodations.
type AccommodationQuery struct {
	Type, Locality, ListingMode string
}

// AccommodationFilter son los filtros ya validados; "" significa sin filtro.
type AccommodationFilter struct {
	Type, Locality, ListingMode string
}

// ErrServiceNotAvailable: el alojamiento o tour no existe o está inactivo (→ 404).
var ErrServiceNotAvailable = errors.New("service not available")

// ValidationError agrupa los errores de validación por campo (→ 400).
type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string { return "validation error: " + e.Message }
