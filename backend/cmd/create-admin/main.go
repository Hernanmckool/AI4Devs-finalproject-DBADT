// Comando create-admin: alta de una cuenta ADMIN sin registro público
// (SPEC-EF-02 §3, ADR-P01). Lee DATABASE_URL, ADMIN_EMAIL, ADMIN_NAME y
// ADMIN_PASSWORD del entorno; nunca imprime la contraseña ni su hash.
// Uso: make admin-create
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/repositories"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "create-admin:", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL es obligatoria (ver .env.example)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	svc := services.NewAccountService(repositories.NewUserRepository(pool))
	u, err := svc.CreateAdmin(ctx, os.Getenv("ADMIN_NAME"), os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD"))
	var ve *models.ValidationError
	switch {
	case errors.As(err, &ve):
		keys := make([]string, 0, len(ve.Fields))
		for k := range ve.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(os.Stderr, "  %s: %s\n", k, ve.Fields[k])
		}
		return errors.New(ve.Message)
	case errors.Is(err, models.ErrEmailTaken):
		return errors.New("ya existe una cuenta con ese correo; no se modificó")
	case err != nil:
		return err
	}
	fmt.Printf("Cuenta ADMIN creada: %s (id %s)\n", u.Email, u.ID)
	return nil
}
