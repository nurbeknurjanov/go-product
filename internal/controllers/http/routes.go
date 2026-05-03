package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/nurbeknurjanov/go-product/pkg/metrics"
	serverHttp "github.com/nurbeknurjanov/go-product/pkg/server/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
	"net/http"
	"time"
)

func registerMiddlewares(r *chi.Mux) {
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(5 * time.Second))
	r.Use(serverHttp.CORSMiddleware)
	r.Use(metrics.TrackMetrics)
	r.Use(serverHttp.Recoverer)
}

func registerRoutes(r *chi.Mux, h *HttpHandlers) {
	r.Get("/metrics", promhttp.Handler().ServeHTTP)

	r.Get("/swagger/*", httpSwagger.WrapHandler) //http://localhost:3001/swagger/index.html

	h.ProductHandler.Register(r)
	h.CategoryHandler.Register(r)
	h.FileHandler.Register(r)
	h.HelloHandler.Register(r)

	h.GuestHandler.Register(r, HasRefreshToken)

	r.Group(func(r chi.Router) {
		r.Use(Authenticate)
		h.ProfileHandler.Register(r)
	})
	h.UserHandler.Register(r, Owner, Authenticate, IsAdministrator)
}

func NewChiRouter(h *HttpHandlers) *chi.Mux {
	r := chi.NewRouter()

	registerMiddlewares(r)
	registerRoutes(r, h)

	// Обслуживание статических файлов
	fs := http.FileServer(http.Dir("./public/uploads"))
	r.Handle("/public/*", http.StripPrefix("/public/", fs))

	return r
}
