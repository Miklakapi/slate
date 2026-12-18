package config

import (
	"time"

	"github.com/Miklakapi/lokislog"
)

type Config struct {
	Listen   string    `yaml:"listen"`   // Default :8080.
	Database string    `yaml:"database"` // SQLite file. Default /data/slate.db.
	Log      LogConfig `yaml:"log"`

	LoginAttempts  int           `yaml:"login_attempts"`  // Wrong passwords before a block. Default 5, -1 means no limit.
	BlockFor       time.Duration `yaml:"block_for"`       // Default 1h.
	TrustedProxies []string      `yaml:"trusted_proxies"` // Addresses whose X-Forwarded-For is believed.
}

// Only Loki is filtered by the level. The container log gets everything.
type LogConfig struct {
	Level string           `yaml:"level"` // debug, info, warn or error. Default info.
	Loki  *lokislog.Config `yaml:"loki"`  // Missing means logs stay in the container.
}
