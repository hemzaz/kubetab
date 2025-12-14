package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/eladnoor/kubetab/internal/config"
	"github.com/eladnoor/kubetab/internal/daemon"
	"github.com/spf13/cobra"
)

var statusFlags struct {
	idSource string
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of kubetab for current terminal",
	Long:  `Displays diagnostic information about the current kubetab session.`,
	RunE:  runStatus,
}

func init() {
	statusCmd.Flags().StringVar(&statusFlags.idSource, "id-source", "iterm", "ID source (iterm|env|uuid)")
}

func runStatus(cmd *cobra.Command, args []string) error {
	// Determine tab ID
	tabID, err := config.GetTabID(config.IDSource(statusFlags.idSource))
	if err != nil {
		return fmt.Errorf("failed to determine tab ID: %w", err)
	}

	// Get paths
	paths, err := config.GetPaths("", "", tabID)
	if err != nil {
		return fmt.Errorf("failed to get paths: %w", err)
	}

	fmt.Printf("Kubetab Status\n")
	fmt.Printf("==============\n\n")
	fmt.Printf("Session ID:     %s\n", tabID)
	fmt.Printf("Base config:    %s\n", paths.BaseConfig)
	fmt.Printf("Tab config:     %s\n", paths.TabConfig)
	fmt.Printf("Log file:       %s\n", paths.LogFile)
	fmt.Printf("PID file:       %s\n", paths.PIDFile)
	fmt.Printf("\n")

	// Check if tab config exists
	if stat, err := os.Stat(paths.TabConfig); err == nil {
		fmt.Printf("Tab config:     exists (size: %d bytes, modified: %s)\n",
			stat.Size(), stat.ModTime().Format(time.RFC3339))
	} else {
		fmt.Printf("Tab config:     not found\n")
	}

	// Check watcher status
	running, pid, err := daemon.IsWatcherRunning(paths.PIDFile)
	if err != nil {
		fmt.Printf("Watcher:        error checking status: %v\n", err)
	} else if running {
		fmt.Printf("Watcher:        running (PID: %d)\n", pid)
	} else if pid > 0 {
		fmt.Printf("Watcher:        not running (stale PID: %d)\n", pid)
	} else {
		fmt.Printf("Watcher:        not running\n")
	}

	// Check log file
	if stat, err := os.Stat(paths.LogFile); err == nil {
		fmt.Printf("Log file:       exists (size: %d bytes, modified: %s)\n",
			stat.Size(), stat.ModTime().Format(time.RFC3339))
	} else {
		fmt.Printf("Log file:       not found\n")
	}

	return nil
}
