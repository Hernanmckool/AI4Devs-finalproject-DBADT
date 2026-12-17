package controllers

import (
	"context"
	"net/http"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/dto"
	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/models"
)

type AttractionLister interface {
	List(ctx context.Context, q models.AttractionQuery) (models.AttractionList, error)
	ListCategories(ctx context.Context) ([]models.Category, error)
}

type AttractionController struct {
	svc AttractionLister
}

func NewAttractionController(svc AttractionLister) *AttractionController {
	return &AttractionController{svc: svc}
}

// List atiende GET /api/v1/attractions (HU-001, SPEC-EF-01).
func (c *AttractionController) List(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	res, err := c.svc.List(r.Context(), models.AttractionQuery{
		Q: qs.Get("q"), Category: qs.Get("category"), Page: qs.Get("page"), Limit: qs.Get("limit"),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := dto.AttractionList{
		Data:       make([]dto.Attraction, 0, len(res.Items)),
		Pagination: dto.Pagination{Page: res.Page, Limit: res.Limit, Total: res.Total, TotalPages: res.TotalPages},
	}
	for _, a := range res.Items {
		item := dto.Attraction{
			ID: a.ID, Name: a.Name, Description: a.Description, Location: a.Location,
			Latitude: a.Latitude, Longitude: a.Longitude,
			Categories: toCategories(a.Categories),
			Images:     make([]dto.AttractionImage, 0, len(a.Images)),
		}
		for _, im := range a.Images {
			item.Images = append(item.Images, dto.AttractionImage{
				ImageURL: im.ImageURL, IsPrimary: im.IsPrimary, DisplayOrder: im.DisplayOrder,
				Author: im.Author, License: im.License, SourceURL: im.SourceURL,
			})
		}
		out.Data = append(out.Data, item)
	}
	writeJSON(w, http.StatusOK, out)
}

// ListCategories atiende GET /api/v1/categories (D-EF-04).
func (c *AttractionController) ListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := c.svc.ListCategories(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.CategoryList{Data: toCategories(cats)})
}

func toCategories(in []models.Category) []dto.Category {
	out := make([]dto.Category, 0, len(in))
	for _, c := range in {
		out = append(out, dto.Category{Name: c.Name, Slug: c.Slug})
	}
	return out
}
