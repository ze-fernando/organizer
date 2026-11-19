package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

type Config struct {
	mu                 sync.RWMutex
	watcher            *fsnotify.Watcher
	done               chan struct{}
	WatchDir           string            `yaml:"watch_dir"`
	Destinations       map[string]string `yaml:"destinations"`
	DefaultDestination string            `yaml:"default_destination"`
	OrganizeEnv        bool              `yaml:"organize_env"`
}

func defaultDestinations(watchDir string) map[string]string {
	destinations := map[string]string{
		"pdf":      "~/Documentos/pdf",
		"xls":      "~/Documentos/sheets",
		"xlsx":     "~/Documentos/sheets",
		"csv":      "~/Documentos/sheets",
		"ods":      "~/Documentos/sheets",
		"doc":      "~/Documentos/Docs",
		"docx":     "~/Documentos/Docs",
		"odt":      "~/Documentos/Docs",
		"jpg":      "~/Imagens",
		"jpeg":     "~/Imagens",
		"png":      "~/Imagens",
		"webp":     "~/Imagens",
		"gif":      "~/Imagens",
		"mp4":      "~/Vídeos",
		"webm":     "~/Vídeos",
		"mov":      "~/Vídeos",
		"kdenlive": "~/Vídeos/kdenlive",
		"mp3":      "~/Músicas",
		"wav":      "~/Músicas",
		"ogg":      "~/Músicas",
		"potx":     "~/Documentos/slides",
		"pptx":     "~/Documentos/slides",
		"ppt":      "~/Documentos/slides",
		"ppsx":     "~/Documentos/slides",
		"appimage": filepath.Join(watchDir, "AppImages"),
		"env":      filepath.Join(watchDir, "Env"),
	}
	archives := filepath.Join(watchDir, "Compactados")
	for _, ext := range []string{"zip", "7z", "rar", "tar", "gz", "tgz", "tar.gz", "bz2", "tbz", "tbz2", "tar.bz2", "xz", "txz", "tar.xz", "zst", "tar.zst"} {
		destinations[ext] = archives
	}
	scripts := filepath.Join(watchDir, "Scripts")
	for _, ext := range []string{"sh", "bash", "zsh"} {
		destinations[ext] = scripts
	}
	return destinations
}

func ExpandPath(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if path == "~" {
		return os.UserHomeDir()
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

func DefaultConfigPath() (string, error) {
	if env := os.Getenv("ORGANIZER_CONFIG"); env != "" {
		return ExpandPath(env)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "organizer", "config.yaml"), nil
}

func applyEnvOverrides(cfg *Config) {
	if envWatch := os.Getenv("ORGANIZER_WATCH_DIR"); envWatch != "" {
		cfg.WatchDir = envWatch
	}
}

func expandConfigPaths(cfg *Config) error {
	var err error
	cfg.WatchDir, err = ExpandPath(cfg.WatchDir)
	if err != nil {
		return err
	}
	cfg.DefaultDestination, err = ExpandPath(cfg.DefaultDestination)
	if err != nil {
		return err
	}
	for k, v := range cfg.Destinations {
		expanded, err := ExpandPath(v)
		if err != nil {
			return err
		}
		cfg.Destinations[k] = expanded
	}
	return nil
}

func prepareConfig(cfg *Config) error {
	if cfg.WatchDir == "" {
		cfg.WatchDir = "~/Downloads"
	}
	applyEnvOverrides(cfg)
	watchDir, err := ExpandPath(cfg.WatchDir)
	if err != nil {
		return err
	}
	cfg.WatchDir = watchDir

	custom := cfg.Destinations
	cfg.Destinations = defaultDestinations(watchDir)
	seen := make(map[string]bool, len(custom))
	for ext, destination := range custom {
		ext = normalizeExtension(ext)
		if seen[ext] {
			return fmt.Errorf("duplicate destination for extension %q", ext)
		}
		seen[ext] = true
		cfg.Destinations[ext] = destination
	}
	return expandConfigPaths(cfg)
}

func NewDefaultConfig() (*Config, error) {
	cfg := &Config{}
	if err := prepareConfig(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func Load(path string) (*Config, error) {
	if path == "" {
		p, err := DefaultConfigPath()
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(p); os.IsNotExist(err) && os.Getenv("ORGANIZER_CONFIG") == "" {
			return NewDefaultConfig()
		}
		path = p
	}

	expanded, err := ExpandPath(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := cfg.Reload(expanded); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Reload(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var newCfg Config
	if err := yaml.Unmarshal(data, &newCfg); err != nil {
		return err
	}

	if err := prepareConfig(&newCfg); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.WatchDir = newCfg.WatchDir
	c.Destinations = newCfg.Destinations
	c.DefaultDestination = newCfg.DefaultDestination
	c.OrganizeEnv = newCfg.OrganizeEnv
	return nil
}

func (c *Config) GetWatchDir() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.WatchDir
}

func (c *Config) GetDefaultDestination() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.DefaultDestination
}

func normalizeExtension(ext string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
}

func (c *Config) GetDestination(ext string) string {
	cleanExt := normalizeExtension(ext)
	c.mu.RLock()
	defer c.mu.RUnlock()
	if cleanExt == "env" {
		if c.OrganizeEnv {
			return c.Destinations[cleanExt]
		}
		return ""
	}
	if dest, ok := c.Destinations[cleanExt]; ok {
		return dest
	}
	return c.DefaultDestination
}

func (c *Config) DestinationForFile(path string) (destination string, environment bool) {
	name := strings.ToLower(filepath.Base(path))
	c.mu.RLock()
	defer c.mu.RUnlock()

	if isEnvironmentName(name) {
		if c.OrganizeEnv {
			return c.Destinations["env"], true
		}
		return "", true
	}
	for suffix := name; ; {
		_, rest, ok := strings.Cut(suffix, ".")
		if !ok {
			break
		}
		if dest, found := c.Destinations[rest]; found {
			return dest, false
		}
		suffix = rest
	}
	return c.DefaultDestination, false
}

func isEnvironmentName(name string) bool {
	if strings.HasPrefix(name, ".env") {
		return true
	}
	for part := range strings.SplitSeq(name, ".") {
		if part == "env" || part == "envrc" {
			return true
		}
	}
	return false
}

func (c *Config) GetDestinations() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	res := make(map[string]string, len(c.Destinations))
	for k, v := range c.Destinations {
		res[k] = v
	}
	return res
}

func (c *Config) Watch(path string) error {
	expanded, err := ExpandPath(path)
	if err != nil {
		return err
	}
	cleanPath := filepath.Clean(expanded)
	dir := filepath.Dir(cleanPath)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	if err := watcher.Add(dir); err != nil {
		watcher.Close()
		return err
	}

	c.mu.Lock()
	if c.watcher != nil {
		c.watcher.Close()
	}
	if c.done != nil {
		close(c.done)
	}
	c.watcher = watcher
	c.done = make(chan struct{})
	done := c.done
	c.mu.Unlock()

	go func() {
		for {
			select {
			case <-done:
				return
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if filepath.Clean(event.Name) == cleanPath {
					if event.Op&(fsnotify.Write|fsnotify.Create) != 0 {
						_ = c.Reload(cleanPath)
					}
				}
			case _, ok := <-watcher.Errors:
				if !ok {
					return
				}
			}
		}
	}()

	return nil
}

func (c *Config) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.done != nil {
		close(c.done)
		c.done = nil
	}
	if c.watcher != nil {
		err := c.watcher.Close()
		c.watcher = nil
		return err
	}
	return nil
}
