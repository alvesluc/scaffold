package main

import (
	"doce-controle/cmd/server"
	"doce-controle/config"
	database "doce-controle/internal/infra/database/postgres"
	"log"
)

func main() {
	dbConn, err := database.NewPostgresStorage()
	if err != nil {
		log.Fatal(err)
	}

	app := server.NewServer(config.Envs.Port, dbConn)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
