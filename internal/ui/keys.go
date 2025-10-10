package ui

import (
	"github.com/charmbracelet/bubbles/key"
)

// KeyMap defines all keyboard shortcuts
type KeyMap struct {
	// Navigation
	Up   key.Binding
	Down key.Binding

	// Actions
	Toggle       key.Binding
	Add          key.Binding
	Delete       key.Binding
	Restore      key.Binding
	Profiles     key.Binding
	Refresh      key.Binding
	Sync         key.Binding
	ScopeGlobal  key.Binding
	ScopeProject key.Binding

	// Global
	Help key.Binding
	Quit key.Binding
	Back key.Binding
}

// DefaultKeyMap returns the default key bindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		// Navigation
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "move down"),
		),

		// Actions
		Toggle: key.NewBinding(
			key.WithKeys(" ", "enter"),
			key.WithHelp("space/enter", "toggle server"),
		),
		Add: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add new server"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d", "x"),
			key.WithHelp("d/x", "delete server"),
		),
		Restore: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "restore from backup"),
		),
		Profiles: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "switch profile"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "refresh list"),
		),
		Sync: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "sync configurations"),
		),
		ScopeGlobal: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "make global"),
		),
		ScopeProject: key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", "make project local"),
		),

		// Global
		Help: key.NewBinding(
			key.WithKeys("?", "h"),
			key.WithHelp("?/h", "toggle help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "go back"),
		),
	}
}

// ShortHelp returns a quick help text for the status bar
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Up,
		k.Down,
		k.Toggle,
		k.Add,
		k.Delete,
		k.Sync,
		k.Help,
		k.Quit,
	}
}

// FullHelp returns the full help text
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		// Navigation
		{k.Up, k.Down},
		// Actions
		{k.Toggle, k.Add, k.Delete},
		// Advanced
		{k.Restore, k.Profiles, k.Refresh, k.Sync, k.ScopeGlobal, k.ScopeProject},
		// Global
		{k.Help, k.Back, k.Quit},
	}
}
