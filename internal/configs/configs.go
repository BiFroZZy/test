package configs

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Configs struct {
	ServerPort string `envconfig:"SERVER_PORT" default:"8443"`
	Port       string `envconfig:"PORT"`
}

func Load() (*Configs, error) {
	// A local .env file is optional. Hosting platforms provide environment variables.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var cfg Configs
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	if cfg.ServerPort == "" {
		cfg.ServerPort = "8443"
	}
	return &cfg, nil
}

func (c Configs) ListenPort() string {
	if c.Port != "" {
		return c.Port
	}
	return c.ServerPort
}
