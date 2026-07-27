package repository

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func PingDB(db *sql.DB) error {
	return db.Ping()
}

func OpenDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		CloseDB(db)
		return nil, err
	}

	if err := PingDB(db); err != nil {
		return nil, err
	}

	return db, nil
}

func CloseDB(db *sql.DB) error {
	return db.Close()
}
