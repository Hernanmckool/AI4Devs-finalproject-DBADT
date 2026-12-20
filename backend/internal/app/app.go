// Package app ensambla las capas Controller → Service → Repository.
// Lo usan cmd/api y las pruebas de integración, para probar el mismo cableado.
package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/repositories"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

// Options configura lo que no sale de la base: el secreto de firma (D-EF-15)
// y el logger estructurado (D-EF-14).
type Options struct {
	AuthSecret []byte
	Logger     *slog.Logger
	// LoginProxyToken activa el guardián de login del despliegue público
	// (controllers.LoginGuard). Vacío en local: sin efecto.
	LoginProxyToken string
}

// NewHandler falla si el secreto no cumple D-EF-15.
func NewHandler(pool *pgxpool.Pool, opt Options) (http.Handler, error) {
	authSvc, err := services.NewAuthService(repositories.NewUserRepository(pool), opt.AuthSecret)
	if err != nil {
		return nil, err
	}
	log := opt.Logger
	if log == nil {
		log = slog.Default()
	}
	bookingRepo := repositories.NewBookingRepository(pool)
	return controllers.NewRouter(controllers.Routes{
		Bookings:       controllers.NewBookingController(services.NewBookingService(bookingRepo)),
		BookingAdmin:   controllers.NewBookingAdminController(services.NewBookingAdminService(bookingRepo), log),
		Accommodations: controllers.NewAccommodationController(services.NewAccommodationService(repositories.NewAccommodationRepository(pool))),
		Attractions:    controllers.NewAttractionController(services.NewAttractionService(repositories.NewAttractionRepository(pool))),
		Auth:           controllers.NewAuthController(authSvc, log),
		Logger:         log,
		LoginGuard:     controllers.NewLoginGuard(opt.LoginProxyToken, 10, 10*time.Minute),
	}), nil
}
