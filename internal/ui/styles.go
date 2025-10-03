package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	// Primary colors
	colorPrimary   = lipgloss.Color("#7C3AED") // Purple
	colorSecondary = lipgloss.Color("#10B981") // Green
	colorDanger    = lipgloss.Color("#EF4444") // Red
	colorWarning   = lipgloss.Color("#F59E0B") // Amber
	colorInfo      = lipgloss.Color("#3B82F6") // Blue

	// Status colors
	colorConnected    = lipgloss.Color("#10B981") // Green
	colorDisconnected = lipgloss.Color("#6B7280") // Gray
	colorError        = lipgloss.Color("#EF4444") // Red
	colorEnabled      = lipgloss.Color("#3B82F6") // Blue

	// UI colors
	colorBorder     = lipgloss.Color("#4B5563") // Gray
	colorTitle      = lipgloss.Color("#F9FAFB") // White
	colorSubtle     = lipgloss.Color("#9CA3AF") // Light gray
	colorHighlight  = lipgloss.Color("#FCD34D") // Yellow
	colorBackground = lipgloss.Color("#1F2937") // Dark gray
)

// Styles contains all the Lip Gloss styles used in the application
type Styles struct {
	// Title and header styles
	Title       lipgloss.Style
	Subtitle    lipgloss.Style
	ProfileName lipgloss.Style

	// List item styles
	ListItem         lipgloss.Style
	ListItemSelected lipgloss.Style
	ServerName       lipgloss.Style
	ServerCommand    lipgloss.Style

	// Status indicator styles
	StatusConnected    lipgloss.Style
	StatusDisconnected lipgloss.Style
	StatusError        lipgloss.Style
	StatusEnabled      lipgloss.Style
	StatusDisabled     lipgloss.Style

	// UI component styles
	StatusBar      lipgloss.Style
	StatusBarKey   lipgloss.Style
	StatusBarValue lipgloss.Style
	HelpKey        lipgloss.Style
	HelpDesc       lipgloss.Style
	Error          lipgloss.Style
	Success        lipgloss.Style
	Border         lipgloss.Style

	// Dialog styles
	Dialog       lipgloss.Style
	DialogTitle  lipgloss.Style
	DialogButton lipgloss.Style

	// Misc
	Cursor lipgloss.Style
	Subtle lipgloss.Style
}

// DefaultStyles returns the default style set
func DefaultStyles() Styles {
	return Styles{
		// Title and header styles
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(colorTitle).
			Background(colorPrimary).
			Padding(0, 1),

		Subtitle: lipgloss.NewStyle().
			Foreground(colorSubtle).
			Italic(true),

		ProfileName: lipgloss.NewStyle().
			Foreground(colorInfo).
			Bold(true),

		// List item styles
		ListItem: lipgloss.NewStyle().
			PaddingLeft(2).
			PaddingRight(2),

		ListItemSelected: lipgloss.NewStyle().
			PaddingLeft(2).
			PaddingRight(2).
			Background(colorPrimary).
			Foreground(colorTitle).
			Bold(true),

		ServerName: lipgloss.NewStyle().
			Foreground(colorTitle).
			Bold(true),

		ServerCommand: lipgloss.NewStyle().
			Foreground(colorSubtle).
			Italic(true),

		// Status indicator styles
		StatusConnected: lipgloss.NewStyle().
			Foreground(colorConnected).
			Bold(true),

		StatusDisconnected: lipgloss.NewStyle().
			Foreground(colorDisconnected),

		StatusError: lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true),

		StatusEnabled: lipgloss.NewStyle().
			Foreground(colorEnabled).
			Bold(true),

		StatusDisabled: lipgloss.NewStyle().
			Foreground(colorSubtle),

		// UI component styles
		StatusBar: lipgloss.NewStyle().
			Foreground(colorSubtle).
			Background(colorBackground).
			Padding(0, 1),

		StatusBarKey: lipgloss.NewStyle().
			Foreground(colorTitle).
			Bold(true),

		StatusBarValue: lipgloss.NewStyle().
			Foreground(colorSubtle),

		HelpKey: lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true),

		HelpDesc: lipgloss.NewStyle().
			Foreground(colorSubtle),

		Error: lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true).
			Padding(0, 1),

		Success: lipgloss.NewStyle().
			Foreground(colorSecondary).
			Bold(true).
			Padding(0, 1),

		Border: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2),

		// Dialog styles
		Dialog: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 2).
			Width(60),

		DialogTitle: lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true).
			Align(lipgloss.Center),

		DialogButton: lipgloss.NewStyle().
			Foreground(colorTitle).
			Background(colorPrimary).
			Padding(0, 2).
			Margin(0, 1),

		// Misc
		Cursor: lipgloss.NewStyle().
			Foreground(colorHighlight).
			Bold(true),

		Subtle: lipgloss.NewStyle().
			Foreground(colorSubtle),
	}
}

// Global styles instance
var styles = DefaultStyles()

// GetStyles returns the global styles instance
func GetStyles() Styles {
	return styles
}
