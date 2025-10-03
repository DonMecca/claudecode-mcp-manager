package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jamalosman/claudecode-mcp-manager/internal/mcp"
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

	// Server list
	if len(m.servers) == 0 {
		s.WriteString(styles.Subtle.Render("No MCP servers found"))
		s.WriteString("\n\n")
	} else {
		for i, server := range m.servers {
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

	// Server name
	name := styles.ServerName.Render(server.Name)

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

// viewAdd renders the add server form (placeholder)
func (m Model) viewAdd() string {
	return styles.Dialog.Render("Add Server form - Coming soon\n\nPress ESC to go back")
}

// viewDelete renders the delete confirmation dialog (placeholder)
func (m Model) viewDelete() string {
	msg := fmt.Sprintf("Delete server '%s'?\n\nPress ESC to cancel", m.selectedName)
	return styles.Dialog.Render(msg)
}

// viewRestore renders the restore from backup view (placeholder)
func (m Model) viewRestore() string {
	return styles.Dialog.Render("Restore from Backup - Coming soon\n\nPress ESC to go back")
}

// viewProfiles renders the profile switcher (placeholder)
func (m Model) viewProfiles() string {
	s := strings.Builder{}
	s.WriteString("Available Profiles:\n\n")

	for _, profile := range m.profiles {
		marker := " "
		if profile.Active {
			marker = "▶"
		}
		s.WriteString(fmt.Sprintf("%s %s\n", marker, profile.Name))
	}

	s.WriteString("\nPress ESC to go back")
	return styles.Dialog.Render(s.String())
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
