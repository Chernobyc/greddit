package config

import "github.com/caarlos0/env/v11"

type Config struct {
	HTTPAddr    string `env:"HTTP_ADDR" envDefault:"127.0.0.1:8080"`
	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`
}

func Load() (Config, error) {
	return env.ParseAs[Config]()
}
