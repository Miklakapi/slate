package config

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func Load(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("config: %w", err)
	}

	// Unknown fields are errors, so a typo does not silently fall back to a default.
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config: %w", err)
	}

	normalize(&cfg)

	if err := validateLog(cfg.Log); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Log returns the log settings of the file, or defaults when they are wrong.
// It ignores other mistakes, so that a broken file can still be reported to Loki.
func Log(path string) LogConfig {
	var cfg Config

	data, err := os.ReadFile(path)
	if err == nil {
		_ = yaml.Unmarshal(data, &cfg)
	}

	normalize(&cfg)

	if validateLog(cfg.Log) != nil {
		return LogConfig{Level: "info"}
	}

	return cfg.Log
}

func normalize(cfg *Config) {
	cfg.Listen = cmp.Or(strings.TrimSpace(cfg.Listen), ":8080")
	cfg.Database = cmp.Or(strings.TrimSpace(cfg.Database), "/data/slate.db")
	cfg.Log.Level = cmp.Or(strings.ToLower(strings.TrimSpace(cfg.Log.Level)), "info")

	if loki := cfg.Log.Loki; loki != nil {
		loki.URL = strings.TrimSpace(loki.URL)
		loki.Timeout = cmp.Or(loki.Timeout, 3*time.Second)
	}
}

func validateLog(log LogConfig) error {
	switch log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: log.level must be one of: debug, info, warn, error (got: %s)", log.Level)
	}

	loki := log.Loki
	if loki == nil {
		return nil
	}

	if u, err := url.Parse(loki.URL); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("config: log.loki.url must be an http or https URL (got: %q)", loki.URL)
	}
	if loki.Timeout < 0 {
		return errors.New("config: log.loki.timeout must be positive (e.g. 3s)")
	}
	if loki.BasicAuth != nil && loki.BasicAuth.Username == "" {
		return errors.New("config: log.loki.basic_auth.username is required")
	}

	return nil
}
