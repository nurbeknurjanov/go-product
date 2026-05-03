package profile

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/profile"
	userService "github.com/nurbeknurjanov/go-product/internal/use_cases/user"
)

type ProfileHttpHandler struct {
	profileSvc *profile.ProfileService
	userSvc    *userService.UserService
}

func NewProfileHttpHandler(params Params) *ProfileHttpHandler {
	return &ProfileHttpHandler{
		profileSvc: params.ProfileService,
		userSvc:    params.UserService,
	}
}

func (h *ProfileHttpHandler) Register(r chi.Router) {
	r.Route("/profile", func(r chi.Router) {
		r.Get("/", h.Profile())
		r.Post("/", h.UpdateMyProfile())
		r.Put("/update-password", h.UpdateMyPassword())
	})
}
