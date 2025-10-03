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
			return "file://" + filepath.ToSlash(candidate), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("не удалось найти папку 'migrations' начиная с %s", startDir)
		}
		dir = parent
	}
}

func TestDB(t *testing.T, databaseURL string) (*sqlx.DB, func(...string)) {
	t.Helper()

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		t.Fatalf("не удалось подключиться к БД: %v", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("не удалось получить рабочую директорию: %v", err)
	}

	migrationsURL, err := findMigrations(wd)
	if err != nil {
		t.Fatal(err)
	}

	m, err := migrate.New(migrationsURL, databaseURL)
	if err != nil {
		t.Fatalf("не удалось создать экземпляр migrate: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("не удалось применить миграции: %v", err)
	}

	cleanup := func(tables ...string) {
		if len(tables) > 0 {
			query := fmt.Sprintf("TRUNCATE %s RESTART IDENTITY CASCADE", strings.Join(tables, ", "))
			db.Exec(query)
		}
		db.Close()
	}

	return db, cleanup
}
