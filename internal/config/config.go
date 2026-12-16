package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	DefaultShell    = "/bin/sh"
	DefaultTimeout  = 30 * time.Second
	DefaultLogLevel = "info"
)

// File is the on-disk YAML shape.
type File struct {
	Shell    string `yaml:"shell"`
	Timeout  string `yaml:"timeout"`
	LogFile  string `yaml:"log_file"`
	LogLevel string `yaml:"log_level"`
	Rules    []Rule `yaml:"rules"`
}

// Rule is a single check/action pair.
type Rule struct {
	Name    string `yaml:"name"`
	Check   string `yaml:"check"`
	Action  string `yaml:"action"`
	Timeout string `yaml:"timeout"`
}

// Config is the resolved runtime configuration.
type Config struct {
	Shell    string
	Timeout  time.Duration
	LogFile  string
	LogLevel string
	Rules    []ResolvedRule
}

// ResolvedRule has a concrete timeout.
type ResolvedRule struct {
	Name    string
	Check   string
	Action  string
	Timeout time.Duration
}

// Load reads and validates a YAML config file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var raw File
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return raw.resolve()
}

func (f File) resolve() (*Config, error) {
	shell := strings.TrimSpace(f.Shell)
	if shell == "" {
		shell = DefaultShell
	}

	globalTimeout, err := parseTimeout(f.Timeout, DefaultTimeout)
	if err != nil {
		return nil, fmt.Errorf("timeout: %w", err)
	}

	logLevel := strings.ToLower(strings.TrimSpace(f.LogLevel))
	if logLevel == "" {
		logLevel = DefaultLogLevel
	}
	if !validLogLevel(logLevel) {
		return nil, fmt.Errorf("log_level: unsupported value %q (want debug|info|warn|error)", f.LogLevel)
	}

	if len(f.Rules) == 0 {
		return nil, fmt.Errorf("rules: at least one rule is required")
	}

	rules := make([]ResolvedRule, 0, len(f.Rules))
	for i, r := range f.Rules {
		name := strings.TrimSpace(r.Name)
		if name == "" {
			return nil, fmt.Errorf("rules[%d].name: required", i)
		}
		check := strings.TrimSpace(r.Check)
		if check == "" {
			return nil, fmt.Errorf("rules[%d].check: required", i)
		}
		action := strings.TrimSpace(r.Action)
		if action == "" {
			return nil, fmt.Errorf("rules[%d].action: required", i)
		}
		timeout, err := parseTimeout(r.Timeout, globalTimeout)
		if err != nil {
			return nil, fmt.Errorf("rules[%d].timeout: %w", i, err)
		}
		rules = append(rules, ResolvedRule{
			Name:    name,
			Check:   check,
			Action:  action,
			Timeout: timeout,
		})
	}

	return &Config{
		Shell:    shell,
		Timeout:  globalTimeout,
		LogFile:  strings.TrimSpace(f.LogFile),
		LogLevel: logLevel,
		Rules:    rules,
	}, nil
}

func parseTimeout(raw string, fallback time.Duration) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, err
	}
	if d <= 0 {
		return 0, fmt.Errorf("must be > 0")
	}
	return d, nil
}

func validLogLevel(level string) bool {
	switch level {
	case "debug", "info", "warn", "error":
		return true
	default:
		return false
	}
}
