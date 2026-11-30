package product

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/product"
	"github.com/nurbeknurjanov/go-product/pkg/otel"
	"net/http"
)

type ProductHttpHandler struct {
	productSvc *product.ProductService
}

func NewProductHttpHandler(params Params) *ProductHttpHandler {
	return &ProductHttpHandler{productSvc: params.ProductService}
}

func (h *ProductHttpHandler) Register(r *chi.Mux, middlewares ...func(http.Handler) http.Handler) {
	r.Route("/products", func(r chi.Router) {
		r.Use(otel.TraceMiddleware(domains.TracerName))
		r.Post("/", h.Create())
		r.Get("/", h.List())
		r.Get("/{id}", h.Get())
		r.Put("/{id:[0-9]+}", h.Update())
		r.Delete("/{id:[0-9]+}", h.Delete())
		r.Post("/create-with-file", h.CreateWithFile())
	})
}
