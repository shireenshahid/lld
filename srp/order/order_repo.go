package order

import (
	"database/sql"
	"errors"
	"fmt"
)

// order_repo.go — changes when the DB changes
type OrderRepository interface {
	Save(email string, total float64) (int64, error)
}

// SQLiteOrderRepository stores orders. It does not open or close the
// connection: the caller owns the *sql.DB and its lifetime.
type SQLiteOrderRepository struct{ db *sql.DB }

func NewSQLiteOrderRepository(db *sql.DB) (*SQLiteOrderRepository, error) {
	if db == nil {
		return nil, errors.New("order repository: nil *sql.DB")
	}
	return &SQLiteOrderRepository{db: db}, nil
}

// schema creates the orders table if it is missing. IF NOT EXISTS makes it
// safe to run on every start.
const schema = `
CREATE TABLE IF NOT EXISTS orders (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	email      TEXT    NOT NULL,
	total      REAL    NOT NULL,
	created_at TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);`

// Migrate creates the tables this repository needs. The schema lives here
// because it changes for the same reason the queries do: the DB changes.
func (r *SQLiteOrderRepository) Migrate() error {
	if _, err := r.db.Exec(schema); err != nil {
		return fmt.Errorf("order repository: create schema: %w", err)
	}
	return nil
}

func (r *SQLiteOrderRepository) Save(customerEmail string, total float64) (int64, error) {
	res, err := r.db.Exec("INSERT INTO orders (email, total) VALUES (?, ?)", customerEmail, total)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
