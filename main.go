package main

import (
	"log"
	"os"

	"buyer-portal/data"
	"buyer-portal/internal/adapters/httpportal"
	"buyer-portal/internal/adapters/jsonorder"
	"buyer-portal/internal/application"
	"buyer-portal/web"
)

func main() {
	repository := jsonorder.New(data.Files)
	service := application.New(repository)
	server, err := httpportal.New(service, web.Files)
	if err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server.Logger.Fatal(server.Start(":" + port))
}
