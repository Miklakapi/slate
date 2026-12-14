package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "slate.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(write(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":8080" || cfg.Database != "/data/slate.db" || cfg.Log.Level != "info" || cfg.Log.Loki != nil {
		t.Errorf("defaults = %+v", cfg)
	}
}

func TestAnAskedForFileHasToBeThere(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("a missing file was accepted")
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		content string
		valid   bool
	}{
		{"listen: \":9000\"\n", true},
		{"listn: \":9000\"\n", false},
		{"login_attempts: -1\n", true},
		{"login_attempts: -2\n", false},
		{"block_for: -1h\n", false},
		{"trusted_proxies: [192.168.1.10, 172.16.0.0/12]\n", true},
		{"trusted_proxies: [proxy]\n", false},
		{"log:\n  level: loud\n", false},
		{"log:\n  loki:\n    url: https://loki.example/loki/api/v1/push\n", true},
		{"log:\n  loki:\n    url: loki.example\n", false},
		{"log:\n  loki: {}\n", false},
		{"log:\n  loki:\n    url: https://loki.example\n    timeout: -1s\n", false},
		{"log:\n  loki:\n    url: https://loki.example\n    basic_auth:\n      password: x\n", false},
	}

	for _, test := range tests {
		if _, err := Load(write(t, test.content)); (err == nil) != test.valid {
			t.Errorf("%q: valid = %v, error: %v", test.content, test.valid, err)
		}
	}
}

func TestLogSurvivesMistakesElsewhere(t *testing.T) {
	log := Log(write(t, "listn: x\nlog:\n  loki:\n    url: https://loki.example\n"))

	if log.Loki == nil || log.Level != "info" || log.Loki.Timeout != 3*time.Second {
		t.Errorf("Log() = %+v", log)
	}
}
