package config_test

import (
	"path/filepath"
	"testing"

	"github.com/tahxin/keepcli/internal/config"
)

func TestConfigLoadMissingReturnsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nonexistent", "config.json")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	def := config.Default()
	if cfg != def {
		t.Fatalf("expected %+v, got %+v", def, cfg)
	}
}

func TestConfigSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keepcli", "config.json")
	want := config.Config{
		Theme:        "dark",
		DefaultColor: "blue",
		Autosave:     false,
	}
	if err := config.Save(path, want); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	got, err := config.Load(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if got != want {
		t.Fatalf("expected %+v, got %+v", want, got)
	}
}
