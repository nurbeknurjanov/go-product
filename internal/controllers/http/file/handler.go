package file

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/file"
	"net/http"
)

type FileHttpHandler struct {
	fileSvc *file.FileService
}

func NewFileHttpHandler(params Params) *FileHttpHandler {
	return &FileHttpHandler{fileSvc: params.FileService}
}

func (h *FileHttpHandler) Register(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.With(middlewares...).Route("/file", func(r chi.Router) {
		r.Post("/", h.Create())
		r.Get("/", h.List())
		r.Get("/{id}", h.Get())
		r.Delete("/{id:[0-9]+}", h.Delete())
	})
}
