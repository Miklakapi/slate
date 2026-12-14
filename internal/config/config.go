package config

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const defaultPath = "/etc/slate.yaml"

// Load reads the file at the path, or at the default one when the path is empty.
func Load(path string) (Config, error) {
	var cfg Config

	data, err := read(path)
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

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Log returns the log settings of the file, or defaults when they are wrong.
// It ignores other mistakes, so that a broken file can still be reported to Loki.
func Log(path string) LogConfig {
	var cfg Config

	data, err := read(path)
	if err == nil {
		_ = yaml.Unmarshal(data, &cfg)
	}

	normalize(&cfg)

	if validateLog(cfg.Log) != nil {
		return LogConfig{Level: "info"}
	}

	return cfg.Log
}

// Only a file that was asked for has to be there, every option has a default.
func read(path string) ([]byte, error) {
	data, err := os.ReadFile(cmp.Or(path, defaultPath))
	if path == "" && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return data, err
}

func normalize(cfg *Config) {
	cfg.Listen = cmp.Or(strings.TrimSpace(cfg.Listen), ":8080")
	cfg.Database = cmp.Or(strings.TrimSpace(cfg.Database), "/data/slate.db")
	cfg.LoginAttempts = cmp.Or(cfg.LoginAttempts, 5)
	cfg.BlockFor = cmp.Or(cfg.BlockFor, time.Hour)
	cfg.Log.Level = cmp.Or(strings.ToLower(strings.TrimSpace(cfg.Log.Level)), "info")

	if loki := cfg.Log.Loki; loki != nil {
		loki.URL = strings.TrimSpace(loki.URL)
		loki.Timeout = cmp.Or(loki.Timeout, 3*time.Second)
	}
}

func validate(cfg Config) error {
	if cfg.LoginAttempts < -1 {
		return fmt.Errorf("config: login_attempts must be positive, or -1 for no limit (got: %d)", cfg.LoginAttempts)
	}
	if cfg.BlockFor < 0 {
		return errors.New("config: block_for must be positive (e.g. 1h)")
	}
	if _, err := cfg.Proxies(); err != nil {
		return err
	}

	return validateLog(cfg.Log)
}

// Proxies are the trusted ones, each given as an address or a network like 172.16.0.0/12.
func (c Config) Proxies() ([]netip.Prefix, error) {
	var proxies []netip.Prefix

	for _, entry := range c.TrustedProxies {
		if address, err := netip.ParseAddr(entry); err == nil {
			proxies = append(proxies, netip.PrefixFrom(address, address.BitLen()))
			continue
		}

		network, err := netip.ParsePrefix(entry)
		if err != nil {
			return nil, fmt.Errorf("config: trusted_proxies needs addresses or networks (got: %q)", entry)
		}
		proxies = append(proxies, network)
	}

	return proxies, nil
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
