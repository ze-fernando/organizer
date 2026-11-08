package mover

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/ze-fernando/organizer/internal/config"
)

func TestMoveByExtension(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	pdfDest := filepath.Join(tmpDir, "documents", "pdf")
	othersDest := filepath.Join(tmpDir, "others")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"default_destination: " + othersDest + "\n" +
		"destinations:\n" +
		"  pdf: " + pdfDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(watchDir, "sample.pdf")
	if err := os.WriteFile(srcFile, []byte("pdf content"), 0644); err != nil {
		t.Fatalf("failed to write src file: %v", err)
	}

	if err := Move(srcFile, cfg); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	if _, err := os.Stat(srcFile); !os.IsNotExist(err) {
		t.Errorf("expected src file to be removed")
	}

	destFile := filepath.Join(pdfDest, "sample.pdf")
	data, err := os.ReadFile(destFile)
	if err != nil {
		t.Fatalf("expected dest file to exist: %v", err)
	}
	if string(data) != "pdf content" {
		t.Errorf("expected 'pdf content', got %s", string(data))
	}
}

func TestMoveUnknownExtension(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	othersDest := filepath.Join(tmpDir, "others")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"default_destination: " + othersDest + "\n" +
		"destinations:\n" +
		"  pdf: " + filepath.Join(tmpDir, "pdf") + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(watchDir, "notes.xyz")
	if err := os.WriteFile(srcFile, []byte("xyz content"), 0644); err != nil {
		t.Fatalf("failed to write src file: %v", err)
	}

	if err := Move(srcFile, cfg); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	destFile := filepath.Join(othersDest, "notes.xyz")
	data, err := os.ReadFile(destFile)
	if err != nil {
		t.Fatalf("expected dest file in others: %v", err)
	}
	if string(data) != "xyz content" {
		t.Errorf("expected 'xyz content', got %s", string(data))
	}
}

func TestMoveNonExistentFile(t *testing.T) {
	cfg, err := config.NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = Move("/path/that/does/not/exist/at/all.pdf", cfg)
	if err == nil {
		t.Fatal("expected error for non-existent file, got nil")
	}
}

func TestMoveDirectoryError(t *testing.T) {
	tmpDir := t.TempDir()
	cfg, err := config.NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = Move(tmpDir, cfg)
	if err == nil {
		t.Fatal("expected error for directory, got nil")
	}
}

func TestMoveNameConflict(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	pdfDest := filepath.Join(tmpDir, "pdf")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}
	if err := os.MkdirAll(pdfDest, 0755); err != nil {
		t.Fatalf("failed to create pdf dest: %v", err)
	}

	if err := os.WriteFile(filepath.Join(pdfDest, "doc.pdf"), []byte("orig"), 0644); err != nil {
		t.Fatalf("failed to write original: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pdfDest, "doc(1).pdf"), []byte("orig 1"), 0644); err != nil {
		t.Fatalf("failed to write orig 1: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"destinations:\n" +
		"  pdf: " + pdfDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(watchDir, "doc.pdf")
	if err := os.WriteFile(srcFile, []byte("new doc"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	if err := Move(srcFile, cfg); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	expectedPath := filepath.Join(pdfDest, "doc(2).pdf")
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("expected doc(2).pdf to exist: %v", err)
	}
	if string(data) != "new doc" {
		t.Errorf("expected 'new doc', got %s", string(data))
	}
}

func TestMoveNoExtensionConflict(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	othersDest := filepath.Join(tmpDir, "others")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}
	if err := os.MkdirAll(othersDest, 0755); err != nil {
		t.Fatalf("failed to create others dest: %v", err)
	}

	if err := os.WriteFile(filepath.Join(othersDest, "README"), []byte("orig readme"), 0644); err != nil {
		t.Fatalf("failed to write original: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"default_destination: " + othersDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(watchDir, "README")
	if err := os.WriteFile(srcFile, []byte("new readme"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	if err := Move(srcFile, cfg); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	expectedPath := filepath.Join(othersDest, "README(1)")
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("expected README(1) to exist: %v", err)
	}
	if string(data) != "new readme" {
		t.Errorf("expected 'new readme', got %s", string(data))
	}
}

func TestMoveCrossDeviceFallback(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	pdfDest := filepath.Join(tmpDir, "pdf")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"destinations:\n" +
		"  pdf: " + pdfDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(watchDir, "sample.pdf")
	if err := os.WriteFile(srcFile, []byte("cross-device content"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	oldRename := renameFunc
	defer func() { renameFunc = oldRename }()

	renameFunc = func(oldpath, newpath string) error {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.EXDEV}
	}

	if err := Move(srcFile, cfg); err != nil {
		t.Fatalf("Move with cross-device fallback failed: %v", err)
	}

	destFile := filepath.Join(pdfDest, "sample.pdf")
	data, err := os.ReadFile(destFile)
	if err != nil {
		t.Fatalf("expected dest file to exist: %v", err)
	}
	if string(data) != "cross-device content" {
		t.Errorf("expected 'cross-device content', got %s", string(data))
	}
	if _, err := os.Stat(srcFile); !os.IsNotExist(err) {
		t.Errorf("expected src file to be removed after fallback")
	}
}

func TestMoveDestinationMkdirError(t *testing.T) {
	tmpDir := t.TempDir()
	blockingFile := filepath.Join(tmpDir, "blocker")
	if err := os.WriteFile(blockingFile, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to write blocker: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + tmpDir + "\n" +
		"destinations:\n" +
		"  pdf: " + filepath.Join(blockingFile, "invalid") + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(tmpDir, "file.pdf")
	if err := os.WriteFile(srcFile, []byte("content"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	if err := Move(srcFile, cfg); err == nil {
		t.Fatal("expected error when destination directory cannot be created, got nil")
	}
}

func TestCopyAndDeleteError(t *testing.T) {
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "src.pdf")
	if err := os.WriteFile(srcFile, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	blockingFile := filepath.Join(tmpDir, "blocker")
	if err := os.WriteFile(blockingFile, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to write blocker: %v", err)
	}

	impossibleDst := filepath.Join(blockingFile, "sub", "dest.pdf")
	if err := copyAndDelete(srcFile, impossibleDst); err == nil {
		t.Fatal("expected error copying to impossible destination, got nil")
	}

	if err := copyAndDelete("/path/does/not/exist.pdf", filepath.Join(tmpDir, "dest.pdf")); err == nil {
		t.Fatal("expected error copying from non-existent file, got nil")
	}
}

func TestResolveDestinationCandidateStatError(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	pdfDest := filepath.Join(tmpDir, "pdf")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}
	if err := os.MkdirAll(pdfDest, 0755); err != nil {
		t.Fatalf("failed to create pdf dest: %v", err)
	}

	if err := os.WriteFile(filepath.Join(pdfDest, "doc.pdf"), []byte("orig"), 0644); err != nil {
		t.Fatalf("failed to write original: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n" +
		"destinations:\n" +
		"  pdf: " + pdfDest + "\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	srcFile := filepath.Join(watchDir, "doc.pdf")
	if err := os.WriteFile(srcFile, []byte("new doc"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}

	oldStat := statFunc
	defer func() { statFunc = oldStat }()

	statFunc = func(name string) (os.FileInfo, error) {
		if filepath.Base(name) == "doc(1).pdf" {
			return nil, errors.New("candidate stat error")
		}
		return oldStat(name)
	}

	if err := Move(srcFile, cfg); err == nil {
		t.Fatal("expected error on candidate stat failure, got nil")
	}
}

func TestCopyAndDeleteCopyError(t *testing.T) {
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "src.pdf")
	if err := os.WriteFile(srcFile, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}
	dstFile := filepath.Join(tmpDir, "dst.pdf")

	oldCopy := copyFunc
	defer func() { copyFunc = oldCopy }()

	copyFunc = func(dst io.Writer, src io.Reader) (int64, error) {
		return 0, errors.New("simulated copy error")
	}

	if err := copyAndDelete(srcFile, dstFile); err == nil {
		t.Fatal("expected error on copy failure, got nil")
	}
}

func TestResolveDestinationPathExistsError(t *testing.T) {
	oldStat := statFunc
	defer func() { statFunc = oldStat }()

	statFunc = func(name string) (os.FileInfo, error) {
		return nil, errors.New("simulated stat error")
	}

	if _, err := resolveDestinationPath("/dir", "file.pdf"); err == nil {
		t.Fatal("expected error on stat error, got nil")
	}
}
