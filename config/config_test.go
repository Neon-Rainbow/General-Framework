package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInitAndDefaults(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	content := `
[server]
port = "9090"
mode = "test"
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if err := Init(cfgPath, false); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	got := Get()
	if got.Server.Port != "9090" {
		t.Fatalf("expected port 9090, got %s", got.Server.Port)
	}
	if got.Server.Host != "localhost" {
		t.Fatalf("expected default host localhost, got %s", got.Server.Host)
	}
	if got.Server.Addr() != "localhost:9090" {
		t.Fatalf("unexpected addr: %s", got.Server.Addr())
	}
	if got.Log.MaxBodyBytes != 4096 {
		t.Fatalf("expected default max_body_bytes 4096, got %d", got.Log.MaxBodyBytes)
	}
}

func TestInitValidationFailure(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "bad.toml")
	content := `
[server]
port = "8080"
mode = "invalid_mode"
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}
	if err := Init(cfgPath, false); err == nil {
		t.Fatalf("expected validation error for invalid mode")
	}
}

func TestHotReload(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "watch.toml")
	initial := `
[server]
host = "127.0.0.1"
port = "8080"
mode = "test"
version = "v1"
`
	if err := os.WriteFile(cfgPath, []byte(initial), 0o600); err != nil {
		t.Fatalf("write initial config: %v", err)
	}
	if err := Init(cfgPath, true); err != nil {
		t.Fatalf("Init watch failed: %v", err)
	}

	updated := `
[server]
host = "127.0.0.1"
port = "8080"
mode = "test"
version = "v2"
`
	if err := os.WriteFile(cfgPath, []byte(updated), 0o600); err != nil {
		t.Fatalf("write updated config: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if Get().Server.Version == "v2" {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("expected hot-reloaded version v2, got %s", Get().Server.Version)
}

func TestRepoDefaultConfig(t *testing.T) {
	if err := Init(filepath.Join("..", "etc", "config.toml"), false); err != nil {
		t.Fatalf("load repo etc/config.toml failed: %v", err)
	}
	got := Get()
	if got.Server.Port != "8080" || got.Server.Mode != "debug" {
		t.Fatalf("unexpected repo config: %+v", got.Server)
	}
}
