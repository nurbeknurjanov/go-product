package db_postgres

import (
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"strings"
)

type DbConfig struct {
	Host     string `env:"HOST"`
	Port     string `env:"PORT"`
	Username string `env:"USERNAME"`
	Password string `env:"PASSWORD"`
	DbName   string `env:"DB_NAME"`
	SSLMode  string `env:"SSL_MODE" envDefault:"disable"`
}

func (c DbConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Host, validation.Required),
		validation.Field(&c.Port, validation.Required),
		validation.Field(&c.Username, validation.Required),
		validation.Field(&c.Password, validation.Required),
		validation.Field(&c.DbName, validation.Required),
	)
}

func NewDbPostgres(dbConfig DbConfig) (*sqlx.DB, error) {
	connect := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.DbName,
		dbConfig.SSLMode)
	db, err := sqlx.Open("postgres", connect)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w, %s", err, connect)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping to postgres: %w, %s", err, connect)
	}

	return db, nil
}

func NewDbPostgresTest(dbConfig DbConfig) (*sqlx.DB, func(...string), error) {
	db, err := NewDbPostgres(dbConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to test postgres: %w", err)
	}

	cleanUp := func(tables ...string) {
		if len(tables) != 0 {
			if _, err := db.Exec(fmt.Sprintf("TRUNCATE %s RESTART IDENTITY", strings.Join(tables, ","))); err != nil {
				logrus.Fatal(err)
			}
		}
		db.Close()
	}
	return db, cleanUp, nil
}
