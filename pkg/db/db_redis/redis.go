package db_redis

import (
	"context"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Enable bool   `env:"ENABLE"`
	Host   string `env:"HOST"`
	Port   string `env:"PORT"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Enable, validation.By(helpers.BooleanRule())),
		validation.Field(&c.Host, validation.Required),
		validation.Field(&c.Port, validation.Required),
	)
}

func NewRedisClient(params Config) (CacheInterface, error) {
	var rdb CacheInterface = &NoopCache{}
	if !params.Enable {
		return rdb, nil
	}

	rdb = redis.NewClient(&redis.Options{
		Addr:     params.Host + ":" + params.Port,
		Username: "default", // из твоей строки redis://default@redis:6379
		Password: "",        // если пароль не задан
		DB:       0,         // стандартная база
	})

	// Проверка соединения
	if err := rdb.(*redis.Client).Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("could not connect to redis: %w", err)
	}

	return rdb, nil
}
