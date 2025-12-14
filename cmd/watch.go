package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eladnoor/kubetab/internal/config"
	"github.com/eladnoor/kubetab/internal/daemon"
	"github.com/eladnoor/kubetab/internal/watcher"
	"github.com/spf13/cobra"
)

var watchFlags struct {
	baseConfig   string
	outPath      string
	id           string
	preserve     string
	debounce     time.Duration
	pollInterval time.Duration
	watch        string
	logPath      string
	pidPath      string
	logLevel     string
}

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Run the watcher daemon",
	Long:  `Long-running watcher process that monitors base kubeconfig for changes.`,
	RunE:  runWatch,
}

func init() {
	watchCmd.Flags().StringVar(&watchFlags.baseConfig, "base", "", "Base kubeconfig path (required)")
	watchCmd.Flags().StringVar(&watchFlags.outPath, "out", "", "Output kubeconfig path (required)")
	watchCmd.Flags().StringVar(&watchFlags.id, "id", "", "Session ID (required)")
	watchCmd.Flags().StringVar(&watchFlags.preserve, "preserve", "ns", "Preserve mode (ns|all)")
	watchCmd.Flags().DurationVar(&watchFlags.debounce, "debounce", config.DefaultDebounce, "Debounce duration")
	watchCmd.Flags().DurationVar(&watchFlags.pollInterval, "poll-interval", config.DefaultPollInterval, "Polling interval")
	watchCmd.Flags().StringVar(&watchFlags.watch, "watch", "auto", "Watch mode (auto|fsnotify|poll)")
	watchCmd.Flags().StringVar(&watchFlags.logPath, "log", "", "Log file path")
	watchCmd.Flags().StringVar(&watchFlags.pidPath, "pidfile", "", "PID file path")
	watchCmd.Flags().StringVar(&watchFlags.logLevel, "log-level", "info", "Log level (error|info|debug)")

	watchCmd.MarkFlagRequired("base")
	watchCmd.MarkFlagRequired("out")
	watchCmd.MarkFlagRequired("id")
}

func runWatch(cmd *cobra.Command, args []string) error {
	// Setup logger
	var logFile *os.File
	var err error

	if watchFlags.logPath != "" {
		logFile, err = os.OpenFile(watchFlags.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
		defer logFile.Close()
	} else {
		logFile = os.Stderr
	}

	logger := log.New(logFile, "[kubetab] ", log.LstdFlags)

	logger.Printf("Starting watcher for session %s", watchFlags.id)
	logger.Printf("Base: %s", watchFlags.baseConfig)
	logger.Printf("Out: %s", watchFlags.outPath)
	logger.Printf("Watch mode: %s", watchFlags.watch)
	logger.Printf("Poll interval: %s", watchFlags.pollInterval)
	logger.Printf("Debounce: %s", watchFlags.debounce)

	// Write PID file
	if watchFlags.pidPath != "" {
		if err := daemon.WritePIDFile(watchFlags.pidPath); err != nil {
			return fmt.Errorf("failed to write PID file: %w", err)
		}
		defer daemon.RemovePIDFile(watchFlags.pidPath)
		logger.Printf("PID file: %s", watchFlags.pidPath)
	}

	// Setup signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logger.Printf("Received signal %s, shutting down...", sig)
		cancel()
	}()

	// Get signature path
	paths, err := config.GetPaths("", "", watchFlags.id)
	if err != nil {
		return fmt.Errorf("failed to get paths: %w", err)
	}

	// Create and run watcher
	w := watcher.New(watcher.Config{
		BasePath:     watchFlags.baseConfig,
		OutPath:      watchFlags.outPath,
		SigPath:      paths.SignatureFile,
		PreserveMode: config.PreserveMode(watchFlags.preserve),
		WatchMode:    config.WatchMode(watchFlags.watch),
		PollInterval: watchFlags.pollInterval,
		Debounce:     watchFlags.debounce,
		Logger:       logger,
	})

	logger.Printf("Watcher started")
	if err := w.Run(ctx); err != nil {
		logger.Printf("Watcher error: %v", err)
		return err
	}

	logger.Printf("Watcher stopped cleanly")
	return nil
}
