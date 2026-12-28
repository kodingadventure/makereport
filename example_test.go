package makereport_test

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

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
	"github.com/kodingadventure/makereport/fiberadapter"
)

// Serve makereport from the standard library. Open http://localhost:3000/designer/.
func Example_netHTTP() {
	engine := makereport.New()
	engine.SetBasePath("/designer")

	mux := http.NewServeMux()
	mux.Handle("/designer/", engine.Handler())

	srv := &http.Server{Addr: ":3000", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

// Embed makereport into a Fiber application with one data source. Open
// http://localhost:3000 for the designer UI.
func Example() {
	type order struct {
		ID       string  `json:"id"`
		Customer string  `json:"customer"`
		Amount   float64 `json:"amount"`
		Status   string  `json:"status"`
	}

	// In-memory storage and Fagus PDF are the defaults.
	engine := makereport.New()
	engine.RegisterDataSource("orders", datasource.New(
		func(ctx context.Context, params map[string]interface{}) ([]order, error) {
			return []order{
				{ID: "ORD-001", Customer: "Jane Smith", Amount: 1500.00, Status: "Completed"},
				{ID: "ORD-002", Customer: "Bob Johnson", Amount: 2300.50, Status: "Pending"},
			}, nil
		},
	))

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, engine)

	log.Fatal(app.Listen(":3000"))
}

// Replace the default in-memory storage with FileStorage, which persists
// templates as JSON files so saved reports survive restarts.
func Example_customStorage() {
	storage, err := newFileStorage("./data/templates")
	if err != nil {
		log.Fatal(err)
	}

	engine := makereport.New()
	engine.SetStorage(storage)

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, engine)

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

	engine := makereport.New()
	engine.RegisterDataSource("products", datasource.New(fetch, datasource.WithTestConnection(check)))

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, engine)

	log.Fatal(app.Listen(":3000"))
}

// fileStorage implements makereport.Storage on top of a directory of JSON files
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

func (s *fileStorage) write(template *makereport.Template) error {
	data, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(template.ID), data, 0o644)
}

// readAll loads every template in the directory, skipping unreadable files.
func (s *fileStorage) readAll() ([]*makereport.Template, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	templates := make([]*makereport.Template, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			continue
		}
		template := &makereport.Template{}
		if err := json.Unmarshal(data, template); err != nil {
			continue
		}
		templates = append(templates, template)
	}
	return templates, nil
}

func (s *fileStorage) Create(ctx context.Context, template *makereport.Template) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(template.ID)); err == nil {
		return fmt.Errorf("template already exists: %s", template.ID)
	}
	if err := s.checkSlug(template); err != nil {
		return err
	}
	return s.write(template)
}

// checkSlug returns ErrSlugInUse when another template has the same slug.
func (s *fileStorage) checkSlug(template *makereport.Template) error {
	if template.Slug == "" {
		return nil
	}
	templates, err := s.readAll()
	if err != nil {
		return err
	}
	for _, other := range templates {
		if other.Slug == template.Slug && other.ID != template.ID {
			return fmt.Errorf("slug %q: %w", template.Slug, makereport.ErrSlugInUse)
		}
	}
	return nil
}

func (s *fileStorage) Get(ctx context.Context, id string) (*makereport.Template, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("template %s: %w", id, makereport.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	template := &makereport.Template{}
	if err := json.Unmarshal(data, template); err != nil {
		return nil, err
	}
	return template, nil
}

func (s *fileStorage) GetBySlug(ctx context.Context, slug string) (*makereport.Template, error) {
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
	return nil, fmt.Errorf("template with slug %q: %w", slug, makereport.ErrNotFound)
}

func (s *fileStorage) Update(ctx context.Context, template *makereport.Template) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(template.ID)); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("template %s: %w", template.ID, makereport.ErrNotFound)
	} else if err != nil {
		return err
	}
	if err := s.checkSlug(template); err != nil {
		return err
	}
	return s.write(template)
}

func (s *fileStorage) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := os.Remove(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("template %s: %w", id, makereport.ErrNotFound)
	}
	return err
}

func (s *fileStorage) List(ctx context.Context, skip, limit int) ([]*makereport.Template, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	templates, err := s.readAll()
	if err != nil {
		return nil, err
	}

	// Newest first.
	sort.Slice(templates, func(i, j int) bool {
		return templates[i].CreatedAt.After(templates[j].CreatedAt)
	})

	if skip >= len(templates) {
		return []*makereport.Template{}, nil
	}
	end := skip + limit
	if limit <= 0 || end > len(templates) {
		end = len(templates)
	}
	return templates[skip:end], nil
}

// Point makereport at a specific PDF engine and tell the user what is wrong with
// it. The set of codes may grow, so keep a default branch.
func ExampleEngine_SetPDFEngine() {
	engine := makereport.New()

	// The fagus program.
	const path = "/opt/fagus/fagus"
	_, err := makereport.CheckPDFEngine(context.Background(), path)
	if err != nil {
		log.Printf("PDF engine unusable: %v", err)
		return
	}
	engine.SetPDFEngine(path)
}

// Check a path before saving it, and turn the reason into a message.
func ExampleCheckPDFEngine() {
	info, err := makereport.CheckPDFEngine(context.Background(), "/opt/fagus/fagus")

	var engineErr *makereport.PDFEngineError
	if errors.As(err, &engineErr) {
		switch engineErr.Code {
		case makereport.PDFEngineNotFound:
			fmt.Println("No program at that path.")
		case makereport.PDFEngineUnrecognized:
			fmt.Println("That program is not Fagus.")
		case makereport.PDFEngineTooOld:
			fmt.Printf("Fagus %s is too old.\n", engineErr.Version)
		default:
			fmt.Println("That path cannot render PDFs.")
		}
		return
	}
	fmt.Println("Ready:", info.Kind, info.Version)
}

// Offer the engines found on this machine, and save the first ready one.
func ExampleFindPDFEngines() {
	engine := makereport.New()
	for _, info := range makereport.FindPDFEngines(context.Background()) {
		if info.Ready() {
			engine.SetPDFEngine(info.Path)
			return
		}
	}
	fmt.Println("No PDF engine found.")
}
