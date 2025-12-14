package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultSessionsDir  = ".kube/sessions"
	DefaultBaseConfig   = ".kube/config"
	DefaultPollInterval = 2 * time.Second
	DefaultDebounce     = 300 * time.Millisecond
	FilePerm            = 0600
	DirPerm             = 0700
)

type PreserveMode string

const (
	PreserveModeNS  PreserveMode = "ns"
	PreserveModeAll PreserveMode = "all"
)

type WatchMode string

const (
	WatchModeAuto     WatchMode = "auto"
	WatchModeFsnotify WatchMode = "fsnotify"
	WatchModePoll     WatchMode = "poll"
	WatchModeOff      WatchMode = "off"
)

type IDSource string

const (
	IDSourceIterm IDSource = "iterm"
	IDSourceEnv   IDSource = "env"
	IDSourceUUID  IDSource = "uuid"
)

type PrintMode string

const (
	PrintModeEnv  PrintMode = "env"
	PrintModeJSON PrintMode = "json"
	PrintModeNone PrintMode = "none"
)

type LogLevel string

const (
	LogLevelError LogLevel = "error"
	LogLevelInfo  LogLevel = "info"
	LogLevelDebug LogLevel = "debug"
)

// Config holds the runtime configuration
type Config struct {
	BaseConfig   string
	SessionsDir  string
	SessionID    string
	PreserveMode PreserveMode
	WatchMode    WatchMode
	PollInterval time.Duration
	Debounce     time.Duration
	LogLevel     LogLevel
}

// GetTabID determines the tab identifier based on IDSource
func GetTabID(source IDSource) (string, error) {
	var id string

	switch source {
	case IDSourceIterm:
		id = os.Getenv("ITERM_SESSION_ID")
		if id == "" {
			// Fallback to TERM_SESSION_ID
			id = os.Getenv("TERM_SESSION_ID")
		}
		if id == "" {
			// Generate UUID as final fallback
			id = uuid.New().String()
		}
	case IDSourceEnv:
		id = os.Getenv("TERM_SESSION_ID")
		if id == "" {
			id = os.Getenv("ITERM_SESSION_ID")
		}
		if id == "" {
			id = uuid.New().String()
		}
	case IDSourceUUID:
		id = uuid.New().String()
	default:
		return "", fmt.Errorf("unknown ID source: %s", source)
	}

	return sanitizeID(id), nil
}

// sanitizeID makes an ID filename-safe
func sanitizeID(id string) string {
	// Replace problematic characters
	replacer := strings.NewReplacer(
		":", "_",
		"/", "_",
		"\\", "_",
		" ", "_",
		"\t", "_",
		"\n", "_",
		"\r", "_",
	)
	sanitized := replacer.Replace(id)

	// Truncate if too long
	if len(sanitized) > 64 {
		sanitized = sanitized[:64]
	}

	return sanitized
}

// GetSessionsDir returns the sessions directory path, creating it if needed
func GetSessionsDir(baseDir string) (string, error) {
	if baseDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot determine home directory: %w", err)
		}
		baseDir = filepath.Join(home, DefaultSessionsDir)
	}

	// Ensure directory exists with correct permissions
	if err := os.MkdirAll(baseDir, DirPerm); err != nil {
		return "", fmt.Errorf("cannot create sessions directory: %w", err)
	}

	return baseDir, nil
}

// GetBaseConfigPath returns the base kubeconfig path
func GetBaseConfigPath(basePath string) (string, error) {
	if basePath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot determine home directory: %w", err)
		}
		basePath = filepath.Join(home, DefaultBaseConfig)
	}

	// Expand ~ if present
	if strings.HasPrefix(basePath, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		basePath = filepath.Join(home, basePath[2:])
	}

	return basePath, nil
}

// Paths holds all the file paths for a session
type Paths struct {
	SessionsDir   string
	BaseConfig    string
	TabConfig     string
	PIDFile       string
	LogFile       string
	SignatureFile string
}

// GetPaths returns all paths for a given session ID
func GetPaths(sessionsDir, baseConfig, sessionID string) (*Paths, error) {
	dir, err := GetSessionsDir(sessionsDir)
	if err != nil {
		return nil, err
	}

	base, err := GetBaseConfigPath(baseConfig)
	if err != nil {
		return nil, err
	}

	return &Paths{
		SessionsDir:   dir,
		BaseConfig:    base,
		TabConfig:     filepath.Join(dir, fmt.Sprintf("kubeconfig.%s.yaml", sessionID)),
		PIDFile:       filepath.Join(dir, fmt.Sprintf("kubetab.%s.pid", sessionID)),
		LogFile:       filepath.Join(dir, fmt.Sprintf("kubetab.%s.log", sessionID)),
		SignatureFile: filepath.Join(dir, fmt.Sprintf("kubetab.%s.base.sig", sessionID)),
	}, nil
}
