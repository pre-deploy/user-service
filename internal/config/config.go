//go:build !goverter

package config

import (
	"github.com/caarlos0/env/v11"

	"github.com/pre-deploy/user-service/internal/storage/postgres"
	httptransport "github.com/pre-deploy/user-service/internal/transport/http"
)

type Config struct {
	DB   postgres.Config      `envPrefix:"DB_"`
	HTTP httptransport.Config `envPrefix:"HTTP_"`
}

func MustLoad() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
