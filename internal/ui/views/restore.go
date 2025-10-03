package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/donmecca/claudecode-mcp-manager/internal/config"
)

// RestoreModel represents the backup restore view state
type RestoreModel struct {
	backups     []config.Backup
	cursor      int
	confirmed   bool
	cancelled   bool
	err         error
	styles      RestoreStyles
	keys        RestoreKeyMap
}

// RestoreStyles defines styles for the restore view
type RestoreStyles struct {
	Dialog      lipgloss.Style
	Title       lipgloss.Style
	Item        lipgloss.Style
	ItemSelected lipgloss.Style
	Timestamp   lipgloss.Style
	Size        lipgloss.Style
	Warning     lipgloss.Style
	Subtle      lipgloss.Style
	Error       lipgloss.Style
}

// RestoreKeyMap defines key bindings for the restore view
type RestoreKeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Select  key.Binding
	Cancel  key.Binding
}

// NewRestoreModel creates a new restore view
func NewRestoreModel(styles RestoreStyles) RestoreModel {
	// Load backups
	backups, err := config.ListBackups()

	return RestoreModel{
		backups:   backups,
		cursor:    0,
		confirmed: false,
		cancelled: false,
		err:       err,
		styles:    styles,
		keys: RestoreKeyMap{
			Up: key.NewBinding(
				key.WithKeys("up", "k"),
				key.WithHelp("↑/k", "move up"),
			),
			Down: key.NewBinding(
				key.WithKeys("down", "j"),
				key.WithHelp("↓/j", "move down"),
			),
			Select: key.NewBinding(
				key.WithKeys("enter"),
				key.WithHelp("enter", "restore backup"),
			),
			Cancel: key.NewBinding(
				key.WithKeys("esc"),
				key.WithHelp("esc", "cancel"),
			),
		},
	}
}

// Update handles messages for the restore view
func (m RestoreModel) Update(msg tea.Msg) (RestoreModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Cancel):
			m.cancelled = true
			return m, nil

		case key.Matches(msg, m.keys.Select):
			if len(m.backups) > 0 {
				m.confirmed = true
			}
			return m, nil

		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}

		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.backups)-1 {
				m.cursor++
			}
		}
	}

	return m, nil
}

// View renders the restore view
func (m RestoreModel) View() string {
	// Title
	title := m.styles.Title.Render("📦 Restore from Backup")

	// Error state
	if m.err != nil {
		errorMsg := m.styles.Error.Render(fmt.Sprintf("Error loading backups: %v", m.err))
		help := m.styles.Subtle.Render("Press ESC to go back")
		content := lipgloss.JoinVertical(lipgloss.Left, title, "", errorMsg, "", help)
		return m.styles.Dialog.Render(content)
	}

	// No backups
	if len(m.backups) == 0 {
		noBackups := m.styles.Subtle.Render("No backups found")
		help := m.styles.Subtle.Render("Press ESC to go back")
		content := lipgloss.JoinVertical(lipgloss.Left, title, "", noBackups, "", help)
		return m.styles.Dialog.Render(content)
	}

	// Backup list
	items := []string{}
	for i, backup := range m.backups {
		items = append(items, m.renderBackupItem(i, backup))
	}

	backupList := strings.Join(items, "\n")

	// Warning
	warning := m.styles.Warning.Render(
		"⚠️  This will replace your current configuration.\n" +
		"A backup of the current state will be created first.")

	// Help
	help := m.styles.Subtle.Render("↑/↓ to navigate • Enter to restore • ESC to cancel")

	// Combine all parts
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		backupList,
		"",
		warning,
		"",
		help,
	)

	return m.styles.Dialog.Render(content)
}

// renderBackupItem renders a single backup item
func (m RestoreModel) renderBackupItem(index int, backup config.Backup) string {
	// Format timestamp
	timestamp := backup.Timestamp.Format("Jan 02, 2006 15:04:05")

	// Format size
	sizeKB := float64(backup.Size) / 1024
	size := fmt.Sprintf("%.1f KB", sizeKB)

	// Build item text
	line := fmt.Sprintf("%s (%s)",
		m.styles.Timestamp.Render(timestamp),
		m.styles.Size.Render(size),
	)

	// Add cursor
	if index == m.cursor {
		line = "▶ " + line
		return m.styles.ItemSelected.Render(line)
	}

	line = "  " + line
	return m.styles.Item.Render(line)
}

// IsConfirmed returns true if user confirmed restore
func (m RestoreModel) IsConfirmed() bool {
	return m.confirmed
}

// IsCancelled returns true if user cancelled
func (m RestoreModel) IsCancelled() bool {
	return m.cancelled
}

// GetSelectedBackup returns the currently selected backup
func (m RestoreModel) GetSelectedBackup() *config.Backup {
	if len(m.backups) == 0 || m.cursor >= len(m.backups) {
		return nil
	}
	return &m.backups[m.cursor]
}
