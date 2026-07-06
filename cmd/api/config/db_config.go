package config

import "fmt"

type DBConfig struct {
	Username string `env:"USER"`
	Password string `env:"PASSWORD"`
	Database string `env:"DATABASE"`
	Port     string `env:"PORT" envDefault:"5432"`
	Host     string `env:"HOST" envDefault:"localhost"`
	SslMode  string `env:"SSL_MODE" envDefault:"disable"`
}

func (cfg *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Username,
		cfg.Password,
		cfg.SslMode,
	)
}
