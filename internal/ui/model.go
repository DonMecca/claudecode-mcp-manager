package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/donmecca/claudecode-mcp-manager/internal/config"
	"github.com/donmecca/claudecode-mcp-manager/internal/mcp"
	"github.com/donmecca/claudecode-mcp-manager/internal/sync"
	"github.com/donmecca/claudecode-mcp-manager/internal/ui/components"
	"github.com/donmecca/claudecode-mcp-manager/internal/ui/views"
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
	profile           *config.Profile
	profiles          []config.Profile
	switchProfile     bool   // Flag to indicate profile switch requested
	switchProfileName string // Profile name to switch to
	projectPath       string // Active project path for project-scoped MCPs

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

	// View models
	deleteView  views.DeleteModel
	addView     views.AddModel
	restoreView views.RestoreModel
	profileView views.ProfileModel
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

	// List all MCP servers and determine current project path
	servers, projectPath, err := mcp.ListServers()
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
		// Include Sync in Advanced to show in help menu
		{"Advanced", []key.Binding{keys.Restore, keys.Profiles, keys.Refresh, keys.Sync}},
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
		mode:        ViewList,
		servers:     servers,
		cursor:      0,
		profile:     profile,
		profiles:    profiles,
		projectPath: projectPath,
		keys:        keys,
		statusBar:   statusBar,
		help:        help,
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
		// Handle view-specific updates first
		switch m.mode {
		case ViewDelete:
			return m.updateDeleteView(msg)
		case ViewAdd:
			return m.updateAddView(msg)
		case ViewRestore:
			return m.updateRestoreView(msg)
		case ViewProfiles:
			return m.updateProfileView(msg)
		}
		return m.handleKeyPress(msg)

	case errorMsg:
		m.err = msg.err
		return m, nil

	case successMsg:
		m.message = msg.message
		m.messageTimer = 3 // Show for 3 seconds
		return m, nil

	case syncCompletedMsg:
		// Sync completed with changes, refresh server list
		m.message = fmt.Sprintf("Sync completed: %s", msg.result.Message)
		m.messageTimer = 5 // Show longer for sync results
		return m.refreshServers()

	case serversRefreshedMsg:
		// Server list has been refreshed with new data
		m.servers = msg.servers
		if msg.projectPath != "" {
			m.projectPath = msg.projectPath
		}
		// Keep cursor in bounds
		if m.cursor >= len(m.servers) {
			m.cursor = len(m.servers) - 1
		}
		if m.cursor < 0 {
			m.cursor = 0
		}
		return m, nil

	case scopeChangedMsg:
		m.servers = msg.servers
		if msg.projectPath != "" {
			m.projectPath = msg.projectPath
		}
		if idx := m.findServerIndex(msg.selected); idx >= 0 {
			m.cursor = idx
		}
		m.message = msg.message
		m.messageTimer = 4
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
		// Initialize add view
		s := GetStyles()
		m.addView = views.NewAddModel(views.AddStyles{
			Dialog:       s.Dialog,
			Title:        s.DialogTitle,
			Label:        s.ServerName,
			Input:        s.Subtle,
			InputFocused: s.StatusEnabled,
			Button:       s.DialogButton,
			ButtonActive: s.StatusEnabled,
			Error:        s.Error,
			Subtle:       s.Subtle,
		})
		m.mode = ViewAdd
		return m, nil

	case key.Matches(msg, m.keys.Delete):
		if len(m.servers) > 0 {
			m.selectedName = m.servers[m.cursor].Name
			// Initialize delete view
			s := GetStyles()
			m.deleteView = views.NewDeleteModel(m.selectedName, views.DeleteStyles{
				Dialog:     s.Dialog,
				Title:      s.DialogTitle,
				ServerName: s.ServerName,
				Warning:    s.Subtle,
				Button:     s.DialogButton,
				ButtonYes:  s.Error,
				ButtonNo:   s.StatusEnabled,
				Subtle:     s.Subtle,
			})
			m.mode = ViewDelete
		}
		return m, nil

	case key.Matches(msg, m.keys.Restore):
		// Initialize restore view
		s := GetStyles()
		m.restoreView = views.NewRestoreModel(views.RestoreStyles{
			Dialog:       s.Dialog,
			Title:        s.DialogTitle,
			Item:         s.ListItem,
			ItemSelected: s.ListItemSelected,
			Timestamp:    s.ServerName,
			Size:         s.Subtle,
			Warning:      s.Subtle,
			Subtle:       s.Subtle,
			Error:        s.Error,
		})
		m.mode = ViewRestore
		return m, nil

	case key.Matches(msg, m.keys.Profiles):
		// Initialize profile view
		s := GetStyles()
		m.profileView = views.NewProfileModel(views.ProfileStyles{
			Dialog:       s.Dialog,
			Title:        s.DialogTitle,
			Item:         s.ListItem,
			ItemSelected: s.ListItemSelected,
			ItemActive:   s.StatusEnabled,
			ProfileName:  s.ServerName,
			ProfilePath:  s.ServerCommand,
			ActiveBadge:  s.StatusConnected,
			Warning:      s.Subtle,
			Subtle:       s.Subtle,
			Error:        s.Error,
		})
		m.mode = ViewProfiles
		return m, nil

	case key.Matches(msg, m.keys.Refresh):
		return m.refreshServers()

	case key.Matches(msg, m.keys.Sync):
		return m.syncConfigurations()

	case key.Matches(msg, m.keys.ScopeGlobal):
		return m.makeServerGlobal()

	case key.Matches(msg, m.keys.ScopeProject):
		return m.makeServerProjectLocal()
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

	// Perform automatic sync after toggle
	return m, func() tea.Msg {
		// Try auto-sync but don't fail if it doesn't work
		if syncErr := sync.AutoSync(); syncErr != nil {
			// Just log it and continue
			fmt.Printf("Warning: Auto sync failed: %v\n", syncErr)
		}

		// Refresh server list
		servers, projectPath, refreshErr := mcp.ListServers()
		if refreshErr != nil {
			return errorMsg{refreshErr}
		}

		return serversRefreshedMsg{servers: servers, projectPath: projectPath}
	}
}

// makeServerGlobal moves the selected server into global scope
func (m Model) makeServerGlobal() (tea.Model, tea.Cmd) {
	if len(m.servers) == 0 {
		return m, nil
	}

	server := m.servers[m.cursor]
	if server.Scope == mcp.ScopeGlobal {
		m.message = fmt.Sprintf("%s is already global", server.Name)
		m.messageTimer = 3
		return m, nil
	}

	return m, func() tea.Msg {
		if err := mcp.MakeServerGlobal(server.Name); err != nil {
			return errorMsg{err}
		}

		servers, projectPath, err := mcp.ListServers()
		if err != nil {
			return errorMsg{err}
		}

		msg := fmt.Sprintf("%s moved to global scope", server.Name)
		return scopeChangedMsg{
			servers:     servers,
			projectPath: projectPath,
			selected:    server.Name,
			message:     msg,
		}
	}
}

// makeServerProjectLocal moves the selected server into the current project scope
func (m Model) makeServerProjectLocal() (tea.Model, tea.Cmd) {
	if len(m.servers) == 0 {
		return m, nil
	}

	server := m.servers[m.cursor]
	if server.Scope == mcp.ScopeProject {
		m.message = fmt.Sprintf("%s is already project-local", server.Name)
		m.messageTimer = 3
		return m, nil
	}

	projectName := m.projectDisplayName()
	return m, func() tea.Msg {
		if err := mcp.MakeServerProjectLocal(server.Name); err != nil {
			return errorMsg{err}
		}

		servers, projectPath, err := mcp.ListServers()
		if err != nil {
			return errorMsg{err}
		}

		msg := fmt.Sprintf("%s limited to project %s", server.Name, projectName)
		return scopeChangedMsg{
			servers:     servers,
			projectPath: projectPath,
			selected:    server.Name,
			message:     msg,
		}
	}
}

// refreshServers reloads the server list from the system
func (m Model) refreshServers() (tea.Model, tea.Cmd) {
	servers, projectPath, err := mcp.ListServers()
	if err != nil {
		return m, func() tea.Msg {
			return errorMsg{err}
		}
	}

	m.servers = servers
	m.projectPath = projectPath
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

// updateDeleteView handles updates for the delete confirmation view
func (m Model) updateDeleteView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.deleteView, cmd = m.deleteView.Update(msg)

	// Check if user confirmed deletion
	if m.deleteView.IsConfirmed() {
		// Delete the server
		err := mcp.RemoveServer(m.selectedName)
		if err != nil {
			m.err = err
			m.mode = ViewList
			return m, nil
		}

		// Perform auto-sync after deleting server
		m.mode = ViewList
		return m, func() tea.Msg {
			// Try auto-sync but don't fail if it doesn't work
			if syncErr := sync.AutoSync(); syncErr != nil {
				// Just log it and continue
				fmt.Printf("Warning: Auto sync failed: %v\n", syncErr)
			}

			// Refresh server list
			servers, projectPath, refreshErr := mcp.ListServers()
			if refreshErr != nil {
				return errorMsg{refreshErr}
			}

			return serversRefreshedMsg{servers: servers, projectPath: projectPath}
		}
	}

	// Check if user cancelled
	if m.deleteView.IsCancelled() {
		m.mode = ViewList
		return m, nil
	}

	return m, cmd
}

// updateAddView handles updates for the add server form view
func (m Model) updateAddView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.addView, cmd = m.addView.Update(msg)

	// Check if user submitted the form
	if m.addView.IsSubmitted() {
		// Add the server
		name := m.addView.GetName()
		command := m.addView.GetCommand()
		args := m.addView.GetArgs()

		err := mcp.AddServer(name, command, args)
		if err != nil {
			m.err = err
			m.mode = ViewList
			return m, nil
		}

		// Perform auto-sync after adding server
		m.mode = ViewList
		return m, func() tea.Msg {
			// Try auto-sync but don't fail if it doesn't work
			if syncErr := sync.AutoSync(); syncErr != nil {
				// Just log it and continue
				fmt.Printf("Warning: Auto sync failed: %v\n", syncErr)
			}

			// Refresh server list
			servers, projectPath, refreshErr := mcp.ListServers()
			if refreshErr != nil {
				return errorMsg{refreshErr}
			}

			return serversRefreshedMsg{servers: servers, projectPath: projectPath}
		}
	}

	// Check if user cancelled
	if m.addView.IsCancelled() {
		m.mode = ViewList
		return m, nil
	}

	return m, cmd
}

// updateRestoreView handles updates for the backup restore view
func (m Model) updateRestoreView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.restoreView, cmd = m.restoreView.Update(msg)

	// Check if user confirmed restore
	if m.restoreView.IsConfirmed() {
		backup := m.restoreView.GetSelectedBackup()
		if backup != nil {
			// Restore the backup
			err := config.RestoreBackup(backup.Path)
			if err != nil {
				m.err = err
				m.mode = ViewList
				return m, nil
			}

			// Refresh server list
			m.mode = ViewList
			m.message = "Backup restored successfully"
			m.messageTimer = 3
			return m.refreshServers()
		}
	}

	// Check if user cancelled
	if m.restoreView.IsCancelled() {
		m.mode = ViewList
		return m, nil
	}

	return m, cmd
}

// updateProfileView handles updates for the profile switcher view
func (m Model) updateProfileView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.profileView, cmd = m.profileView.Update(msg)

	// Check if user selected a profile
	if m.profileView.IsSelected() {
		profile := m.profileView.GetSelectedProfile()
		if profile != nil {
			// Set profile switch flags and quit
			m.switchProfile = true
			m.switchProfileName = profile.Name
			return m, tea.Quit
		}
	}

	// Check if user cancelled
	if m.profileView.IsCancelled() {
		m.mode = ViewList
		return m, nil
	}

	return m, cmd
}

// errorMsg is sent when an error occurs
type errorMsg struct {
	err error
}

// successMsg is sent when an operation succeeds
type successMsg struct {
	message string
}

// syncCompletedMsg is sent when sync operation completes with changes
type syncCompletedMsg struct {
	result *sync.SyncResult
}

// serversRefreshedMsg is sent when server list is refreshed with new data
type serversRefreshedMsg struct {
	servers     mcp.ServerList
	projectPath string
}

// scopeChangedMsg is sent when an MCP server changes scope
type scopeChangedMsg struct {
	servers     mcp.ServerList
	projectPath string
	selected    string
	message     string
}

// findServerIndex returns the index of the server with the given name
func (m Model) findServerIndex(name string) int {
	for i, server := range m.servers {
		if server.Name == name {
			return i
		}
	}
	return -1
}

func (m Model) projectDisplayName() string {
	if m.projectPath == "" {
		return "current project"
	}
	base := filepath.Base(m.projectPath)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return m.projectPath
	}
	return base
}

func (m Model) formattedProjectPath() string {
	if m.projectPath == "" {
		return ""
	}
	path := m.projectPath
	if home, err := os.UserHomeDir(); err == nil {
		if strings.HasPrefix(path, home) {
			path = "~" + strings.TrimPrefix(path, home)
		}
	}
	return path
}

func (m Model) projectHeaderLine() string {
	if m.projectPath == "" {
		return "Project scope: none (showing global MCPs only)"
	}
	display := m.projectDisplayName()
	full := m.formattedProjectPath()
	if full == "" {
		return fmt.Sprintf("Project scope: %s", display)
	}
	return fmt.Sprintf("Project scope: %s (%s)", display, full)
}

func (m Model) scopeHeader(scope mcp.Scope) string {
	switch scope {
	case mcp.ScopeGlobal:
		return "Global MCP servers (all projects)"
	case mcp.ScopeProject:
		return fmt.Sprintf("Project MCP servers (%s)", m.projectDisplayName())
	case mcp.ScopeDisabled:
		return "Disabled MCP servers"
	default:
		return string(scope)
	}
}

// syncConfigurations performs sync between snapshot and active config
func (m Model) syncConfigurations() (tea.Model, tea.Cmd) {
	return m, func() tea.Msg {
		result, err := sync.SyncFromSnapshotToActive()
		if err != nil {
			return errorMsg{fmt.Errorf("sync failed: %w", err)}
		}

		if result.Synced {
			return successMsg{result.Message}
		}

		// If sync made changes, refresh the server list
		return syncCompletedMsg{result: result}
	}
}

// ShouldSwitchProfile returns true if a profile switch was requested
func (m Model) ShouldSwitchProfile() bool {
	return m.switchProfile
}

// GetSwitchProfileName returns the name of the profile to switch to
func (m Model) GetSwitchProfileName() string {
	return m.switchProfileName
}
