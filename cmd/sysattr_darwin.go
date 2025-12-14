//go:build darwin
// +build darwin

package cmd

import (
	"syscall"
)

// getSysProcAttr returns platform-specific process attributes for daemon
func getSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		Setsid: true, // Create new session
	}
}
