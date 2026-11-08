package watcher

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/ze-fernando/organizer/internal/config"
	"github.com/ze-fernando/organizer/internal/mover"
)

var (
	pollInterval   = 500 * time.Millisecond
	stableDuration = 2 * time.Second
	moverFunc      = mover.Move
	newWatcherFunc = fsnotify.NewWatcher
)

func isIgnored(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".part") ||
		strings.HasSuffix(lower, ".tmp") ||
		strings.HasSuffix(lower, ".crdownload")
}

func waitStable(ctx context.Context, path string) bool {
	var lastSize int64 = -1
	var stableSince time.Time

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			info, err := os.Stat(path)
			if err != nil {
				return false
			}
			if info.IsDir() {
				return false
			}

			size := info.Size()
			if size == lastSize {
				if stableSince.IsZero() {
					stableSince = time.Now()
				} else if time.Since(stableSince) >= stableDuration {
					return true
				}
			} else {
				lastSize = size
				stableSince = time.Time{}
			}
		}
	}
}

func Start(cfg *config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return StartWithContext(ctx, cfg)
}

func StartWithContext(ctx context.Context, cfg *config.Config) error {
	watchDir := cfg.GetWatchDir()

	watcher, err := newWatcherFunc()
	if err != nil {
		return err
	}
	defer watcher.Close()

	if err := watcher.Add(watchDir); err != nil {
		return err
	}

	var active sync.Map
	var wg sync.WaitGroup

	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				wg.Wait()
				return nil
			}
			if event.Op&fsnotify.Create == 0 {
				continue
			}
			if isIgnored(event.Name) {
				continue
			}

			cleanPath := filepath.Clean(event.Name)
			if _, loaded := active.LoadOrStore(cleanPath, struct{}{}); loaded {
				continue
			}

			wg.Add(1)
			go func(filePath string) {
				defer wg.Done()
				defer active.Delete(filePath)

				if waitStable(ctx, filePath) {
					if err := moverFunc(filePath, cfg); err != nil {
						slog.Error("failed to move file", "path", filePath, "error", err)
					}
				}
			}(cleanPath)

		case err, ok := <-watcher.Errors:
			if !ok {
				wg.Wait()
				return nil
			}
			slog.Error("watcher error", "error", err)
		}
	}
}
