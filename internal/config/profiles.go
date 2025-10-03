package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Profile represents a Claude Code configuration profile
type Profile struct {
	Name   string // e.g., "default", "glm", "staging"
	Path   string // e.g., "~/.claude", "~/.claude-glm"
	Active bool   // Is this the currently active profile?
}

// ListProfiles discovers all available profiles by finding ~/.claude* directories
func ListProfiles() ([]Profile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	// Get current active profile path
	currentConfigDir, err := GetConfigDir()
	if err != nil {
		return nil, err
	}

	// Find all .claude* directories
	pattern := filepath.Join(home, ".claude*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to glob for profiles: %w", err)
	}

	var profiles []Profile
	for _, path := range matches {
		// Check if it's a directory
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			continue
		}

		// Extract profile name from path
		name := extractProfileName(path)
		if name == "" {
			continue
		}

		// Check if this is the active profile
		active := (path == currentConfigDir)

		profiles = append(profiles, Profile{
			Name:   name,
			Path:   path,
			Active: active,
		})
	}

	// If no profiles found, create default profile entry
	if len(profiles) == 0 {
		defaultPath := filepath.Join(home, ".claude")
		profiles = append(profiles, Profile{
			Name:   "default",
			Path:   defaultPath,
			Active: true,
		})
	}

	return profiles, nil
}

// GetActiveProfile returns the currently active profile
func GetActiveProfile() (*Profile, error) {
	profiles, err := ListProfiles()
	if err != nil {
		return nil, err
	}

	for _, profile := range profiles {
		if profile.Active {
			return &profile, nil
		}
	}

	// Should never happen, but return default as fallback
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	return &Profile{
		Name:   "default",
		Path:   filepath.Join(home, ".claude"),
		Active: true,
	}, nil
}

// GetProfileByName returns a profile by its name
func GetProfileByName(name string) (*Profile, error) {
	profiles, err := ListProfiles()
	if err != nil {
		return nil, err
	}

	for _, profile := range profiles {
		if profile.Name == name {
			return &profile, nil
		}
	}

	return nil, fmt.Errorf("profile not found: %s", name)
}

// extractProfileName extracts the profile name from a path
// Examples:
//   - ~/.claude -> "default"
//   - ~/.claude-glm -> "glm"
//   - ~/.claude-staging -> "staging"
func extractProfileName(path string) string {
	base := filepath.Base(path)

	// Handle .claude directory (default profile)
	if base == ".claude" {
		return "default"
	}

	// Handle .claude-* directories
	if strings.HasPrefix(base, ".claude-") {
		name := strings.TrimPrefix(base, ".claude-")
		if name != "" {
			return name
		}
	}

	return ""
}

// ProfileExists checks if a profile exists
func ProfileExists(name string) bool {
	profiles, err := ListProfiles()
	if err != nil {
		return false
	}

	for _, profile := range profiles {
		if profile.Name == name {
			return true
		}
	}

	return false
}

// CreateProfile creates a new profile directory
func CreateProfile(name string) (*Profile, error) {
	if name == "" {
		return nil, fmt.Errorf("profile name cannot be empty")
	}

	// Check if profile already exists
	if ProfileExists(name) {
		return nil, fmt.Errorf("profile already exists: %s", name)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	// Construct profile path
	var profilePath string
	if name == "default" {
		profilePath = filepath.Join(home, ".claude")
	} else {
		profilePath = filepath.Join(home, fmt.Sprintf(".claude-%s", name))
	}

	// Create profile directory
	if err := os.MkdirAll(profilePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create profile directory: %w", err)
	}

	// Create empty settings.local.json with default structure
	configPath := filepath.Join(profilePath, "settings.local.json")
	defaultConfig := &Config{
		EnabledMcpServers: []string{},
	}

	// Use a temporary config dir to write the initial config
	originalConfigDir := os.Getenv("CLAUDE_CONFIG_DIR")
	os.Setenv("CLAUDE_CONFIG_DIR", profilePath)
	defer func() {
		if originalConfigDir == "" {
			os.Unsetenv("CLAUDE_CONFIG_DIR")
		} else {
			os.Setenv("CLAUDE_CONFIG_DIR", originalConfigDir)
		}
	}()

	if err := WriteConfig(defaultConfig); err != nil {
		return nil, fmt.Errorf("failed to create initial config: %w", err)
	}

	return &Profile{
		Name:   name,
		Path:   profilePath,
		Active: false,
	}, nil
}
