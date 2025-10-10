package mcp

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"

	"github.com/donmecca/claudecode-mcp-manager/internal/config"
)

// ListServers reads all MCP servers from config (both enabled and disabled, across all scopes)
// and returns them grouped by scope alongside the active project path.
func ListServers() (ServerList, string, error) {
	// Read config to get both enabled and disabled servers with cross-scope awareness
	cfg, err := config.ReadConfig()
	if err != nil {
		return nil, "", fmt.Errorf("failed to read config: %w", err)
	}

	var globalServers, projectServers, disabledServers ServerList

	// Use the new GetAllMcpInfos function to get all MCPs with scope information
	mcpInfos := cfg.GetAllMcpInfos()

	for _, info := range mcpInfos {
		// Determine command representation
		var command string
		var args []string

		if info.Type == "http" {
			command = info.URL
			args = nil
		} else {
			command = info.Command
			args = info.Args
		}

		// Determine status based on enabled state
		var connected bool
		var status ServerStatus

		if info.IsEnabled {
			connected = true // Assume connected (can enhance later with health check)
			status = StatusConnected
		} else {
			connected = false // Disabled servers are not connected
			status = StatusDisconnected
		}

		server := MCPServer{
			Name:      info.Name,
			Command:   command,
			Args:      args,
			Enabled:   info.IsEnabled,
			Connected: connected,
			Status:    status,
		}

		switch info.Scope {
		case config.ScopeUser:
			if info.IsEnabled {
				server.Scope = ScopeGlobal
				globalServers = append(globalServers, server)
			} else {
				server.Scope = ScopeDisabled
				disabledServers = append(disabledServers, server)
			}
		case config.ScopeProject:
			server.Scope = ScopeProject
			projectServers = append(projectServers, server)
		default:
			server.Scope = Scope(info.Scope)
			projectServers = append(projectServers, server)
		}
	}

	servers := append(globalServers, projectServers...)
	servers = append(servers, disabledServers...)

	return servers, cfg.CurrentProjectPath, nil
}

// parseServerList parses the output of `claude mcp list`
// Expected format:
// Checking MCP server health...
//
// fetch-mcp: node /path/to/server.js - ✓ Connected
// brave-search: npx -y @modelcontextprotocol/server-brave-search - ✓ Connected
func parseServerList(output string) (ServerList, error) {
	var servers ServerList
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and header lines
		if line == "" || strings.HasPrefix(line, "Checking") {
			continue
		}

		// Parse server line
		server, err := parseServerLine(line)
		if err != nil {
			// Skip lines that don't parse (might be headers or other output)
			continue
		}

		servers = append(servers, *server)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading output: %w", err)
	}

	return servers, nil
}

// parseServerLine parses a single server line from `claude mcp list`
// Format: "server-name: command args - ✓ Connected" or "server-name: command args - ✗ Failed"
func parseServerLine(line string) (*MCPServer, error) {
	// Split by first colon to get name and rest
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid line format")
	}

	name := strings.TrimSpace(parts[0])
	rest := strings.TrimSpace(parts[1])

	// Split by " - " to separate command from status
	commandAndStatus := strings.SplitN(rest, " - ", 2)
	if len(commandAndStatus) != 2 {
		return nil, fmt.Errorf("invalid command/status format")
	}

	commandStr := strings.TrimSpace(commandAndStatus[0])
	statusStr := strings.TrimSpace(commandAndStatus[1])

	// Parse command and args
	command, args := parseCommand(commandStr)

	// Parse status
	var connected bool
	var status ServerStatus
	if strings.Contains(statusStr, "Connected") || strings.Contains(statusStr, "✓") {
		connected = true
		status = StatusConnected
	} else if strings.Contains(statusStr, "Failed") || strings.Contains(statusStr, "✗") {
		connected = false
		status = StatusError
	} else {
		connected = false
		status = StatusDisconnected
	}

	return &MCPServer{
		Name:      name,
		Command:   command,
		Args:      args,
		Enabled:   false, // Will be set by caller based on config
		Connected: connected,
		Status:    status,
	}, nil
}

// parseCommand parses a command string into command and arguments
// Example: "npx -y @modelcontextprotocol/server-brave-search" -> ("npx", ["-y", "@modelcontextprotocol/server-brave-search"])
func parseCommand(cmdStr string) (string, []string) {
	parts := strings.Fields(cmdStr)
	if len(parts) == 0 {
		return "", nil
	}
	if len(parts) == 1 {
		return parts[0], nil
	}
	return parts[0], parts[1:]
}

// AddServer executes `claude mcp add` to add a new MCP server
func AddServer(name, command string, args []string) error {
	// Build the command: claude mcp add <name> <command> <args...>
	cmdArgs := []string{"mcp", "add", name, command}
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.Command("claude", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add server: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// RemoveServer executes `claude mcp remove` to remove an MCP server
func RemoveServer(name string) error {
	cmd := exec.Command("claude", "mcp", "remove", name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to remove server: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// ToggleServer toggles a server's enabled state in the config
func ToggleServer(serverName string) error {
	// Create backup before making changes
	if err := config.CreateBackup(); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Read current config
	cfg, err := config.ReadConfig()
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	// Toggle the server
	if cfg.IsServerEnabled(serverName) {
		cfg.DisableServer(serverName)
	} else {
		cfg.EnableServer(serverName)
	}

	// Write updated config
	if err := config.WriteConfig(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// EnableServer enables a server in the config
func EnableServer(serverName string) error {
	// Create backup before making changes
	if err := config.CreateBackup(); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Read current config
	cfg, err := config.ReadConfig()
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	// Enable the server
	if !cfg.EnableServer(serverName) {
		return nil // Already enabled
	}

	// Write updated config
	if err := config.WriteConfig(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// DisableServer disables a server in the config
func DisableServer(serverName string) error {
	// Create backup before making changes
	if err := config.CreateBackup(); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Read current config
	cfg, err := config.ReadConfig()
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	// Disable the server
	if !cfg.DisableServer(serverName) {
		return nil // Already disabled
	}

	// Write updated config
	if err := config.WriteConfig(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// MakeServerGlobal moves a server into global (user) scope
func MakeServerGlobal(serverName string) error {
	return config.MakeServerGlobal(serverName)
}

// MakeServerProjectLocal moves a server into the current project scope
func MakeServerProjectLocal(serverName string) error {
	return config.MakeServerProjectLocal(serverName)
}
