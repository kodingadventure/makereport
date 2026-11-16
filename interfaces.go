package goweasy

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kodingadventure/goweasy/internal/pdf"
)

// Storage persists report templates. Implement it to plug in your database.
type Storage interface {
	Create(ctx context.Context, template *Template) error
	Get(ctx context.Context, id string) (*Template, error)
	// GetBySlug looks up a template by its Slug field and returns an error
	// when no template has that slug. Callers are responsible for rejecting
	// empty-string lookups before calling this; implementations need not
	// treat "" specially.
	GetBySlug(ctx context.Context, slug string) (*Template, error)
	Update(ctx context.Context, template *Template) error
	// Delete removes the template. It must return an error wrapping
	// ErrNotFound when no template has that id (the API answers 404);
	// any other error is answered 500.
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, skip, limit int) ([]*Template, error)
}

// DataSource feeds report data at design time (field discovery) and render time.
// Schema inference (InferSchema) derives field metadata automatically from
// Fetch output, so implementors only need to provide Fetch and TestConnection.
type DataSource interface {
	// Fetch retrieves data. params can include filters, limits, offsets, etc.
	// The result must be one of two shapes:
	//   - []map[string]interface{} for row-like data, iterated as "rows" in
	//     templates and schema.
	//   - map[string]interface{} for a single object, passed through directly
	//     as the template context and schema root.
	// Any other shape (nil, a scalar, a slice of non-maps, ...) is rejected by
	// callers with a descriptive error naming the offending type.
	Fetch(ctx context.Context, params map[string]interface{}) (interface{}, error)

	// TestConnection validates that the data source is accessible.
	TestConnection(ctx context.Context) error
}

// PDFGenerator converts a rendered HTML document into PDF bytes.
type PDFGenerator interface {
	Generate(ctx context.Context, htmlContent []byte) ([]byte, error)
}

// FetchPolicy decides which URLs a PDF render may fetch.
type FetchPolicy = pdf.FetchPolicy

// PolicyAwarePDFGenerator is implemented by generators that enforce a
// FetchPolicy. The built-in WeasyPrint generator does; a custom
// PDFGenerator that doesn't is responsible for its own URL fetching.
type PolicyAwarePDFGenerator interface {
	GenerateWithPolicy(ctx context.Context, html []byte, p FetchPolicy) ([]byte, error)
}

// DataSourceRegistry manages multiple named data sources.
type DataSourceRegistry struct {
	mu      sync.RWMutex
	sources map[string]DataSource
}

// NewDataSourceRegistry creates a new registry.
func NewDataSourceRegistry() *DataSourceRegistry {
	return &DataSourceRegistry{
		sources: make(map[string]DataSource),
	}
}

// Register registers a data source under a name.
func (r *DataSourceRegistry) Register(name string, source DataSource) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sources[name] = source
}

// Get retrieves a data source by name (nil when not registered).
func (r *DataSourceRegistry) Get(name string) DataSource {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.sources[name]
}

// Names returns all registered data source names.
func (r *DataSourceRegistry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.sources))
	for name := range r.sources {
		names = append(names, name)
	}
	return names
}

// Exists checks if a data source is registered.
func (r *DataSourceRegistry) Exists(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.sources[name]
	return exists
}

// MemoryStorage is the built-in Storage backed by an in-memory map.
type MemoryStorage struct {
	mu        sync.RWMutex
	templates map[string]*Template
	order     []string
}

// NewMemoryStorage creates a new in-memory storage.
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		templates: make(map[string]*Template),
	}
}

func (m *MemoryStorage) Create(_ context.Context, template *Template) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.templates[template.ID]; exists {
		return fmt.Errorf("template already exists: %s", template.ID)
	}

	m.templates[template.ID] = template
	m.order = append(m.order, template.ID)
	return nil
}

func (m *MemoryStorage) Get(_ context.Context, id string) (*Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	template, exists := m.templates[id]
	if !exists {
		return nil, fmt.Errorf("template not found: %s", id)
	}

	return template, nil
}

func (m *MemoryStorage) GetBySlug(_ context.Context, slug string) (*Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, id := range m.order {
		if t := m.templates[id]; t.Slug == slug {
			return t, nil
		}
	}

	return nil, fmt.Errorf("template not found with slug: %s", slug)
}

func (m *MemoryStorage) Update(_ context.Context, template *Template) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.templates[template.ID]; !exists {
		return fmt.Errorf("template not found: %s", template.ID)
	}

	template.UpdatedAt = time.Now()
	m.templates[template.ID] = template
	return nil
}

func (m *MemoryStorage) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.templates[id]; !exists {
		return fmt.Errorf("template %s: %w", id, ErrNotFound)
	}

	delete(m.templates, id)
	for i, tid := range m.order {
		if tid == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	return nil
}

func (m *MemoryStorage) List(_ context.Context, skip, limit int) ([]*Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	templates := make([]*Template, 0, len(m.order))
	for _, id := range m.order {
		templates = append(templates, m.templates[id])
	}

	if skip >= len(templates) {
		return []*Template{}, nil
	}
	end := len(templates)
	if limit > 0 && skip+limit < end {
		end = skip + limit
	}

	return templates[skip:end], nil
}
