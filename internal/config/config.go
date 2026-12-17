// Package config reads application settings from the environment.
package config

import "github.com/caarlos0/env/v11"

// Config contains the HTTP listen address and PostgreSQL connection URL.
type Config struct {
	CSRFSigningKey      string   `env:"CSRF_SIGNING_KEY"`
	TrustedProxies      []string `env:"TRUSTED_PROXIES"`
	SessionCookieSecure bool     `env:"SESSION_COOKIE_SECURE" envDefault:"false"`
	HTTPAddr            string   `env:"HTTP_ADDR" envDefault:"127.0.0.1:18765"`
	DatabaseURL         string   `env:"DATABASE_URL,required,notEmpty"`
}

// Load applies environment defaults and validates required settings.
func Load() (Config, error) {
	return env.ParseAs[Config]()
}
