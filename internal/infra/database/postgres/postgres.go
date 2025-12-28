package database

import (
	"database/sql"
	"doce-controle/config"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func NewPostgresStorage() (*sql.DB, error) {
	db, err := sql.Open("postgres", config.Envs.DBUrl)
	if err != nil {
		return nil, fmt.Errorf("error opening database handle: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("error connecting to database %s", err)
	}

	log.Println("db: successfully connected")

	return db, nil
}
