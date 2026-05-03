package hello

import (
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"net/http"
)

func (h *HelloHttpHandler) Otel() http.HandlerFunc {
	tracer := otel.Tracer("example-tracer")

	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "handleHelloRequest")
		_ = ctx
		defer span.End()

		render.Text(w, "Pong1", http.StatusOK)

		// Добавляем атрибут к спану
		span.SetAttributes(semconv.HTTPMethodKey.String(r.Method))
		span.SetAttributes(attribute.String("UserName", "Nurbek"))
	}
}
