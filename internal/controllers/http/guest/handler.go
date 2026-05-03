package guest

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/guest"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/user"
	"net/http"
)

type GuestHttpHandler struct {
	guestSvc *guest.GuestService
	userSvc  *user.UserService
}

func NewGuestHttpHandler(params Params) *GuestHttpHandler {
	return &GuestHttpHandler{
		guestSvc: params.GuestService,
		userSvc:  params.UserService,
	}
}

func (h *GuestHttpHandler) Register(r *chi.Mux, middlewares ...func(http.Handler) http.Handler) {
	r.Route("/guest", func(r chi.Router) {
		r.Post("/login", h.Login())
		r.Post("/signup", h.Signup())
		r.Get("/kafka", h.SendKafkaMessageEvent())
		r.With(middlewares...).Get("/get-access-token", h.GetAccessToken())
	})
}
