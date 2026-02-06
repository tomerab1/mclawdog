package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	DefaultPort  = 8000
	DaemonLabel  = "com.mclawdog.daemon"
	PlistFileName = "com.mclawdog.daemon.plist"
)

type Config struct {
	Port    int
	DataDir string // ~/.mclawdog/data/
	LogDir  string // ~/.mclawdog/logs/
	PIDFile string // ~/.mclawdog/daemon.pid
	BaseDir string // ~/.mclawdog/
	UIDir   string // ~/.mclawdog/ui/
}

func Default() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	baseDir := filepath.Join(home, ".mclawdog")

	return &Config{
		Port:    DefaultPort,
		BaseDir: baseDir,
		DataDir: filepath.Join(baseDir, "data"),
		LogDir:  filepath.Join(baseDir, "logs"),
		PIDFile: filepath.Join(baseDir, "daemon.pid"),
		UIDir:   filepath.Join(baseDir, "ui"),
	}, nil
}

func (c *Config) EnsureDirs() error {
	for _, dir := range []string{c.BaseDir, c.DataDir, c.LogDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}
	return nil
}

func (c *Config) DaemonAddr() string {
	return fmt.Sprintf("localhost:%d", c.Port)
}

func (c *Config) PlistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", PlistFileName)
}
