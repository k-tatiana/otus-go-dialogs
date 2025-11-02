package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Tarantool struct {
	Host     string        `envconfig:"TARANTOOL_HOST" default:"localhost"`
	Port     string        `envconfig:"TARANTOOL_PORT" default:"3301"`
	User     string        `envconfig:"TARANTOOL_USER" default:"guest"`
	Password string        `envconfig:"TARANTOOL_PASSWORD" default:""`
	Timeout  time.Duration `envconfig:"TARANTOOL_TIMEOUT" default:"10s"`
}

type Config struct {
	Tarantool Tarantool
}

func EnvParse() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
