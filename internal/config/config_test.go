package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadFromYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := "server:\n  host: \"127.0.0.1\"\n  port: 9090\n  shutdown_timeout: \"3s\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.HTTPAddr != "127.0.0.1:9090" {
		t.Fatalf("expected 127.0.0.1:9090, got %s", cfg.HTTPAddr)
	}
	if cfg.ShutdownTimeout != 3*time.Second {
		t.Fatalf("expected 3s, got %s", cfg.ShutdownTimeout)
	}
}

func TestLoadEnvOverridesYAML(t *testing.T) {
	t.Setenv("SERVER_HOST", "0.0.0.0")
	t.Setenv("SERVER_PORT", "8081")
	t.Setenv("SHUTDOWN_TIMEOUT", "4s")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := "server:\n  host: \"127.0.0.1\"\n  port: 9090\n  shutdown_timeout: \"3s\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.HTTPAddr != "0.0.0.0:8081" {
		t.Fatalf("expected 0.0.0.0:8081, got %s", cfg.HTTPAddr)
	}
	if cfg.ShutdownTimeout != 4*time.Second {
		t.Fatalf("expected 4s, got %s", cfg.ShutdownTimeout)
	}
}
