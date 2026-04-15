package sqlite

import (
	"fmt"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	*sqlx.DB
}

func NewDB(dsn string) (*DB, error) {
	db, err := sqlx.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
	}

	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return nil, fmt.Errorf("failed to execute pragma %q: %w", p, err)
		}
	}

	return &DB{db}, nil
}

// RunMigrations lê um arquivo SQL bruto. 
// Requer que o SQL contenha sentenças do tipo IF NOT EXISTS para ser seguro e idempotente.
func (db *DB) RunMigrations(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("could not read migration file %s: %w", path, err)
	}

	_, err = db.Exec(string(content))
	if err != nil {
		return fmt.Errorf("migration run failed: %w", err)
	}

	return nil
}
