package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type AttractionRepository struct {
	pool *pgxpool.Pool
}

func NewAttractionRepository(pool *pgxpool.Pool) *AttractionRepository {
	return &AttractionRepository{pool: pool}
}

// filterSQL aplica D-EF-03: solo activos; $1 = patrón ILIKE ya escapado (o vacío);
// $2 = slug de categoría (o vacío). q y category se combinan con Y.
const filterSQL = `
	FROM attractions a
	WHERE a.is_active
	  AND ($1 = '' OR a.name ILIKE '%' || $1 || '%' ESCAPE '\')
	  AND ($2 = '' OR EXISTS (
	        SELECT 1 FROM attraction_categories ac
	        JOIN categories c ON c.id = ac.category_id
	        WHERE ac.attraction_id = a.id AND c.slug = $2))`

// List devuelve una página de atractivos activos y el total de coincidencias.
// El recuento y la página se leen en una transacción de solo lectura con la misma
// instantánea, para que total y datos sean coherentes.
func (r *AttractionRepository) List(ctx context.Context, f models.AttractionFilter) (models.AttractionPage, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return models.AttractionPage{}, fmt.Errorf("begin attractions tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	pattern := escapeLike(f.Q)
	var page models.AttractionPage
	if err := tx.QueryRow(ctx, `SELECT count(*)`+filterSQL, pattern, f.Category).Scan(&page.Total); err != nil {
		return models.AttractionPage{}, fmt.Errorf("count attractions: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT a.id::text, a.name, a.description, a.location, a.latitude::float8, a.longitude::float8`+filterSQL+`
		ORDER BY a.name, a.id
		LIMIT $3 OFFSET $4`, pattern, f.Category, f.Limit, f.Offset)
	if err != nil {
		return models.AttractionPage{}, fmt.Errorf("list attractions: %w", err)
	}
	page.Items = []models.Attraction{}
	index := map[string]int{}
	var ids []string
	for rows.Next() {
		a := models.Attraction{Categories: []models.Category{}, Images: []models.AttractionImage{}}
		if err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.Location, &a.Latitude, &a.Longitude); err != nil {
			rows.Close()
			return models.AttractionPage{}, fmt.Errorf("scan attraction: %w", err)
		}
		index[a.ID] = len(page.Items)
		ids = append(ids, a.ID)
		page.Items = append(page.Items, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return models.AttractionPage{}, fmt.Errorf("list attractions: %w", err)
	}
	if len(ids) == 0 {
		return page, nil
	}

	if err := r.loadCategories(ctx, tx, ids, index, page.Items); err != nil {
		return models.AttractionPage{}, err
	}
	if err := r.loadImages(ctx, tx, ids, index, page.Items); err != nil {
		return models.AttractionPage{}, err
	}
	return page, nil
}

func (r *AttractionRepository) loadCategories(ctx context.Context, tx pgx.Tx, ids []string, index map[string]int, items []models.Attraction) error {
	rows, err := tx.Query(ctx, `
		SELECT ac.attraction_id::text, c.name, c.slug
		FROM attraction_categories ac
		JOIN categories c ON c.id = ac.category_id
		WHERE ac.attraction_id = ANY($1::uuid[])
		ORDER BY c.name, c.slug`, ids)
	if err != nil {
		return fmt.Errorf("list attraction categories: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var c models.Category
		if err := rows.Scan(&id, &c.Name, &c.Slug); err != nil {
			return fmt.Errorf("scan attraction category: %w", err)
		}
		items[index[id]].Categories = append(items[index[id]].Categories, c)
	}
	return rows.Err()
}

// loadImages ordena la principal primero y después por display_order (EF1-AC06).
func (r *AttractionRepository) loadImages(ctx context.Context, tx pgx.Tx, ids []string, index map[string]int, items []models.Attraction) error {
	rows, err := tx.Query(ctx, `
		SELECT attraction_id::text, image_url, is_primary, display_order, author, license, source_url
		FROM attraction_images
		WHERE attraction_id = ANY($1::uuid[])
		ORDER BY is_primary DESC, display_order, id`, ids)
	if err != nil {
		return fmt.Errorf("list attraction images: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var im models.AttractionImage
		if err := rows.Scan(&id, &im.ImageURL, &im.IsPrimary, &im.DisplayOrder, &im.Author, &im.License, &im.SourceURL); err != nil {
			return fmt.Errorf("scan attraction image: %w", err)
		}
		items[index[id]].Images = append(items[index[id]].Images, im)
	}
	return rows.Err()
}

// ListCategories devuelve todas las categorías ordenadas por nombre (D-EF-04).
func (r *AttractionRepository) ListCategories(ctx context.Context) ([]models.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT name, slug FROM categories ORDER BY name, slug`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()
	out := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.Name, &c.Slug); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// escapeLike neutraliza los comodines de LIKE para que q se busque como texto literal.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLike(s string) string { return likeEscaper.Replace(s) }
