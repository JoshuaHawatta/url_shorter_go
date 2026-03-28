package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var (
	driver   = os.Getenv("DB_DRIVER")
	filename = os.Getenv("DB_SCHEMA")
	start    = time.Now()
)

func Conn() (*sql.DB, error) {
	if driver == "" || filename == "" {
		return nil, fmt.Errorf("ERROR: Missing Conecction data to DB.")
	}

	db, err := sql.Open(driver, filename)

	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	db.Exec("PRAGMA journal_mode=WAL;")
	db.Exec("PRAGMA synchronous=NORMAL;")

	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return nil, fmt.Errorf("failed to set WAL mode: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	migrate(db)

	fmt.Printf("DB Connection stablished in %dms", time.Since(start).Milliseconds())

	return db, nil
}

func migrate(db *sql.DB) {
	createShortUrlTable(db)
}
