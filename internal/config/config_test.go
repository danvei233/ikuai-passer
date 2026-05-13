package config

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"ikuaipasser/internal/support"
)

func TestLoadOrInitCreatesDefaultConfig(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	manager, err := LoadOrInit(path)
	if err != nil {
		t.Fatalf("LoadOrInit() error = %v", err)
	}

	cfg := manager.Get()
	if cfg.AdminUsername != "admin" {
		t.Fatalf("expected default admin username, got %q", cfg.AdminUsername)
	}
	if err := support.ComparePassword(cfg.AdminPasswordHash, "admin"); err != nil {
		t.Fatalf("default password hash mismatch: %v", err)
	}
	if cfg.JWTSecret == "" {
		t.Fatal("expected generated jwt secret")
	}
	if cfg.DBDriver != "sqlite" {
		t.Fatalf("expected sqlite db driver, got %q", cfg.DBDriver)
	}
}

func TestUpdateAdminAccountPersists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	manager, err := LoadOrInit(path)
	if err != nil {
		t.Fatalf("LoadOrInit() error = %v", err)
	}

	hash, err := support.HashPassword("new-secret")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if err := manager.UpdateAdmin("rooter", hash); err != nil {
		t.Fatalf("UpdateAdmin() error = %v", err)
	}

	reloaded, err := LoadOrInit(path)
	if err != nil {
		t.Fatalf("reload config error = %v", err)
	}

	cfg := reloaded.Get()
	if cfg.AdminUsername != "rooter" {
		t.Fatalf("expected username rooter, got %q", cfg.AdminUsername)
	}
	if err := support.ComparePassword(cfg.AdminPasswordHash, "new-secret"); err != nil {
		t.Fatalf("updated password hash mismatch: %v", err)
	}
}

func TestConfigCanBeCustomizedOnDisk(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	manager, err := LoadOrInit(path)
	if err != nil {
		t.Fatalf("LoadOrInit() error = %v", err)
	}

	cfg := manager.Get()
	cfg.DBPath = filepath.Join(filepath.Dir(path), "service.db")
	cfg.PortRangeStart = 1
	cfg.PortRangeEnd = 65535

	content, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("yaml marshal error = %v", err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write config error = %v", err)
	}

	reloaded, err := LoadOrInit(path)
	if err != nil {
		t.Fatalf("reload config error = %v", err)
	}

	updated := reloaded.Get()
	if updated.PortRangeStart != 1 || updated.PortRangeEnd != 65535 {
		t.Fatalf("expected customized port range, got %d-%d", updated.PortRangeStart, updated.PortRangeEnd)
	}
}
