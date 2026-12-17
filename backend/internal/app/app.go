// Package app ensambla las capas Controller → Service → Repository.
// Lo usan cmd/api y las pruebas de integración, para probar el mismo cableado.
package app

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/repositories"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

func NewHandler(pool *pgxpool.Pool) http.Handler {
	bookingSvc := services.NewBookingService(repositories.NewBookingRepository(pool))
	accSvc := services.NewAccommodationService(repositories.NewAccommodationRepository(pool))
	attrSvc := services.NewAttractionService(repositories.NewAttractionRepository(pool))
	return controllers.NewRouter(
		controllers.NewBookingController(bookingSvc),
		controllers.NewAccommodationController(accSvc),
		controllers.NewAttractionController(attrSvc),
	)
}
