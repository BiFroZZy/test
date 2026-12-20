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
	repository:= jsonorder.New(data.Files)
	service := application.New(repository)
	logger:= logger.Logger()
	cfg, err := configs.Load()
	if err!= nil{
		logger.Err(err).Msg("Error occured while loading configs")
	}
	server, err := httpportal.New(service, web.Files)
	if err != nil {
		logger.Err(err).Msg("Error occured while starting server")
	}
	addr := "0.0.0.0:" + cfg.SERVER_PORT
	server.Logger.Fatal(server.Start(addr))
	logger.Info().Msg("App started")
}
