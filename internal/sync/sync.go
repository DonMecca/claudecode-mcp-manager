package sync

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/donmecca/claudecode-mcp-manager/internal/config"
	"github.com/donmecca/claudecode-mcp-manager/internal/mcp"
)

// SyncResult represents the result of a sync operation
type SyncResult struct {
	Synced      bool     `json:"synced"`
	Added       []string `json:"added,omitempty"`
	Removed     []string `json:"removed,omitempty"`
	Updated     []string `json:"updated,omitempty"`
	FromSnapshot string   `json:"fromSnapshot,omitempty"`
	ToActive    string   `json:"toActive,omitempty"`
	Message     string   `json:"message"`
}

// SyncDirection represents which direction to sync
type SyncDirection int

const (
	SyncSnapshotToActive SyncDirection = iota // Sync from snapshot to active config
	SyncActiveToSnapshot                     // Sync from active config to snapshot
)

// ConfigFile represents a generic MCP configuration file
type ConfigFile struct {
	McpServers map[string]*mcp.MCPServer `json:"mcpServers,omitempty"`
	// Add other fields as needed for different file formats
}

// DetectSyncConflict compares the active config with snapshot configs and detects discrepancies
func DetectSyncConflict() (*SyncResult, error) {
	// Get active configuration
	activeConfig, err := config.ReadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to read active config: %w", err)
	}

	// Look for snapshot files in the current project directory
	snapshotFiles, err := findSnapshotFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to find snapshot files: %w", err)
	}

	if len(snapshotFiles) == 0 {
		return &SyncResult{
			Synced:  true,
			Message: "No snapshot files found - active config is source of truth",
		}, nil
	}

	// Use the first/most recent snapshot file
	snapshotFile := snapshotFiles[0]
	snapshotConfig, err := readSnapshotConfig(snapshotFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read snapshot config %s: %w", snapshotFile, err)
	}

	return compareConfigs(activeConfig, snapshotConfig, snapshotFile), nil
}

// SyncFromSnapshotToActive syncs configuration from snapshot to active config
func SyncFromSnapshotToActive() (*SyncResult, error) {
	// Detect what needs to be synced
	detection, err := DetectSyncConflict()
	if err != nil {
		return nil, err
	}

	if detection.Synced {
		return detection, nil
	}

	// Read the snapshot config
	snapshotFiles, err := findSnapshotFiles()
	if err != nil {
		return nil, err
	}

	if len(snapshotFiles) == 0 {
		return &SyncResult{Message: "No snapshot files found"}, nil
	}

	snapshotFile := snapshotFiles[0]
	snapshotConfig, err := readSnapshotConfig(snapshotFile)
	if err != nil {
		return nil, err
	}

	// Read active config
	activeConfig, err := config.ReadConfig()
	if err != nil {
		return nil, err
	}

	// Create backup before making changes
	if err := config.CreateBackup(); err != nil {
		return nil, fmt.Errorf("failed to create backup: %w", err)
	}

	// Convert active config to ConfigFile format for sync
	activeConfigFile := &ConfigFile{
		McpServers: make(map[string]*mcp.MCPServer),
	}

	for name, server := range activeConfig.McpServers {
		activeConfigFile.McpServers[name] = &mcp.MCPServer{
			Name:    name,
			Command: server.Command,
			Args:    server.Args,
			Enabled: true,
		}
	}

	for name, server := range activeConfig.DisabledMcpServers {
		activeConfigFile.McpServers[name] = &mcp.MCPServer{
			Name:    name,
			Command: server.Command,
			Args:    server.Args,
			Enabled: false,
		}
	}

	// Perform the sync
	result := syncConfigs(snapshotConfig, activeConfigFile, SyncSnapshotToActive, snapshotFile)

	// Write the updated active config
	if err := config.WriteConfig(activeConfig); err != nil {
		return nil, fmt.Errorf("failed to write updated config: %w", err)
	}

	return result, nil
}

// SyncFromActiveToSnapshot syncs configuration from active config to snapshot
func SyncFromActiveToSnapshot() (*SyncResult, error) {
	// Read active config
	activeConfig, err := config.ReadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to read active config: %w", err)
	}

	// Look for snapshot files
	snapshotFiles, err := findSnapshotFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to find snapshot files: %w", err)
	}

	if len(snapshotFiles) == 0 {
		return &SyncResult{Message: "No snapshot files found to sync to"}, nil
	}

	snapshotFile := snapshotFiles[0]

	// Read current snapshot config
	snapshotConfig, err := readSnapshotConfig(snapshotFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read snapshot config %s: %w", snapshotFile, err)
	}

	// Convert active config to ConfigFile format for sync
	activeConfigFile := &ConfigFile{
		McpServers: make(map[string]*mcp.MCPServer),
	}

	for name, server := range activeConfig.McpServers {
		activeConfigFile.McpServers[name] = &mcp.MCPServer{
			Name:    name,
			Command: server.Command,
			Args:    server.Args,
			Enabled: true,
		}
	}

	for name, server := range activeConfig.DisabledMcpServers {
		activeConfigFile.McpServers[name] = &mcp.MCPServer{
			Name:    name,
			Command: server.Command,
			Args:    server.Args,
			Enabled: false,
		}
	}

	// Perform the sync
	result := syncConfigs(activeConfigFile, snapshotConfig, SyncActiveToSnapshot, snapshotFile)

	// Write the updated snapshot config
	if err := writeSnapshotConfig(snapshotFile, snapshotConfig); err != nil {
		return nil, fmt.Errorf("failed to write updated snapshot config: %w", err)
	}

	return result, nil
}

// AutoSync performs automatic sync when servers are enabled/disabled
func AutoSync() error {
	// Try to sync from snapshot to active (most common case)
	result, err := SyncFromSnapshotToActive()
	if err != nil {
		return fmt.Errorf("auto sync failed: %w", err)
	}

	// Only log if there were actual changes
	if !result.Synced && (len(result.Added) > 0 || len(result.Removed) > 0 || len(result.Updated) > 0) {
		fmt.Printf("Auto-sync: %s\n", result.Message)
	}

	return nil
}

// findSnapshotFiles looks for MCP configuration snapshot files in the current project
func findSnapshotFiles() ([]string, error) {
	var snapshotFiles []string

	// Common snapshot file patterns
	patterns := []string{
		"claude-mcp-config-snapshot.json",
		"*mcp*config*.json",
		"claude*config*.json",
	}

	// Get current working directory
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(wd, pattern))
		if err != nil {
			continue
		}

		for _, match := range matches {
			// Check if it's actually an MCP config file
			if isMcpConfigFile(match) {
				snapshotFiles = append(snapshotFiles, match)
			}
		}
	}

	return snapshotFiles, nil
}

// isMcpConfigFile checks if a file contains MCP server configuration
func isMcpConfigFile(filename string) bool {
	data, err := os.ReadFile(filename)
	if err != nil {
		return false
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		return false
	}

	// Look for MCP-related keys
	for _, key := range []string{"mcpServers", "enabled_mcp_servers", "mcp_manager", "mcp"} {
		if _, exists := config[key]; exists {
			return true
		}
	}

	// Also check in nested structures
	if val, exists := config["mcp_manager"]; exists {
		if mcpManager, ok := val.(map[string]interface{}); ok {
			if _, exists := mcpManager["mcp_servers"]; exists {
				return true
			}
		}
	}

	return false
}

// readSnapshotConfig reads a snapshot configuration file
func readSnapshotConfig(filename string) (*ConfigFile, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// First try to read as a standard MCP config
	var standardConfig ConfigFile
	if err := json.Unmarshal(data, &standardConfig); err == nil {
		// Check if it has mcpServers directly
		if standardConfig.McpServers != nil {
			return &standardConfig, nil
		}
	}

	// Try to read as a snapshot format (like claude-mcp-config-snapshot.json)
	var snapshotFormat map[string]interface{}
	if err := json.Unmarshal(data, &snapshotFormat); err != nil {
		return nil, err
	}

	// Look for mcp_servers in various nested structures
	var mcpServers map[string]*mcp.MCPServer

	// Check mcp_manager.mcp_servers
	if mcpManager, exists := snapshotFormat["mcp_manager"]; exists {
		if manager, ok := mcpManager.(map[string]interface{}); ok {
			if servers, exists := manager["mcp_servers"]; exists {
				if serversData, err := json.Marshal(servers); err == nil {
					json.Unmarshal(serversData, &mcpServers)
				}
			}
		}
	}

	// Check enabled_mcp_servers
	if enabledServers, exists := snapshotFormat["enabled_mcp_servers"]; exists {
		if serversList, ok := enabledServers.([]interface{}); ok {
			if mcpServers == nil {
				mcpServers = make(map[string]*mcp.MCPServer)
			}
			for _, serverName := range serversList {
				if name, ok := serverName.(string); ok {
					// Add placeholder - will need to be filled from elsewhere
					mcpServers[name] = &mcp.MCPServer{
						Name:    name,
						Enabled: true,
					}
				}
			}
		}
	}

	return &ConfigFile{McpServers: mcpServers}, nil
}

// writeSnapshotConfig writes a snapshot configuration file
func writeSnapshotConfig(filename string, config *ConfigFile) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// compareConfigs compares active and snapshot configs
func compareConfigs(activeConfig *config.Config, snapshotConfig *ConfigFile, snapshotFile string) *SyncResult {
	result := &SyncResult{
		FromSnapshot: snapshotFile,
		ToActive:    "active config",
	}

	// Convert active config MCP servers to comparable format
	activeServers := make(map[string]*mcp.MCPServer)
	for name, server := range activeConfig.McpServers {
		activeServers[name] = &mcp.MCPServer{
			Name:    name,
			Command: server.Command,
			Args:    server.Args,
			Enabled: true, // If in mcpServers, it's enabled
		}
	}

	// Add disabled servers
	for name, server := range activeConfig.DisabledMcpServers {
		activeServers[name] = &mcp.MCPServer{
			Name:    name,
			Command: server.Command,
			Args:    server.Args,
			Enabled: false,
		}
	}

	// Compare servers
	var added, removed, updated []string

	// Check for servers in snapshot but not in active (need to add)
	for name, snapshotServer := range snapshotConfig.McpServers {
		if activeServer, exists := activeServers[name]; !exists {
			added = append(added, name)
		} else {
			// Check if configuration differs
			if !serversEqual(snapshotServer, activeServer) {
				updated = append(updated, name)
			}
		}
	}

	// Check for servers in active but not in snapshot (might need to remove)
	for name := range activeServers {
		if _, exists := snapshotConfig.McpServers[name]; !exists {
			removed = append(removed, name)
		}
	}

	// Determine if sync is needed
	if len(added) == 0 && len(removed) == 0 && len(updated) == 0 {
		result.Synced = true
		result.Message = "Configurations are already in sync"
	} else {
		result.Synced = false
		result.Added = added
		result.Removed = removed
		result.Updated = updated
		result.Message = fmt.Sprintf("Sync needed: %d to add, %d to remove, %d to update",
			len(added), len(removed), len(updated))
	}

	return result
}

// syncConfigs performs the actual sync operation between configurations
func syncConfigs(sourceConfig *ConfigFile, targetConfig interface{}, direction SyncDirection, snapshotFile string) *SyncResult {
	result := &SyncResult{
		FromSnapshot: snapshotFile,
	}

	switch direction {
	case SyncSnapshotToActive:
		result.ToActive = "active config"
		// Cast target to active config
		if active, ok := targetConfig.(*config.Config); ok {
			var added, updated []string

			// Add/update servers from snapshot to active
			for name, sourceServer := range sourceConfig.McpServers {
				if active.McpServers == nil {
					active.McpServers = make(map[string]*config.McpServer)
				}

				if existing, exists := active.McpServers[name]; exists {
					// Update existing server
					existing.Command = sourceServer.Command
					existing.Args = sourceServer.Args
					if existing.Type == "" {
						existing.Type = "stdio"
					}
					updated = append(updated, name)
				} else {
					// Add new server
					active.McpServers[name] = &config.McpServer{
						Type:    "stdio",
						Command: sourceServer.Command,
						Args:    sourceServer.Args,
					}
					added = append(added, name)
				}
			}

			result.Added = added
			result.Updated = updated
			result.Message = fmt.Sprintf("Synced from snapshot: %d added, %d updated", len(added), len(updated))
		}

	case SyncActiveToSnapshot:
		result.ToActive = "snapshot"
		// This functionality would need to be implemented based on requirements
		// For now, we'll focus on snapshot to active sync
		result.Message = "Sync to snapshot not yet implemented"
	}

	return result
}

// serversEqual checks if two MCPServer configurations are equal
func serversEqual(a, b *mcp.MCPServer) bool {
	if a.Name != b.Name {
		return false
	}
	if a.Command != b.Command {
		return false
	}
	if len(a.Args) != len(b.Args) {
		return false
	}

	for i, arg := range a.Args {
		if i >= len(b.Args) || arg != b.Args[i] {
			return false
		}
	}

	return true
}