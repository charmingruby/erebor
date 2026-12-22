package postgrex

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // Register the PostgreSQL migration driver.
	_ "github.com/golang-migrate/migrate/v4/source/file"       // Register the file migration source.
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	pg "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// ConnectContainer returns a migrated PostgreSQL connection for a test.
// It uses TEST_DATABASE_URL when set and starts a container otherwise.
// migrationsDir is relative to the caller's Go module.
// The external database must be dedicated to tests because its tables are reset.
func ConnectContainer(t testing.TB, database, migrationsDir string) *sqlx.DB {
	t.Helper()

	_, callerFile, _, ok := runtime.Caller(1)
	if !ok {
		t.Fatal("locate caller for PostgreSQL migrations")
	}

	migrationPath := filepath.Join(moduleRoot(t, callerFile), migrationsDir)
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	external := databaseURL != ""
	if !external {
		databaseURL = startContainer(t, database)
	}

	runMigrations(t, databaseURL, migrationPath)

	db, err := Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test PostgreSQL connection: %v", err)
		}
	})

	if external {
		resetDatabase(t.Context(), t, db)
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			resetDatabase(ctx, t, db)
		})
	}

	return db
}

func startContainer(t testing.TB, database string) string {
	t.Helper()

	ctx := t.Context()
	ctr, err := pg.Run(
		ctx,
		"postgres:16-alpine",
		pg.WithUsername("postgres"),
		pg.WithPassword("postgres"),
		pg.WithDatabase(database),
		pg.BasicWaitStrategies(),
	)
	if ctr != nil {
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			if err := ctr.Terminate(ctx); err != nil {
				t.Errorf("terminate PostgreSQL container: %v", err)
			}
		})
	}
	if err != nil {
		t.Fatalf("start PostgreSQL container: %v", err)
	}

	databaseURL, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get PostgreSQL connection URL: %v", err)
	}

	return databaseURL
}

func moduleRoot(t testing.TB, callerFile string) string {
	t.Helper()

	dir := filepath.Dir(callerFile)
	for {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			return dir
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("look for go.mod in %s: %v", dir, err)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("go.mod not found above %s", callerFile)
		}
		dir = parent
	}
}

func runMigrations(t testing.TB, databaseURL, migrationPath string) {
	t.Helper()

	source := url.URL{Scheme: "file", Path: filepath.ToSlash(migrationPath)}
	m, err := migrate.New(source.String(), databaseURL)
	if err != nil {
		t.Fatalf("open PostgreSQL migrations: %v", err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		if err := errors.Join(sourceErr, databaseErr); err != nil {
			t.Errorf("close PostgreSQL migrations: %v", err)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("apply PostgreSQL migrations: %v", err)
	}
}

func resetDatabase(ctx context.Context, t testing.TB, db *sqlx.DB) {
	t.Helper()

	var tables []string
	err := db.SelectContext(ctx, &tables, `
		SELECT tablename
		FROM pg_tables
		WHERE schemaname = 'public' AND tablename <> 'schema_migrations'
	`)
	if err != nil {
		t.Fatalf("list PostgreSQL tables for reset: %v", err)
	}
	if len(tables) == 0 {
		return
	}

	for i, table := range tables {
		tables[i] = "public." + pq.QuoteIdentifier(table)
	}

	query := "TRUNCATE " + strings.Join(tables, ", ") + " RESTART IDENTITY CASCADE"
	if _, err := db.ExecContext(ctx, query); err != nil {
		t.Fatalf("reset PostgreSQL tables: %v", err)
	}
}
