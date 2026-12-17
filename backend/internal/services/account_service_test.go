package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

type memUsers struct{ created []models.NewUser }

func (m *memUsers) FindByEmail(context.Context, string) (models.User, error) {
	return models.User{}, models.ErrUserNotFound
}
func (m *memUsers) FindByID(context.Context, string) (models.User, error) {
	return models.User{}, models.ErrUserNotFound
}
func (m *memUsers) Create(_ context.Context, u models.NewUser) (models.User, error) {
	for _, x := range m.created {
		if x.Email == u.Email {
			return models.User{}, models.ErrEmailTaken
		}
	}
	m.created = append(m.created, u)
	return models.User{ID: "id", Email: u.Email, Role: u.Role, IsActive: true}, nil
}

// SPEC-EF-02 §3: alta de ADMIN normalizando el correo y cifrando con bcrypt (coste 12).
func TestCreateAdmin_NormalizesAndHashes(t *testing.T) {
	repo := &memUsers{}
	u, err := services.NewAccountService(repo).CreateAdmin(context.Background(), " Ana ", "  Ana@Example.COM ", "una-clave-de-12+")
	if err != nil {
		t.Fatal(err)
	}
	got := repo.created[0]
	if u.Email != "ana@example.com" || got.Role != models.RoleAdmin || got.Name != "Ana" {
		t.Errorf("cuenta = %+v", got)
	}
	if got.PasswordHash == "una-clave-de-12+" || bcrypt.CompareHashAndPassword([]byte(got.PasswordHash), []byte("una-clave-de-12+")) != nil {
		t.Errorf("la contraseña no se guardó como hash bcrypt")
	}
	if cost, _ := bcrypt.Cost([]byte(got.PasswordHash)); cost != services.BcryptCost {
		t.Errorf("coste bcrypt = %d", cost)
	}
	if _, err := services.NewAccountService(repo).CreateAdmin(context.Background(), "Otra", "ana@example.com", "otra-clave-larga"); !errors.Is(err, models.ErrEmailTaken) {
		t.Errorf("correo repetido: err = %v", err)
	}
}

func TestCreateAdmin_Validation(t *testing.T) {
	cases := map[string]struct{ name, email, pass, field string }{
		"sin nombre":            {"", "a@example.com", "una-clave-larga", "ADMIN_NAME"},
		"correo inválido":       {"A", "no-es-correo", "una-clave-larga", "ADMIN_EMAIL"},
		"correo con nombre":     {"A", "Ana <a@example.com>", "una-clave-larga", "ADMIN_EMAIL"},
		"contraseña corta":      {"A", "a@example.com", "11-chars-xx", "ADMIN_PASSWORD"},
		"contraseña > 72 bytes": {"A", "a@example.com", strings.Repeat("x", 73), "ADMIN_PASSWORD"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &memUsers{}
			_, err := services.NewAccountService(repo).CreateAdmin(context.Background(), tc.name, tc.email, tc.pass)
			var ve *models.ValidationError
			if !errors.As(err, &ve) || ve.Fields[tc.field] == "" {
				t.Fatalf("err = %v, se esperaba error en %s", err, tc.field)
			}
			if len(repo.created) != 0 {
				t.Errorf("no debe crear la cuenta")
			}
		})
	}
}
