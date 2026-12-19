package config

import (
	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/weblogin"
)

type Config struct {
	Listen   string    `yaml:"listen"`   // Default :8080.
	Database string    `yaml:"database"` // SQLite file. Default /data/slate.db.
	Log      LogConfig `yaml:"log"`

	Login weblogin.Config `yaml:",inline"` // login_attempts, block_for and trusted_proxies.
}

// Only Loki is filtered by the level. The container log gets everything.
type LogConfig struct {
	Level string           `yaml:"level"` // debug, info, warn or error. Default info.
	Loki  *lokislog.Config `yaml:"loki"`  // Missing means logs stay in the container.
}
