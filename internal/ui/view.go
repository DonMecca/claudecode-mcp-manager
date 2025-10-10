package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/donmecca/claudecode-mcp-manager/internal/mcp"
)

// View renders the current state of the application
func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	switch m.mode {
	case ViewList:
		return m.viewList()
	case ViewHelp:
		return m.viewHelp()
	case ViewAdd:
		return m.viewAdd()
	case ViewDelete:
		return m.viewDelete()
	case ViewRestore:
		return m.viewRestore()
	case ViewProfiles:
		return m.viewProfiles()
	default:
		return "Unknown view"
	}
}

// viewList renders the main server list view
func (m Model) viewList() string {
	s := strings.Builder{}

	// Title
	title := styles.Title.Render("ClaudeCode MCP Manager")
	s.WriteString(title)
	s.WriteString("\n")

	// Profile name
	if m.profile != nil {
		profileText := fmt.Sprintf("Profile: %s", m.profile.Name)
		s.WriteString(styles.ProfileName.Render(profileText))
		s.WriteString("\n\n")
	}

	// Project scope information
	projectLine := m.projectHeaderLine()
	s.WriteString(styles.Subtle.Render(projectLine))
	s.WriteString("\n\n")

	// Server list
	if len(m.servers) == 0 {
		s.WriteString(styles.Subtle.Render("No MCP servers found"))
		s.WriteString("\n\n")
	} else {
		var lastScope mcp.Scope
		for i, server := range m.servers {
			if i == 0 || server.Scope != lastScope {
				header := m.scopeHeader(server.Scope)
				if header != "" {
					s.WriteString(styles.Subtitle.Render(header))
					s.WriteString("\n")
				}
				lastScope = server.Scope
			}

			s.WriteString(m.renderServerItem(i, server))
			s.WriteString("\n")
		}
		s.WriteString("\n")
	}

	// Error message
	if m.err != nil {
		s.WriteString(styles.Error.Render(fmt.Sprintf("Error: %v", m.err)))
		s.WriteString("\n\n")
	}

	// Success message
	if m.message != "" && m.messageTimer > 0 {
		s.WriteString(styles.Success.Render(m.message))
		s.WriteString("\n\n")
	}

	// Status bar
	s.WriteString(m.renderStatusBar())

	return s.String()
}

// renderServerItem renders a single server list item
func (m Model) renderServerItem(index int, server mcp.MCPServer) string {
	// Cursor indicator
	cursor := "  "
	if index == m.cursor {
		cursor = styles.Cursor.Render("▶ ")
	}

	// Enabled checkbox
	enabledBox := "□"
	if server.Enabled {
		enabledBox = "✓"
	}

	// Status indicator
	statusIndicator := server.Status.StatusIndicator()
	var statusStyle lipgloss.Style
	switch server.Status {
	case mcp.StatusConnected:
		statusStyle = styles.StatusConnected
	case mcp.StatusError:
		statusStyle = styles.StatusError
	default:
		statusStyle = styles.StatusDisconnected
	}

	// Server name with scope tag
	scopeTag := styles.Subtle.Render(fmt.Sprintf("[%s]", server.Scope.Label()))
	name := styles.ServerName.Render(server.Name) + " " + scopeTag

	// Command (truncated if too long)
	command := server.FullCommand()
	if len(command) > 50 {
		command = command[:47] + "..."
	}
	commandText := styles.ServerCommand.Render(command)

	// Combine all parts
	line := fmt.Sprintf("%s%s %s %s  %s",
		cursor,
		enabledBox,
		statusStyle.Render(statusIndicator),
		name,
		commandText,
	)

	// Apply selection style if this is the current item
	if index == m.cursor {
		return styles.ListItemSelected.Render(line)
	}
	return styles.ListItem.Render(line)
}

// renderStatusBar renders the bottom status bar using the StatusBar component
func (m Model) renderStatusBar() string {
	return m.statusBar.Render(m.servers, m.profile, m.width)
}

// viewHelp renders the help screen using the Help component
func (m Model) viewHelp() string {
	return m.help.Render()
}

// viewAdd renders the add server form
func (m Model) viewAdd() string {
	return m.addView.View()
}

// viewDelete renders the delete confirmation dialog
func (m Model) viewDelete() string {
	return m.deleteView.View()
}

// viewRestore renders the restore from backup view
func (m Model) viewRestore() string {
	return m.restoreView.View()
}

// viewProfiles renders the profile switcher
func (m Model) viewProfiles() string {
	return m.profileView.View()
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
