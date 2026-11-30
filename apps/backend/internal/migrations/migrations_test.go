package migrations

import "testing"

func TestParseMigrationFileName(t *testing.T) {
	version, name, err := parseMigrationFileName("0001_phase0_baseline.sql")
	if err != nil {
		t.Fatalf("expected migration file name to parse: %v", err)
	}

	if version != "0001" {
		t.Fatalf("expected version 0001, got %q", version)
	}

	if name != "phase0_baseline" {
		t.Fatalf("expected name phase0_baseline, got %q", name)
	}
}

func TestParseMigrationFileNameRejectsInvalidName(t *testing.T) {
	_, _, err := parseMigrationFileName("not-a-migration.sql")
	if err == nil {
		t.Fatal("expected invalid migration file name to return an error")
	}
}
