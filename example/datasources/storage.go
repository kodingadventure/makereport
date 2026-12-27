package datasources

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kodingadventure/makereport"
)

// SQLiteStorage implements makereport.Storage backed by a report_templates table.
type SQLiteStorage struct {
	db *sql.DB
}

// NewSQLiteStorage creates a new SQLite-backed storage.
func NewSQLiteStorage(db *sql.DB) *SQLiteStorage {
	return &SQLiteStorage{db: db}
}

func (s *SQLiteStorage) Create(ctx context.Context, t *makereport.Template) error {
	configJSON, err := json.Marshal(t.Config)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO report_templates (id, name, description, slug, data_source, config, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.Description, t.Slug, t.DataSource.Type, configJSON,
		t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return writeError("insert template", t.Slug, err)
	}
	return nil
}

func (s *SQLiteStorage) Get(ctx context.Context, id string) (*makereport.Template, error) {
	var t makereport.Template
	var configJSON []byte

	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, slug, data_source, config, created_at, updated_at
		 FROM report_templates WHERE id = ?`, id,
	).Scan(
		&t.ID, &t.Name, &t.Description, &t.Slug, &t.DataSource.Type,
		&configJSON, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("template %s: %w", id, makereport.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("query template: %w", err)
	}

	if err := json.Unmarshal(configJSON, &t.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &t, nil
}

func (s *SQLiteStorage) GetBySlug(ctx context.Context, slug string) (*makereport.Template, error) {
	var t makereport.Template
	var configJSON []byte

	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, slug, data_source, config, created_at, updated_at
		 FROM report_templates WHERE slug = ?`, slug,
	).Scan(
		&t.ID, &t.Name, &t.Description, &t.Slug, &t.DataSource.Type,
		&configJSON, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("template with slug %q: %w", slug, makereport.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("query template: %w", err)
	}

	if err := json.Unmarshal(configJSON, &t.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &t, nil
}

func (s *SQLiteStorage) Update(ctx context.Context, t *makereport.Template) error {
	configJSON, err := json.Marshal(t.Config)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	res, err := s.db.ExecContext(ctx,
		`UPDATE report_templates
		 SET name=?, description=?, slug=?, data_source=?, config=?, updated_at=?
		 WHERE id=?`,
		t.Name, t.Description, t.Slug, t.DataSource.Type, configJSON,
		t.UpdatedAt, t.ID,
	)
	if err != nil {
		return writeError("update template", t.Slug, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("template %s: %w", t.ID, makereport.ErrNotFound)
	}
	return nil
}

// slugConflictMsg is the text SQLite (modernc.org/sqlite) puts in the error
// when a write breaks the unique index idx_report_templates_slug.
const slugConflictMsg = "UNIQUE constraint failed: report_templates.slug"

// writeError wraps a failed Create or Update. A write that breaks the unique
// slug index becomes makereport.ErrSlugInUse, which the API answers with 409.
func writeError(op, slug string, err error) error {
	if strings.Contains(err.Error(), slugConflictMsg) {
		return fmt.Errorf("%s: slug %q: %w", op, slug, makereport.ErrSlugInUse)
	}
	return fmt.Errorf("%s: %w", op, err)
}

func (s *SQLiteStorage) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx,
		"DELETE FROM report_templates WHERE id = ?", id,
	)
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("template %s: %w", id, makereport.ErrNotFound)
	}
	return nil
}

func (s *SQLiteStorage) List(ctx context.Context, skip, limit int) ([]*makereport.Template, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, description, slug, data_source, config, created_at, updated_at
		 FROM report_templates ORDER BY created_at DESC
		 LIMIT ? OFFSET ?`, limit, skip,
	)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var templates []*makereport.Template
	for rows.Next() {
		var t makereport.Template
		var configJSON []byte
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Description, &t.Slug, &t.DataSource.Type,
			&configJSON, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan template: %w", err)
		}
		if err := json.Unmarshal(configJSON, &t.Config); err != nil {
			return nil, fmt.Errorf("unmarshal config: %w", err)
		}
		templates = append(templates, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate templates: %w", err)
	}

	if templates == nil {
		templates = []*makereport.Template{}
	}
	return templates, nil
}
