package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ze-fernando/organizer/internal/config"
)

func TestParseArgsDefault(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "watch" {
		t.Errorf("expected 'watch', got %s", cmd)
	}
	if cfgPath != "" {
		t.Errorf("expected empty cfgPath, got %s", cfgPath)
	}
}

func TestParseArgsInit(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{"init"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "init" {
		t.Errorf("expected 'init', got %s", cmd)
	}
	if cfgPath != "" {
		t.Errorf("expected empty cfgPath, got %s", cfgPath)
	}
}

func TestParseArgsWatch(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{"watch"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "watch" {
		t.Errorf("expected 'watch', got %s", cmd)
	}
	if cfgPath != "" {
		t.Errorf("expected empty cfgPath, got %s", cfgPath)
	}
}

func TestParseArgsConfigFlag(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{"--config", "custom.yaml"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "watch" {
		t.Errorf("expected default cmd 'watch', got %s", cmd)
	}
	if cfgPath != "custom.yaml" {
		t.Errorf("expected 'custom.yaml', got %s", cfgPath)
	}
}

func TestParseArgsConfigBeforeCommand(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{"--config", "custom.yaml", "init"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "init" {
		t.Errorf("expected 'init', got %s", cmd)
	}
	if cfgPath != "custom.yaml" {
		t.Errorf("expected 'custom.yaml', got %s", cfgPath)
	}
}

func TestParseArgsConfigAfterCommand(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{"init", "--config", "custom.yaml"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "init" {
		t.Errorf("expected 'init', got %s", cmd)
	}
	if cfgPath != "custom.yaml" {
		t.Errorf("expected 'custom.yaml', got %s", cfgPath)
	}
}

func TestParseArgsConfigEqual(t *testing.T) {
	cmd, cfgPath, err := parseArgs([]string{"--config=custom.yaml", "watch"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd != "watch" {
		t.Errorf("expected 'watch', got %s", cmd)
	}
	if cfgPath != "custom.yaml" {
		t.Errorf("expected 'custom.yaml', got %s", cfgPath)
	}
}

func TestParseArgsFlagError(t *testing.T) {
	_, _, err := parseArgs([]string{"--invalid-flag"})
	if err == nil {
		t.Fatal("expected error for invalid flag, got nil")
	}
}

func TestRunInit(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	defaultDest := filepath.Join(tmpDir, "others")
	pdfDest := filepath.Join(tmpDir, "pdf")

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"default_destination: " + defaultDest + "\n" +
		"destinations:\n" +
		"  pdf: " + pdfDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	if err := run([]string{"--config", cfgFile, "init"}); err != nil {
		t.Fatalf("run init failed: %v", err)
	}

	for _, dir := range []string{watchDir, defaultDest, pdfDest} {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Errorf("expected directory %s to exist", dir)
		}
	}
}

func TestRunWatch(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgFile, []byte("watch_dir: ~/Downloads"), 0o644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	oldWatch := watchFunc
	defer func() { watchFunc = oldWatch }()

	var watchCalled bool
	watchFunc = func(cfg *config.Config) error {
		watchCalled = true
		return nil
	}

	if err := run([]string{"--config", cfgFile, "watch"}); err != nil {
		t.Fatalf("unexpected error running watch: %v", err)
	}
	if !watchCalled {
		t.Fatal("expected watchFunc to be called")
	}
}

func TestMainFunctionSuccess(t *testing.T) {
	oldWatch := watchFunc
	oldArgs := os.Args
	defer func() {
		watchFunc = oldWatch
		os.Args = oldArgs
	}()

	watchFunc = func(cfg *config.Config) error {
		return nil
	}
	os.Args = []string{"organizer", "watch"}

	main()
}

func TestMainFunctionFailure(t *testing.T) {
	oldArgs := os.Args
	oldExit := exitFunc
	defer func() {
		os.Args = oldArgs
		exitFunc = oldExit
	}()

	var exitCode int
	exitFunc = func(code int) {
		exitCode = code
	}
	os.Args = []string{"organizer", "--invalid-flag"}

	main()

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	if err := run([]string{"invalid_command"}); err == nil {
		t.Fatal("expected error for unknown command, got nil")
	}
}

func TestRunConfigError(t *testing.T) {
	if err := run([]string{"--config", "/path/that/does/not/exist.yaml", "init"}); err == nil {
		t.Fatal("expected error for non-existent config file, got nil")
	}
}
