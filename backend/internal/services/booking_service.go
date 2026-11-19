// Package services concentra las reglas de negocio (README §2.2).
package services

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

const dateLayout = "2006-01-02"

// Límites alineados con las columnas de la migración 000001 (D-E2-06).
const (
	maxNameLen  = 200
	maxEmailLen = 254
	maxPhoneLen = 30
	maxObsLen   = 2000
)

// BookingRepository es el puerto de persistencia que necesita el Service.
type BookingRepository interface {
	// Create inserta la solicitud solo si el servicio existe y está activo.
	// Devuelve models.ErrServiceNotAvailable en caso contrario.
	Create(ctx context.Context, b models.NewBookingRequest) (models.BookingRequestCreated, error)
}

type BookingService struct {
	repo BookingRepository
}

func NewBookingService(repo BookingRepository) *BookingService {
	return &BookingService{repo: repo}
}

// Create valida la solicitud (RN-10 a RN-18, HU-002) y la registra en PENDING.
func (s *BookingService) Create(ctx context.Context, in dto.BookingRequestCreate) (models.BookingRequestCreated, error) {
	nb, err := validate(in)
	if err != nil {
		return models.BookingRequestCreated{}, err
	}
	return s.repo.Create(ctx, nb)
}

func validate(in dto.BookingRequestCreate) (models.NewBookingRequest, error) {
	fields := map[string]string{}
	message := ""
	var nb models.NewBookingRequest

	accID := trimmed(in.AccommodationID)
	tourID := trimmed(in.TourID)

	// Exactamente un servicio (DC-10).
	switch {
	case accID != "" && tourID != "":
		fields["accommodation_id"] = "Excluyente con tour_id."
		fields["tour_id"] = "Excluyente con accommodation_id."
		message = "La solicitud debe referirse a un alojamiento o a un tour, no a ambos."
	case accID == "" && tourID == "":
		fields["accommodation_id"] = "Indica un alojamiento o un tour."
		message = "La solicitud debe indicar un alojamiento o un tour."
	case accID != "":
		nb.ServiceType = models.ServiceAccommodation
		nb.ServiceID = accID
		if _, err := uuid.Parse(accID); err != nil {
			fields["accommodation_id"] = "Debe ser un UUID válido."
		}
	default:
		nb.ServiceType = models.ServiceTour
		nb.ServiceID = tourID
		if _, err := uuid.Parse(tourID); err != nil {
			fields["tour_id"] = "Debe ser un UUID válido."
		}
	}

	// Contacto.
	nb.ContactName = trimmed(in.ContactName)
	if nb.ContactName == "" {
		fields["contact_name"] = "El nombre es obligatorio."
	} else if utf8.RuneCountInString(nb.ContactName) > maxNameLen {
		fields["contact_name"] = "No puede superar 200 caracteres."
	}

	nb.ContactEmail = trimmed(in.ContactEmail)
	if nb.ContactEmail == "" {
		fields["contact_email"] = "El correo electrónico es obligatorio."
	} else if !validEmail(nb.ContactEmail) {
		fields["contact_email"] = "Debe ser un correo electrónico válido."
	}

	if p := trimmed(in.ContactPhone); p != "" {
		if utf8.RuneCountInString(p) > maxPhoneLen {
			fields["contact_phone"] = "No puede superar 30 caracteres."
		}
		nb.ContactPhone = &p
	}
	if o := trimmed(in.Observations); o != "" {
		if utf8.RuneCountInString(o) > maxObsLen {
			fields["observations"] = "No puede superar 2000 caracteres."
		}
		nb.Observations = &o
	}

	// Personas (DC-11).
	if in.PeopleCount == nil || *in.PeopleCount < 1 {
		fields["people_count"] = "Debe ser un número entero mayor que cero."
	} else {
		nb.PeopleCount = *in.PeopleCount
	}

	// Fechas (DC-12). A12 (fechas pasadas) sigue pendiente: no se valida (D-E2-08).
	start, startOK := parseDate(in.StartDate, "start_date", fields)
	nb.StartDate = start
	endRaw := trimmed(in.EndDate)
	switch nb.ServiceType {
	case models.ServiceAccommodation:
		if endRaw == "" {
			fields["end_date"] = "La fecha de salida es obligatoria para alojamientos."
		} else if end, ok := parseDate(in.EndDate, "end_date", fields); ok {
			if startOK && !end.After(start) {
				fields["end_date"] = "Debe ser posterior a start_date."
				if message == "" {
					message = "La fecha de salida debe ser posterior a la fecha de entrada."
				}
			}
			nb.EndDate = &end
		}
	case models.ServiceTour:
		if endRaw != "" {
			fields["end_date"] = "Debe omitirse en solicitudes de tour."
		}
	}

	if len(fields) > 0 {
		if message == "" || len(fields) > 2 {
			message = "Revisa los datos de la solicitud."
		}
		return models.NewBookingRequest{}, &models.ValidationError{Message: message, Fields: fields}
	}
	return nb, nil
}

func trimmed(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func parseDate(p *string, field string, fields map[string]string) (time.Time, bool) {
	v := trimmed(p)
	if v == "" {
		fields[field] = "La fecha es obligatoria."
		return time.Time{}, false
	}
	t, err := time.Parse(dateLayout, v)
	if err != nil {
		fields[field] = "Debe tener el formato AAAA-MM-DD."
		return time.Time{}, false
	}
	return t, true
}

func validEmail(s string) bool {
	if len(s) > maxEmailLen {
		return false
	}
	addr, err := mail.ParseAddress(s)
	// Rechaza formatos "Nombre <correo>": solo se acepta la dirección.
	return err == nil && addr.Address == s && strings.Contains(s[strings.LastIndex(s, "@"):], ".")
}
