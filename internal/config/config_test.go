package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadExample(t *testing.T) {
	path := filepath.Join("..", "..", "example", "watchdog.yaml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Shell != "/bin/sh" {
		t.Fatalf("Shell=%q", cfg.Shell)
	}
	if cfg.Timeout != 30*time.Second {
		t.Fatalf("Timeout=%v", cfg.Timeout)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel=%q", cfg.LogLevel)
	}
	if len(cfg.Rules) != 3 {
		t.Fatalf("Rules len=%d", len(cfg.Rules))
	}
	if cfg.Rules[1].Timeout != 60*time.Second {
		t.Fatalf("worker timeout=%v", cfg.Rules[1].Timeout)
	}
}

func TestLoadDefaultsAndValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ok.yaml")
	content := `
rules:
  - name: a
    check: "true"
    action: "true"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Shell != DefaultShell {
		t.Fatalf("default shell=%q", cfg.Shell)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Fatalf("default timeout=%v", cfg.Timeout)
	}
	if cfg.LogLevel != DefaultLogLevel {
		t.Fatalf("default log_level=%q", cfg.LogLevel)
	}
}

func TestLoadRejectsEmptyRules(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("shell: /bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRejectsBadLogLevel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	content := `
log_level: verbose
rules:
  - name: a
    check: "true"
    action: "true"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}
