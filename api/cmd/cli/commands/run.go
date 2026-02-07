package commands

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"com.tomerab1.mclawdog/internal/config"
	"com.tomerab1.mclawdog/internal/daemon"
	"com.tomerab1.mclawdog/internal/models"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	colorReset = "\033[0m"
	colorGreen = "\033[32m"
	colorRed   = "\033[31m"
	colorDim   = "\033[2m"
)

func runCmd() *cobra.Command {
	var matcherType string
	var matcherPattern string
	var interactive bool

	cmd := &cobra.Command{
		Use:   "run [command...]",
		Short: "Run a command and stream its logs",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			command := strings.Join(args, " ")

			cfg, err := config.Default()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			client := daemon.NewClient(cfg)

			if err := client.HealthCheck(); err != nil {
				return fmt.Errorf("daemon not running (start with: mclg daemon start)")
			}

			dir, _ := os.Getwd()

			session, err := client.CreateSession(daemon.CreateSessionOpts{
				Command:     command,
				Dir:         dir,
				Matcher: models.MatcherConfig{
					Type:    matcherType,
					Pattern: matcherPattern,
				},
				Interactive: interactive,
			})
			if err != nil {
				return fmt.Errorf("failed to create session: %w", err)
			}

			fmt.Fprintf(os.Stderr, "Session %s started (PID: %d)\n", session.ID, session.PID)

			rawMode := interactive && term.IsTerminal(int(os.Stdin.Fd()))
			if rawMode {
				oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
				if err != nil {
					return fmt.Errorf("failed to set raw mode: %w", err)
				}
				defer term.Restore(int(os.Stdin.Fd()), oldState)

				go func() {
					buf := make([]byte, 1)
					for {
						n, err := os.Stdin.Read(buf)
						if err != nil || n == 0 {
							return
						}
						if err := client.SendInput(session.ID, buf[:n]); err != nil {
							return
						}
					}
				}()
			}

			body, err := client.StreamLogs(session.ID)
			if err != nil {
				return fmt.Errorf("failed to connect to log stream: %w", err)
			}
			defer body.Close()

			lineEnd := "\n"
			if rawMode {
				lineEnd = "\r\n"
			}

			scanner := bufio.NewScanner(body)
			for scanner.Scan() {
				line := scanner.Text()
				if !strings.HasPrefix(line, "data: ") {
					continue
				}

				data := strings.TrimPrefix(line, "data: ")
				var entry models.LogEntry
				if err := json.Unmarshal([]byte(data), &entry); err != nil {
					continue
				}

				timestamp := entry.Timestamp.Format("15:04:05.000")
				color := colorGreen
				if entry.Level == models.LogLevelStderr {
					color = colorRed
				}

				fmt.Printf("%s[%s]%s %s%s%s%s", colorDim, timestamp, colorReset, color, entry.Message, colorReset, lineEnd)
			}

			return scanner.Err()
		},
	}

	cmd.Flags().StringVar(&matcherType, "matcher", "simple", "Matcher type: simple or boundary")
	cmd.Flags().StringVar(&matcherPattern, "pattern", "", "Regex pattern for boundary matcher")
	cmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Enable interactive mode (pipe stdin to the process)")

	return cmd
}
