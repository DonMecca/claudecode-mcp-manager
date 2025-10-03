package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jamalosman/claudecode-mcp-manager/internal/config"
	"github.com/jamalosman/claudecode-mcp-manager/internal/mcp"
	"github.com/jamalosman/claudecode-mcp-manager/internal/ui/components"
)

// ViewMode represents the current view/screen in the TUI
type ViewMode int

const (
	ViewList ViewMode = iota
	ViewAdd
	ViewDelete
	ViewRestore
	ViewProfiles
	ViewHelp
)

// Model represents the main application state
type Model struct {
	// Current view
	mode ViewMode

	// Server list state
	servers      mcp.ServerList
	cursor       int
	selectedName string

	// Profile state
	profile      *config.Profile
	profiles     []config.Profile

	// UI state
	width        int
	height       int
	ready        bool
	err          error
	message      string
	messageTimer int

	// Key bindings
	keys KeyMap

	// Components
	statusBar *components.StatusBar
	help      *components.Help
}

// New creates a new Model with initial state
func New() (*Model, error) {
	// Get active profile
	profile, err := config.GetActiveProfile()
	if err != nil {
		return nil, fmt.Errorf("failed to get active profile: %w", err)
	}

	// List all profiles
	profiles, err := config.ListProfiles()
	if err != nil {
		return nil, fmt.Errorf("failed to list profiles: %w", err)
	}

	// List all MCP servers
	servers, err := mcp.ListServers()
	if err != nil {
		return nil, fmt.Errorf("failed to list servers: %w", err)
	}

	// Get styles
	s := GetStyles()

	// Create components
	statusBar := components.NewStatusBar(components.StatusBarStyles{
		Base:  s.StatusBar,
		Key:   s.StatusBarKey,
		Value: s.StatusBarValue,
	})

	// Create help sections
	keys := DefaultKeyMap()
	helpSections := []components.HelpSection{
		{"Navigation", []key.Binding{keys.Up, keys.Down}},
		{"Actions", []key.Binding{keys.Toggle, keys.Add, keys.Delete}},
		{"Advanced", []key.Binding{keys.Restore, keys.Profiles, keys.Refresh}},
		{"Global", []key.Binding{keys.Help, keys.Back, keys.Quit}},
	}

	help := components.NewHelp(components.HelpStyles{
		Title:  s.Title,
		Border: s.Border,
		Key:    s.HelpKey,
		Desc:   s.HelpDesc,
		Name:   s.ServerName,
		Subtle: s.Subtle,
	}, helpSections)

	return &Model{
		mode:      ViewList,
		servers:   servers,
		cursor:    0,
		profile:   profile,
		profiles:  profiles,
		keys:      keys,
		statusBar: statusBar,
		help:      help,
	}, nil
}

// Init is called when the program starts
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles incoming messages and updates the model state
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case errorMsg:
		m.err = msg.err
		return m, nil

	case successMsg:
		m.message = msg.message
		m.messageTimer = 3 // Show for 3 seconds
		return m, nil
	}

	return m, nil
}

// handleKeyPress processes keyboard input
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys (work in any view)
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keys.Help):
		m.mode = ViewHelp
		return m, nil

	case key.Matches(msg, m.keys.Back):
		if m.mode != ViewList {
			m.mode = ViewList
			return m, nil
		}
	}

	// View-specific keys
	switch m.mode {
	case ViewList:
		return m.handleListKeys(msg)
	case ViewHelp:
		return m.handleHelpKeys(msg)
	// Add other views as we implement them
	}

	return m, nil
}

// handleListKeys handles keyboard input in the main list view
func (m Model) handleListKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		if m.cursor > 0 {
			m.cursor--
		}

	case key.Matches(msg, m.keys.Down):
		if m.cursor < len(m.servers)-1 {
			m.cursor++
		}

	case key.Matches(msg, m.keys.Toggle):
		return m.toggleCurrentServer()

	case key.Matches(msg, m.keys.Add):
		m.mode = ViewAdd
		return m, nil

	case key.Matches(msg, m.keys.Delete):
		if len(m.servers) > 0 {
			m.selectedName = m.servers[m.cursor].Name
			m.mode = ViewDelete
		}
		return m, nil

	case key.Matches(msg, m.keys.Restore):
		m.mode = ViewRestore
		return m, nil

	case key.Matches(msg, m.keys.Profiles):
		m.mode = ViewProfiles
		return m, nil

	case key.Matches(msg, m.keys.Refresh):
		return m.refreshServers()
	}

	return m, nil
}

// handleHelpKeys handles keyboard input in the help view
func (m Model) handleHelpKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Any key press exits help
	m.mode = ViewList
	return m, nil
}

// toggleCurrentServer toggles the enabled state of the currently selected server
func (m Model) toggleCurrentServer() (tea.Model, tea.Cmd) {
	if len(m.servers) == 0 {
		return m, nil
	}

	server := m.servers[m.cursor]
	err := mcp.ToggleServer(server.Name)
	if err != nil {
		return m, func() tea.Msg {
			return errorMsg{err}
		}
	}

	// Refresh server list
	return m.refreshServers()
}

// refreshServers reloads the server list from the system
func (m Model) refreshServers() (tea.Model, tea.Cmd) {
	servers, err := mcp.ListServers()
	if err != nil {
		return m, func() tea.Msg {
			return errorMsg{err}
		}
	}

	m.servers = servers
	// Keep cursor in bounds
	if m.cursor >= len(m.servers) {
		m.cursor = len(m.servers) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}

	return m, func() tea.Msg {
		return successMsg{"Server list refreshed"}
	}
}

// errorMsg is sent when an error occurs
type errorMsg struct {
	err error
}

// successMsg is sent when an operation succeeds
type successMsg struct {
	message string
}
