package config

import "testing"

func TestLoadFromEnvironmentUsesDefaults(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("FRONTEND_ORIGIN", "")

	loadedConfig := LoadFromEnvironment()

	if loadedConfig.HTTPAddr != defaultHTTPAddr {
		t.Fatalf("expected default HTTP address %q, got %q", defaultHTTPAddr, loadedConfig.HTTPAddr)
	}

	if loadedConfig.DatabaseURL != defaultDatabaseURL {
		t.Fatalf("expected default database URL %q, got %q", defaultDatabaseURL, loadedConfig.DatabaseURL)
	}

	if loadedConfig.FrontendOrigin != defaultFrontendOrigin {
		t.Fatalf("expected default frontend origin %q, got %q", defaultFrontendOrigin, loadedConfig.FrontendOrigin)
	}
}

func TestLoadFromEnvironmentUsesOverrides(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("FRONTEND_ORIGIN", "http://example.test")

	loadedConfig := LoadFromEnvironment()

	if loadedConfig.HTTPAddr != ":9090" {
		t.Fatalf("expected overridden HTTP address, got %q", loadedConfig.HTTPAddr)
	}

	if loadedConfig.DatabaseURL != "postgres://example" {
		t.Fatalf("expected overridden database URL, got %q", loadedConfig.DatabaseURL)
	}

	if loadedConfig.FrontendOrigin != "http://example.test" {
		t.Fatalf("expected overridden frontend origin, got %q", loadedConfig.FrontendOrigin)
	}
}
