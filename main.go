package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/vearne/watchdog/internal/config"
	"github.com/vearne/watchdog/internal/logger"
	"github.com/vearne/watchdog/internal/runner"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("watchdog", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("c", "", "path to YAML config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "usage: watchdog -c /path/to/watchdog.yaml")
		return 2
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		return 1
	}

	closer, err := logger.Setup(cfg.LogFile, cfg.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "setup logger: %v\n", err)
		return 1
	}
	defer closer.Close()

	slog.Info("watchdog start", "rules", len(cfg.Rules), "shell", cfg.Shell)
	res := runner.Run(cfg)
	slog.Info("watchdog done",
		"total", res.Total,
		"ran", res.Ran,
		"skipped", res.Skipped,
		"failed", res.Failed,
	)

	if res.Failed > 0 {
		return 1
	}
	return 0
}
