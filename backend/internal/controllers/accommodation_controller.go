package controllers

import (
	"context"
	"net/http"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type AccommodationLister interface {
	List(ctx context.Context, q models.AccommodationQuery) ([]models.Accommodation, error)
}

type AccommodationController struct {
	svc AccommodationLister
}

func NewAccommodationController(svc AccommodationLister) *AccommodationController {
	return &AccommodationController{svc: svc}
}

// List atiende GET /api/v1/accommodations (D-E2-01, SPEC-EF-04 §4.1).
func (c *AccommodationController) List(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	items, err := c.svc.List(r.Context(), models.AccommodationQuery{
		Type: qs.Get("type"), Locality: qs.Get("locality"), ListingMode: qs.Get("listing_mode"),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := dto.AccommodationList{Data: make([]dto.Accommodation, 0, len(items))}
	for _, a := range items {
		item := dto.Accommodation{
			ID: a.ID, Name: a.Name, AccommodationType: a.AccommodationType,
			Address: a.Address, Description: a.Description,
			ListingMode: a.ListingMode, IsDemo: a.IsDemo, Locality: a.Locality, Zone: a.Zone,
			OfficialURL: a.OfficialURL, VerificationMethod: a.VerificationMethod,
		}
		if a.VerifiedAt != nil {
			d := a.VerifiedAt.Format("2006-01-02")
			item.VerifiedAt = &d
		}
		out.Data = append(out.Data, item)
	}
	writeJSON(w, http.StatusOK, out)
}
