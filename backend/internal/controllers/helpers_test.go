package controllers_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/controllers"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/services"
)

var discardLog = slog.New(slog.NewJSONHandler(io.Discard, nil))

// withAuth completa Routes para las pruebas que no ejercitan la autenticación.
func withAuth(rt controllers.Routes) controllers.Routes {
	if rt.Auth == nil {
		svc, err := services.NewAuthService(newUserRepo(), testSecret)
		if err != nil {
			panic(err)
		}
		rt.Auth = controllers.NewAuthController(svc, discardLog)
	}
	if rt.Logger == nil {
		rt.Logger = discardLog
	}
	return rt
}

var testSecret = []byte("secreto-de-pruebas-unitarias-de-32-bytes-o-mas")

const (
	adminID    = "0d3a1c52-6a0e-4c7b-9a43-2b8f6f0e5a11"
	touristID  = "6c2b7d40-3e9a-4f8b-8d21-5a7c9e1b3f22"
	inactiveID = "9e4f2a18-7b3c-4d5e-a6f7-8b9c0d1e2f33"
	adminPass  = "contraseña-de-prueba-larga"
)

// userRepo simula la tabla users en memoria.
type userRepo struct {
	mu    sync.Mutex
	users map[string]models.User
}

func newUserRepo() *userRepo {
	hash, _ := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.MinCost)
	h := string(hash)
	return &userRepo{users: map[string]models.User{
		adminID:    {ID: adminID, Name: "Admin", Email: "admin@example.com", PasswordHash: h, Role: models.RoleAdmin, IsActive: true},
		touristID:  {ID: touristID, Name: "Turista", Email: "turista@example.com", PasswordHash: h, Role: models.RoleTourist, IsActive: true},
		inactiveID: {ID: inactiveID, Name: "Inactivo", Email: "inactivo@example.com", PasswordHash: h, Role: models.RoleAdmin, IsActive: false},
	}}
}

func (r *userRepo) FindByEmail(_ context.Context, email string) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, models.ErrUserNotFound
}

func (r *userRepo) FindByID(_ context.Context, id string) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.users[id]; ok {
		return u, nil
	}
	return models.User{}, models.ErrUserNotFound
}

func (r *userRepo) Create(_ context.Context, u models.NewUser) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.users {
		if x.Email == u.Email {
			return models.User{}, models.ErrEmailTaken
		}
	}
	nu := models.User{ID: "f0e1d2c3-b4a5-4697-8879-6a5b4c3d2e1f", Name: u.Name, Email: u.Email, PasswordHash: u.PasswordHash, Role: u.Role, IsActive: true}
	r.users[nu.ID] = nu
	return nu, nil
}

// logBuffer captura el log JSON de forma segura entre goroutines.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func assertNotLogged(t *testing.T, logs string, secrets ...string) {
	t.Helper()
	for _, s := range secrets {
		if s != "" && strings.Contains(logs, s) {
			t.Errorf("el log contiene un dato prohibido %q:\n%s", s, logs)
		}
	}
}

var fixedNow = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func newJSONLogger(w io.Writer) *slog.Logger { return slog.New(slog.NewJSONHandler(w, nil)) }
