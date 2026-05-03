package db_mongo

import (
	"context"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type Config struct {
	Host     string `env:"HOST"`
	Port     string `env:"PORT"`
	Db       string `env:"DB"`
	User     string `env:"USER"`
	Password string `env:"PASSWORD"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Host, validation.Required),
		validation.Field(&c.Port, validation.Required),
		validation.Field(&c.Db, validation.Required),
		validation.Field(&c.User, validation.Required),
		validation.Field(&c.Password, validation.Required),
	)
}

func NewMongoDb(config Config) (*mongo.Client, error) {
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s", config.User, config.Password, config.Host, config.Port)

	// Настройка клиента
	clientOpts := options.Client().ApplyURI(uri)

	// Контекст с тайм-аутом на подключение
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Подключение к MongoDB
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("cant connect to MongoDB: %w", err)
	}

	// Проверка подключения
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("cant ping to MongoDB: %w", err)
	}

	return client, nil
}
