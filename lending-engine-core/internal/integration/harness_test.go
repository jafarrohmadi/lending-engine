//go:build integration

// Package integration holds tests that need a real PostgreSQL. They are skipped unless
// TEST_DB_ADMIN_DSN points at a server where the test may create and drop databases, e.g.
//
//	TEST_DB_ADMIN_DSN='postgres://postgres:secret@localhost:15432/postgres?sslmode=disable' \
//	  go test -tags integration ./internal/integration/...
package integration

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// newTestDB creates a fresh database, applies every *.up.sql migration in order and
// returns a connection to it. The database is dropped when the test ends.
func newTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	adminDSN := os.Getenv("TEST_DB_ADMIN_DSN")
	if adminDSN == "" {
		t.Skip("TEST_DB_ADMIN_DSN not set")
	}
	admin, err := sqlx.Connect("postgres", adminDSN)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	name := fmt.Sprintf("crediq_it_%d_%d", time.Now().UnixNano(), rand.Intn(1000))
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	dsn := replaceDBName(adminDSN, name)
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)")
		_ = admin.Close()
	})

	_, thisFile, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(thisFile), "..", "..", "database", "migrations")
	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found in %s: %v", dir, err)
	}
	sort.Strings(files)
	for _, f := range files {
		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(sqlBytes)); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(f), err)
		}
	}
	return db
}

func replaceDBName(dsn, name string) string {
	// postgres://user:pass@host:port/dbname?params
	i := strings.LastIndex(dsn, "/")
	rest := dsn[i+1:]
	params := ""
	if q := strings.Index(rest, "?"); q >= 0 {
		params = rest[q:]
	}
	return dsn[:i+1] + name + params
}

// seedCompanyAndProduct inserts a company and one credit product and returns the product id.
func seedCompanyAndProduct(t *testing.T, db *sqlx.DB, companyID string) string {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO companies (id, name) VALUES ($1, $2) ON CONFLICT DO NOTHING`, companyID, "Co "+companyID); err != nil {
		t.Fatal(err)
	}
	productID := "prod-" + companyID
	_, err := db.Exec(`INSERT INTO credit_products (
		id, company_id, name, repayment_structure, currency_code, interest_rate, interest_type,
		repayment_number_of_installments, repayment_period_unit, penalty_rate, repayment_allocation_order,
		processing_fee_type, processing_fee_frequency, overpayment_handling, default_dpd_threshold)
		VALUES ($1,$2,'P','INSTALLMENT_BASED','IDR',0.12,'DECLINING_BALANCE',3,'MONTHS',0.001,'PENALTY,FEE,INTEREST,PRINCIPAL',
		'FLAT','ONE_TIME','ADVANCE_PAYMENT',90)`, productID, companyID)
	if err != nil {
		t.Fatal(err)
	}
	return productID
}
