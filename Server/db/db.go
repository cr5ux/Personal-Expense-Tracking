package db

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Connect() (*sqlx.DB, error) {

	db, err := sqlx.Connect("postgres", "postgres://postgres:Another@1234@localhost:5432/Personal_Expense_Tracking_DB?sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("db.Connect: %w", err)
	}

	// connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}
