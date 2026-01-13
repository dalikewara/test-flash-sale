package common

import (
	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
)

type Env struct {
	AppName string `env:"APP_NAME" envDefault:"test-flash-sale"`
	AppEnv  string `env:"APP_ENV" envDefault:"development"`

	RESTPort string `env:"REST_PORT" envDefault:"8080"`

	DBHost     string `env:"DB_HOST" envDefault:"test-flash-sale-postgres"`
	DBPort     string `env:"DB_PORT" envDefault:"5432"`
	DBDatabase string `env:"DB_DATABASE"`
	DBUsername string `env:"DB_USERNAME"`
	DBPassword string `env:"DB_PASSWORD"`
	DBSchema   string `env:"DB_SCHEMA"`
}

func NewEnv() (*Env, error) {
	_ = godotenv.Load()

	cfg := &Env{}

	if err := env.Parse(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
