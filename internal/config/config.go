package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the Claude Code settings.local.json structure
type Config struct {
	Permissions             *Permissions `json:"permissions,omitempty"`
	EnableAllProjectMcpServers bool      `json:"enableAllProjectMcpServers,omitempty"`
	EnabledMcpServers       []string     `json:"enabledMcpjsonServers,omitempty"`
}

// Permissions represents the permissions section of the config
type Permissions struct {
	Allow []string `json:"allow,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

// GetConfigPath returns the path to settings.local.json based on profile
// Checks CLAUDE_CONFIG_DIR env var first, defaults to ~/.claude
func GetConfigPath() (string, error) {
	configDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		configDir = filepath.Join(home, ".claude")
	}

	// Ensure config directory exists
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(configDir, "settings.local.json"), nil
}

// ReadConfig reads and parses the settings.local.json file
func ReadConfig() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	// If file doesn't exist, return empty config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return &Config{
			EnabledMcpServers: []string{},
		}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Ensure EnabledMcpServers is initialized
	if config.EnabledMcpServers == nil {
		config.EnabledMcpServers = []string{}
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

	// Marshal with indentation for readability
	data, err := json.MarshalIndent(config, "", "  ")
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

// IsServerEnabled checks if a server is in the enabled list
func (c *Config) IsServerEnabled(serverName string) bool {
	for _, name := range c.EnabledMcpServers {
		if name == serverName {
			return true
		}
	}
	return false
}

// EnableServer adds a server to the enabled list if not already present
func (c *Config) EnableServer(serverName string) bool {
	if c.IsServerEnabled(serverName) {
		return false // Already enabled
	}
	c.EnabledMcpServers = append(c.EnabledMcpServers, serverName)
	return true
}

// DisableServer removes a server from the enabled list
func (c *Config) DisableServer(serverName string) bool {
	for i, name := range c.EnabledMcpServers {
		if name == serverName {
			// Remove by creating new slice without this element
			c.EnabledMcpServers = append(c.EnabledMcpServers[:i], c.EnabledMcpServers[i+1:]...)
			return true
		}
	}
	return false // Not found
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
