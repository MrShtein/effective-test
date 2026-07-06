package config

type LoggerConfig struct {
	LogLevel    string `env:"LEVEL" envDefault:"info"`
	Environment string `env:"ENV" envDefault:"dev"`
}
