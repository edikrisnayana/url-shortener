package config

import "testing"

func TestLoadDefaultsAndEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/example")
	t.Setenv("HTTP_ADDR", "127.0.0.1:9090")
	t.Setenv("DB_MAX_CONNS", "25")

	config, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if config.DatabaseURL != "postgres://localhost/example" || config.HTTPAddr != "127.0.0.1:9090" || config.DatabaseMaxConns != 25 {
		t.Fatalf("Load() = %+v", config)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want missing DATABASE_URL error")
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/example")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("DB_MAX_CONNS", "")

	config, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if config.HTTPAddr != ":8080" || config.DatabaseMaxConns != 10 {
		t.Fatalf("Load() defaults = %+v", config)
	}
}
