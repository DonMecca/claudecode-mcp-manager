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

	// Merge project-scoped MCPs (added via CLI) with user-scoped MCPs
	if projects, ok := rawData["projects"].(map[string]interface{}); ok {
		for _, project := range projects {
			if projectData, ok := project.(map[string]interface{}); ok {
				if projectMcpServers, ok := projectData["mcpServers"].(map[string]interface{}); ok {
					// Convert project MCPs to our format and merge
					for name, serverData := range projectMcpServers {
						if serverBytes, err := json.Marshal(serverData); err == nil {
							var server McpServer
							if err := json.Unmarshal(serverBytes, &server); err == nil {
								// Normalize Type field for project-scoped servers
								if server.Type == "" {
									server.Type = "stdio"
								}
								// Only add if not already present in user scope
								if _, exists := config.McpServers[name]; !exists {
									config.McpServers[name] = &server
								}
							}
						}
					}
				}
			}
		}
	}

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

// WriteConfig writes the config to settings.local.json atomically
// Uses temp file + rename for atomic operation
func WriteConfig(config *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Start with rawData to preserve all fields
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

// IsServerEnabled checks if a server exists in mcpServers (user-scoped config)
func (c *Config) IsServerEnabled(serverName string) bool {
	if c.McpServers == nil {
		return false
	}
	_, exists := c.McpServers[serverName]
	return exists
}

// EnableServer moves a server from disabled list back to mcpServers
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

			// Move from disabled to enabled
			if c.McpServers == nil {
				c.McpServers = make(map[string]*McpServer)
			}
			c.McpServers[serverName] = serverConfig
			delete(c.DisabledMcpServers, serverName)
			return true
		}
	}

	// Server not found in disabled list
	return false
}

// DisableServer moves a server from mcpServers to disabled list
func (c *Config) DisableServer(serverName string) bool {
	// Check if server exists in mcpServers
	if c.McpServers == nil {
		return false
	}

	serverConfig, exists := c.McpServers[serverName]
	if !exists {
		return false // Server not found
	}

	// Ensure Type field is set (fix for empty type field bug)
	if serverConfig.Type == "" {
		serverConfig.Type = "stdio"
	}

	// Move to disabled list
	if c.DisabledMcpServers == nil {
		c.DisabledMcpServers = make(map[string]*McpServer)
	}
	c.DisabledMcpServers[serverName] = serverConfig

	// Remove from active servers
	delete(c.McpServers, serverName)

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
