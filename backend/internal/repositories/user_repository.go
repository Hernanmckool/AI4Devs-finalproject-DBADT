package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const selectUser = `
SELECT id::text, COALESCE(name, ''), email, COALESCE(password_hash, ''), role, is_active
FROM users`

func scanUser(row pgx.Row) (models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, models.ErrUserNotFound
	}
	if err != nil {
		return u, fmt.Errorf("select user: %w", err)
	}
	return u, nil
}

// FindByEmail busca por correo ya normalizado (minúsculas, sin espacios).
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (models.User, error) {
	return scanUser(r.pool.QueryRow(ctx, selectUser+` WHERE email = $1`, email))
}

// FindByID busca por clave primaria (D-EF-13: una consulta por petición administrativa).
func (r *UserRepository) FindByID(ctx context.Context, id string) (models.User, error) {
	return scanUser(r.pool.QueryRow(ctx, selectUser+` WHERE id = $1`, id))
}

// Create inserta la cuenta; un correo repetido devuelve ErrEmailTaken sin modificar nada.
func (r *UserRepository) Create(ctx context.Context, u models.NewUser) (models.User, error) {
	row := r.pool.QueryRow(ctx, `
INSERT INTO users (name, email, password_hash, role)
VALUES ($1, $2, $3, $4)
RETURNING id::text, COALESCE(name, ''), email, COALESCE(password_hash, ''), role, is_active`,
		u.Name, u.Email, u.PasswordHash, u.Role)
	out, err := scanUser(row)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return models.User{}, models.ErrEmailTaken
	}
	return out, err
}
