package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema embed.FS

func Open(path string) (*sql.DB, error) {
	if path == "" {
		path = "christmas-bingo.db"
	}
	if path != ":memory:" && !filepath.IsAbs(path) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	database.SetMaxOpenConns(1)

	for _, statement := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	} {
		if _, err := database.Exec(statement); err != nil {
			database.Close()
			return nil, fmt.Errorf("configure database: %w", err)
		}
	}

	schemaSQL, err := schema.ReadFile("schema.sql")
	if err != nil {
		database.Close()
		return nil, fmt.Errorf("read database schema: %w", err)
	}

	if _, err := database.Exec(string(schemaSQL)); err != nil {
		database.Close()
		return nil, fmt.Errorf("initialize database schema: %w", err)
	}

	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return database, nil
}
