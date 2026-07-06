package config

import (
	"net"
	"time"
)

type HTTPConfig struct {
	Host                string        `env:"HOST" envDefault:"localhost"`
	Port                string        `env:"PORT" envDefault:"8080"`
	ReadHeaderTimeout   time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout         time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout        time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout         time.Duration `env:"IDLE_TIMEOUT" envDefault:"120s"`
	HTTPShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func (cfg *HTTPConfig) Address() string {
	return net.JoinHostPort(cfg.Host, cfg.Port)
}
