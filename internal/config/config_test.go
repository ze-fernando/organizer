package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(cfg.GetWatchDir(), "Downloads") {
		t.Errorf("expected watch dir to end with Downloads, got %s", cfg.GetWatchDir())
	}
	if cfg.GetDefaultDestination() != "" {
		t.Errorf("expected no fallback destination, got %s", cfg.GetDefaultDestination())
	}
	if dest := cfg.GetDestination("pdf"); !strings.HasSuffix(dest, filepath.Join("Documentos", "pdf")) {
		t.Errorf("expected pdf destination, got %s", dest)
	}
}

func TestDestinationForFileCategories(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg, err := NewDefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	for name, dest := range map[string]string{
		"backup.ZIP":     filepath.Join("Downloads", "Compactados"),
		"backup.TAR.GZ":  filepath.Join("Downloads", "Compactados"),
		"backup.tar.xz":  filepath.Join("Downloads", "Compactados"),
		"Tool.AppImage":  filepath.Join("Downloads", "AppImages"),
		"install.sh":     filepath.Join("Downloads", "Scripts"),
		"notes.DOCX":     filepath.Join("Documentos", "Docs"),
		"budget.ods":     filepath.Join("Documentos", "sheets"),
		"statement.pdf":  filepath.Join("Documentos", "pdf"),
		"something.xlsx": filepath.Join("Documentos", "sheets"),
	} {
		if got, env := cfg.DestinationForFile(filepath.Join(cfg.GetWatchDir(), name)); got != filepath.Join(home, dest) || env {
			t.Errorf("%s: got (%q, %t), want (%q, false)", name, got, env, filepath.Join(home, dest))
		}
	}
	for _, name := range []string{"unrecognized.abc", "README"} {
		if got, env := cfg.DestinationForFile(name); got != "" || env {
			t.Errorf("%s: expected file to stay in place, got (%q, %t)", name, got, env)
		}
	}
}

func TestDestinationForFileRespectsOldConfigAndLongestSuffix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, "config.yaml")
	data := `
watch_dir: ~/Inbox
default_destination: ~/Other
destinations:
  PDF: ~/CustomPDF
  '.tar.gz': ~/CompressedTarballs
  gz: ~/Gzip
  sh: ''
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, dest := range map[string]string{
		"file.PDF":      filepath.Join(home, "CustomPDF"),
		"backup.TAR.GZ": filepath.Join(home, "CompressedTarballs"),
		"file.GZ":       filepath.Join(home, "Gzip"),
		"file.ZIP":      filepath.Join(home, "Inbox", "Compactados"),
		"file.sh":       "",
		"unknown.abc":   filepath.Join(home, "Other"),
	} {
		if got, env := cfg.DestinationForFile(name); got != dest || env {
			t.Errorf("%s: got (%q, %t), want (%q, false)", name, got, env, dest)
		}
	}
}

func TestDestinationForFileEnvRequiresOptIn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ORGANIZER_WATCH_DIR", "~/OverrideInbox")
	path := filepath.Join(home, "config.yaml")
	const settings = "watch_dir: ~/Inbox\ndefault_destination: ~/Other\n"
	if err := os.WriteFile(path, []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{".env", ".ENV.local", "project.env", "project.env.local", ".env.pdf", ".envrc"}
	for _, name := range names {
		if got, env := cfg.DestinationForFile(name); got != "" || !env {
			t.Errorf("%s: got (%q, %t), want no file movement", name, got, env)
		}
	}
	for data, dest := range map[string]string{
		"organize_env: true\n": filepath.Join(home, "OverrideInbox", "Env"),
		"organize_env: true\ndestinations:\n  env: ~/Private\n": filepath.Join(home, "Private"),
	} {
		if err := os.WriteFile(path, []byte(settings+data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := cfg.Reload(path); err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if got, env := cfg.DestinationForFile(name); got != dest || !env {
				t.Errorf("%s: got (%q, %t), want (%q, true)", name, got, env, dest)
			}
		}
	}
}

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("failed to get home dir: %v", err)
	}

	tests := []struct {
		input    string
		expected string
	}{
		{"~/Downloads", filepath.Join(home, "Downloads")},
		{"~", home},
		{"/var/log", "/var/log"},
		{"relative/path", "relative/path"},
		{"", ""},
	}

	for _, tt := range tests {
		got, err := ExpandPath(tt.input)
		if err != nil {
			t.Errorf("ExpandPath(%q) unexpected error: %v", tt.input, err)
		}
		if got != tt.expected {
			t.Errorf("ExpandPath(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestDefaultConfigPath(t *testing.T) {
	os.Unsetenv("ORGANIZER_CONFIG")
	p, err := DefaultConfigPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(p, filepath.Join(".config", "organizer", "config.yaml")) {
		t.Errorf("unexpected default config path: %s", p)
	}

	os.Setenv("ORGANIZER_CONFIG", "/custom/config.yaml")
	defer os.Unsetenv("ORGANIZER_CONFIG")
	p, err = DefaultConfigPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p != "/custom/config.yaml" {
		t.Errorf("expected /custom/config.yaml, got %s", p)
	}
}

func TestLoadNonExistentFile(t *testing.T) {
	_, err := Load("/path/that/does/not/exist/organizer_config.yaml")
	if err == nil {
		t.Fatal("expected error for non-existent file, got nil")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgFile, []byte("invalid: yaml: ["), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	_, err := Load(cfgFile)
	if err == nil {
		t.Fatal("expected error for invalid yaml, got nil")
	}
}

func TestLoadYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := `
watch_dir: ~/CustomDownloads
destinations:
  pdf: ~/CustomDocs/pdf
  png: ~/CustomImages
default_destination: ~/CustomOthers
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasSuffix(cfg.GetWatchDir(), "CustomDownloads") {
		t.Errorf("expected CustomDownloads, got %s", cfg.GetWatchDir())
	}
	if !strings.HasSuffix(cfg.GetDefaultDestination(), "CustomOthers") {
		t.Errorf("expected CustomOthers, got %s", cfg.GetDefaultDestination())
	}
	if !strings.HasSuffix(cfg.GetDestination("pdf"), filepath.Join("CustomDocs", "pdf")) {
		t.Errorf("expected CustomDocs/pdf, got %s", cfg.GetDestination("pdf"))
	}
	if !strings.HasSuffix(cfg.GetDestination("png"), "CustomImages") {
		t.Errorf("expected CustomImages, got %s", cfg.GetDestination("png"))
	}
}

func TestLoadWithEnvWatchDir(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := `
watch_dir: ~/CustomDownloads
default_destination: ~/CustomOthers
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	os.Setenv("ORGANIZER_WATCH_DIR", "~/EnvDownloads")
	defer os.Unsetenv("ORGANIZER_WATCH_DIR")

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasSuffix(cfg.GetWatchDir(), "EnvDownloads") {
		t.Errorf("expected EnvDownloads, got %s", cfg.GetWatchDir())
	}
}

func TestLoadEmptyPath(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := `watch_dir: ~/DefaultFromEnv`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	os.Setenv("ORGANIZER_CONFIG", cfgFile)
	defer os.Unsetenv("ORGANIZER_CONFIG")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(cfg.GetWatchDir(), "DefaultFromEnv") {
		t.Errorf("expected DefaultFromEnv, got %s", cfg.GetWatchDir())
	}
}

func TestLoadEmptyPathMissingDefault(t *testing.T) {
	os.Unsetenv("ORGANIZER_CONFIG")
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(cfg.GetWatchDir(), "Downloads") {
		t.Errorf("expected Downloads, got %s", cfg.GetWatchDir())
	}
}

func TestGetDestinationCaseAndPrefix(t *testing.T) {
	cfg, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := cfg.GetDestination("pdf")
	if got := cfg.GetDestination(".pdf"); got != expected {
		t.Errorf("expected %s, got %s", expected, got)
	}
	if got := cfg.GetDestination(".PDF"); got != expected {
		t.Errorf("expected %s, got %s", expected, got)
	}
	if got := cfg.GetDestination("PDF"); got != expected {
		t.Errorf("expected %s, got %s", expected, got)
	}

	unknown := cfg.GetDestination("unknown_ext_123")
	if unknown != cfg.GetDefaultDestination() {
		t.Errorf("expected default destination %s, got %s", cfg.GetDefaultDestination(), unknown)
	}
}

func TestHotReload(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	initialContent := `
destinations:
  abc: ~/InitialABC
`
	if err := os.WriteFile(cfgFile, []byte(initialContent), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasSuffix(cfg.GetDestination("abc"), "InitialABC") {
		t.Fatalf("expected InitialABC, got %s", cfg.GetDestination("abc"))
	}

	if err := cfg.Watch(cfgFile); err != nil {
		t.Fatalf("failed to watch: %v", err)
	}
	defer cfg.Close()

	time.Sleep(50 * time.Millisecond)

	updatedContent := `
destinations:
  abc: ~/UpdatedABC
`
	if err := os.WriteFile(cfgFile, []byte(updatedContent), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	var updated bool
	for i := 0; i < 40; i++ {
		time.Sleep(50 * time.Millisecond)
		if strings.HasSuffix(cfg.GetDestination("abc"), "UpdatedABC") {
			updated = true
			break
		}
	}

	if !updated {
		t.Errorf("expected hot-reload to update destination to UpdatedABC, got %s", cfg.GetDestination("abc"))
	}
}

func TestWatchInvalidPath(t *testing.T) {
	cfg, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err = cfg.Watch("/path/that/does/not/exist/at/all/config.yaml")
	if err == nil {
		t.Fatal("expected error watching non-existent path, got nil")
	}
}

func TestWatchReloadInvalidContent(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	initialContent := `
destinations:
  xyz: ~/InitialXYZ
`
	if err := os.WriteFile(cfgFile, []byte(initialContent), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := cfg.Watch(cfgFile); err != nil {
		t.Fatalf("failed to watch: %v", err)
	}
	defer cfg.Close()

	time.Sleep(50 * time.Millisecond)

	if err := os.WriteFile(cfgFile, []byte("invalid: yaml: ["), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if !strings.HasSuffix(cfg.GetDestination("xyz"), "InitialXYZ") {
		t.Errorf("expected InitialXYZ to be preserved, got %s", cfg.GetDestination("xyz"))
	}
}

func TestGetDestinations(t *testing.T) {
	cfg, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dests := cfg.GetDestinations()
	if len(dests) == 0 {
		t.Fatal("expected destinations to not be empty")
	}
	if _, ok := dests["pdf"]; !ok {
		t.Fatal("expected pdf in destinations")
	}
}

func TestWatchTwice(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgFile, []byte("watch_dir: ~/Downloads"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer cfg.Close()
	if err := cfg.Watch(cfgFile); err != nil {
		t.Fatalf("failed first watch: %v", err)
	}
	if err := cfg.Watch(cfgFile); err != nil {
		t.Fatalf("failed second watch: %v", err)
	}
}

func TestHomeDirErrors(t *testing.T) {
	t.Setenv("HOME", "")
	if _, err := ExpandPath("~/test"); err == nil {
		t.Fatal("expected error from ExpandPath with empty HOME")
	}
	if _, err := DefaultConfigPath(); err == nil {
		t.Fatal("expected error from DefaultConfigPath with empty HOME")
	}
	if _, err := NewDefaultConfig(); err == nil {
		t.Fatal("expected error from NewDefaultConfig with empty HOME")
	}
	if _, err := Load(""); err == nil {
		t.Fatal("expected error from Load empty path with empty HOME")
	}
	if _, err := Load("~/test.yaml"); err == nil {
		t.Fatal("expected error from Load tilde path with empty HOME")
	}
	cfg := &Config{
		WatchDir: "/tmp",
	}
	if err := cfg.Watch("~/test.yaml"); err == nil {
		t.Fatal("expected error from Watch with empty HOME")
	}
	cfgNoHome := &Config{
		WatchDir:           "/tmp",
		DefaultDestination: "~/others",
	}
	if err := expandConfigPaths(cfgNoHome); err == nil {
		t.Fatal("expected error from expandConfigPaths for DefaultDestination with empty HOME")
	}
	cfgNoHome2 := &Config{
		WatchDir:           "/tmp",
		DefaultDestination: "/tmp/others",
		Destinations:       map[string]string{"pdf": "~/pdf"},
	}
	if err := expandConfigPaths(cfgNoHome2); err == nil {
		t.Fatal("expected error from expandConfigPaths for Destinations with empty HOME")
	}
}

func TestReloadHomeDirError(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgFile, []byte("watch_dir: ~/Downloads"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
	cfg := &Config{}
	t.Setenv("HOME", "")
	if err := cfg.Reload(cfgFile); err == nil {
		t.Fatal("expected error from Reload with empty HOME")
	}
}

func TestCloseWithoutWatch(t *testing.T) {
	cfg, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := cfg.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := cfg.Close(); err != nil {
		t.Fatalf("unexpected error on second close: %v", err)
	}
}
