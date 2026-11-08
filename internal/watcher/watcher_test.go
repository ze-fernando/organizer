package watcher

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/ze-fernando/organizer/internal/config"
)

func TestIsIgnored(t *testing.T) {
	ignored := []string{
		"file.part",
		"file.tmp",
		"file.crdownload",
		"path/to/download.PART",
		"path/to/download.TMP",
		"path/to/download.CRDOWNLOAD",
	}
	for _, p := range ignored {
		if !isIgnored(p) {
			t.Errorf("expected %s to be ignored", p)
		}
	}

	notIgnored := []string{
		"file.pdf",
		"file.png",
		"file.txt",
		"tmp.pdf",
		"part.docx",
	}
	for _, p := range notIgnored {
		if isIgnored(p) {
			t.Errorf("expected %s to NOT be ignored", p)
		}
	}
}

func TestWaitStable(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "sample.txt")

	oldPoll := pollInterval
	oldStable := stableDuration
	pollInterval = 10 * time.Millisecond
	stableDuration = 30 * time.Millisecond
	defer func() {
		pollInterval = oldPoll
		stableDuration = oldStable
	}()

	if err := os.WriteFile(filePath, []byte("initial"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	ctx := context.Background()
	if !waitStable(ctx, filePath) {
		t.Fatal("expected waitStable to return true for unchanged file")
	}

	ctxCancel, cancel := context.WithCancel(context.Background())
	cancel()
	if waitStable(ctxCancel, filePath) {
		t.Fatal("expected waitStable to return false when context is canceled")
	}

	if waitStable(ctx, "/path/does/not/exist") {
		t.Fatal("expected waitStable to return false for non-existent file")
	}

	if waitStable(ctx, tmpDir) {
		t.Fatal("expected waitStable to return false for directory")
	}
}

func TestWaitStableWithGrowth(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "growing.txt")

	oldPoll := pollInterval
	oldStable := stableDuration
	pollInterval = 10 * time.Millisecond
	stableDuration = 50 * time.Millisecond
	defer func() {
		pollInterval = oldPoll
		stableDuration = oldStable
	}()

	if err := os.WriteFile(filePath, []byte("a"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = os.WriteFile(filePath, []byte("ab"), 0644)
		time.Sleep(20 * time.Millisecond)
		_ = os.WriteFile(filePath, []byte("abc"), 0644)
	}()

	ctx := context.Background()
	start := time.Now()
	if !waitStable(ctx, filePath) {
		t.Fatal("expected waitStable to return true after file stabilizes")
	}
	if time.Since(start) < 70*time.Millisecond {
		t.Errorf("expected waitStable to take at least 70ms, took %v", time.Since(start))
	}
}

func TestWatcherDetectCreateAndMove(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	pdfDest := filepath.Join(tmpDir, "pdf")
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

	oldPoll := pollInterval
	oldStable := stableDuration
	pollInterval = 10 * time.Millisecond
	stableDuration = 30 * time.Millisecond
	defer func() {
		pollInterval = oldPoll
		stableDuration = oldStable
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- StartWithContext(ctx, cfg)
	}()

	time.Sleep(50 * time.Millisecond)

	sampleFile := filepath.Join(watchDir, "test.pdf")
	if err := os.WriteFile(sampleFile, []byte("pdf data"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	destFile := filepath.Join(pdfDest, "test.pdf")
	var moved bool
	for i := 0; i < 50; i++ {
		time.Sleep(20 * time.Millisecond)
		if _, err := os.Stat(destFile); err == nil {
			moved = true
			break
		}
	}

	if !moved {
		t.Fatal("expected test.pdf to be moved to pdf destination")
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("StartWithContext returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("StartWithContext did not shut down in time")
	}
}

func TestWatcherIgnoreTemporaryFiles(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	othersDest := filepath.Join(tmpDir, "others")

	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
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

	oldPoll := pollInterval
	oldStable := stableDuration
	pollInterval = 10 * time.Millisecond
	stableDuration = 30 * time.Millisecond
	defer func() {
		pollInterval = oldPoll
		stableDuration = oldStable
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- StartWithContext(ctx, cfg)
	}()

	time.Sleep(50 * time.Millisecond)

	tmpFile := filepath.Join(watchDir, "download.crdownload")
	if err := os.WriteFile(tmpFile, []byte("partial data"), 0644); err != nil {
		t.Fatalf("failed to write tmp file: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if _, err := os.Stat(tmpFile); err != nil {
		t.Fatalf("expected ignored file to remain in watch_dir: %v", err)
	}

	cancel()
	<-errCh
}

func TestWatcherInvalidWatchDir(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: /path/that/does/not/exist/downloads\n"

	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()
	if err := StartWithContext(ctx, cfg); err == nil {
		t.Fatal("expected error for non-existent watch dir, got nil")
	}
}

func TestWatcherMoveError(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n"
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	oldPoll := pollInterval
	oldStable := stableDuration
	pollInterval = 10 * time.Millisecond
	stableDuration = 20 * time.Millisecond
	defer func() {
		pollInterval = oldPoll
		stableDuration = oldStable
	}()

	oldMover := moverFunc
	defer func() { moverFunc = oldMover }()

	var moveCalled atomic.Bool
	moverFunc = func(path string, c *config.Config) error {
		moveCalled.Store(true)
		return os.ErrPermission
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- StartWithContext(ctx, cfg)
	}()

	time.Sleep(50 * time.Millisecond)

	sample := filepath.Join(watchDir, "error_test.txt")
	if err := os.WriteFile(sample, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	for i := 0; i < 50; i++ {
		time.Sleep(20 * time.Millisecond)
		if moveCalled.Load() {
			break
		}
	}

	if !moveCalled.Load() {
		t.Fatal("expected moverFunc to be called")
	}

	cancel()
	<-errCh
}

func TestWatcherNonCreateEvent(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n"
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	existingFile := filepath.Join(watchDir, "existing.txt")
	if err := os.WriteFile(existingFile, []byte("orig"), 0644); err != nil {
		t.Fatalf("failed to write existing: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- StartWithContext(ctx, cfg)
	}()

	time.Sleep(50 * time.Millisecond)

	if err := os.WriteFile(existingFile, []byte("modified"), 0644); err != nil {
		t.Fatalf("failed to write modification: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	cancel()
	<-errCh
}

func TestWatcherNewWatcherError(t *testing.T) {
	oldNewWatcher := newWatcherFunc
	defer func() { newWatcherFunc = oldNewWatcher }()

	newWatcherFunc = func() (*fsnotify.Watcher, error) {
		return nil, syscall.EMFILE
	}

	cfg, err := config.NewDefaultConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := StartWithContext(context.Background(), cfg); err == nil {
		t.Fatal("expected error from StartWithContext when newWatcherFunc fails, got nil")
	}
}

func TestWatcherErrorsAndChannelClose(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n"
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	customWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatalf("failed to create fsnotify watcher: %v", err)
	}

	oldNewWatcher := newWatcherFunc
	defer func() { newWatcherFunc = oldNewWatcher }()
	newWatcherFunc = func() (*fsnotify.Watcher, error) {
		return customWatcher, nil
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- StartWithContext(context.Background(), cfg)
	}()

	time.Sleep(50 * time.Millisecond)

	customWatcher.Events <- fsnotify.Event{Name: filepath.Join(watchDir, "dup.pdf"), Op: fsnotify.Create}
	customWatcher.Events <- fsnotify.Event{Name: filepath.Join(watchDir, "dup.pdf"), Op: fsnotify.Create}
	time.Sleep(50 * time.Millisecond)

	customWatcher.Errors <- syscall.EIO
	time.Sleep(50 * time.Millisecond)

	_ = customWatcher.Close()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("unexpected error on channel close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("StartWithContext did not return when watcher channels closed")
	}
}

func TestStartWithSignal(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "downloads")
	if err := os.MkdirAll(watchDir, 0755); err != nil {
		t.Fatalf("failed to create watch dir: %v", err)
	}

	cfgFile := filepath.Join(tmpDir, "config.yaml")
	content := "watch_dir: " + watchDir + "\n"
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		wg.Done()
		errCh <- Start(cfg)
	}()

	wg.Wait()
	time.Sleep(50 * time.Millisecond)

	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatalf("failed to find process: %v", err)
	}
	if err := p.Signal(syscall.SIGINT); err != nil {
		t.Fatalf("failed to send signal: %v", err)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Start returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not shut down on signal")
	}
}
