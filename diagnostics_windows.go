//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func diagnosticWindowsVersion() string { return fmt.Sprintf("Windows build %d", winBuild()) }

// Desktop can be redirected to OneDrive, so check the usual places before falling back to the home folder.
func diagnosticDesktop() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	for _, p := range []string{
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "OneDrive", "Desktop"),
	} {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p, nil
		}
	}
	return home, nil
}
