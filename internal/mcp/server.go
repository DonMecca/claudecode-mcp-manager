package mcp

import (
	"fmt"
)

// MCPServer represents a Model Context Protocol server
type MCPServer struct {
	Name      string       // Server name (e.g., "fetch-mcp")
	Command   string       // Command to run (e.g., "npx")
	Args      []string     // Command arguments
	Enabled   bool         // Is it in enabledMcpjsonServers?
	Connected bool         // Is it currently running?
	Status    ServerStatus // Connection status
	Scope     Scope        // Source scope (global/project/disabled)
}

// ServerStatus represents the connection status of an MCP server
type ServerStatus string

// Scope represents the configuration scope for an MCP
type Scope string

const (
	StatusConnected    ServerStatus = "connected"
	StatusDisconnected ServerStatus = "disconnected"
	StatusError        ServerStatus = "error"
	StatusUnknown      ServerStatus = "unknown"

	ScopeGlobal   Scope = "global"
	ScopeProject  Scope = "project"
	ScopeDisabled Scope = "disabled"
)

// String returns the status as a string
func (s ServerStatus) String() string {
	return string(s)
}

// StatusIndicator returns a visual indicator for the status
func (s ServerStatus) StatusIndicator() string {
	switch s {
	case StatusConnected:
		return "●" // Green dot (will be colored in UI)
	case StatusDisconnected:
		return "○" // Empty circle
	case StatusError:
		return "✗" // X mark
	default:
		return "?"
	}
}

// EnabledIndicator returns a checkbox indicator for enabled status
func (s *MCPServer) EnabledIndicator() string {
	if s.Enabled {
		return "✓"
	}
	return "□"
}

// DisplayStatus returns a human-readable status string
func (s *MCPServer) DisplayStatus() string {
	if s.Enabled && s.Connected {
		return "Running"
	} else if s.Enabled && !s.Connected {
		return "Enabled"
	} else if !s.Enabled && s.Connected {
		return "Connected" // Shouldn't normally happen
	}
	return "Stopped"
}

// Label returns a friendly name for the scope
func (s Scope) Label() string {
	switch s {
	case ScopeGlobal:
		return "Global"
	case ScopeProject:
		return "Project"
	case ScopeDisabled:
		return "Disabled"
	default:
		return string(s)
	}
}

// FullCommand returns the full command line string
func (s *MCPServer) FullCommand() string {
	if len(s.Args) == 0 {
		return s.Command
	}
	return fmt.Sprintf("%s %v", s.Command, s.Args)
}

// ServerList is a collection of MCP servers
type ServerList []MCPServer

// FindByName finds a server by name
func (sl ServerList) FindByName(name string) *MCPServer {
	for i := range sl {
		if sl[i].Name == name {
			return &sl[i]
		}
	}
	return nil
}

// EnabledServers returns only enabled servers
func (sl ServerList) EnabledServers() ServerList {
	var enabled ServerList
	for _, server := range sl {
		if server.Enabled {
			enabled = append(enabled, server)
		}
	}
	return enabled
}

// DisabledServers returns only disabled servers
func (sl ServerList) DisabledServers() ServerList {
	var disabled ServerList
	for _, server := range sl {
		if !server.Enabled {
			disabled = append(disabled, server)
		}
	}
	return disabled
}

// ConnectedServers returns only connected servers
func (sl ServerList) ConnectedServers() ServerList {
	var connected ServerList
	for _, server := range sl {
		if server.Connected {
			connected = append(connected, server)
		}
	}
	return connected
}
