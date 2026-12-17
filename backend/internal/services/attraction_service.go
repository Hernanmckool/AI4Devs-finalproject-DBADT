package services

import (
	"context"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

// Reglas de GET /attractions (SPEC-EF-01 §3, D-EF-03).
const (
	defaultAttractionLimit = 20
	maxAttractionLimit     = 100
	maxSearchLength        = 100
)

// AttractionRepository consulta el catálogo de atractivos y las categorías.
type AttractionRepository interface {
	List(ctx context.Context, f models.AttractionFilter) (models.AttractionPage, error)
	ListCategories(ctx context.Context) ([]models.Category, error)
}

type AttractionService struct {
	repo AttractionRepository
}

func NewAttractionService(repo AttractionRepository) *AttractionService {
	return &AttractionService{repo: repo}
}

// List valida los parámetros y devuelve la página pedida de atractivos activos.
// Los parámetros inválidos se rechazan sin consultar la base (EF1-AC09).
func (s *AttractionService) List(ctx context.Context, in models.AttractionQuery) (models.AttractionList, error) {
	fields := map[string]string{}

	q := strings.TrimSpace(in.Q)
	switch {
	case !isText(q):
		fields["q"] = invalidText
	case utf8.RuneCountInString(q) > maxSearchLength:
		fields["q"] = "Debe tener como máximo 100 caracteres."
	}
	category := strings.TrimSpace(in.Category)
	if !isText(category) {
		fields["category"] = invalidText
	}
	page, ok := parsePositive(in.Page, 1)
	if !ok {
		fields["page"] = "Debe ser un número entero mayor o igual que 1."
	}
	limit, ok := parsePositive(in.Limit, defaultAttractionLimit)
	if !ok || limit > maxAttractionLimit {
		fields["limit"] = "Debe estar entre 1 y 100."
	}
	if len(fields) > 0 {
		return models.AttractionList{}, &models.ValidationError{
			Message: "Los parámetros de consulta no son válidos.", Fields: fields,
		}
	}

	// Una página tan alta que desborda el desplazamiento solo puede estar fuera de rango.
	offset := int64(math.MaxInt64)
	if int64(page-1) <= math.MaxInt64/int64(limit) {
		offset = int64(page-1) * int64(limit)
	}

	res, err := s.repo.List(ctx, models.AttractionFilter{
		Q: q, Category: category, Limit: limit, Offset: offset,
	})
	if err != nil {
		return models.AttractionList{}, err
	}
	items := res.Items
	if items == nil {
		items = []models.Attraction{}
	}
	return models.AttractionList{
		Items: items, Page: page, Limit: limit, Total: res.Total,
		TotalPages: (res.Total + limit - 1) / limit,
	}, nil
}

// ListCategories devuelve todas las categorías ordenadas por nombre (D-EF-04).
func (s *AttractionService) ListCategories(ctx context.Context) ([]models.Category, error) {
	return s.repo.ListCategories(ctx)
}

const invalidText = "Contiene caracteres no válidos."

// isText exige UTF-8 válido y sin byte nulo: PostgreSQL rechaza ambos casos y la
// petición acabaría en 500 en lugar de 400 (revisión de F3).
func isText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// parsePositive interpreta un entero ≥ 1; vacío devuelve el valor por defecto.
func parsePositive(raw string, def int) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}
