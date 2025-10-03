package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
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

// renderStatusBar renders the bottom status bar
func (m Model) renderStatusBar() string {
	// Calculate stats
	totalServers := len(m.servers)
	enabledServers := len(m.servers.EnabledServers())
	connectedServers := len(m.servers.ConnectedServers())

	// Build status bar sections
	stats := fmt.Sprintf("Total: %s  Enabled: %s  Connected: %s",
		styles.StatusBarValue.Render(fmt.Sprintf("%d", totalServers)),
		styles.StatusBarValue.Render(fmt.Sprintf("%d", enabledServers)),
		styles.StatusBarValue.Render(fmt.Sprintf("%d", connectedServers)),
	)

	help := styles.Subtle.Render("Press ? for help")

	// Combine with padding
	statusBar := lipgloss.JoinHorizontal(
		lipgloss.Top,
		stats,
		strings.Repeat(" ", max(0, m.width-lipgloss.Width(stats)-lipgloss.Width(help)-4)),
		help,
	)

	return styles.StatusBar.Render(statusBar)
}

// viewHelp renders the help screen
func (m Model) viewHelp() string {
	s := strings.Builder{}

	// Title
	title := styles.Title.Render("Keyboard Shortcuts")
	s.WriteString(title)
	s.WriteString("\n\n")

	// Help sections
	sections := []struct {
		title string
		keys  []key.Binding
	}{
		{"Navigation", []key.Binding{m.keys.Up, m.keys.Down}},
		{"Actions", []key.Binding{m.keys.Toggle, m.keys.Add, m.keys.Delete}},
		{"Advanced", []key.Binding{m.keys.Restore, m.keys.Profiles, m.keys.Refresh}},
		{"Global", []key.Binding{m.keys.Help, m.keys.Back, m.keys.Quit}},
	}

	for _, section := range sections {
		s.WriteString(styles.ServerName.Render(section.title))
		s.WriteString("\n")

		for _, kb := range section.keys {
			keyStr := styles.HelpKey.Render(fmt.Sprintf("  %-15s", kb.Help().Key))
			descStr := styles.HelpDesc.Render(kb.Help().Desc)
			s.WriteString(keyStr)
			s.WriteString(" ")
			s.WriteString(descStr)
			s.WriteString("\n")
		}
		s.WriteString("\n")
	}

	s.WriteString(styles.Subtle.Render("Press any key to return"))
	s.WriteString("\n")

	return styles.Border.Render(s.String())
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
