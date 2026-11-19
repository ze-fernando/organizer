package initializer

import (
	"os"

	"github.com/ze-fernando/organizer/internal/config"
)

func Init(cfg *config.Config) error {
	dirs := []string{cfg.GetWatchDir(), cfg.GetDefaultDestination()}
	for ext, dest := range cfg.GetDestinations() {
		if ext != "env" {
			dirs = append(dirs, dest)
		}
	}

	seen := make(map[string]struct{}, len(dirs))
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if _, ok := seen[dir]; ok {
			continue
		}
		seen[dir] = struct{}{}
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}
