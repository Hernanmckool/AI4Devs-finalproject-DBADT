package controllers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Routes agrupa los controladores que monta NewRouter.
type Routes struct {
	Bookings       *BookingController
	Accommodations *AccommodationController
	Attractions    *AttractionController
	Auth           *AuthController
	BookingAdmin   *BookingAdminController
	Logger         *slog.Logger
	// LoginGuard solo existe en el despliegue público (LOGIN_PROXY_TOKEN); nil = sin efecto.
	LoginGuard *LoginGuard
}

// NewRouter monta las rutas implementadas (SPEC-E2-01, SPEC-EF-01 y SPEC-EF-02).
func NewRouter(rt Routes) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(requestLogger(rt.Logger)) // JSON: método, ruta, estado; nunca cabeceras ni cuerpo
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/accommodations", rt.Accommodations.List)
		r.Get("/attractions", rt.Attractions.List)
		r.Get("/categories", rt.Attractions.ListCategories)
		r.Post("/booking-requests", rt.Bookings.Create)
		r.Post("/auth/login", rt.LoginGuard.Wrap(rt.Auth.Login))

		// HU-003: solo ADMIN activo (SPEC-EF-02 §4).
		if rt.BookingAdmin != nil {
			r.Group(func(r chi.Router) {
				r.Use(rt.Auth.RequireAdmin)
				r.Get("/booking-requests", rt.BookingAdmin.List)
				r.Patch("/booking-requests/{id}/status", rt.BookingAdmin.UpdateStatus)
			})
		}
	})
	return r
}
