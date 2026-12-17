// Pruebas de integración SPEC-EF-01 (HU-001): catálogo de atractivos y categorías
// contra PostgreSQL real. Los datos de prueba llevan el prefijo "Prueba" y cada
// prueba los elimina al terminar; el seed real (D-EF-06) no se modifica.
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Cantidades del seed real (database/seeds/002_attractions.sql).
const (
	seedAttractions = 11
	seedCategories  = 7
)

type attractionsResponse struct {
	Data []struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Description *string  `json:"description"`
		Location    *string  `json:"location"`
		Latitude    *float64 `json:"latitude"`
		Longitude   *float64 `json:"longitude"`
		Categories  []struct {
			Name string `json:"name"`
			Slug string `json:"slug"`
		} `json:"categories"`
		Images []struct {
			ImageURL     string  `json:"image_url"`
			IsPrimary    bool    `json:"is_primary"`
			DisplayOrder int     `json:"display_order"`
			Author       *string `json:"author"`
			License      *string `json:"license"`
			SourceURL    *string `json:"source_url"`
		} `json:"images"`
	} `json:"data"`
	Pagination struct {
		Page       int `json:"page"`
		Limit      int `json:"limit"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

func getAttractions(t *testing.T, params url.Values) (int, attractionsResponse, map[string]any) {
	t.Helper()
	resp, err := http.Get(api.URL + "/api/v1/attractions?" + params.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	var out attractionsResponse
	b, _ := json.Marshal(raw)
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, out, raw
}

func names(r attractionsResponse) []string {
	out := make([]string, 0, len(r.Data))
	for _, a := range r.Data {
		out = append(out, a.Name)
	}
	return out
}

func exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// newAttraction crea un atractivo de prueba y lo elimina (con sus relaciones) al terminar.
func newAttraction(t *testing.T, name string, active bool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(context.Background(), `
		INSERT INTO attractions (name, description, location, is_active)
		VALUES ($1, 'Registro de prueba.', 'Ubicación de prueba', $2) RETURNING id::text`, name, active).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, "DELETE FROM attraction_images WHERE attraction_id = $1", id)
		_, _ = pool.Exec(ctx, "DELETE FROM attraction_categories WHERE attraction_id = $1", id)
		_, _ = pool.Exec(ctx, "DELETE FROM attractions WHERE id = $1", id)
	})
	return id
}

// newCategory crea una categoría de prueba; se elimina después que los atractivos que la usan.
func newCategory(t *testing.T, name, slug string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		"INSERT INTO categories (name, slug) VALUES ($1, $2) RETURNING id::text", name, slug).Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, "DELETE FROM attraction_categories WHERE category_id = $1", id)
		_, _ = pool.Exec(ctx, "DELETE FROM categories WHERE id = $1", id)
	})
	return id
}

func link(t *testing.T, attractionID, categoryID string) {
	t.Helper()
	exec(t, "INSERT INTO attraction_categories (attraction_id, category_id) VALUES ($1, $2)", attractionID, categoryID)
}

// INT-A01 (EF1-AC01, EF1-AC06): responde sin autenticación y con la forma del contrato.
func TestListAttractions_PublicAndContractShape(t *testing.T) {
	status, out, raw := getAttractions(t, url.Values{})
	if status != http.StatusOK {
		t.Fatalf("status = %d, quiero 200: %v", status, raw)
	}
	if out.Pagination.Total != seedAttractions || len(out.Data) != seedAttractions {
		t.Fatalf("total = %d, elementos = %d; quiero %d del seed", out.Pagination.Total, len(out.Data), seedAttractions)
	}
	first := raw["data"].([]any)[0].(map[string]any)
	var keys []string
	for k := range first {
		keys = append(keys, k)
	}
	want := []string{"categories", "description", "id", "images", "latitude", "location", "longitude", "name"}
	if !sameSet(keys, want) {
		t.Errorf("campos = %v, quiero exactamente %v", keys, want)
	}
	pag := raw["pagination"].(map[string]any)
	for _, k := range []string{"page", "limit", "total", "total_pages"} {
		if _, ok := pag[k]; !ok {
			t.Errorf("falta pagination.%s", k)
		}
	}
}

// INT-A02 (EF1-AC02): los atractivos inactivos no se devuelven.
func TestListAttractions_OnlyActive(t *testing.T) {
	newAttraction(t, "Prueba Activo Visible", true)
	newAttraction(t, "Prueba Inactivo Oculto", false)
	_, out, _ := getAttractions(t, url.Values{"q": {"Prueba"}})
	if got := names(out); !reflect.DeepEqual(got, []string{"Prueba Activo Visible"}) {
		t.Errorf("nombres = %v, quiero solo el activo", got)
	}
}

// INT-A03 (EF1-AC03): búsqueda parcial sin distinguir mayúsculas.
func TestListAttractions_SearchIsCaseInsensitivePartial(t *testing.T) {
	newAttraction(t, "Prueba Mirador Alto", true)
	for _, q := range []string{"mirador alto", "MIRADOR", "dor al", "  Mirador  "} {
		_, out, _ := getAttractions(t, url.Values{"q": {q}})
		if got := names(out); !reflect.DeepEqual(got, []string{"Prueba Mirador Alto"}) {
			t.Errorf("q=%q → %v", q, got)
		}
	}
}

// INT-A04 (EF1-AC03): % y _ se buscan como texto, no como comodines.
func TestListAttractions_WildcardsAreLiteral(t *testing.T) {
	newAttraction(t, "Prueba 100% Natural", true)
	for q, want := range map[string]int{"%": 1, "_": 0, `\`: 0, "100%": 1} {
		_, out, _ := getAttractions(t, url.Values{"q": {q}})
		if out.Pagination.Total != want {
			t.Errorf("q=%q → total %d (%v), quiero %d", q, out.Pagination.Total, names(out), want)
		}
	}
}

// INT-A05 y INT-A06 (EF1-AC04): filtro por slug; un atractivo con dos categorías aparece una vez y lista ambas.
func TestListAttractions_CategoryFilter(t *testing.T) {
	catA := newCategory(t, "Prueba Categoría A", "prueba-cat-a")
	catB := newCategory(t, "Prueba Categoría B", "prueba-cat-b")
	both := newAttraction(t, "Prueba Dos Categorías", true)
	onlyB := newAttraction(t, "Prueba Solo B", true)
	newAttraction(t, "Prueba Sin Categoría", true)
	link(t, both, catB)
	link(t, both, catA)
	link(t, onlyB, catB)

	_, outA, _ := getAttractions(t, url.Values{"category": {"prueba-cat-a"}})
	if got := names(outA); !reflect.DeepEqual(got, []string{"Prueba Dos Categorías"}) {
		t.Errorf("categoría A → %v", got)
	}
	_, outB, _ := getAttractions(t, url.Values{"category": {"prueba-cat-b"}})
	if got := names(outB); !reflect.DeepEqual(got, []string{"Prueba Dos Categorías", "Prueba Solo B"}) {
		t.Errorf("categoría B → %v", got)
	}
	if outB.Pagination.Total != 2 {
		t.Errorf("total = %d, quiero 2 (sin duplicados)", outB.Pagination.Total)
	}
	var slugs []string
	for _, c := range outB.Data[0].Categories {
		slugs = append(slugs, c.Slug)
	}
	if !reflect.DeepEqual(slugs, []string{"prueba-cat-a", "prueba-cat-b"}) {
		t.Errorf("categorías = %v, quiero ambas ordenadas por nombre", slugs)
	}
}

// INT-A07 (EF1-AC05): q y category se combinan con Y.
func TestListAttractions_SearchAndCategoryCombined(t *testing.T) {
	cat := newCategory(t, "Prueba Combinada", "prueba-combinada")
	a := newAttraction(t, "Prueba Laguna Norte", true)
	b := newAttraction(t, "Prueba Laguna Sur", true)
	newAttraction(t, "Prueba Laguna Este", true)
	link(t, a, cat)
	link(t, b, cat)
	_, out, _ := getAttractions(t, url.Values{"q": {"laguna n"}, "category": {"prueba-combinada"}})
	if got := names(out); !reflect.DeepEqual(got, []string{"Prueba Laguna Norte"}) {
		t.Errorf("q + category → %v", got)
	}
}

// INT-A08 y INT-A09 (EF1-AC06, EF1-AC12): imágenes ordenadas con su atribución; sin imágenes → [].
func TestListAttractions_ImagesOrderAndAttribution(t *testing.T) {
	id := newAttraction(t, "Prueba Con Fotos", true)
	newAttraction(t, "Prueba Sin Fotos", true)
	exec(t, `INSERT INTO attraction_images (attraction_id, image_url, is_primary, display_order, author, license, source_url) VALUES
		($1, '/images/prueba/segunda.webp', false, 2, 'Autora B', 'CC BY 4.0', 'https://example.org/b'),
		($1, '/images/prueba/principal.webp', true, 5, 'Autor A', 'CC BY-SA 4.0', 'https://example.org/a'),
		($1, '/images/prueba/primera.webp', false, 1, NULL, NULL, NULL)`, id)

	_, out, raw := getAttractions(t, url.Values{"q": {"Prueba Con Fotos"}})
	if len(out.Data) != 1 {
		t.Fatalf("data = %v", raw)
	}
	var urls []string
	for _, im := range out.Data[0].Images {
		urls = append(urls, im.ImageURL)
	}
	want := []string{"/images/prueba/principal.webp", "/images/prueba/primera.webp", "/images/prueba/segunda.webp"}
	if !reflect.DeepEqual(urls, want) {
		t.Errorf("orden = %v, quiero %v", urls, want)
	}
	p := out.Data[0].Images[0]
	if !p.IsPrimary || p.Author == nil || *p.Author != "Autor A" || p.License == nil || *p.License != "CC BY-SA 4.0" || p.SourceURL == nil || *p.SourceURL != "https://example.org/a" {
		t.Errorf("imagen principal = %+v", p)
	}
	img := raw["data"].([]any)[0].(map[string]any)["images"].([]any)[1].(map[string]any)
	for _, k := range []string{"author", "license", "source_url"} {
		if v, ok := img[k]; !ok || v != nil {
			t.Errorf("%s = %v (presente=%v), quiero null explícito", k, v, ok)
		}
	}

	_, empty, rawEmpty := getAttractions(t, url.Values{"q": {"Prueba Sin Fotos"}})
	images := rawEmpty["data"].([]any)[0].(map[string]any)["images"]
	if list, ok := images.([]any); !ok || len(list) != 0 || len(empty.Data[0].Categories) != 0 {
		t.Errorf("sin fotos: images = %#v, categories = %v; quiero listas vacías", images, empty.Data[0].Categories)
	}
}

// INT-A10 (EF1-AC07): paginación estable, sin repetir ni omitir, con total_pages correcto.
func TestListAttractions_Pagination(t *testing.T) {
	var want []string
	for _, n := range []string{"E", "C", "A", "D", "B"} {
		newAttraction(t, "Prueba Página "+n, true)
	}
	want = []string{"Prueba Página A", "Prueba Página B", "Prueba Página C", "Prueba Página D", "Prueba Página E"}
	var got []string
	for page := 1; page <= 3; page++ {
		status, out, raw := getAttractions(t, url.Values{"q": {"Prueba Página"}, "limit": {"2"}, "page": {fmt.Sprint(page)}})
		if status != http.StatusOK {
			t.Fatalf("page %d: %v", page, raw)
		}
		if out.Pagination.Total != 5 || out.Pagination.TotalPages != 3 || out.Pagination.Page != page || out.Pagination.Limit != 2 {
			t.Errorf("page %d: pagination = %+v", page, out.Pagination)
		}
		got = append(got, names(out)...)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("recorrido = %v, quiero %v", got, want)
	}
}

// INT-A11 (EF1-AC08): página fuera de rango, categoría inexistente o sin coincidencias → 200 con [].
func TestListAttractions_EmptyResultsAreNotErrors(t *testing.T) {
	newAttraction(t, "Prueba Fuera De Rango", true)
	cases := []url.Values{
		{"q": {"Prueba Fuera De Rango"}, "page": {"9"}},
		{"category": {"no-existe"}},
		{"q": {"zzz-sin-coincidencias-zzz"}},
	}
	for _, params := range cases {
		status, out, raw := getAttractions(t, params)
		data, isList := raw["data"].([]any)
		if status != http.StatusOK || !isList || len(data) != 0 {
			t.Errorf("%v → status %d, data %#v", params, status, raw["data"])
		}
		if params.Get("page") == "9" && out.Pagination.Total != 1 {
			t.Errorf("fuera de rango: total = %d, quiero el total real (1)", out.Pagination.Total)
		}
	}
}

// INT-A12 (EF1-AC10): categorías públicas ordenadas por nombre, solo name y slug.
func TestListCategories(t *testing.T) {
	resp, err := http.Get(api.URL + "/api/v1/categories")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || len(out.Data) != seedCategories {
		t.Fatalf("status = %d, categorías = %d; quiero 200 y %d", resp.StatusCode, len(out.Data), seedCategories)
	}
	var got []string
	for _, c := range out.Data {
		if len(c) != 2 || c["name"] == nil || c["slug"] == nil {
			t.Errorf("categoría con campos inesperados: %v", c)
		}
		got = append(got, c["slug"].(string))
	}
	want := []string{"cultural", "deportivo", "entretenimiento", "gastronomico", "historico", "naturaleza", "religioso"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("slugs = %v, quiero %v (orden por nombre)", got, want)
	}
}

// INT-A13 (DC-03, DC-04, DC-06, DC-07, DC-08): PostgreSQL rechaza datos inconsistentes.
func TestAttractionConstraints(t *testing.T) {
	id := newAttraction(t, "Prueba Restricciones", true)
	cat := newCategory(t, "Prueba Restricción", "prueba-restriccion")
	exec(t, "INSERT INTO attraction_images (attraction_id, image_url, is_primary) VALUES ($1, '/x/1.webp', true)", id)
	link(t, id, cat)
	cases := map[string]string{
		"segunda imagen principal":    "INSERT INTO attraction_images (attraction_id, image_url, is_primary) VALUES ('" + id + "', '/x/2.webp', true)",
		"display_order negativo":      "INSERT INTO attraction_images (attraction_id, image_url, display_order) VALUES ('" + id + "', '/x/3.webp', -1)",
		"imagen sin URL":              "INSERT INTO attraction_images (attraction_id, image_url) VALUES ('" + id + "', NULL)",
		"latitud fuera de rango":      "INSERT INTO attractions (name, description, location, latitude, longitude) VALUES ('Prueba Lat', 'x', 'x', 91, 0)",
		"longitud fuera de rango":     "INSERT INTO attractions (name, description, location, latitude, longitude) VALUES ('Prueba Lon', 'x', 'x', 0, -181)",
		"slug duplicado":              "INSERT INTO categories (name, slug) VALUES ('Otra', 'prueba-restriccion')",
		"asociación duplicada":        "INSERT INTO attraction_categories (attraction_id, category_id) VALUES ('" + id + "', '" + cat + "')",
		"atractivo sin nombre":        "INSERT INTO attractions (name, description, location) VALUES (NULL, 'x', 'x')",
		"categoría de atractivo nula": "INSERT INTO attraction_categories (attraction_id, category_id) VALUES ('" + id + "', NULL)",
	}
	for name, sql := range cases {
		if _, err := pool.Exec(context.Background(), sql); err == nil {
			t.Errorf("%s: PostgreSQL lo aceptó", name)
		}
	}
}

// INT-A14 (D-EF-06, D-EF-07, EF1-AC12): el seed real es coherente y cada foto tiene atribución y archivo.
func TestAttractionSeedIntegrity(t *testing.T) {
	ctx := context.Background()
	var noCategory, missingAttribution, withCoords int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM attractions a WHERE NOT EXISTS
		(SELECT 1 FROM attraction_categories ac WHERE ac.attraction_id = a.id)`).Scan(&noCategory); err != nil {
		t.Fatal(err)
	}
	if noCategory != 0 {
		t.Errorf("%d atractivos del seed sin categoría", noCategory)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM attraction_images
		WHERE author IS NULL OR license IS NULL OR source_url IS NULL`).Scan(&missingAttribution); err != nil {
		t.Fatal(err)
	}
	if missingAttribution != 0 {
		t.Errorf("%d imágenes del seed sin atribución completa", missingAttribution)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM attractions WHERE latitude IS NOT NULL OR longitude IS NOT NULL").Scan(&withCoords); err != nil {
		t.Fatal(err)
	}
	if withCoords != 0 {
		t.Errorf("%d atractivos con coordenadas: no se publican sin verificar (D-EF-06)", withCoords)
	}

	rows, err := pool.Query(ctx, "SELECT image_url FROM attraction_images")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	publicDir := filepath.Join("..", "..", "..", "frontend", "public")
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(u, "/images/attractions/") {
			t.Errorf("image_url %q fuera de /images/attractions/", u)
			continue
		}
		if _, err := os.Stat(filepath.Join(publicDir, filepath.FromSlash(u))); err != nil {
			t.Errorf("image_url %q sin archivo en frontend/public: %v", u, err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]int{}
	for _, x := range a {
		seen[x]++
	}
	for _, x := range b {
		if seen[x] == 0 {
			return false
		}
		seen[x]--
	}
	return true
}
