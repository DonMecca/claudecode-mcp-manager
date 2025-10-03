package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Backup represents a backup file with metadata
type Backup struct {
	Path      string
	Timestamp time.Time
	Size      int64
}

// GetBackupDir returns the backups directory path
func GetBackupDir() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}

	backupDir := filepath.Join(configDir, "backups")

	// Ensure backup directory exists
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	return backupDir, nil
}

// CreateBackup creates a timestamped backup of the current config
func CreateBackup() error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil // No config to backup
	}

	backupDir, err := GetBackupDir()
	if err != nil {
		return err
	}

	// Generate timestamped backup filename
	timestamp := time.Now().Format("2006-01-02-150405")
	backupPath := filepath.Join(backupDir, fmt.Sprintf("settings.local.json.%s.bak", timestamp))

	// Read current config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config for backup: %w", err)
	}

	// Write backup file
	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write backup file: %w", err)
	}

	// Clean up old backups (keep last 10)
	if err := CleanupOldBackups(10); err != nil {
		// Log error but don't fail the backup
		fmt.Fprintf(os.Stderr, "Warning: failed to cleanup old backups: %v\n", err)
	}

	return nil
}

// ListBackups returns all available backups, sorted by timestamp (newest first)
func ListBackups() ([]Backup, error) {
	backupDir, err := GetBackupDir()
	if err != nil {
		return nil, err
	}

	// Read all files in backup directory
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Backup{}, nil
		}
		return nil, fmt.Errorf("failed to read backup directory: %w", err)
	}

	var backups []Backup
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Only process .bak files
		if !strings.HasSuffix(entry.Name(), ".bak") {
			continue
		}

		path := filepath.Join(backupDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		timestamp, err := ParseBackupTimestamp(entry.Name())
		if err != nil {
			continue
		}

		backups = append(backups, Backup{
			Path:      path,
			Timestamp: timestamp,
			Size:      info.Size(),
		})
	}

	// Sort by timestamp, newest first
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].Timestamp.After(backups[j].Timestamp)
	})

	return backups, nil
}

// RestoreBackup restores config from a specific backup file
func RestoreBackup(backupPath string) error {
	// Verify backup file exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file does not exist: %s", backupPath)
	}

	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Create a backup of current config before restoring (safety!)
	if err := CreateBackup(); err != nil {
		return fmt.Errorf("failed to create safety backup: %w", err)
	}

	// Read backup data
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	// Validate it's valid JSON before restoring
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("backup file contains invalid JSON: %w", err)
	}

	// Write to config file atomically
	tempFile := configPath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	if err := os.Rename(tempFile, configPath); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("failed to replace config file: %w", err)
	}

	return nil
}

// CleanupOldBackups keeps only the most recent N backups
func CleanupOldBackups(keepCount int) error {
	backups, err := ListBackups()
	if err != nil {
		return err
	}

	if len(backups) <= keepCount {
		return nil // Nothing to clean up
	}

	// Delete old backups
	for i := keepCount; i < len(backups); i++ {
		if err := os.Remove(backups[i].Path); err != nil {
			return fmt.Errorf("failed to remove old backup %s: %w", backups[i].Path, err)
		}
	}

	return nil
}

// ParseBackupTimestamp extracts the timestamp from a backup filename
// Expected format: settings.local.json.YYYY-MM-DD-HHMMSS.bak
func ParseBackupTimestamp(filename string) (time.Time, error) {
	// Remove .bak extension
	name := strings.TrimSuffix(filename, ".bak")

	// Extract timestamp part (last component)
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return time.Time{}, fmt.Errorf("invalid backup filename format")
	}

	timestampStr := parts[len(parts)-1]

	// Parse timestamp: YYYY-MM-DD-HHMMSS
	timestamp, err := time.Parse("2006-01-02-150405", timestampStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	return timestamp, nil
}

// GetLatestBackup returns the most recent backup, or nil if none exist
func GetLatestBackup() (*Backup, error) {
	backups, err := ListBackups()
	if err != nil {
		return nil, err
	}

	if len(backups) == 0 {
		return nil, nil
	}

	return &backups[0], nil
}
