package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/ze-fernando/organizer/internal/config"
	"github.com/ze-fernando/organizer/internal/initializer"
	"github.com/ze-fernando/organizer/internal/watcher"
)

func parseArgs(args []string) (string, string, error) {
	fs := flag.NewFlagSet("organizer", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var configPath string
	fs.StringVar(&configPath, "config", "", "")

	filtered := make([]string, 0, len(args))
	cmd := ""

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "init" || arg == "watch" {
			if cmd == "" {
				cmd = arg
				continue
			}
		}
		filtered = append(filtered, arg)
	}

	if err := fs.Parse(filtered); err != nil {
		return "", "", err
	}

	if cmd == "" {
		rem := fs.Args()
		if len(rem) > 0 {
			cmd = rem[0]
		} else {
			cmd = "watch"
		}
	}

	return cmd, configPath, nil
}

var (
	watchFunc = watcher.Start
	exitFunc  = os.Exit
)

func run(args []string) error {
	cmd, configPath, err := parseArgs(args)
	if err != nil {
		return err
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	switch cmd {
	case "init":
		return initializer.Init(cfg)
	case "watch":
		actualConfigPath := configPath
		if actualConfigPath == "" {
			actualConfigPath, _ = config.DefaultConfigPath()
		}
		if actualConfigPath != "" {
			if _, statErr := os.Stat(actualConfigPath); statErr == nil {
				_ = cfg.Watch(actualConfigPath)
				defer cfg.Close()
			}
		}
		return watchFunc(cfg)
	default:
		return fmt.Errorf("unknown command: %s", cmd)
	}
}

func main() {
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))

	if err := run(os.Args[1:]); err != nil {
		slog.Error("organizer execution failed", "error", err)
		exitFunc(1)
	}
}
