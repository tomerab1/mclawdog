package runner

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

// userShell returns the current user's login shell, falling back to /bin/zsh.
func userShell() string {
	if sh := os.Getenv("SHELL"); sh != "" {
		return sh
	}
	if u, err := user.Current(); err == nil {
		// On macOS, user.Current() doesn't provide shell directly,
		// but dscl does. Fall through to default.
		_ = u
	}
	return "/bin/zsh"
}

// shellCmd wraps command in the user's login shell with interactive mode
// so that profile config (nvm, PATH, etc.) is available. This is necessary
// when the daemon runs under launchd with a minimal environment.
func shellCmd(command string, dir string) (*exec.Cmd, error) {
	if strings.TrimSpace(command) == "" {
		return nil, fmt.Errorf("empty command")
	}

	shell := userShell()
	cmd := exec.Command(shell, "-lic", command)
	if dir != "" {
		cmd.Dir = dir
	}
	return cmd, nil
}
