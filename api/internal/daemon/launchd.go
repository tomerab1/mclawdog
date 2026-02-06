package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"com.tomerab1.mclawdog/internal/config"
)

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>%s</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
    </array>
    <key>StandardOutPath</key>
    <string>%s</string>
    <key>StandardErrorPath</key>
    <string>%s</string>
    <key>WorkingDirectory</key>
    <string>%s</string>
    <key>EnvironmentVariables</key>
    <dict>
        <key>MCLAWDOG_PORT</key>
        <string>%d</string>
    </dict>
    <key>RunAtLoad</key>
    <false/>
    <key>KeepAlive</key>
    <false/>
</dict>
</plist>`

func InstallPlist(cfg *config.Config, serverBinaryPath string) error {
	content := fmt.Sprintf(plistTemplate,
		config.DaemonLabel,
		serverBinaryPath,
		cfg.LogDir+"/daemon.stdout.log",
		cfg.LogDir+"/daemon.stderr.log",
		cfg.BaseDir,
		cfg.Port,
	)

	plistPath := cfg.PlistPath()

	if err := os.MkdirAll(plistPath[:strings.LastIndex(plistPath, "/")], 0o755); err != nil {
		return fmt.Errorf("failed to create LaunchAgents directory: %w", err)
	}

	if err := os.WriteFile(plistPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write plist: %w", err)
	}

	return nil
}

func LoadDaemon(cfg *config.Config) error {
	cmd := exec.Command("launchctl", "load", cfg.PlistPath())
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl load failed: %s: %w", string(output), err)
	}
	return nil
}

func UnloadDaemon(cfg *config.Config) error {
	cmd := exec.Command("launchctl", "unload", cfg.PlistPath())
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl unload failed: %s: %w", string(output), err)
	}
	return nil
}

func IsRunning(cfg *config.Config) (bool, int) {
	data, err := os.ReadFile(cfg.PIDFile)
	if err != nil {
		return false, 0
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return false, 0
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return false, 0
	}

	err = process.Signal(syscall.Signal(0))
	if err != nil {
		return false, pid
	}

	return true, pid
}
