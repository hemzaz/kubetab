package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "kubetab",
	Short: "Per-terminal-tab kubeconfig isolation",
	Long: `kubetab provides per-terminal-tab kubeconfig isolation for interactive use,
keeping each tab's private kubeconfig automatically refreshed from a single base kubeconfig.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(watchCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(cleanupCmd)
}
