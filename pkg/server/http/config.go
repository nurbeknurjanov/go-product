package http

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"time"
)

const (
	shutdownTimeout = 10 * time.Second
)

type Config struct {
	Port string `env:"PORT"`
}

func (c Config) Validate() error {
	rules := []validation.Rule{validation.Required}
	fields := []*validation.FieldRules{validation.Field(&c.Port, rules...)}
	return validation.ValidateStruct(&c, fields...)
	/*return validation.ValidateStruct(&c,
		validation.Field(&c.Port, validation.Required),
	)*/
}
