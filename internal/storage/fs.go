package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	// MverDirName is the name of the .mver directory
	MverDirName = ".mver"

	// ConfigFileName is the name of the config file
	ConfigFileName = "config.yaml"

	// HistoryFileName is the name of the history file
	HistoryFileName = "history.json"
)

// GetMverDir returns the path to the .mver directory
func GetMverDir() (string, error) {
	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	return filepath.Join(cwd, MverDirName), nil
}

// GetConfigPath returns the path to the config file
func GetConfigPath() (string, error) {
	mverDir, err := GetMverDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(mverDir, ConfigFileName), nil
}

// GetHistoryPath returns the path to the history file
func GetHistoryPath() (string, error) {
	mverDir, err := GetMverDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(mverDir, HistoryFileName), nil
}

// MverDirExists checks if the .mver directory exists
func MverDirExists() (bool, error) {
	mverDir, err := GetMverDir()
	if err != nil {
		return false, err
	}

	info, err := os.Stat(mverDir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check .mver directory: %w", err)
	}

	if !info.IsDir() {
		return false, fmt.Errorf(".mver exists but is not a directory")
	}

	return true, nil
}

// CreateMverDir creates the .mver directory
func CreateMverDir() error {
	mverDir, err := GetMverDir()
	if err != nil {
		return err
	}

	// Check if it already exists
	exists, err := MverDirExists()
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf(".mver directory already exists")
	}

	// Create directory
	if err := os.Mkdir(mverDir, 0755); err != nil {
		return fmt.Errorf("failed to create .mver directory: %w", err)
	}

	return nil
}

// EnsureMverDir ensures the .mver directory exists, creates it if not
func EnsureMverDir() error {
	exists, err := MverDirExists()
	if err != nil {
		return err
	}

	if !exists {
		return CreateMverDir()
	}

	return nil
}

// FileExists checks if a file exists
func FileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	if info.IsDir() {
		return false, fmt.Errorf("%s is a directory, not a file", path)
	}

	return true, nil
}

// ConfigExists checks if the config file exists
func ConfigExists() (bool, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return false, err
	}

	return FileExists(configPath)
}

// HistoryExists checks if the history file exists
func HistoryExists() (bool, error) {
	historyPath, err := GetHistoryPath()
	if err != nil {
		return false, err
	}

	return FileExists(historyPath)
}

// ReadFile reads a file and returns its contents
func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return data, nil
}

// WriteFile writes data to a file
func WriteFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}
	return nil
}

// FindMverDirUpwards searches for .mver directory in current and parent directories
// Returns the path to the .mver directory or error if not found
func FindMverDirUpwards() (string, error) {
	// Start from current directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	dir := cwd

	// Search up to root
	for {
		mverPath := filepath.Join(dir, MverDirName)
		info, err := os.Stat(mverPath)
		if err == nil && info.IsDir() {
			return mverPath, nil
		}

		// Get parent directory
		parent := filepath.Dir(dir)

		// If we've reached the root, stop
		if parent == dir {
			break
		}

		dir = parent
	}

	return "", fmt.Errorf(".mver directory not found in current or parent directories")
}
