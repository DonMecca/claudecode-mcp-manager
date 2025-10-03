package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// AddModel represents the add server form state
type AddModel struct {
	inputs      []textinput.Model
	focusIndex  int
	submitted   bool
	cancelled   bool
	styles      AddStyles
	keys        AddKeyMap
	err         string
}

// Field indices
const (
	nameField = iota
	commandField
	argsField
	numFields
)

// AddStyles defines styles for the add form
type AddStyles struct {
	Dialog      lipgloss.Style
	Title       lipgloss.Style
	Label       lipgloss.Style
	Input       lipgloss.Style
	InputFocused lipgloss.Style
	Button      lipgloss.Style
	ButtonActive lipgloss.Style
	Error       lipgloss.Style
	Subtle      lipgloss.Style
}

// AddKeyMap defines key bindings for the add form
type AddKeyMap struct {
	Next   key.Binding
	Prev   key.Binding
	Submit key.Binding
	Cancel key.Binding
}

// NewAddModel creates a new add server form
func NewAddModel(styles AddStyles) AddModel {
	// Create text inputs
	inputs := make([]textinput.Model, numFields)

	// Name input
	inputs[nameField] = textinput.New()
	inputs[nameField].Placeholder = "e.g., my-custom-mcp"
	inputs[nameField].Focus()
	inputs[nameField].CharLimit = 50
	inputs[nameField].Width = 40

	// Command input
	inputs[commandField] = textinput.New()
	inputs[commandField].Placeholder = "e.g., npx, node, python"
	inputs[commandField].CharLimit = 100
	inputs[commandField].Width = 40

	// Args input
	inputs[argsField] = textinput.New()
	inputs[argsField].Placeholder = "e.g., -y @org/package or /path/to/script.js"
	inputs[argsField].CharLimit = 200
	inputs[argsField].Width = 40

	return AddModel{
		inputs:     inputs,
		focusIndex: 0,
		submitted:  false,
		cancelled:  false,
		styles:     styles,
		keys: AddKeyMap{
			Next: key.NewBinding(
				key.WithKeys("tab", "down"),
				key.WithHelp("tab/↓", "next field"),
			),
			Prev: key.NewBinding(
				key.WithKeys("shift+tab", "up"),
				key.WithHelp("shift+tab/↑", "previous field"),
			),
			Submit: key.NewBinding(
				key.WithKeys("enter"),
				key.WithHelp("enter", "submit"),
			),
			Cancel: key.NewBinding(
				key.WithKeys("esc"),
				key.WithHelp("esc", "cancel"),
			),
		},
	}
}

// Update handles messages for the add form
func (m AddModel) Update(msg tea.Msg) (AddModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Cancel):
			m.cancelled = true
			return m, nil

		case key.Matches(msg, m.keys.Submit):
			// Validate inputs
			if err := m.validate(); err != nil {
				m.err = err.Error()
				return m, nil
			}
			m.submitted = true
			return m, nil

		case key.Matches(msg, m.keys.Next):
			m.nextField()
			return m, nil

		case key.Matches(msg, m.keys.Prev):
			m.prevField()
			return m, nil
		}
	}

	// Update the focused input
	var cmd tea.Cmd
	m.inputs[m.focusIndex], cmd = m.inputs[m.focusIndex].Update(msg)
	return m, cmd
}

// View renders the add server form
func (m AddModel) View() string {
	// Title
	title := m.styles.Title.Render("Add New MCP Server")

	// Fields
	fields := []string{title, ""}

	// Name field
	nameLabel := m.styles.Label.Render("Server Name:")
	nameInput := m.renderInput(nameField)
	fields = append(fields, nameLabel, nameInput)

	// Command field
	commandLabel := m.styles.Label.Render("Command:")
	commandInput := m.renderInput(commandField)
	fields = append(fields, "", commandLabel, commandInput)

	// Args field
	argsLabel := m.styles.Label.Render("Arguments (optional):")
	argsInput := m.renderInput(argsField)
	fields = append(fields, "", argsLabel, argsInput)

	// Error message
	if m.err != "" {
		fields = append(fields, "", m.styles.Error.Render("❌ "+m.err))
	}

	// Help text
	help := m.styles.Subtle.Render("Tab to navigate • Enter to submit • ESC to cancel")
	fields = append(fields, "", help)

	// Combine all parts
	content := lipgloss.JoinVertical(lipgloss.Left, fields...)

	return m.styles.Dialog.Render(content)
}

// renderInput renders a text input with appropriate styling
func (m AddModel) renderInput(index int) string {
	input := m.inputs[index].View()

	if index == m.focusIndex {
		return m.styles.InputFocused.Render(input)
	}
	return m.styles.Input.Render(input)
}

// nextField moves focus to the next field
func (m *AddModel) nextField() {
	m.inputs[m.focusIndex].Blur()
	m.focusIndex = (m.focusIndex + 1) % numFields
	m.inputs[m.focusIndex].Focus()
	m.err = "" // Clear error when navigating
}

// prevField moves focus to the previous field
func (m *AddModel) prevField() {
	m.inputs[m.focusIndex].Blur()
	m.focusIndex--
	if m.focusIndex < 0 {
		m.focusIndex = numFields - 1
	}
	m.inputs[m.focusIndex].Focus()
	m.err = "" // Clear error when navigating
}

// validate checks if the form inputs are valid
func (m AddModel) validate() error {
	name := strings.TrimSpace(m.inputs[nameField].Value())
	command := strings.TrimSpace(m.inputs[commandField].Value())

	if name == "" {
		return fmt.Errorf("server name is required")
	}

	if command == "" {
		return fmt.Errorf("command is required")
	}

	// Check for invalid characters in name
	if strings.ContainsAny(name, " /\\:*?\"<>|") {
		return fmt.Errorf("server name contains invalid characters")
	}

	return nil
}

// IsSubmitted returns true if the form was submitted
func (m AddModel) IsSubmitted() bool {
	return m.submitted
}

// IsCancelled returns true if the form was cancelled
func (m AddModel) IsCancelled() bool {
	return m.cancelled
}

// GetName returns the server name input value
func (m AddModel) GetName() string {
	return strings.TrimSpace(m.inputs[nameField].Value())
}

// GetCommand returns the command input value
func (m AddModel) GetCommand() string {
	return strings.TrimSpace(m.inputs[commandField].Value())
}

// GetArgs returns the arguments input value as a slice
func (m AddModel) GetArgs() []string {
	argsStr := strings.TrimSpace(m.inputs[argsField].Value())
	if argsStr == "" {
		return nil
	}

	// Split args by spaces, respecting quotes
	return strings.Fields(argsStr)
}
