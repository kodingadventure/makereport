// Command seed runs migrations and inserts example data into the database.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/seeds"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatalf("get working directory: %v", err)
	}

	dataDir := db.DataDir(filepath.Join(dir, "data"))
	dbPath := filepath.Join(dataDir, "example.db")
	migrationsDir := filepath.Join(dir, "db", "migrations")

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() { _ = database.Close() }()

	if err := db.RunMigrations(database, migrationsDir); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	if err := seeds.Run(database); err != nil {
		log.Fatalf("seed: %v", err)
	}

	log.Println("database seeded successfully")
}
