package dto

// Category corresponde al schema Category.
type Category struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// CategoryList es la respuesta de GET /categories (D-EF-04).
type CategoryList struct {
	Data []Category `json:"data"`
}

// AttractionImage corresponde al schema AttractionImage. La atribución se envía
// siempre, con null explícito cuando no existe (D-EF-12).
type AttractionImage struct {
	ImageURL     string  `json:"image_url"`
	IsPrimary    bool    `json:"is_primary"`
	DisplayOrder int     `json:"display_order"`
	Author       *string `json:"author"`
	License      *string `json:"license"`
	SourceURL    *string `json:"source_url"`
}

// Attraction corresponde al schema Attraction.
type Attraction struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Location    string            `json:"location"`
	Latitude    *float64          `json:"latitude"`
	Longitude   *float64          `json:"longitude"`
	Categories  []Category        `json:"categories"`
	Images      []AttractionImage `json:"images"`
}

// Pagination corresponde al schema Pagination.
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// AttractionList es la respuesta de GET /attractions.
type AttractionList struct {
	Data       []Attraction `json:"data"`
	Pagination Pagination   `json:"pagination"`
}
