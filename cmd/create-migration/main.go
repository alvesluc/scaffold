package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const migrationsDir = "internal/infra/database/migrations"

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/make-migration/main.go <migration-name>")
	}

	timestamp := time.Now().Format("20060102150405")
	migrationName := os.Args[1]
	baseName := fmt.Sprintf("%s_%s", timestamp, migrationName)

	upFile := filepath.Join(migrationsDir, baseName+".up.sql")
	downFile := filepath.Join(migrationsDir, baseName+".down.sql")

	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		log.Fatalf("Failed to create directory %s: %v", migrationsDir, err)
	}

	if err := createFile(upFile); err != nil {
		log.Fatalf("Failed to create UP file: %v", err)
	}

	if err := createFile(downFile); err != nil {
		log.Fatalf("Failed to create DOWN file: %v", err)
	}

	log.Printf("Created migration files:\n%s\n%s", upFile, downFile)
}

func createFile(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}
