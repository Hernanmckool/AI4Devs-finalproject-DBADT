package models

// Category es una categoría del catálogo, compartida por atractivos y tours (data-model §3.2).
type Category struct {
	Name string
	Slug string
}

// AttractionImage es una fotografía de un atractivo con su atribución (D-EF-12).
type AttractionImage struct {
	ImageURL     string
	IsPrimary    bool
	DisplayOrder int
	Author       *string
	License      *string
	SourceURL    *string
}

// Attraction es un atractivo activo tal como lo expone el catálogo (SPEC-EF-01).
type Attraction struct {
	ID          string
	Name        string
	Description string
	Location    string
	Latitude    *float64
	Longitude   *float64
	Categories  []Category
	Images      []AttractionImage
}

// AttractionQuery son los parámetros crudos de GET /attractions, tal como llegan en la URL.
type AttractionQuery struct {
	Q        string
	Category string
	Page     string
	Limit    string
}

// AttractionFilter es la consulta ya validada que recibe el repositorio (D-EF-03).
type AttractionFilter struct {
	Q        string // texto literal; vacío = sin filtro
	Category string // slug; vacío = sin filtro
	Limit    int
	Offset   int64
}

// AttractionPage es una página de resultados y el total de coincidencias.
type AttractionPage struct {
	Items []Attraction
	Total int
}

// AttractionList es la respuesta paginada que devuelve el Service.
type AttractionList struct {
	Items      []Attraction
	Page       int
	Limit      int
	Total      int
	TotalPages int
}
