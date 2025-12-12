package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Name == "" {
		t.Error("expected name to be set")
	}
	if cfg.Target.URL == "" {
		t.Error("expected target URL to be set")
	}
	if cfg.Target.Method != "GET" {
		t.Errorf("expected method GET, got %s", cfg.Target.Method)
	}
	if cfg.Load.Workers != 10 {
		t.Errorf("expected 10 workers, got %d", cfg.Load.Workers)
	}
	if cfg.Load.RPS != 100 {
		t.Errorf("expected 100 RPS, got %d", cfg.Load.RPS)
	}
	if cfg.Load.Duration != 60*time.Second {
		t.Errorf("expected 60s duration, got %v", cfg.Load.Duration)
	}
}

func TestLoadFromFile(t *testing.T) {
	yaml := `
name: test-scenario
target:
  url: http://test:8080
  method: POST
load:
  pattern: ramp-up
  duration: 120s
  workers: 20
  rps: 200
output:
  format: json
  dir: ./out
`
	f, err := os.CreateTemp("", "test-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString(yaml); err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := LoadFromFile(f.Name())
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	if cfg.Name != "test-scenario" {
		t.Errorf("expected name 'test-scenario', got %s", cfg.Name)
	}
	if cfg.Target.URL != "http://test:8080" {
		t.Errorf("expected url 'http://test:8080', got %s", cfg.Target.URL)
	}
	if cfg.Load.Pattern != "ramp-up" {
		t.Errorf("expected pattern 'ramp-up', got %s", cfg.Load.Pattern)
	}
	if cfg.Load.Workers != 20 {
		t.Errorf("expected 20 workers, got %d", cfg.Load.Workers)
	}
}

func TestLoadFromFile_AppliesDefaults(t *testing.T) {
	yaml := `
name: minimal
target:
  url: http://test:8080
`
	f, err := os.CreateTemp("", "test-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString(yaml); err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := LoadFromFile(f.Name())
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	// defaults should be applied
	if cfg.Target.Method != "GET" {
		t.Errorf("expected default method GET, got %s", cfg.Target.Method)
	}
	if cfg.Load.Pattern != "constant" {
		t.Errorf("expected default pattern 'constant', got %s", cfg.Load.Pattern)
	}
	if cfg.Output.Format != "json" {
		t.Errorf("expected default format 'json', got %s", cfg.Output.Format)
	}
}
