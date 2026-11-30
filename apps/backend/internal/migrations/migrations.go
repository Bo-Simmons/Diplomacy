package migrations

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed sql/*.sql
var migrationFiles embed.FS

const schemaMigrationsTable = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`

type Migration struct {
	Version string
	Name    string
	Path    string
	SQL     string
}

type AppliedMigration struct {
	Version   string
	Name      string
	AppliedAt time.Time
}

type Result struct {
	KnownCount     int
	Applied        []AppliedMigration
	AlreadyApplied []AppliedMigration
	LatestVersion  string
}

func Apply(ctx context.Context, databasePool *pgxpool.Pool) (Result, error) {
	if _, err := databasePool.Exec(ctx, schemaMigrationsTable); err != nil {
		return Result{}, fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	availableMigrations, err := loadAvailableMigrations()
	if err != nil {
		return Result{}, err
	}

	result := Result{
		KnownCount: len(availableMigrations),
	}

	for _, migration := range availableMigrations {
		alreadyApplied, appliedAt, err := migrationAlreadyApplied(ctx, databasePool, migration)
		if err != nil {
			return Result{}, err
		}

		if alreadyApplied {
			result.AlreadyApplied = append(result.AlreadyApplied, AppliedMigration{
				Version:   migration.Version,
				Name:      migration.Name,
				AppliedAt: appliedAt,
			})
			result.LatestVersion = migration.Version
			continue
		}

		appliedMigration, err := applyMigration(ctx, databasePool, migration)
		if err != nil {
			return Result{}, err
		}

		result.Applied = append(result.Applied, appliedMigration)
		result.LatestVersion = migration.Version
	}

	return result, nil
}

func loadAvailableMigrations() ([]Migration, error) {
	entries, err := migrationFiles.ReadDir("sql")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}

	migrations := make([]Migration, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		migration, err := loadMigration(entry.Name())
		if err != nil {
			return nil, err
		}

		migrations = append(migrations, migration)
	}

	sort.Slice(migrations, func(leftIndex int, rightIndex int) bool {
		return migrations[leftIndex].Version < migrations[rightIndex].Version
	})

	return migrations, nil
}

func loadMigration(fileName string) (Migration, error) {
	version, name, err := parseMigrationFileName(fileName)
	if err != nil {
		return Migration{}, err
	}

	migrationPath := filepath.ToSlash(filepath.Join("sql", fileName))
	migrationSQLBytes, err := migrationFiles.ReadFile(migrationPath)
	if err != nil {
		return Migration{}, fmt.Errorf("read migration %s: %w", fileName, err)
	}

	return Migration{
		Version: version,
		Name:    name,
		Path:    migrationPath,
		SQL:     string(migrationSQLBytes),
	}, nil
}

func parseMigrationFileName(fileName string) (string, string, error) {
	trimmedFileName := strings.TrimSuffix(fileName, ".sql")
	parts := strings.SplitN(trimmedFileName, "_", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("migration file %q must use <version>_<name>.sql", fileName)
	}

	return parts[0], parts[1], nil
}

func migrationAlreadyApplied(ctx context.Context, databasePool *pgxpool.Pool, migration Migration) (bool, time.Time, error) {
	var appliedAt time.Time

	err := databasePool.QueryRow(ctx, `
		SELECT applied_at
		FROM schema_migrations
		WHERE version = $1
	`, migration.Version).Scan(&appliedAt)
	if err == nil {
		return true, appliedAt, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return false, time.Time{}, nil
	}

	return false, time.Time{}, fmt.Errorf("check migration %s: %w", migration.Version, err)
}

func applyMigration(ctx context.Context, databasePool *pgxpool.Pool, migration Migration) (AppliedMigration, error) {
	transaction, err := databasePool.Begin(ctx)
	if err != nil {
		return AppliedMigration{}, fmt.Errorf("begin migration %s: %w", migration.Version, err)
	}

	defer func() {
		_ = transaction.Rollback(ctx)
	}()

	if _, err := transaction.Exec(ctx, migration.SQL); err != nil {
		return AppliedMigration{}, fmt.Errorf("execute migration %s: %w", migration.Version, err)
	}

	var appliedAt time.Time
	err = transaction.QueryRow(ctx, `
		INSERT INTO schema_migrations (version, name)
		VALUES ($1, $2)
		RETURNING applied_at
	`, migration.Version, migration.Name).Scan(&appliedAt)
	if err != nil {
		return AppliedMigration{}, fmt.Errorf("record migration %s: %w", migration.Version, err)
	}

	if err := transaction.Commit(ctx); err != nil {
		return AppliedMigration{}, fmt.Errorf("commit migration %s: %w", migration.Version, err)
	}

	return AppliedMigration{
		Version:   migration.Version,
		Name:      migration.Name,
		AppliedAt: appliedAt,
	}, nil
}
