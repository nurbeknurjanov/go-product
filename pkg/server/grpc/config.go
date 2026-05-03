package grpc

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"time"
)

const (
	shutdownTimeout = 10 * time.Second
)

type Config struct {
	Port    string `env:"PORT"`
	WebPort string `env:"WEB_PORT"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Port, validation.Required),
	)
}
