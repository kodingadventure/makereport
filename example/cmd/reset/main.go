// Command reset wipes the database, re-runs migrations, re-seeds,
// and removes the artifacts directory.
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
	artifactsDir := filepath.Join(dataDir, "artifacts")

	database, err := db.Reset(dbPath)
	if err != nil {
		log.Fatalf("reset database: %v", err)
	}
	defer func() { _ = database.Close() }()

	if err := db.RunMigrations(database, migrationsDir); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	if err := seeds.Run(database); err != nil {
		log.Fatalf("seed: %v", err)
	}

	if err := os.RemoveAll(artifactsDir); err != nil {
		log.Fatalf("remove artifacts: %v", err)
	}

	log.Println("database reset and re-seeded successfully")
}
