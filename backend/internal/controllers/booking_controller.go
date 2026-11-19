package controllers

import (
	"context"
	"net/http"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

const bookingReceivedMessage = "Tu solicitud fue recibida correctamente."

type BookingCreator interface {
	Create(ctx context.Context, in dto.BookingRequestCreate) (models.BookingRequestCreated, error)
}

type BookingController struct {
	svc BookingCreator
}

func NewBookingController(svc BookingCreator) *BookingController {
	return &BookingController{svc: svc}
}

// Create atiende POST /api/v1/booking-requests (público, sin autenticación).
func (c *BookingController) Create(w http.ResponseWriter, r *http.Request) {
	var in dto.BookingRequestCreate
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	created, err := c.svc.Create(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.BookingCreated{
		ID:        created.ID,
		Status:    created.Status,
		Message:   bookingReceivedMessage,
		CreatedAt: created.CreatedAt.UTC(),
	})
}
