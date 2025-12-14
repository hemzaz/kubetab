package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eladnoor/kubetab/internal/config"
	"github.com/eladnoor/kubetab/internal/daemon"
	"github.com/spf13/cobra"
)

var cleanupFlags struct {
	dryRun bool
}

var cleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Clean up stale session files",
	Long:  `Removes stale session files and dead PID files from the sessions directory.`,
	RunE:  runCleanup,
}

func init() {
	cleanupCmd.Flags().BoolVar(&cleanupFlags.dryRun, "dry-run", false, "Show what would be deleted without actually deleting")
}

func runCleanup(cmd *cobra.Command, args []string) error {
	// Get sessions directory
	sessionsDir, err := config.GetSessionsDir("")
	if err != nil {
		return fmt.Errorf("failed to get sessions directory: %w", err)
	}

	fmt.Printf("Cleaning up sessions directory: %s\n", sessionsDir)

	// Read directory
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return fmt.Errorf("failed to read sessions directory: %w", err)
	}

	var cleaned, skipped int

	// Find all PID files and check if processes are running
	deadSessions := make(map[string]bool)

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".pid") {
			continue
		}

		pidPath := filepath.Join(sessionsDir, name)
		running, _, err := daemon.IsWatcherRunning(pidPath)

		if err != nil || !running {
			// Extract session ID from filename (kubetab.<id>.pid)
			sessionID := strings.TrimSuffix(strings.TrimPrefix(name, "kubetab."), ".pid")
			deadSessions[sessionID] = true

			if cleanupFlags.dryRun {
				fmt.Printf("[DRY RUN] Would remove stale PID file: %s\n", name)
			} else {
				if err := os.Remove(pidPath); err != nil {
					fmt.Printf("Warning: failed to remove %s: %v\n", name, err)
				} else {
					fmt.Printf("Removed stale PID file: %s\n", name)
					cleaned++
				}
			}
		}
	}

	// Clean up associated files for dead sessions
	for sessionID := range deadSessions {
		// Clean up kubeconfig
		kubeconfigName := fmt.Sprintf("kubeconfig.%s.yaml", sessionID)
		kubeconfigPath := filepath.Join(sessionsDir, kubeconfigName)
		if _, err := os.Stat(kubeconfigPath); err == nil {
			if cleanupFlags.dryRun {
				fmt.Printf("[DRY RUN] Would remove stale kubeconfig: %s\n", kubeconfigName)
			} else {
				if err := os.Remove(kubeconfigPath); err != nil {
					fmt.Printf("Warning: failed to remove %s: %v\n", kubeconfigName, err)
				} else {
					fmt.Printf("Removed stale kubeconfig: %s\n", kubeconfigName)
					cleaned++
				}
			}
		}

		// Clean up log file
		logName := fmt.Sprintf("kubetab.%s.log", sessionID)
		logPath := filepath.Join(sessionsDir, logName)
		if _, err := os.Stat(logPath); err == nil {
			if cleanupFlags.dryRun {
				fmt.Printf("[DRY RUN] Would remove stale log: %s\n", logName)
			} else {
				if err := os.Remove(logPath); err != nil {
					fmt.Printf("Warning: failed to remove %s: %v\n", logName, err)
				} else {
					fmt.Printf("Removed stale log: %s\n", logName)
					cleaned++
				}
			}
		}

		// Clean up signature file
		sigName := fmt.Sprintf("kubetab.%s.base.sig", sessionID)
		sigPath := filepath.Join(sessionsDir, sigName)
		if _, err := os.Stat(sigPath); err == nil {
			if cleanupFlags.dryRun {
				fmt.Printf("[DRY RUN] Would remove stale signature: %s\n", sigName)
			} else {
				if err := os.Remove(sigPath); err != nil {
					fmt.Printf("Warning: failed to remove %s: %v\n", sigName, err)
				} else {
					fmt.Printf("Removed stale signature: %s\n", sigName)
					cleaned++
				}
			}
		}
	}

	if cleanupFlags.dryRun {
		fmt.Printf("\nDry run completed. Would have cleaned %d files.\n", cleaned)
	} else {
		fmt.Printf("\nCleanup completed. Removed %d files, skipped %d.\n", cleaned, skipped)
	}

	return nil
}
