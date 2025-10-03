package views

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DeleteModel represents the delete confirmation dialog state
type DeleteModel struct {
	serverName string
	confirmed  bool
	cancelled  bool
	styles     DeleteStyles
	keys       DeleteKeyMap
}

// DeleteStyles defines styles for the delete dialog
type DeleteStyles struct {
	Dialog      lipgloss.Style
	Title       lipgloss.Style
	ServerName  lipgloss.Style
	Warning     lipgloss.Style
	Button      lipgloss.Style
	ButtonYes   lipgloss.Style
	ButtonNo    lipgloss.Style
	Subtle      lipgloss.Style
}

// DeleteKeyMap defines key bindings for the delete dialog
type DeleteKeyMap struct {
	Yes    key.Binding
	No     key.Binding
	Cancel key.Binding
}

// NewDeleteModel creates a new delete confirmation dialog
func NewDeleteModel(serverName string, styles DeleteStyles) DeleteModel {
	return DeleteModel{
		serverName: serverName,
		confirmed:  false,
		cancelled:  false,
		styles:     styles,
		keys: DeleteKeyMap{
			Yes: key.NewBinding(
				key.WithKeys("y", "Y"),
				key.WithHelp("y", "confirm delete"),
			),
			No: key.NewBinding(
				key.WithKeys("n", "N"),
				key.WithHelp("n", "cancel"),
			),
			Cancel: key.NewBinding(
				key.WithKeys("esc"),
				key.WithHelp("esc", "cancel"),
			),
		},
	}
}

// Update handles messages for the delete dialog
func (m DeleteModel) Update(msg tea.Msg) (DeleteModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Yes):
			m.confirmed = true
			return m, nil

		case key.Matches(msg, m.keys.No), key.Matches(msg, m.keys.Cancel):
			m.cancelled = true
			return m, nil
		}
	}

	return m, nil
}

// View renders the delete confirmation dialog
func (m DeleteModel) View() string {
	// Title
	title := m.styles.Title.Render("⚠️  Delete Server")

	// Server name
	serverText := fmt.Sprintf("Are you sure you want to delete '%s'?",
		m.styles.ServerName.Render(m.serverName))

	// Warning message
	warning := m.styles.Warning.Render(
		"This will remove the server from your configuration.\n" +
			"You can add it back later if needed.")

	// Buttons
	yesButton := m.styles.ButtonYes.Render("[Y] Yes, delete")
	noButton := m.styles.ButtonNo.Render("[N] No, cancel")
	buttons := lipgloss.JoinHorizontal(lipgloss.Top, yesButton, "  ", noButton)

	// Help text
	help := m.styles.Subtle.Render("Press ESC to cancel")

	// Combine all parts
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		serverText,
		"",
		warning,
		"",
		buttons,
		"",
		help,
	)

	return m.styles.Dialog.Render(content)
}

// IsConfirmed returns true if the user confirmed the deletion
func (m DeleteModel) IsConfirmed() bool {
	return m.confirmed
}

// IsCancelled returns true if the user cancelled the deletion
func (m DeleteModel) IsCancelled() bool {
	return m.cancelled
}
