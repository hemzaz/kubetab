package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/eladnoor/kubetab/internal/config"
	"github.com/eladnoor/kubetab/internal/daemon"
	"github.com/eladnoor/kubetab/internal/shell"
	"github.com/eladnoor/kubetab/internal/sync"
	"github.com/spf13/cobra"
)

var initFlags struct {
	shellType    string
	baseConfig   string
	sessionsDir  string
	preserve     string
	watch        string
	pollInterval time.Duration
	debounce     time.Duration
	idSource     string
	print        string
	logLevel     string
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize kubetab for the current terminal tab",
	Long: `Performs initial sync and ensures a watcher is running.
Prints shell code to set environment variables.`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().StringVar(&initFlags.shellType, "shell", "zsh", "Shell type (zsh|bash|fish|posix)")
	initCmd.Flags().StringVar(&initFlags.baseConfig, "base", "", "Base kubeconfig path (default: ~/.kube/config)")
	initCmd.Flags().StringVar(&initFlags.sessionsDir, "sessions-dir", "", "Sessions directory (default: ~/.kube/sessions)")
	initCmd.Flags().StringVar(&initFlags.preserve, "preserve", "ns", "Preserve mode (ns|all)")
	initCmd.Flags().StringVar(&initFlags.watch, "watch", "auto", "Watch mode (auto|fsnotify|poll|off)")
	initCmd.Flags().DurationVar(&initFlags.pollInterval, "poll-interval", config.DefaultPollInterval, "Polling interval")
	initCmd.Flags().DurationVar(&initFlags.debounce, "debounce", config.DefaultDebounce, "Debounce duration")
	initCmd.Flags().StringVar(&initFlags.idSource, "id-source", "iterm", "ID source (iterm|env|uuid)")
	initCmd.Flags().StringVar(&initFlags.print, "print", "env", "Print mode (env|json|none)")
	initCmd.Flags().StringVar(&initFlags.logLevel, "log-level", "info", "Log level (error|info|debug)")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Determine tab ID
	tabID, err := config.GetTabID(config.IDSource(initFlags.idSource))
	if err != nil {
		return fmt.Errorf("failed to determine tab ID: %w", err)
	}

	// Get paths
	paths, err := config.GetPaths(initFlags.sessionsDir, initFlags.baseConfig, tabID)
	if err != nil {
		return fmt.Errorf("failed to get paths: %w", err)
	}

	// Perform initial sync
	syncer := sync.NewSyncer(config.PreserveMode(initFlags.preserve))
	if err := syncer.SyncOnce(paths.BaseConfig, paths.TabConfig); err != nil {
		// Try to be graceful - if base doesn't exist yet, create empty tab config
		if os.IsNotExist(err) {
			// This is acceptable for first-time setup
			log.Printf("Base config not found, will wait for it to appear")
		} else {
			return fmt.Errorf("initial sync failed: %w", err)
		}
	}

	// Start or check watcher
	var watcherPID int
	if config.WatchMode(initFlags.watch) != config.WatchModeOff {
		pid, err := ensureWatcher(paths, tabID)
		if err != nil {
			// In auto mode, this is not fatal
			if config.WatchMode(initFlags.watch) == config.WatchModeAuto {
				log.Printf("Warning: watcher failed to start, will rely on manual refreshes: %v", err)
			} else {
				return fmt.Errorf("watcher failed: %w", err)
			}
		} else {
			watcherPID = pid
		}
	}

	// Format and print output
	output := shell.InitOutput{
		Kubeconfig: paths.TabConfig,
		TabID:      tabID,
		LogFile:    paths.LogFile,
		PIDFile:    paths.PIDFile,
		WatcherPID: watcherPID,
	}

	formatted, err := shell.FormatOutput(output, shell.OutputMode(initFlags.print), shell.ShellType(initFlags.shellType))
	if err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	fmt.Print(formatted)
	return nil
}

// ensureWatcher ensures a watcher is running for this session
func ensureWatcher(paths *config.Paths, tabID string) (int, error) {
	// Check if watcher is already running - non-blocking check
	running, pid, err := daemon.IsWatcherRunning(paths.PIDFile)
	if err == nil && running {
		// Watcher already running, return its PID
		return pid, nil
	}

	// Either no watcher or error checking - try to start a new one
	// If one is already running, the new one will detect the PID file and exit
	return startWatcher(paths, tabID)
}

// startWatcher starts a new watcher process
func startWatcher(paths *config.Paths, tabID string) (int, error) {
	// Get path to current executable
	exe, err := os.Executable()
	if err != nil {
		return 0, fmt.Errorf("failed to get executable path: %w", err)
	}

	// Open /dev/null for the child process
	devNull, err := os.OpenFile("/dev/null", os.O_RDWR, 0)
	if err != nil {
		return 0, fmt.Errorf("failed to open /dev/null: %w", err)
	}
	defer devNull.Close()

	// Build command
	cmd := exec.Command(exe, "watch",
		"--base", paths.BaseConfig,
		"--out", paths.TabConfig,
		"--id", tabID,
		"--preserve", initFlags.preserve,
		"--debounce", initFlags.debounce.String(),
		"--poll-interval", initFlags.pollInterval.String(),
		"--watch", initFlags.watch,
		"--log", paths.LogFile,
		"--pidfile", paths.PIDFile,
		"--log-level", initFlags.logLevel,
	)

	// Redirect all std streams to /dev/null to fully detach
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	cmd.SysProcAttr = getSysProcAttr()

	// Start process in background
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("failed to start watcher: %w", err)
	}

	pid := cmd.Process.Pid

	// Release immediately - fully detach
	cmd.Process.Release()

	// Return the PID immediately - don't wait or verify
	return pid, nil
}
