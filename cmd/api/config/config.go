package config

import (
	"fmt"

	"github.com/caarlos0/env/v10"
)

type Config struct {
	DBConfig     DBConfig     `envPrefix:"DB_"`
	HTTPConfig   HTTPConfig   `envPrefix:"HTTP_"`
	LoggerConfig LoggerConfig `envPrefix:"LOG_"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	opts := env.Options{RequiredIfNoDef: true}
	if err := env.ParseWithOptions(cfg, opts); err != nil {
		return nil, fmt.Errorf("parse config from env: %w", err)
	}

	return cfg, nil
}
