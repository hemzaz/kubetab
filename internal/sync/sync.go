package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/eladnoor/kubetab/internal/config"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// Syncer handles syncing base kubeconfig to tab kubeconfig
type Syncer struct {
	preserveMode config.PreserveMode
}

// NewSyncer creates a new Syncer
func NewSyncer(mode config.PreserveMode) *Syncer {
	return &Syncer{
		preserveMode: mode,
	}
}

// SyncOnce performs a single sync operation
func (s *Syncer) SyncOnce(basePath, outPath string) error {
	// Load base config
	baseConfig, err := loadConfig(basePath)
	if err != nil {
		return fmt.Errorf("failed to load base config: %w", err)
	}

	// Load existing tab config (if exists)
	var tabConfig *clientcmdapi.Config
	if _, err := os.Stat(outPath); err == nil {
		tabConfig, err = loadConfig(outPath)
		if err != nil {
			// If tab config is corrupted, treat as if it doesn't exist
			tabConfig = nil
		}
	}

	// Create new output config
	newConfig := s.mergeConfigs(baseConfig, tabConfig)

	// Skip validation - it can trigger exec auth plugins which hang
	// The config is a copy/merge of existing valid configs, so it should be fine

	// Write atomically
	if err := writeConfigAtomic(outPath, newConfig); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// mergeConfigs merges base config with tab-local overrides
func (s *Syncer) mergeConfigs(base, tab *clientcmdapi.Config) *clientcmdapi.Config {
	// Start with a deep copy of base
	newConfig := base.DeepCopy()

	if tab == nil {
		return newConfig
	}

	// Preserve current-context if it still exists
	if tab.CurrentContext != "" {
		if _, exists := newConfig.Contexts[tab.CurrentContext]; exists {
			newConfig.CurrentContext = tab.CurrentContext
		}
	}

	// Process context overrides based on preserve mode
	for ctxName, tabCtx := range tab.Contexts {
		baseCtx, exists := newConfig.Contexts[ctxName]
		if !exists {
			// Context removed from base, don't resurrect
			continue
		}

		// Preserve namespace
		if tabCtx.Namespace != "" {
			baseCtx.Namespace = tabCtx.Namespace
		}

		// For "all" mode, also preserve cluster and user overrides
		if s.preserveMode == config.PreserveModeAll {
			// Only preserve if they differ from what base has
			baseOriginal := base.Contexts[ctxName]
			if tabCtx.Cluster != "" && baseOriginal != nil && tabCtx.Cluster != baseOriginal.Cluster {
				baseCtx.Cluster = tabCtx.Cluster
			}
			if tabCtx.AuthInfo != "" && baseOriginal != nil && tabCtx.AuthInfo != baseOriginal.AuthInfo {
				baseCtx.AuthInfo = tabCtx.AuthInfo
			}
		}

		newConfig.Contexts[ctxName] = baseCtx
	}

	return newConfig
}

// loadConfig loads a kubeconfig file
func loadConfig(path string) (*clientcmdapi.Config, error) {
	config, err := clientcmd.LoadFromFile(path)
	if err != nil {
		return nil, err
	}
	return config, nil
}

// writeConfigAtomic writes a kubeconfig file atomically
func writeConfigAtomic(path string, config *clientcmdapi.Config) error {
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, ".kubetab-tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath) // Clean up if we fail

	// Write config
	if err := clientcmd.WriteToFile(*config, tmpPath); err != nil {
		tmpFile.Close()
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Set permissions
	if err := os.Chmod(tmpPath, 0600); err != nil {
		tmpFile.Close()
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	// Sync to disk
	if err := tmpFile.Sync(); err != nil {
		tmpFile.Close()
		return fmt.Errorf("failed to sync: %w", err)
	}

	tmpFile.Close()

	// Atomic rename
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to rename: %w", err)
	}

	return nil
}

// ComputeSignature computes a signature (hash) of a file
func ComputeSignature(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// HasChanged checks if a file has changed compared to stored signature
func HasChanged(path, signaturePath string) (bool, error) {
	// Compute current signature
	currentSig, err := ComputeSignature(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil // File doesn't exist yet
		}
		return false, err
	}

	// Read stored signature
	storedSigBytes, err := os.ReadFile(signaturePath)
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil // No stored signature means changed
		}
		return false, err
	}

	storedSig := string(storedSigBytes)
	return currentSig != storedSig, nil
}

// SaveSignature saves the signature of a file
func SaveSignature(path, signaturePath string) error {
	sig, err := ComputeSignature(path)
	if err != nil {
		return err
	}

	return os.WriteFile(signaturePath, []byte(sig), config.FilePerm)
}
