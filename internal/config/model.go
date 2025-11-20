package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Environment string `env:"ENV" env-default:"development"`

	Host    string        `env:"HOST"         env-default:"localhost"`
	Port    string        `env:"PORT"         env-default:"8080"`
	Timeout time.Duration `env:"HTTP_TIMEOUT" env-default:"30s"`

	DebeziumBaseURL string `env:"DEBEZIUM_BASE_URL" env-default:"http://localhost:8080"`
}

func ParseConfig[T any](path string) (*T, error) {
	cfg := new(T)

	err := cleanenv.ReadConfig(path, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return cfg, nil
}
