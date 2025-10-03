package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/donmecca/claudecode-mcp-manager/internal/config"
)

// ProfileModel represents the profile switcher view state
type ProfileModel struct {
	profiles    []config.Profile
	cursor      int
	selected    bool
	cancelled   bool
	err         error
	styles      ProfileStyles
	keys        ProfileKeyMap
}

// ProfileStyles defines styles for the profile view
type ProfileStyles struct {
	Dialog        lipgloss.Style
	Title         lipgloss.Style
	Item          lipgloss.Style
	ItemSelected  lipgloss.Style
	ItemActive    lipgloss.Style
	ProfileName   lipgloss.Style
	ProfilePath   lipgloss.Style
	ActiveBadge   lipgloss.Style
	Warning       lipgloss.Style
	Subtle        lipgloss.Style
	Error         lipgloss.Style
}

// ProfileKeyMap defines key bindings for the profile view
type ProfileKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Select key.Binding
	Cancel key.Binding
}

// NewProfileModel creates a new profile switcher view
func NewProfileModel(styles ProfileStyles) ProfileModel {
	// Load profiles
	profiles, err := config.ListProfiles()

	// Find current cursor position (active profile)
	cursor := 0
	for i, profile := range profiles {
		if profile.Active {
			cursor = i
			break
		}
	}

	return ProfileModel{
		profiles:  profiles,
		cursor:    cursor,
		selected:  false,
		cancelled: false,
		err:       err,
		styles:    styles,
		keys: ProfileKeyMap{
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
				key.WithHelp("enter", "switch profile"),
			),
			Cancel: key.NewBinding(
				key.WithKeys("esc"),
				key.WithHelp("esc", "cancel"),
			),
		},
	}
}

// Update handles messages for the profile view
func (m ProfileModel) Update(msg tea.Msg) (ProfileModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Cancel):
			m.cancelled = true
			return m, nil

		case key.Matches(msg, m.keys.Select):
			if len(m.profiles) > 0 {
				m.selected = true
			}
			return m, nil

		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}

		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.profiles)-1 {
				m.cursor++
			}
		}
	}

	return m, nil
}

// View renders the profile switcher view
func (m ProfileModel) View() string {
	// Title
	title := m.styles.Title.Render("👤 Switch Profile")

	// Error state
	if m.err != nil {
		errorMsg := m.styles.Error.Render(fmt.Sprintf("Error loading profiles: %v", m.err))
		help := m.styles.Subtle.Render("Press ESC to go back")
		content := lipgloss.JoinVertical(lipgloss.Left, title, "", errorMsg, "", help)
		return m.styles.Dialog.Render(content)
	}

	// No profiles
	if len(m.profiles) == 0 {
		noProfiles := m.styles.Subtle.Render("No profiles found")
		help := m.styles.Subtle.Render("Press ESC to go back")
		content := lipgloss.JoinVertical(lipgloss.Left, title, "", noProfiles, "", help)
		return m.styles.Dialog.Render(content)
	}

	// Profile list
	items := []string{}
	for i, profile := range m.profiles {
		items = append(items, m.renderProfileItem(i, profile))
	}

	profileList := strings.Join(items, "\n")

	// Warning
	warning := m.styles.Warning.Render(
		"⚠️  Switching profiles will reload the application.\n" +
		"You'll need to restart with CLAUDE_CONFIG_DIR set to switch.")

	// Help
	help := m.styles.Subtle.Render("↑/↓ to navigate • Enter to view • ESC to cancel")

	// Combine all parts
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		profileList,
		"",
		warning,
		"",
		help,
	)

	return m.styles.Dialog.Render(content)
}

// renderProfileItem renders a single profile item
func (m ProfileModel) renderProfileItem(index int, profile config.Profile) string {
	// Profile name
	name := m.styles.ProfileName.Render(profile.Name)

	// Profile path (shortened for display)
	path := profile.Path
	if len(path) > 40 {
		path = "..." + path[len(path)-37:]
	}
	pathText := m.styles.ProfilePath.Render(path)

	// Active badge
	badge := ""
	if profile.Active {
		badge = m.styles.ActiveBadge.Render(" [ACTIVE]")
	}

	// Build item text
	line := fmt.Sprintf("%s%s\n  %s", name, badge, pathText)

	// Add cursor
	if index == m.cursor {
		line = "▶ " + line
		if profile.Active {
			return m.styles.ItemActive.Render(line)
		}
		return m.styles.ItemSelected.Render(line)
	}

	line = "  " + line
	return m.styles.Item.Render(line)
}

// IsSelected returns true if user selected a profile
func (m ProfileModel) IsSelected() bool {
	return m.selected
}

// IsCancelled returns true if user cancelled
func (m ProfileModel) IsCancelled() bool {
	return m.cancelled
}

// GetSelectedProfile returns the currently selected profile
func (m ProfileModel) GetSelectedProfile() *config.Profile {
	if len(m.profiles) == 0 || m.cursor >= len(m.profiles) {
		return nil
	}
	return &m.profiles[m.cursor]
}
