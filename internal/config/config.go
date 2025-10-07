package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the Claude Code ~/.claude.json structure
type Config struct {
	Permissions             *Permissions          `json:"permissions,omitempty"`
	EnableAllProjectMcpServers bool               `json:"enableAllProjectMcpServers,omitempty"`
	EnabledMcpServers       []string              `json:"enabledMcpjsonServers,omitempty"`
	McpServers              map[string]*McpServer `json:"mcpServers,omitempty"`
	// Our custom field to track disabled servers (for re-enabling later)
	DisabledMcpServers      map[string]*McpServer `json:"_mcpManagerDisabledServers,omitempty"`
	// Cache for merged MCP servers (user + project scope)
	MergedMcpServers        map[string]*McpServer `json:"-"`
	// Cache for project-scoped MCP servers
	ProjectMcpServers       map[string]*McpServer `json:"-"`
	// Other fields are preserved but not used by this tool
	RawData                 map[string]interface{} `json:"-"`
}

// McpServer represents an individual MCP server configuration
type McpServer struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// McpScope tracks where an MCP server is defined
type McpScope string

const (
	ScopeUser    McpScope = "user"    // Defined in user scope (mcpServers)
	ScopeProject McpScope = "project" // Defined in project scope (projects.*.mcpServers)
)

// McpInfo represents an MCP with its configuration and scope information
type McpInfo struct {
	*McpServer
	Name      string   `json:"name"`
	Scope     McpScope `json:"scope"`
	Project   string   `json:"project,omitempty"` // Project path if scope is project
	IsEnabled bool     `json:"isEnabled"`
}

// Permissions represents the permissions section of the config
type Permissions struct {
	Allow []string `json:"allow,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

// GetConfigPath returns the path to .claude.json for the active profile
// Each profile has its own .claude.json with its own mcpServers configuration
// - Default profile: ~/.claude.json (when CLAUDE_CONFIG_DIR not set)
// - GLM profile: ~/.claude-glm/.claude.json (when CLAUDE_CONFIG_DIR=~/.claude-glm)
// This ensures complete profile isolation
func GetConfigPath() (string, error) {
	configDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if configDir == "" {
		// When CLAUDE_CONFIG_DIR is not set, use ~/.claude.json directly
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		return filepath.Join(home, ".claude.json"), nil
	}

	// When CLAUDE_CONFIG_DIR is set, use .claude.json within that directory
	// Ensure config directory exists
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(configDir, ".claude.json"), nil
}

// ReadConfig reads and parses the profile-specific .claude.json file
// Merges MCPs from both user scope and project scope for comprehensive management
func ReadConfig() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	// If file doesn't exist, return empty config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return &Config{
			EnabledMcpServers: []string{},
			McpServers:        make(map[string]*McpServer),
			RawData:           make(map[string]interface{}),
		}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// First, unmarshal into raw map to preserve all fields
	var rawData map[string]interface{}
	if err := json.Unmarshal(data, &rawData); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Then unmarshal into our struct
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config structure: %w", err)
	}

	// Store raw data for preservation
	config.RawData = rawData

	// Ensure maps/slices are initialized
	if config.EnabledMcpServers == nil {
		config.EnabledMcpServers = []string{}
	}
	if config.McpServers == nil {
		config.McpServers = make(map[string]*McpServer)
	}
	if config.DisabledMcpServers == nil {
		config.DisabledMcpServers = make(map[string]*McpServer)
	}

	// Initialize caches
	config.MergedMcpServers = make(map[string]*McpServer)
	config.ProjectMcpServers = make(map[string]*McpServer)

	// Process project-scoped MCPs separately and handle conflicts
	if projects, ok := rawData["projects"].(map[string]interface{}); ok {
		for _, project := range projects {
			if projectData, ok := project.(map[string]interface{}); ok {
				if projectMcpServers, ok := projectData["mcpServers"].(map[string]interface{}); ok {
					// Convert project MCPs to our format
					for name, serverData := range projectMcpServers {
						if serverBytes, err := json.Marshal(serverData); err == nil {
							var server McpServer
							if err := json.Unmarshal(serverBytes, &server); err == nil {
								// Normalize Type field for project-scoped servers
								if server.Type == "" {
									server.Type = "stdio"
								}

								// Store in project cache with project path info
								config.ProjectMcpServers[name] = &server

								// Add to merged cache if not already present in user scope
								// User scope takes precedence
								if _, exists := config.McpServers[name]; !exists {
									config.MergedMcpServers[name] = &server
								}
							}
						}
					}
				}
			}
		}
	}

	// Add user-scoped MCPs to merged cache
	for name, server := range config.McpServers {
		config.MergedMcpServers[name] = server
	}

	// Clean up configuration conflicts
	config.cleanupConflicts()

	// Normalize Type field for all servers (fix for empty type field bug)
	for _, server := range config.McpServers {
		if server.Type == "" {
			server.Type = "stdio"
		}
	}
	for _, server := range config.DisabledMcpServers {
		if server.Type == "" {
			server.Type = "stdio"
		}
	}

	return &config, nil
}

// cleanupConflicts removes MCPs that appear in both enabled and disabled lists
// Note: This is for cleaning up inconsistent configurations, not for managing intentional overrides
func (c *Config) cleanupConflicts() {
	if c.DisabledMcpServers == nil {
		return
	}

	// Find MCPs that are in both user scope enabled and disabled list
	// (We allow project scope MCPs to be in disabled list as intentional overrides)
	var conflicts []string

	// Only check user scope enabled MCPs for conflicts
	// Project scope MCPs in disabled list are intentional overrides, not conflicts
	for name := range c.McpServers {
		if _, disabled := c.DisabledMcpServers[name]; disabled {
			conflicts = append(conflicts, name)
		}
	}

	// Remove conflicts from disabled list (keep them enabled)
	for _, name := range conflicts {
		delete(c.DisabledMcpServers, name)
	}
}

// GetAllMcpInfos returns all MCP servers with their scope information
func (c *Config) GetAllMcpInfos() []*McpInfo {
	var infos []*McpInfo

	// Add user-scoped MCPs
	for name, server := range c.McpServers {
		infos = append(infos, &McpInfo{
			McpServer: server,
			Name:      name,
			Scope:     ScopeUser,
			IsEnabled: true, // If it's in mcpServers, it's enabled
		})
	}

	// Add project-scoped MCPs (only if not already in user scope)
	for name, server := range c.ProjectMcpServers {
		if _, exists := c.McpServers[name]; !exists {
			// Check if it's explicitly disabled
			isDisabled := c.DisabledMcpServers != nil && c.DisabledMcpServers[name] != nil

			infos = append(infos, &McpInfo{
				McpServer: server,
				Name:      name,
				Scope:     ScopeProject,
				IsEnabled: !isDisabled, // Check disabled list for project MCPs
			})
		}
	}

	// Add disabled MCPs that don't exist in any enabled scope
	for name, server := range c.DisabledMcpServers {
		userExists := c.McpServers != nil && c.McpServers[name] != nil
		projectExists := c.ProjectMcpServers != nil && c.ProjectMcpServers[name] != nil

		if !userExists && !projectExists {
			infos = append(infos, &McpInfo{
				McpServer: server,
				Name:      name,
				Scope:     ScopeUser, // Disabled servers are always user scope
				IsEnabled: false,
			})
		}
	}

	return infos
}

// GetMcpInfo returns detailed information about a specific MCP server
func (c *Config) GetMcpInfo(name string) *McpInfo {
	// First check if it's explicitly disabled (takes precedence)
	if server, disabled := c.DisabledMcpServers[name]; disabled {
		return &McpInfo{
			McpServer: server,
			Name:      name,
			Scope:     ScopeUser,
			IsEnabled: false,
		}
	}

	// Check user scope enabled
	if server, exists := c.McpServers[name]; exists {
		return &McpInfo{
			McpServer: server,
			Name:      name,
			Scope:     ScopeUser,
			IsEnabled: true,
		}
	}

	// Check project scope
	if server, exists := c.ProjectMcpServers[name]; exists {
		return &McpInfo{
			McpServer: server,
			Name:      name,
			Scope:     ScopeProject,
			IsEnabled: true,
		}
	}

	return nil
}

// WriteConfig writes the config to .claude.json atomically
// Uses temp file + rename for atomic operation
func WriteConfig(config *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Start with rawData to preserve all fields (including project data)
	output := config.RawData
	if output == nil {
		output = make(map[string]interface{})
	}

	// Update only the fields we manage
	if config.McpServers != nil {
		output["mcpServers"] = config.McpServers
	}
	if config.DisabledMcpServers != nil && len(config.DisabledMcpServers) > 0 {
		output["_mcpManagerDisabledServers"] = config.DisabledMcpServers
	} else {
		// Remove the field entirely if empty to keep config clean
		delete(output, "_mcpManagerDisabledServers")
	}
	if config.EnabledMcpServers != nil {
		output["enabledMcpjsonServers"] = config.EnabledMcpServers
	}
	if config.Permissions != nil {
		output["permissions"] = config.Permissions
	}
	output["enableAllProjectMcpServers"] = config.EnableAllProjectMcpServers

	// Marshal with indentation for readability
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Add newline at end
	data = append(data, '\n')

	// Write to temp file first (atomic operation)
	tempFile := configPath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Atomically replace the original file
	if err := os.Rename(tempFile, configPath); err != nil {
		os.Remove(tempFile) // Clean up temp file on error
		return fmt.Errorf("failed to replace config file: %w", err)
	}

	return nil
}

// GetEnabledServers returns the list of enabled MCP servers
func (c *Config) GetEnabledServers() []string {
	if c.EnabledMcpServers == nil {
		return []string{}
	}
	return c.EnabledMcpServers
}

// SetEnabledServers sets the list of enabled MCP servers
func (c *Config) SetEnabledServers(servers []string) {
	c.EnabledMcpServers = servers
}

// IsServerEnabled checks if a server exists in either user or project scope and is not disabled
func (c *Config) IsServerEnabled(serverName string) bool {
	// First check if it's explicitly disabled (takes precedence)
	if c.DisabledMcpServers != nil {
		if _, disabled := c.DisabledMcpServers[serverName]; disabled {
			return false
		}
	}

	// Check user scope
	if c.McpServers != nil {
		if _, exists := c.McpServers[serverName]; exists {
			return true
		}
	}

	// Check project scope
	if c.ProjectMcpServers != nil {
		if _, exists := c.ProjectMcpServers[serverName]; exists {
			return true
		}
	}

	return false
}

// EnableServer moves a server from disabled list back to enabled state
func (c *Config) EnableServer(serverName string) bool {
	// If already enabled, nothing to do
	if c.IsServerEnabled(serverName) {
		return false
	}

	// Check if it's in the disabled list
	if c.DisabledMcpServers != nil {
		if serverConfig, exists := c.DisabledMcpServers[serverName]; exists {
			// Ensure Type field is set (fix for empty type field bug)
			if serverConfig.Type == "" {
				serverConfig.Type = "stdio"
			}

			// Move from disabled to user-scope enabled
			if c.McpServers == nil {
				c.McpServers = make(map[string]*McpServer)
			}
			c.McpServers[serverName] = serverConfig
			delete(c.DisabledMcpServers, serverName)

			// Update merged cache
			c.MergedMcpServers[serverName] = serverConfig
			return true
		}
	}

	// Server not found in disabled list
	return false
}

// DisableServer moves a server from enabled state to disabled list
func (c *Config) DisableServer(serverName string) bool {
	var serverConfig *McpServer
	var found bool

	// Check user scope first
	if c.McpServers != nil {
		if config, exists := c.McpServers[serverName]; exists {
			serverConfig = config
			found = true
			// Remove from user scope
			delete(c.McpServers, serverName)
		}
	}

	// For project-scope MCPs, we can't modify the project configuration directly
	// So we add them to the disabled list to override the project scope
	if !found && c.ProjectMcpServers != nil {
		if config, exists := c.ProjectMcpServers[serverName]; exists {
			serverConfig = config
			found = true
			// Note: We don't remove from ProjectMcpServers as it's read-only
		}
	}

	if !found {
		return false // Server not found in any scope
	}

	// Ensure Type field is set (fix for empty type field bug)
	if serverConfig.Type == "" {
		serverConfig.Type = "stdio"
	}

	// Add to disabled list
	if c.DisabledMcpServers == nil {
		c.DisabledMcpServers = make(map[string]*McpServer)
	}
	c.DisabledMcpServers[serverName] = serverConfig

	// Update merged cache
	delete(c.MergedMcpServers, serverName)

	return true
}

// GetConfigDir returns the config directory path (e.g., ~/.claude or ~/.claude-glm)
func GetConfigDir() (string, error) {
	configDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		configDir = filepath.Join(home, ".claude")
	}
	return configDir, nil
}
