package hello

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product-proto/gen/product"
	"github.com/nurbeknurjanov/go-product/internal/use_cases/guest"
)

type HelloHttpHandler struct {
	pgc      product.ProductsServiceClient
	guestSvc *guest.GuestService
}

func NewHelloHttpHandler(params Params) *HelloHttpHandler {
	return &HelloHttpHandler{
		pgc:      params.ProductsServiceClient,
		guestSvc: params.GuestService,
	}
}

func (h *HelloHttpHandler) Register(r chi.Router) {
	r.Post("/manual/{someparam}", h.Manual())
	r.Get("/ping1", h.Ping1())
	r.Get("/ping2", h.Ping2())
	r.Get("/otel", h.Otel())
	r.Get("/click-set", h.ClickSet())
	r.Get("/click-get", h.ClickGet())
	r.Get("/grpc/product/{id}", h.GetProductGrpcClient())
}
