package goweasy_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kodingadventure/goweasy"
	"github.com/kodingadventure/goweasy/datasource"
	"github.com/kodingadventure/goweasy/fiberadapter"
)

// Serve goweasy from the standard library. Open http://localhost:3000/designer/.
func Example_netHTTP() {
	gw := goweasy.New()
	gw.SetBasePath("/designer")

	mux := http.NewServeMux()
	mux.Handle("/designer/", gw.Handler())

	srv := &http.Server{Addr: ":3000", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

// Embed goweasy into a Fiber application with one data source. Open
// http://localhost:3000 for the designer UI.
func Example() {
	type order struct {
		ID       string  `json:"id"`
		Customer string  `json:"customer"`
		Amount   float64 `json:"amount"`
		Status   string  `json:"status"`
	}

	// In-memory storage and WeasyPrint PDF are the defaults.
	gw := goweasy.New()
	gw.RegisterDataSource("orders", datasource.New(
		func(ctx context.Context, params map[string]interface{}) ([]order, error) {
			return []order{
				{ID: "ORD-001", Customer: "Jane Smith", Amount: 1500.00, Status: "Completed"},
				{ID: "ORD-002", Customer: "Bob Johnson", Amount: 2300.50, Status: "Pending"},
			}, nil
		},
	))

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, gw)

	log.Fatal(app.Listen(":3000"))
}

// Replace the default in-memory storage with FileStorage, which persists
// templates as JSON files so saved reports survive restarts.
func Example_customStorage() {
	storage, err := newFileStorage("./data/templates")
	if err != nil {
		log.Fatal(err)
	}

	gw := goweasy.New()
	gw.SetStorage(storage)

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, gw)

	log.Fatal(app.Listen(":3000"))
}

// Override the default no-op TestConnection of a data source.
func Example_testConnection() {
	check := func(ctx context.Context) error {
		// Ping the upstream service here; return an error when it is down.
		return nil
	}
	fetch := func(ctx context.Context, params map[string]interface{}) ([]map[string]interface{}, error) {
		return []map[string]interface{}{
			{"sku": "SKU-100", "name": "Widget", "price": 9.99, "stock": 120},
		}, nil
	}

	gw := goweasy.New()
	gw.RegisterDataSource("products", datasource.New(fetch, datasource.WithTestConnection(check)))

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, gw)

	log.Fatal(app.Listen(":3000"))
}

// fileStorage implements goweasy.Storage on top of a directory of JSON files
// (one file per template, named <id>.json).
type fileStorage struct {
	dir string
	mu  sync.RWMutex
}

func newFileStorage(dir string) (*fileStorage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &fileStorage{dir: dir}, nil
}

func (s *fileStorage) path(id string) string {
	return filepath.Join(s.dir, id+".json")
}

func (s *fileStorage) write(template *goweasy.Template) error {
	data, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(template.ID), data, 0o644)
}

// readAll loads every template in the directory, skipping unreadable files.
func (s *fileStorage) readAll() ([]*goweasy.Template, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	templates := make([]*goweasy.Template, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			continue
		}
		template := &goweasy.Template{}
		if err := json.Unmarshal(data, template); err != nil {
			continue
		}
		templates = append(templates, template)
	}
	return templates, nil
}

func (s *fileStorage) Create(ctx context.Context, template *goweasy.Template) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(template.ID)); err == nil {
		return fmt.Errorf("template already exists: %s", template.ID)
	}
	return s.write(template)
}

func (s *fileStorage) Get(ctx context.Context, id string) (*goweasy.Template, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(s.path(id))
	if err != nil {
		return nil, fmt.Errorf("template not found: %s", id)
	}
	template := &goweasy.Template{}
	if err := json.Unmarshal(data, template); err != nil {
		return nil, err
	}
	return template, nil
}

func (s *fileStorage) GetBySlug(ctx context.Context, slug string) (*goweasy.Template, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	templates, err := s.readAll()
	if err != nil {
		return nil, err
	}
	for _, template := range templates {
		if template.Slug == slug {
			return template, nil
		}
	}
	return nil, fmt.Errorf("template not found with slug: %s", slug)
}

func (s *fileStorage) Update(ctx context.Context, template *goweasy.Template) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(template.ID)); err != nil {
		return fmt.Errorf("template not found: %s", template.ID)
	}
	return s.write(template)
}

func (s *fileStorage) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(s.path(id)); err != nil {
		return fmt.Errorf("template %s: %w", id, goweasy.ErrNotFound)
	}
	return nil
}

func (s *fileStorage) List(ctx context.Context, skip, limit int) ([]*goweasy.Template, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	templates, err := s.readAll()
	if err != nil {
		return nil, err
	}

	// Newest first, mirroring the in-memory storage behavior.
	sort.Slice(templates, func(i, j int) bool {
		return templates[i].CreatedAt.After(templates[j].CreatedAt)
	})

	if skip >= len(templates) {
		return []*goweasy.Template{}, nil
	}
	end := skip + limit
	if limit <= 0 || end > len(templates) {
		end = len(templates)
	}
	return templates[skip:end], nil
}

// Point goweasy at a specific PDF engine and tell the user what is wrong with
// it. The set of codes may grow, so keep a default branch.
func ExampleGoweasy_SetPDFEngine() {
	gw := goweasy.New()

	// A Python interpreter that has WeasyPrint, or the weasyprint command.
	const path = "/opt/report-venv/bin/python"
	_, err := goweasy.CheckPDFEngine(context.Background(), path)
	if err != nil {
		log.Printf("PDF engine unusable: %v", err)
		return
	}
	gw.SetPDFEngine(path)
}

// Check a path before saving it, and turn the reason into a message.
func ExampleCheckPDFEngine() {
	info, err := goweasy.CheckPDFEngine(context.Background(), "/opt/report-venv/bin/python")

	var engineErr *goweasy.PDFEngineError
	if errors.As(err, &engineErr) {
		switch engineErr.Code {
		case goweasy.PDFEngineNotFound:
			fmt.Println("No program at that path.")
		case goweasy.PDFEnginePythonTooOld:
			fmt.Printf("Python %s is too old.\n", engineErr.Version)
		case goweasy.PDFEngineWeasyPrintMissing:
			fmt.Println("Install WeasyPrint in that Python.")
		case goweasy.PDFEngineWeasyPrintTooOld:
			fmt.Printf("WeasyPrint %s is too old.\n", engineErr.Version)
		default:
			fmt.Println("That path cannot render PDFs.")
		}
		return
	}
	fmt.Println("Ready:", info.Kind, info.WeasyPrintVersion)
}

// Offer the engines found on this machine, and save the first ready one.
func ExampleFindPDFEngines() {
	gw := goweasy.New()
	for _, info := range goweasy.FindPDFEngines(context.Background()) {
		if info.Ready() {
			gw.SetPDFEngine(info.Path)
			return
		}
	}
	fmt.Println("No PDF engine found.")
}
