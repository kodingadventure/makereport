package seeds_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
	"github.com/kodingadventure/makereport/example/seeds"
)

func TestSeed_InsertsCompanies(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM companies").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("expected 3 companies, got %d", count)
	}
}

func TestSeed_InsertsInvoices(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM invoices").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 6 {
		t.Errorf("expected 6 invoices, got %d", count)
	}
}

func TestSeed_InvoiceStatuses(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	statuses := map[string]int{}
	rows, err := database.Query("SELECT status FROM invoices")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		statuses[s]++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	want := map[string]int{"draft": 1, "sent": 2, "paid": 2, "overdue": 1}
	for s, w := range want {
		if statuses[s] != w {
			t.Errorf("status %s: want %d, got %d", s, w, statuses[s])
		}
	}
}

func TestSeed_InsertsInvoiceLines(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM invoice_lines").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 11 {
		t.Errorf("expected 11 invoice lines, got %d", count)
	}
}

func TestSeed_InsertsPayments(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM payments").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Errorf("expected 4 payments, got %d", count)
	}
}

func TestSeed_IsIdempotent(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("first Seed: %v", err)
	}
	if err := seeds.Run(database); err != nil {
		t.Fatalf("second Seed: %v", err)
	}

	var companies, invoices, lines, payments int
	if err := database.QueryRow("SELECT COUNT(*) FROM companies").Scan(&companies); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM invoices").Scan(&invoices); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM invoice_lines").Scan(&lines); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM payments").Scan(&payments); err != nil {
		t.Fatal(err)
	}

	if companies != 3 {
		t.Errorf("expected 3 companies after reseed, got %d", companies)
	}
	if invoices != 6 {
		t.Errorf("expected 6 invoices after reseed, got %d", invoices)
	}
	if lines != 11 {
		t.Errorf("expected 11 lines after reseed, got %d", lines)
	}
	if payments != 4 {
		t.Errorf("expected 4 payments after reseed, got %d", payments)
	}
}

func TestSeed_InvoiceTotalsAreConsistent(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	rows, err := database.Query(`
		SELECT i.id, i.subtotal, i.tax_amount, i.total
		FROM invoices i
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			id        int
			subtotal  float64
			taxAmount float64
			total     float64
		)
		if err := rows.Scan(&id, &subtotal, &taxAmount, &total); err != nil {
			t.Fatal(err)
		}
		if total != subtotal+taxAmount {
			t.Errorf("invoice %d: total (%.2f) != subtotal (%.2f) + tax_amount (%.2f)",
				id, total, subtotal, taxAmount)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestSeed_OnlyPaidInvoicesHavePayments(t *testing.T) {
	database := dbtest.Open(t)
	runMigrations(t, database)

	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	rows, err := database.Query(`
		SELECT i.id, i.status
		FROM invoices i
		WHERE i.id IN (SELECT DISTINCT invoice_id FROM payments)
		AND i.status != 'paid'
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			id     int
			status string
		)
		if err := rows.Scan(&id, &status); err != nil {
			t.Fatal(err)
		}
		t.Errorf("invoice %d has payments but status is %s (want paid)", id, status)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func runMigrations(t *testing.T, database *sql.DB) {
	t.Helper()
	if err := db.RunMigrations(database, filepath.Join("..", "db", "migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
}
