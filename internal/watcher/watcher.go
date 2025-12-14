package watcher

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/eladnoor/kubetab/internal/config"
	kubesync "github.com/eladnoor/kubetab/internal/sync"
	"github.com/fsnotify/fsnotify"
)

// Watcher watches for changes to the base kubeconfig
type Watcher struct {
	basePath      string
	outPath       string
	sigPath       string
	syncer        *kubesync.Syncer
	watchMode     config.WatchMode
	pollInterval  time.Duration
	debounce      time.Duration
	logger        *log.Logger
	lastSig       string
	mu            sync.Mutex
	debounceTimer *time.Timer
}

// Config holds watcher configuration
type Config struct {
	BasePath     string
	OutPath      string
	SigPath      string
	PreserveMode config.PreserveMode
	WatchMode    config.WatchMode
	PollInterval time.Duration
	Debounce     time.Duration
	Logger       *log.Logger
}

// New creates a new Watcher
func New(cfg Config) *Watcher {
	if cfg.Logger == nil {
		cfg.Logger = log.New(os.Stderr, "[watcher] ", log.LstdFlags)
	}

	return &Watcher{
		basePath:     cfg.BasePath,
		outPath:      cfg.OutPath,
		sigPath:      cfg.SigPath,
		syncer:       kubesync.NewSyncer(cfg.PreserveMode),
		watchMode:    cfg.WatchMode,
		pollInterval: cfg.PollInterval,
		debounce:     cfg.Debounce,
		logger:       cfg.Logger,
	}
}

// Run starts the watcher
func (w *Watcher) Run(ctx context.Context) error {
	// Initial sync
	if err := w.doSync(); err != nil {
		w.logger.Printf("Initial sync failed: %v", err)
	}

	// Choose watch strategy
	switch w.watchMode {
	case config.WatchModeAuto:
		return w.runAuto(ctx)
	case config.WatchModeFsnotify:
		return w.runFsnotify(ctx)
	case config.WatchModePoll:
		return w.runPoll(ctx)
	case config.WatchModeOff:
		return nil
	default:
		return fmt.Errorf("unknown watch mode: %s", w.watchMode)
	}
}

// runAuto runs with fsnotify and concurrent polling fallback
func (w *Watcher) runAuto(ctx context.Context) error {
	var wg sync.WaitGroup

	// Start fsnotify watcher
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := w.runFsnotify(ctx); err != nil {
			w.logger.Printf("Fsnotify failed, relying on polling: %v", err)
		}
	}()

	// Start polling as backup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := w.runPoll(ctx); err != nil {
			w.logger.Printf("Polling failed: %v", err)
		}
	}()

	wg.Wait()
	return nil
}

// runFsnotify runs with fsnotify watching
func (w *Watcher) runFsnotify(ctx context.Context) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}
	defer watcher.Close()

	// Watch the directory containing the base config
	baseDir := filepath.Dir(w.basePath)
	if err := watcher.Add(baseDir); err != nil {
		return fmt.Errorf("failed to watch directory %s: %w", baseDir, err)
	}

	w.logger.Printf("Watching directory: %s", baseDir)

	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				return fmt.Errorf("watcher events channel closed")
			}

			// Check if this event is related to our base config
			if w.isRelevantEvent(event) {
				w.logger.Printf("Detected change: %s %s", event.Op, event.Name)
				w.scheduleSync()
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return fmt.Errorf("watcher errors channel closed")
			}
			w.logger.Printf("Watcher error: %v", err)
		}
	}
}

// runPoll runs with polling
func (w *Watcher) runPoll(ctx context.Context) error {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	w.logger.Printf("Polling every %s", w.pollInterval)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if w.checkAndSync() {
				w.logger.Printf("Change detected via polling")
			}
		}
	}
}

// isRelevantEvent checks if a fsnotify event is relevant to our base config
func (w *Watcher) isRelevantEvent(event fsnotify.Event) bool {
	// Check if it's our base config file or related
	baseName := filepath.Base(w.basePath)
	eventName := filepath.Base(event.Name)

	// Direct match
	if eventName == baseName {
		return true
	}

	// Temporary files from atomic writes (vim, etc.)
	if filepath.Dir(event.Name) == filepath.Dir(w.basePath) {
		// Could be a temp file being renamed to our config
		return event.Op&fsnotify.Create != 0 || event.Op&fsnotify.Rename != 0
	}

	return false
}

// scheduleSync schedules a debounced sync
func (w *Watcher) scheduleSync() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.debounceTimer != nil {
		w.debounceTimer.Stop()
	}

	w.debounceTimer = time.AfterFunc(w.debounce, func() {
		w.checkAndSync()
	})
}

// checkAndSync checks if base changed and syncs if needed
func (w *Watcher) checkAndSync() bool {
	changed, err := w.hasChanged()
	if err != nil {
		w.logger.Printf("Error checking for changes: %v", err)
		return false
	}

	if !changed {
		return false
	}

	if err := w.doSync(); err != nil {
		w.logger.Printf("Sync failed: %v", err)
		return false
	}

	return true
}

// hasChanged checks if the base config has changed
func (w *Watcher) hasChanged() (bool, error) {
	currentSig, err := kubesync.ComputeSignature(w.basePath)
	if err != nil {
		return false, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.lastSig == currentSig {
		return false, nil
	}

	return true, nil
}

// doSync performs the actual sync
func (w *Watcher) doSync() error {
	w.logger.Printf("Syncing from %s to %s", w.basePath, w.outPath)

	if err := w.syncer.SyncOnce(w.basePath, w.outPath); err != nil {
		return err
	}

	// Update signature
	sig, err := kubesync.ComputeSignature(w.basePath)
	if err != nil {
		return fmt.Errorf("failed to compute signature: %w", err)
	}

	w.mu.Lock()
	w.lastSig = sig
	w.mu.Unlock()

	// Save signature to file
	if err := kubesync.SaveSignature(w.basePath, w.sigPath); err != nil {
		w.logger.Printf("Warning: failed to save signature: %v", err)
	}

	w.logger.Printf("Sync completed successfully")
	return nil
}
