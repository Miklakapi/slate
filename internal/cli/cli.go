package cli

import (
	"flag"
	"fmt"
	"strings"
)

type CLI struct {
	ConfigPath string
	Version    bool

	ResetPassword bool
}

func ParseFlags() (CLI, error) {
	var cfg CLI

	flag.StringVar(&cfg.ConfigPath, "config", "", "Path to YAML config file (default /etc/slate.yaml)")
	flag.StringVar(&cfg.ConfigPath, "c", "", "Shorthand for --config")

	flag.BoolVar(&cfg.Version, "version", false, "Show version and exit")
	flag.BoolVar(&cfg.Version, "v", false, "Shorthand for --version")

	flag.BoolVar(&cfg.ResetPassword, "reset-password", false, "Remove the password of the admin, so the next visit sets a new one")

	flag.Parse()

	if flag.NArg() > 0 {
		return CLI{}, fmt.Errorf("unexpected argument: %s, see: slate --help", flag.Arg(0))
	}

	if strings.TrimSpace(cfg.ConfigPath) == "" {
		cfg.ConfigPath = "/etc/slate.yaml"
	}

	return cfg, nil
}
