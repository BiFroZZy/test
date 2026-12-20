package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Configs struct{
	SERVER_PORT string `envconfig:"SERVER_PORT"`
}

func Load() (*Configs, error){
	var cfg Configs
	if err := godotenv.Load(); err != nil{
		return &cfg, err
	}
	if err := envconfig.Process("", &cfg); err != nil{
		return &cfg, err
	}
	return &cfg, nil
}