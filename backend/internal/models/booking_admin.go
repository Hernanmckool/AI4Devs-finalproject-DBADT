package models

import (
	"errors"
	"time"
)

// Tipos de servicio en el contrato (service.type, filtro service_type).
const (
	ServiceTypeAccommodation = "ACCOMMODATION"
	ServiceTypeTour          = "TOUR"
)

// BookingQuery son los parámetros crudos de GET /booking-requests.
type BookingQuery struct {
	Status, ServiceType, From, To, Page, Limit string
}

// BookingFilter son los parámetros ya validados; vacío significa "sin filtrar".
type BookingFilter struct {
	Status      string
	ServiceType string
	From, To    *time.Time
	Limit       int
	Offset      int64
}

// BookingAdmin es una solicitud tal como la ve la administración (D-EF-02).
type BookingAdmin struct {
	ID           string
	Status       string
	ServiceType  string
	ServiceID    string
	ServiceName  string
	ContactName  string
	ContactEmail string
	ContactPhone *string
	StartDate    time.Time
	EndDate      *time.Time
	PeopleCount  int
	Observations *string
	CreatedAt    time.Time
}

// BookingPage es una página del repositorio con el total de coincidencias.
type BookingPage struct {
	Items []BookingAdmin
	Total int
}

// BookingList es la respuesta del servicio, con la paginación calculada.
type BookingList struct {
	Items                          []BookingAdmin
	Page, Limit, Total, TotalPages int
}

// ErrBookingNotFound: la solicitud no existe (→ 404).
var ErrBookingNotFound = errors.New("booking request not found")

// StatusConflict: la solicitud ya fue resuelta (→ 409 INVALID_STATUS_TRANSITION).
type StatusConflict struct {
	Current, Requested string
}

func (e *StatusConflict) Error() string {
	return "invalid status transition from " + e.Current + " to " + e.Requested
}
