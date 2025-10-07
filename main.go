package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/donmecca/claudecode-mcp-manager/internal/ui"
)

func main() {
	// Parse command line flags
	profileName := flag.String("profile", "", "Profile to use (e.g., glm, default, work)")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	// Show version if requested
	if *showVersion {
		fmt.Println("mcp-manager v1.0.2")
		os.Exit(0)
	}

	// Set CLAUDE_CONFIG_DIR based on profile flag
	if *profileName != "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("Error getting home directory: %v\n", err)
			os.Exit(1)
		}

		var configDir string
		if *profileName == "default" {
			configDir = filepath.Join(home, ".claude")
		} else {
			configDir = filepath.Join(home, fmt.Sprintf(".claude-%s", *profileName))
		}

		// Check if profile directory exists
		if _, err := os.Stat(configDir); os.IsNotExist(err) {
			fmt.Printf("Error: Profile directory does not exist: %s\n", configDir)
			fmt.Printf("Create it with: mkdir -p %s\n", configDir)
			os.Exit(1)
		}

		// Set environment variable for this session
		os.Setenv("CLAUDE_CONFIG_DIR", configDir)
		fmt.Printf("Using profile: %s (%s)\n\n", *profileName, configDir)
	}

	// Create initial model
	model, err := ui.New()
	if err != nil {
		fmt.Printf("Error initializing application: %v\n", err)
		os.Exit(1)
	}

	// Create Bubble Tea program
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // Use alternate screen buffer
		tea.WithMouseCellMotion(), // Enable mouse support
	)

	// Run the program
	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Error running application: %v\n", err)
		os.Exit(1)
	}

	// Check if we need to restart with a different profile
	if m, ok := finalModel.(ui.Model); ok {
		if m.ShouldSwitchProfile() {
			switchProfile := m.GetSwitchProfileName()
			fmt.Printf("\nSwitching to profile: %s\n", switchProfile)
			fmt.Printf("Command: mcp-manager --profile %s\n\n", switchProfile)

			// Provide instruction for manual restart
			fmt.Printf("Run the above command to switch profiles.\n")
		}
	}
}
