package commands

import (
	"fmt"
	"os"
	"os/exec"

	"com.tomerab1.mclawdog/internal/config"
	"com.tomerab1.mclawdog/internal/daemon"
	"github.com/spf13/cobra"
)

func daemonCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Manage the mclawdog daemon",
	}

	cmd.AddCommand(daemonStartCmd())
	cmd.AddCommand(daemonStopCmd())
	cmd.AddCommand(daemonStatusCmd())

	return cmd
}

func findServerBinary() (string, error) {
	// Check next to the current executable
	self, err := os.Executable()
	if err == nil {
		dir := self[:len(self)-len("mclg")]
		candidate := dir + "mclawdog-server"
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	// Check PATH
	path, err := exec.LookPath("mclawdog-server")
	if err == nil {
		return path, nil
	}

	return "", fmt.Errorf("mclawdog-server not found (install with: make install)")
}

func daemonStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the daemon via launchd",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Default()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			if err := cfg.EnsureDirs(); err != nil {
				return fmt.Errorf("failed to create directories: %w", err)
			}

			serverBin, err := findServerBinary()
			if err != nil {
				return err
			}

			fmt.Printf("Installing plist for %s...\n", serverBin)
			if err := daemon.InstallPlist(cfg, serverBin); err != nil {
				return fmt.Errorf("failed to install plist: %w", err)
			}

			fmt.Println("Loading daemon...")
			if err := daemon.LoadDaemon(cfg); err != nil {
				return fmt.Errorf("failed to load daemon: %w", err)
			}

			fmt.Println("Daemon started successfully")
			fmt.Printf("  Address: %s\n", cfg.DaemonAddr())
			fmt.Printf("  Plist:   %s\n", cfg.PlistPath())
			fmt.Printf("  Logs:    %s\n", cfg.LogDir)

			return nil
		},
	}
}

func daemonStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the daemon",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Default()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			fmt.Println("Unloading daemon...")
			if err := daemon.UnloadDaemon(cfg); err != nil {
				return fmt.Errorf("failed to unload daemon: %w", err)
			}

			fmt.Println("Daemon stopped")
			return nil
		},
	}
}

func daemonStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check daemon status",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Default()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			running, pid := daemon.IsRunning(cfg)
			if !running {
				fmt.Println("Daemon is not running")
				if pid > 0 {
					fmt.Printf("  Stale PID file found (PID: %d)\n", pid)
				}
				return nil
			}

			fmt.Printf("Daemon is running (PID: %d)\n", pid)

			client := daemon.NewClient(cfg)
			if err := client.HealthCheck(); err != nil {
				fmt.Printf("  Health check: FAILED (%s)\n", err)
			} else {
				fmt.Println("  Health check: OK")
			}

			return nil
		},
	}
}
