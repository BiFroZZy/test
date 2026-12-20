package main

import (
	"buyer-portal/data"
	"buyer-portal/internal/adapters/httpportal"
	"buyer-portal/internal/adapters/jsonorder"
	"buyer-portal/internal/application"
	"buyer-portal/internal/configs"
	"buyer-portal/internal/logger"
	"buyer-portal/web"
)

func main() {
	log := logger.Logger()
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	repository := jsonorder.New(data.Files)
	service := application.New(repository)
	server, err := httpportal.New(service, web.Files)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize HTTP server")
	}

	if err := server.Start("0.0.0.0:" + cfg.ListenPort()); err != nil {
		log.Fatal().Err(err).Msg("HTTP server stopped")
	}
}
