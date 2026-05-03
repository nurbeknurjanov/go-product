package db_clickhouse

import (
	"context"
	"fmt"
	"github.com/ClickHouse/clickhouse-go/v2"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"time"
)

type Config struct {
	Host string `env:"HOST"`
	Port string `env:"PORT"`
	Db   string `env:"DB"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Host, validation.Required),
		validation.Field(&c.Port, validation.Required),
		validation.Field(&c.Db, validation.Required),
	)
}

func NewClickHouseDb(config Config) (clickhouse.Conn, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{
			fmt.Sprintf("%s:%s",
				config.Host,
				config.Port,
			),
		},
		Auth: clickhouse.Auth{
			Database: config.Db,
			Username: "default",
			Password: "mysecretpassword",
		},
		Protocol:    clickhouse.Native,
		DialTimeout: time.Second * 15,
	})
	if err != nil {
		return nil, fmt.Errorf("open clickhouse connection: %w", err)
	}

	ctx := context.Background()
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("clickhouse ping: %w", err)
	}

	return conn, nil
}
