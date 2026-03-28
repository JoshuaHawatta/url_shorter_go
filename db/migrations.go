package db

import (
	"database/sql"
)

func createShortUrlTable(db *sql.DB) {
	query := `
		CREATE TABLE IF NOT EXISTS urls(
			id INTEGER PRIMARY KEY AUTOINCREMENT
			,url TEXT
			,expires_in DATETIME DEFAULT (DATETIME('now', '+2 years'))
			,created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			,updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`

	_, err := db.Exec(query)

	if err != nil {
		panic("ERROR: " + err.Error())
	}
}
