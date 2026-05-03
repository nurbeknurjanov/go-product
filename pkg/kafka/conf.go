package kafka

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Config struct {
	Host1 string `env:"KAFKA1_HOST"`
	Host2 string `env:"KAFKA2_HOST"`
	Host3 string `env:"KAFKA3_HOST"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Host1, validation.Required),
		validation.Field(&c.Host2, validation.Required),
		validation.Field(&c.Host3, validation.Required),
	)
}
