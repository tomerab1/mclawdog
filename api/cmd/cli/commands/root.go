package commands

import "github.com/spf13/cobra"

func Root() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "mclg",
		Short: "mclawdog CLI - capture and view command logs",
	}

	rootCmd.AddCommand(runCmd())
	rootCmd.AddCommand(daemonCmd())
	rootCmd.AddCommand(sessionsCmd())

	return rootCmd
}
