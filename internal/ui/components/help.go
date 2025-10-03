package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

// HelpStyles defines styles for the help screen
type HelpStyles struct {
	Title  lipgloss.Style
	Border lipgloss.Style
	Key    lipgloss.Style
	Desc   lipgloss.Style
	Name   lipgloss.Style
	Subtle lipgloss.Style
}

// HelpSection represents a section of help items
type HelpSection struct {
	Title string
	Keys  []key.Binding
}

// Help renders the help screen with keyboard shortcuts
type Help struct {
	styles   HelpStyles
	sections []HelpSection
}

// NewHelp creates a new Help component
func NewHelp(styles HelpStyles, sections []HelpSection) *Help {
	return &Help{
		styles:   styles,
		sections: sections,
	}
}

// Render generates the help screen display
func (h *Help) Render() string {
	s := strings.Builder{}

	// Title
	title := h.styles.Title.Render("Keyboard Shortcuts")
	s.WriteString(title)
	s.WriteString("\n\n")

	// Sections
	for _, section := range h.sections {
		s.WriteString(h.renderSection(section))
		s.WriteString("\n")
	}

	// Footer
	s.WriteString(h.styles.Subtle.Render("Press any key to return"))
	s.WriteString("\n")

	return h.styles.Border.Render(s.String())
}

// renderSection formats a single help section
func (h *Help) renderSection(section HelpSection) string {
	s := strings.Builder{}

	// Section title
	s.WriteString(h.styles.Name.Render(section.Title))
	s.WriteString("\n")

	// Key bindings
	for _, kb := range section.Keys {
		keyStr := h.styles.Key.Render(fmt.Sprintf("  %-15s", kb.Help().Key))
		descStr := h.styles.Desc.Render(kb.Help().Desc)
		s.WriteString(keyStr)
		s.WriteString(" ")
		s.WriteString(descStr)
		s.WriteString("\n")
	}

	return s.String()
}

// CreateDefaultSections creates the standard help sections
func CreateDefaultSections(keys interface{}) []HelpSection {
	// Type assertion to get the KeyMap
	// This is a bit of a workaround since we can't import ui.KeyMap here
	// In practice, any struct with the right methods will work
	type keyGetter interface {
		GetNavigationKeys() []key.Binding
		GetActionKeys() []key.Binding
		GetAdvancedKeys() []key.Binding
		GetGlobalKeys() []key.Binding
	}

	// For now, we'll just use a generic approach
	// The actual sections will be created in the UI package
	return nil
}
