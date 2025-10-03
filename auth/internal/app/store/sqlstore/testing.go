package sqlstore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
)

func findMigrations(startDir string) (string, error) {
	dir := startDir
	for {
		candidate := filepath.Join(dir, "migrations")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("не нашли папку migrations начиная с %s", startDir)
		}
		dir = parent
	}
}

func TestDB(t *testing.T, databaseURL string) (*sqlx.DB, func(...string)) {
	t.Helper()

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		t.Fatal(err)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	migrationsPath, err := findMigrations(wd)
	if err != nil {
		t.Fatal(err)
	}

	migrationsPath = filepath.ToSlash(migrationsPath)

	migrationsURL := ""
	if filepath.IsAbs(migrationsPath) && strings.Contains(migrationsPath, ":") {
		migrationsURL = "file://" + migrationsPath
	} else {
		migrationsURL = "file:///" + migrationsPath
	}

	m, err := migrate.New(migrationsURL, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatal(err)
	}

	cleanup := func(tables ...string) {
		if len(tables) > 0 {
			_, _ = db.Exec(fmt.Sprintf("TRUNCATE %s CASCADE", strings.Join(tables, ", ")))
		}
		_ = db.Close()
	}

	return db, cleanup
}
