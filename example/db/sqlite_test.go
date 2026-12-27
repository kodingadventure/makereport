package db_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
)

func TestRunMigrations_CreatesAllTables(t *testing.T) {
	database := dbtest.Open(t)
	migrationsDir := filepath.Join("migrations")

	if err := db.RunMigrations(database, migrationsDir); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	want := []string{"companies", "invoices", "invoice_lines", "payments"}
	for _, table := range want {
		var count int
		err := database.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&count)
		if err != nil {
			t.Fatalf("query sqlite_master for %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("table %s not found after migration", table)
		}
	}
}

func TestRunMigrations_CompaniesColumns(t *testing.T) {
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantCols := map[string]bool{
		"id": true, "name": true, "email": true, "address": true,
		"phone": true, "tax_id": true, "created_at": true, "updated_at": true,
	}
	assertTableColumns(t, database, "companies", wantCols)
}

func TestRunMigrations_InvoicesColumns(t *testing.T) {
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantCols := map[string]bool{
		"id": true, "company_id": true, "number": true, "date": true,
		"due_date": true, "status": true, "subtotal": true, "tax_rate": true,
		"tax_amount": true, "total": true, "notes": true,
		"created_at": true, "updated_at": true,
	}
	assertTableColumns(t, database, "invoices", wantCols)
}

func TestRunMigrations_InvoiceLinesColumns(t *testing.T) {
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantCols := map[string]bool{
		"id": true, "invoice_id": true, "description": true,
		"quantity": true, "unit_price": true, "amount": true,
	}
	assertTableColumns(t, database, "invoice_lines", wantCols)
}

func TestRunMigrations_PaymentsColumns(t *testing.T) {
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantCols := map[string]bool{
		"id": true, "invoice_id": true, "date": true, "amount": true,
		"method": true, "reference": true, "created_at": true,
	}
	assertTableColumns(t, database, "payments", wantCols)
}

func TestRunMigrations_Idempotent(t *testing.T) {
	database := dbtest.Open(t)
	migrationsDir := filepath.Join("migrations")

	if err := db.RunMigrations(database, migrationsDir); err != nil {
		t.Fatalf("first RunMigrations: %v", err)
	}
	if err := db.RunMigrations(database, migrationsDir); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}

	var count int
	if err := database.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='companies'",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("expected 1 companies table after second migration, got %d", count)
	}
}

func assertTableColumns(t *testing.T, database *sql.DB, table string, wantCols map[string]bool) {
	t.Helper()
	rows, err := database.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		t.Fatalf("PRAGMA table_info %s: %v", table, err)
	}
	defer func() { _ = rows.Close() }()

	gotCols := make(map[string]bool)
	for rows.Next() {
		var (
			cid       int
			name      string
			typ       string
			notnull   int
			dfltValue sql.NullString
			pk        int
		)
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dfltValue, &pk); err != nil {
			t.Fatalf("scan column info: %v", err)
		}
		gotCols[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate columns: %v", err)
	}

	for col := range wantCols {
		if !gotCols[col] {
			t.Errorf("table %s missing column %s", table, col)
		}
	}
}
