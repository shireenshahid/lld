package order

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// newTestDB opens a fresh in-memory SQLite database for one test.
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	// Every new connection to ":memory:" gets its own empty database,
	// so keep exactly one connection open for the whole test.
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db
}

func newMigratedRepo(t *testing.T) (*SQLiteOrderRepository, *sql.DB) {
	t.Helper()
	db := newTestDB(t)
	repo, err := NewSQLiteOrderRepository(db)
	if err != nil {
		t.Fatalf("NewSQLiteOrderRepository: %v", err)
	}
	if err := repo.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return repo, db
}

func TestNewSQLiteOrderRepository_NilDB(t *testing.T) {
	if _, err := NewSQLiteOrderRepository(nil); err == nil {
		t.Fatal("NewSQLiteOrderRepository(nil) = nil error, want error")
	}
}

func TestMigrate_CanRunTwice(t *testing.T) {
	repo, _ := newMigratedRepo(t)
	if err := repo.Migrate(); err != nil {
		t.Fatalf("second Migrate() failed: %v", err)
	}
}

func TestSave_WithoutMigrate_Fails(t *testing.T) {
	repo, err := NewSQLiteOrderRepository(newTestDB(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Save("a@b.com", 10); err == nil {
		t.Fatal("Save() before Migrate() = nil error, want 'no such table'")
	}
}

func TestSave_StoresOrder(t *testing.T) {
	repo, db := newMigratedRepo(t)

	id, err := repo.Save("customer@example.com", 48.40)
	if err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	var email string
	var total float64
	err = db.QueryRow("SELECT email, total FROM orders WHERE id = ?", id).Scan(&email, &total)
	if err != nil {
		t.Fatalf("reading saved order: %v", err)
	}
	if email != "customer@example.com" || total != 48.40 {
		t.Errorf("stored (%q, %v), want (%q, %v)", email, total, "customer@example.com", 48.40)
	}
}

func TestSave_ReturnsIncreasingIDs(t *testing.T) {
	repo, _ := newMigratedRepo(t)

	first, err := repo.Save("a@b.com", 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.Save("c@d.com", 2)
	if err != nil {
		t.Fatal(err)
	}
	if second <= first {
		t.Errorf("IDs not increasing: first=%d second=%d", first, second)
	}
}
