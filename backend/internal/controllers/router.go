package controllers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter monta solo las rutas de este corte (SPEC-E2-01).
func NewRouter(bookings *BookingController, accommodations *AccommodationController) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger) // registra método, ruta y estado; nunca el cuerpo
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/accommodations", accommodations.List)
		r.Post("/booking-requests", bookings.Create)
	})
	return r
}
