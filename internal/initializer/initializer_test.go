package initializer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ze-fernando/organizer/internal/config"
)

func TestInitCreatesAllDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	defaultDest := filepath.Join(tmpDir, "downloads", "others")
	pdfDest := filepath.Join(tmpDir, "documents", "pdf")
	imgDest := filepath.Join(tmpDir, "images")

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"default_destination: " + defaultDest + "\n" +
		"destinations:\n" +
		"  pdf: " + pdfDest + "\n" +
		"  png: " + imgDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if err := Init(cfg); err != nil {
		t.Fatalf("Init returned unexpected error: %v", err)
	}

	dirsToCheck := []string{watchDir, defaultDest, pdfDest, imgDest}
	for _, dir := range dirsToCheck {
		info, err := os.Stat(dir)
		if err != nil {
			t.Errorf("expected directory %s to exist, err: %v", dir, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("expected %s to be directory", dir)
		}
	}
}

func TestInitIdempotent(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	defaultDest := filepath.Join(tmpDir, "downloads", "others")

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"default_destination: " + defaultDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if err := Init(cfg); err != nil {
		t.Fatalf("first Init failed: %v", err)
	}
	if err := Init(cfg); err != nil {
		t.Fatalf("second Init failed (not idempotent): %v", err)
	}
}

func TestInitEmptyDir(t *testing.T) {
	cfg := &config.Config{}
	if err := Init(cfg); err != nil {
		t.Fatalf("unexpected error with empty config: %v", err)
	}
}

func TestInitError(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "regular_file")
	if err := os.WriteFile(filePath, []byte("hello"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	impossibleDir := filepath.Join(filePath, "subfolder")

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + tmpDir + "\n" +
		"default_destination: " + impossibleDir + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if err := Init(cfg); err == nil {
		t.Fatal("expected Init to return error for impossible directory path, got nil")
	}
}
