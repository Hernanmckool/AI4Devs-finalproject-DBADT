package services

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

// AccommodationRepository lista los alojamientos públicos (D-E2-01, SPEC-EF-04 §4.1).
type AccommodationRepository interface {
	List(ctx context.Context, f models.AccommodationFilter) ([]models.Accommodation, error)
}

type AccommodationService struct {
	repo AccommodationRepository
}

func NewAccommodationService(repo AccommodationRepository) *AccommodationService {
	return &AccommodationService{repo: repo}
}

const maxLocalityLength = 80

// List valida los filtros opcionales y devuelve los alojamientos activos con
// verificación vigente (o demo). Un valor fuera de enum → 400 sin consultar la base.
func (s *AccommodationService) List(ctx context.Context, in models.AccommodationQuery) ([]models.Accommodation, error) {
	fields := map[string]string{}
	f := models.AccommodationFilter{
		Type:        strings.ToUpper(strings.TrimSpace(in.Type)),
		Locality:    strings.TrimSpace(in.Locality),
		ListingMode: strings.ToUpper(strings.TrimSpace(in.ListingMode)),
	}
	if f.Type != "" && !slices.Contains(models.AccommodationTypes, f.Type) {
		fields["type"] = "Debe ser uno de: " + strings.Join(models.AccommodationTypes, ", ") + "."
	}
	if f.ListingMode != "" && f.ListingMode != models.ListingDirectory && f.ListingMode != models.ListingBookingEnabled {
		fields["listing_mode"] = "Debe ser DIRECTORIO o SOLICITUD_HABILITADA."
	}
	switch {
	case !isText(f.Locality):
		fields["locality"] = invalidText
	case utf8.RuneCountInString(f.Locality) > maxLocalityLength:
		fields["locality"] = "Debe tener como máximo 80 caracteres."
	}
	if len(fields) > 0 {
		return nil, &models.ValidationError{Message: "Los parámetros de consulta no son válidos.", Fields: fields}
	}
	return s.repo.List(ctx, f)
}
