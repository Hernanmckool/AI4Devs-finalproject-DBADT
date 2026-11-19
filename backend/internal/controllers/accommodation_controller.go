package controllers

import (
	"context"
	"net/http"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type AccommodationLister interface {
	ListActive(ctx context.Context) ([]models.Accommodation, error)
}

type AccommodationController struct {
	svc AccommodationLister
}

func NewAccommodationController(svc AccommodationLister) *AccommodationController {
	return &AccommodationController{svc: svc}
}

// List atiende GET /api/v1/accommodations (D-E2-01).
func (c *AccommodationController) List(w http.ResponseWriter, r *http.Request) {
	items, err := c.svc.ListActive(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := dto.AccommodationList{Data: make([]dto.Accommodation, 0, len(items))}
	for _, a := range items {
		out.Data = append(out.Data, dto.Accommodation{
			ID: a.ID, Name: a.Name, AccommodationType: a.AccommodationType,
			Address: a.Address, Description: a.Description,
		})
	}
	writeJSON(w, http.StatusOK, out)
}
