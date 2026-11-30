package user

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/user"
	"net/http"
)

type UserHttpHandler struct {
	userSvc *user.UserService
}

func NewUserHttpHandler(params Params) *UserHttpHandler {
	return &UserHttpHandler{userSvc: params.UserService}
}

func (h *UserHttpHandler) Register(r chi.Router, ownerMiddleware func(http.Handler) http.Handler, middlewares ...func(http.Handler) http.Handler) {
	r.With(middlewares...).Route("/users", func(r chi.Router) {
		r.Post("/", h.Create())
		r.Get("/", h.List())
		r.With(ownerMiddleware).Get("/{id}", h.Get())
		r.With(ownerMiddleware).Put("/{id:[0-9]+}", h.Update())
		r.With(ownerMiddleware).Put("/{id:[0-9]+}/change-password", h.UpdatePassword())
		r.With(ownerMiddleware).Delete("/{id:[0-9]+}", h.Delete())
	})
}
