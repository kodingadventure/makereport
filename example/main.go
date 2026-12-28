// Example is an advanced POC showcasing makereport in a realistic invoicing app.
package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/example/datasources"
	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/handlers"
	"github.com/kodingadventure/makereport/example/showcase"
	"github.com/kodingadventure/makereport/fiberadapter"
)

// setupApp wires the example's own API and the makereport designer (mounted at
// /designer) onto a single Fiber app, given an already-migrated database.
// Extracted from main so tests can exercise the exact same route wiring.
func setupApp(database *sql.DB) *fiber.App {
	engine := makereport.New()
	engine.SetBasePath("/designer")

	store := handlers.NewStore(database)

	engine.RegisterDataSource("invoices-list", datasources.InvoicesList(store))
	engine.RegisterDataSource("invoice-detail", datasources.InvoiceDetail(store))
	engine.RegisterDataSource("companies-list", datasources.CompaniesList(store))
	engine.RegisterDataSource("company-detail", datasources.CompanyDetail(store))
	engine.RegisterDataSource("payments-list", datasources.PaymentsList(store))
	showcase.Register(engine)

	storage := datasources.NewSQLiteStorage(database)
	engine.SetStorage(storage)
	datasources.SeedTemplates(storage)
	showcase.Seed(storage)

	assets, err := makereport.NewLocalAssetStorage(filepath.Join(db.DataDir(projectDir()), "assets"))
	if err != nil {
		log.Fatalf("failed to create asset storage: %v", err)
	}
	engine.SetAssetStorage(assets)
	engine.SetFontStorage(assets)

	assets.SetFontDirectory(filepath.Join(projectDir(), "fonts"))
	if err := assets.RescanFonts(context.Background()); err != nil {
		log.Printf("makereport: initial font scan failed: %v", err)
	}

	assets.SetImageDirectory(filepath.Join(projectDir(), "images"))
	if err := assets.RescanImages(context.Background()); err != nil {
		log.Printf("makereport: initial image scan failed: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "MakeReport Example",
	})

	handlers.RegisterRoutes(app, store)

	app.Get("/api/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	fiberadapter.RegisterRoutes(app, engine)

	return app
}

func main() {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := filepath.Join(db.DataDir(filepath.Join(projectDir(), "data")), "example.db")
	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer func() { _ = database.Close() }()

	migrationsDir := filepath.Join(projectDir(), "db", "migrations")
	if err := db.RunMigrations(database, migrationsDir); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	app := setupApp(database)

	log.Printf("MakeReport Example running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}

// projectDir returns the directory containing this source file (example/).
func projectDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Dir(filename)
}
