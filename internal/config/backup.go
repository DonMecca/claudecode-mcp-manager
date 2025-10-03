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

// CreateBackup creates a timestamped backup of MCP configuration only
// (not the entire ~/.claude.json file which can be huge)
func CreateBackup() error {
	// Read current config
	cfg, err := ReadConfig()
	if err != nil {
		return fmt.Errorf("failed to read config for backup: %w", err)
	}

	backupDir, err := GetBackupDir()
	if err != nil {
		return err
	}

	// Generate timestamped backup filename
	timestamp := time.Now().Format("2006-01-02-150405")
	backupPath := filepath.Join(backupDir, fmt.Sprintf("mcp-config.%s.json", timestamp))

	// Create minimal backup object with only MCP-related fields
	backupData := map[string]interface{}{
		"mcpServers":              cfg.McpServers,
		"_mcpManagerDisabledServers": cfg.DisabledMcpServers,
		"timestamp":                  time.Now().Format(time.RFC3339),
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(backupData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal backup data: %w", err)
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

		// Only process MCP backup files (mcp-config.*.json)
		if !strings.HasPrefix(entry.Name(), "mcp-config.") || !strings.HasSuffix(entry.Name(), ".json") {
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

// RestoreBackup restores MCP config from a specific backup file
func RestoreBackup(backupPath string) error {
	// Verify backup file exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file does not exist: %s", backupPath)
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

	// Parse backup data
	var backupData map[string]interface{}
	if err := json.Unmarshal(data, &backupData); err != nil {
		return fmt.Errorf("backup file contains invalid JSON: %w", err)
	}

	// Read current full config
	cfg, err := ReadConfig()
	if err != nil {
		return fmt.Errorf("failed to read current config: %w", err)
	}

	// Restore MCP-related fields from backup
	if mcpServers, ok := backupData["mcpServers"].(map[string]interface{}); ok {
		// Convert to McpServer map
		cfg.McpServers = make(map[string]*McpServer)
		for name, serverData := range mcpServers {
			serverMap, ok := serverData.(map[string]interface{})
			if !ok {
				continue
			}
			server := &McpServer{
				Type:    getStringField(serverMap, "type"),
				Command: getStringField(serverMap, "command"),
				Args:    getStringArrayField(serverMap, "args"),
				Env:     getStringMapField(serverMap, "env"),
			}
			cfg.McpServers[name] = server
		}
	}

	if disabledServers, ok := backupData["_mcpManagerDisabledServers"].(map[string]interface{}); ok {
		// Convert to McpServer map
		cfg.DisabledMcpServers = make(map[string]*McpServer)
		for name, serverData := range disabledServers {
			serverMap, ok := serverData.(map[string]interface{})
			if !ok {
				continue
			}
			server := &McpServer{
				Type:    getStringField(serverMap, "type"),
				Command: getStringField(serverMap, "command"),
				Args:    getStringArrayField(serverMap, "args"),
				Env:     getStringMapField(serverMap, "env"),
			}
			cfg.DisabledMcpServers[name] = server
		}
	}

	// Write updated config (preserves all other fields)
	if err := WriteConfig(cfg); err != nil {
		return fmt.Errorf("failed to write restored config: %w", err)
	}

	return nil
}

// Helper functions for type conversion from JSON
func getStringField(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getStringArrayField(m map[string]interface{}, key string) []string {
	if arr, ok := m[key].([]interface{}); ok {
		result := make([]string, 0, len(arr))
		for _, item := range arr {
			if str, ok := item.(string); ok {
				result = append(result, str)
			}
		}
		return result
	}
	return nil
}

func getStringMapField(m map[string]interface{}, key string) map[string]string {
	if obj, ok := m[key].(map[string]interface{}); ok {
		result := make(map[string]string)
		for k, v := range obj {
			if str, ok := v.(string); ok {
				result[k] = str
			}
		}
		return result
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
// Expected format: mcp-config.YYYY-MM-DD-HHMMSS.json
func ParseBackupTimestamp(filename string) (time.Time, error) {
	// Remove .json extension
	name := strings.TrimSuffix(filename, ".json")

	// Remove "mcp-config." prefix
	name = strings.TrimPrefix(name, "mcp-config.")

	timestampStr := name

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
