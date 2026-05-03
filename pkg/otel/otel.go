package otel

import (
	"bytes"
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"github.com/nurbeknurjanov/go-product/pkg/types"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"io"
	"net/http"
)

type Config struct {
	Enable       bool   `env:"ENABLE"`
	ServiceName  string `env:"SERVICE_NAME"`
	EndpointHost string `env:"ENDPOINT_HOST"`
	EndpointPort string `env:"ENDPOINT_PORT"`
	InstanceID   string `env:"INSTANCE_ID"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Enable, validation.By(helpers.BooleanRule())),
		validation.Field(&c.ServiceName, validation.Required),
		validation.Field(&c.EndpointHost, validation.Required),
		validation.Field(&c.EndpointPort, validation.Required),
		validation.Field(&c.InstanceID, validation.Required),
	)
}

type Params struct {
	ServiceName  string
	EndpointHost string
	EndpointPort string
	InstanceID   string
}

func NewOtel(ctx context.Context, params Params) (func(context.Context) error, error) {
	// Создаем экспортер для вывода трассировок в консоль
	//exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	exporter, err := otlptracegrpc.New(
		ctx,
		otlptracegrpc.WithEndpoint(params.EndpointHost+":"+params.EndpointPort),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("create exporter for otel: %w", err)
	}

	// Создаем TracerProvider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(params.ServiceName),
			semconv.ServiceInstanceIDKey.String(params.InstanceID), //semconv.ServiceName("go-example-service"),
		)),
	)

	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}

func TraceMiddleware(nameTracer string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rc := chi.RouteContext(r.Context())
			path := "/unknown"
			if rc != nil {
				path = rc.RoutePattern()
			}

			tracer := otel.Tracer(nameTracer)
			ctx, span := tracer.Start(r.Context(), "HTTP "+path) //span всегда привязывается к контексту
			defer span.End()

			wrapperWriter := &types.ResponseWriterExtended{ResponseWriter: w}

			if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
				//bodyBytes, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
				bodyBytes, _ := io.ReadAll(r.Body)
				if len(bodyBytes) > 0 {
					span.SetAttributes(
						attribute.String("http.request.body", string(bodyBytes)),
					)
				}

				r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}

			//BEFORE the handler
			next.ServeHTTP(wrapperWriter, r.WithContext(ctx))
			//AFTER the handler

			span.SetAttributes(
				semconv.HTTPMethodKey.String(r.Method),
				attribute.Int("http.status_code", wrapperWriter.Status),
			)
		})
	}
}
