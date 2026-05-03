package category

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/category"
	"net/http"
)

type CategoryHttpHandler struct {
	categorySvc *category.CategoryService
}

func NewCategoryHttpHandler(params Params) *CategoryHttpHandler {
	return &CategoryHttpHandler{categorySvc: params.CategoryService}
}

func (h *CategoryHttpHandler) Register(r *chi.Mux, middlewares ...func(http.Handler) http.Handler) {
	r.Route("/category", func(r chi.Router) {
		r.Post("/", h.Create())
		r.Get("/{id}", h.Get())
		r.Put("/{id}", h.Update())
		r.Delete("/{id}", h.Delete())
		r.Get("/", h.List())
	})
}
