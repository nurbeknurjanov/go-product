package conf

import (
	"context"
	"fmt"
	"github.com/caarlos0/env/v9"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/joho/godotenv"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_clickhouse"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_mongo"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_postgres"
	"github.com/nurbeknurjanov/go-product/pkg/db/db_redis"
	grpc_client "github.com/nurbeknurjanov/go-product/pkg/grpc-client"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"github.com/nurbeknurjanov/go-product/pkg/kafka"
	"github.com/nurbeknurjanov/go-product/pkg/log"
	"github.com/nurbeknurjanov/go-product/pkg/otel"
	grpcServers "github.com/nurbeknurjanov/go-product/pkg/server/grpc"
	httpServers "github.com/nurbeknurjanov/go-product/pkg/server/http"
	"github.com/nurbeknurjanov/go-product/pkg/smtp"
	"os"
)

type Config struct {
	HttpServer    httpServers.Config   `envPrefix:"HTTP_SERVER_"`
	GrpcServer    grpcServers.Config   `envPrefix:"GRPC_SERVER_"`
	GrpcClient    grpc_client.Config   `envPrefix:"GRPC_CLIENT_"`
	Db            db_postgres.DbConfig `envPrefix:"DB_"`
	Redis         db_redis.Config      `envPrefix:"REDIS_"`
	SmtpMailer    smtp.Config          `envPrefix:"SMTP_"`
	Log           log.Config           `envPrefix:"LOG_"`
	MetricsEnable bool                 `env:"METRICS_ENABLE"`
	Otel          otel.Config          `envPrefix:"OTEL_"`
	ClickHouse    db_clickhouse.Config `envPrefix:"CLICKHOUSE_"`
	Mongo         db_mongo.Config      `envPrefix:"MONGO_"`
	Kafka         kafka.Config
}

func (c Config) ValidateWithContext(ctx context.Context) error {
	fields := []*validation.FieldRules{
		validation.Field(&c.HttpServer),
		validation.Field(&c.GrpcServer),
		validation.Field(&c.Db),
		validation.Field(&c.Redis),
		validation.Field(&c.SmtpMailer),
		validation.Field(&c.Log),
		validation.Field(&c.Kafka),
		validation.Field(&c.Otel),
		validation.Field(&c.MetricsEnable, validation.By(helpers.BooleanRule())),
		validation.Field(&c.ClickHouse),
		validation.Field(&c.Mongo),
	}

	if err := validation.ValidateStructWithContext(ctx, &c, fields...); err != nil {
		return fmt.Errorf("validate global config: %w", err)
	}

	return nil
}

func ParseConfig(ctx context.Context) (Config, error) {
	envFile := os.Getenv("ENVFILE")
	if envFile == "" {
		envFile = ".env"
	}
	if err := godotenv.Load(envFile); err != nil {
		return Config{}, fmt.Errorf("loading .env file: %w", err)
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parsing env: %w", err)
	}

	if err := cfg.ValidateWithContext(ctx); err != nil {
		return Config{}, fmt.Errorf("validate env: %w", err)
	}

	return cfg, nil
}
