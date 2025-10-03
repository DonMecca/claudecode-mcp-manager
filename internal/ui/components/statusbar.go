package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/jamalosman/claudecode-mcp-manager/internal/config"
	"github.com/jamalosman/claudecode-mcp-manager/internal/mcp"
)

// StatusBarStyles defines styles for the status bar
type StatusBarStyles struct {
	Base  lipgloss.Style
	Key   lipgloss.Style
	Value lipgloss.Style
}

// StatusBar renders a bottom status bar with server stats and metadata
type StatusBar struct {
	styles StatusBarStyles
}

// NewStatusBar creates a new StatusBar component
func NewStatusBar(styles StatusBarStyles) *StatusBar {
	return &StatusBar{
		styles: styles,
	}
}

// Render generates the status bar display
func (sb *StatusBar) Render(servers mcp.ServerList, profile *config.Profile, width int) string {
	// Calculate stats
	totalServers := len(servers)
	enabledServers := len(servers.EnabledServers())
	connectedServers := len(servers.ConnectedServers())

	// Build stats section
	stats := sb.renderStats(totalServers, enabledServers, connectedServers)

	// Build metadata section
	metadata := sb.renderMetadata(profile)

	// Build help hint
	help := sb.styles.Value.Render("Press ? for help")

	// Calculate spacing
	usedWidth := lipgloss.Width(stats) + lipgloss.Width(metadata) + lipgloss.Width(help)
	spacing := strings.Repeat(" ", max(0, width-usedWidth-6))

	// Combine all sections
	statusBar := lipgloss.JoinHorizontal(
		lipgloss.Top,
		stats,
		spacing,
		metadata,
		"  ",
		help,
	)

	return sb.styles.Base.Render(statusBar)
}

// renderStats formats the server statistics
func (sb *StatusBar) renderStats(total, enabled, connected int) string {
	return fmt.Sprintf("Total: %s  Enabled: %s  Connected: %s",
		sb.styles.Value.Render(fmt.Sprintf("%d", total)),
		sb.styles.Value.Render(fmt.Sprintf("%d", enabled)),
		sb.styles.Value.Render(fmt.Sprintf("%d", connected)),
	)
}

// renderMetadata formats profile name and last backup time
func (sb *StatusBar) renderMetadata(profile *config.Profile) string {
	var parts []string

	// Profile name
	if profile != nil {
		profileText := fmt.Sprintf("Profile: %s", sb.styles.Key.Render(profile.Name))
		parts = append(parts, profileText)
	}

	// Last backup time
	lastBackup := sb.getLastBackupTime()
	if lastBackup != "" {
		backupText := fmt.Sprintf("Last backup: %s", sb.styles.Value.Render(lastBackup))
		parts = append(parts, backupText)
	}

	return strings.Join(parts, "  ")
}

// getLastBackupTime retrieves the timestamp of the most recent backup
func (sb *StatusBar) getLastBackupTime() string {
	backups, err := config.ListBackups()
	if err != nil || len(backups) == 0 {
		return ""
	}

	// Get the most recent backup (they're sorted by timestamp descending)
	mostRecent := backups[0]

	// Format relative time
	return formatRelativeTime(mostRecent.Timestamp)
}

// formatRelativeTime formats a timestamp as a human-readable relative time
func formatRelativeTime(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", minutes)
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case diff < 7*24*time.Hour:
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("Jan 2")
	}
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
