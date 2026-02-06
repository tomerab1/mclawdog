package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"com.tomerab1.mclawdog/internal/config"
	"com.tomerab1.mclawdog/internal/daemon"
	"github.com/spf13/cobra"
)

func sessionsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sessions [id]",
		Short: "List sessions or show session detail",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Default()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			client := daemon.NewClient(cfg)

			if err := client.HealthCheck(); err != nil {
				return fmt.Errorf("daemon not running (start with: mclg daemon start)")
			}

			if len(args) == 1 {
				return showSession(client, args[0])
			}

			return listSessions(client)
		},
	}
}

func listSessions(client *daemon.Client) error {
	sessions, err := client.ListSessions()
	if err != nil {
		return err
	}

	if len(sessions) == 0 {
		fmt.Println("No sessions found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tCOMMAND\tSTATUS\tSTARTED\tPID")

	for _, s := range sessions {
		status := "running"
		if s.EndedAt != nil {
			status = "ended"
		}

		started := s.StartedAt.Format("15:04:05")
		command := s.Command
		if len(command) > 40 {
			command = command[:37] + "..."
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\n", s.ID[:8], command, status, started, s.PID)
	}

	return w.Flush()
}

func showSession(client *daemon.Client, id string) error {
	session, err := client.GetSession(id)
	if err != nil {
		return err
	}

	status := "running"
	if session.EndedAt != nil {
		status = "ended"
	}

	fmt.Printf("ID:      %s\n", session.ID)
	fmt.Printf("Command: %s\n", session.Command)
	fmt.Printf("Status:  %s\n", status)
	fmt.Printf("PID:     %d\n", session.PID)
	fmt.Printf("Started: %s\n", session.StartedAt.Format("2006-01-02 15:04:05"))
	if session.EndedAt != nil {
		fmt.Printf("Ended:   %s\n", session.EndedAt.Format("2006-01-02 15:04:05"))
	}

	return nil
}
