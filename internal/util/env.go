package util

import (
	"fmt"
	"os"
	"path/filepath"
)

// GetIndexPath returns the path to the cgvg index file
func GetIndexPath() (string, error) {
	stateHome := os.Getenv("XDG_STATE_HOME")
	if stateHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		stateHome = filepath.Join(home, ".local", "state")
	}
	
	// Ensure directory exists
	if err := os.MkdirAll(stateHome, 0755); err != nil {
		return "", fmt.Errorf("failed to create state directory: %w", err)
	}
	
	return filepath.Join(stateHome, "cgvg.index"), nil
}
