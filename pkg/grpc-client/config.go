package grpc_client

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Config struct {
	Host string `env:"HOST"`
	Port string `env:"PORT"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Host, validation.Required),
		validation.Field(&c.Port, validation.Required),
	)
}
