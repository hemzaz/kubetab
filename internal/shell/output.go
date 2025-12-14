package shell

import (
	"encoding/json"
	"fmt"
	"strings"
)

// OutputMode defines the output format
type OutputMode string

const (
	OutputModeEnv  OutputMode = "env"
	OutputModeJSON OutputMode = "json"
	OutputModeNone OutputMode = "none"
)

// ShellType defines the shell type
type ShellType string

const (
	ShellTypeZsh   ShellType = "zsh"
	ShellTypeBash  ShellType = "bash"
	ShellTypeFish  ShellType = "fish"
	ShellTypePosix ShellType = "posix"
)

// InitOutput holds the output data for init command
type InitOutput struct {
	Kubeconfig string `json:"kubeconfig"`
	TabID      string `json:"tab_id"`
	LogFile    string `json:"log_file"`
	PIDFile    string `json:"pid_file"`
	WatcherPID int    `json:"watcher_pid,omitempty"`
}

// FormatOutput formats the init output for the specified mode and shell
func FormatOutput(output InitOutput, mode OutputMode, shell ShellType) (string, error) {
	switch mode {
	case OutputModeEnv:
		return formatEnv(output, shell), nil
	case OutputModeJSON:
		return formatJSON(output)
	case OutputModeNone:
		return "", nil
	default:
		return "", fmt.Errorf("unknown output mode: %s", mode)
	}
}

// formatEnv formats as shell export statements
func formatEnv(output InitOutput, shell ShellType) string {
	var sb strings.Builder

	switch shell {
	case ShellTypeFish:
		sb.WriteString(fmt.Sprintf("set -gx KUBECONFIG %s;\n", shellQuote(output.Kubeconfig)))
		sb.WriteString(fmt.Sprintf("set -gx KUBETAB_ID %s;\n", shellQuote(output.TabID)))
		sb.WriteString(fmt.Sprintf("set -gx KUBETAB_LOG %s;\n", shellQuote(output.LogFile)))
		if output.WatcherPID > 0 {
			sb.WriteString(fmt.Sprintf("set -gx KUBETAB_PID %d;\n", output.WatcherPID))
		}
	default:
		// zsh, bash, posix
		sb.WriteString(fmt.Sprintf("export KUBECONFIG=%s\n", shellQuote(output.Kubeconfig)))
		sb.WriteString(fmt.Sprintf("export KUBETAB_ID=%s\n", shellQuote(output.TabID)))
		sb.WriteString(fmt.Sprintf("export KUBETAB_LOG=%s\n", shellQuote(output.LogFile)))
		if output.WatcherPID > 0 {
			sb.WriteString(fmt.Sprintf("export KUBETAB_PID=%d\n", output.WatcherPID))
		}
	}

	return sb.String()
}

// formatJSON formats as JSON
func formatJSON(output InitOutput) (string, error) {
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// shellQuote quotes a string for safe use in shell
func shellQuote(s string) string {
	// Simple single-quote escaping for POSIX shells
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}
