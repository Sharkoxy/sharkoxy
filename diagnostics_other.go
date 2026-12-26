//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
)

func diagnosticWindowsVersion() string { return runtime.GOOS }

func diagnosticDesktop() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Desktop"), nil
}
