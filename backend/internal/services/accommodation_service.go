package services

import (
	"context"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

// AccommodationRepository lista alojamientos activos (D-E2-01).
type AccommodationRepository interface {
	ListActive(ctx context.Context) ([]models.Accommodation, error)
}

type AccommodationService struct {
	repo AccommodationRepository
}

func NewAccommodationService(repo AccommodationRepository) *AccommodationService {
	return &AccommodationService{repo: repo}
}

// ListActive devuelve solo los alojamientos que admiten solicitudes nuevas.
func (s *AccommodationService) ListActive(ctx context.Context) ([]models.Accommodation, error) {
	return s.repo.ListActive(ctx)
}
