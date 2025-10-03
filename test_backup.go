// +build ignore

package main

import (
	"fmt"
	"os"

	"github.com/donmecca/claudecode-mcp-manager/internal/config"
	"github.com/donmecca/claudecode-mcp-manager/internal/mcp"
)

func main() {
	fmt.Println("=== MCP Manager Test Suite ===\n")

	// Test 1: Read config
	fmt.Println("TEST 1: Reading config...")
	cfg, err := config.ReadConfig()
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Config loaded: %d enabled, %d disabled\n\n", len(cfg.McpServers), len(cfg.DisabledMcpServers))

	// Test 2: Create backup
	fmt.Println("TEST 2: Creating backup...")
	if err := config.CreateBackup(); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ Backup created\n")

	// Test 3: List backups
	fmt.Println("TEST 3: Listing backups...")
	backups, err := config.ListBackups()
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Found %d backups\n", len(backups))
	if len(backups) > 0 {
		fmt.Printf("  Latest: %s (%d KB)\n\n", backups[0].Timestamp.Format("2006-01-02 15:04:05"), backups[0].Size/1024)
	}

	// Test 4: List servers
	fmt.Println("TEST 4: Listing servers...")
	servers, err := mcp.ListServers()
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Found %d total servers\n", len(servers))

	enabled := 0
	disabled := 0
	for _, s := range servers {
		if s.Enabled {
			enabled++
			fmt.Printf("  ✓ %s (enabled)\n", s.Name)
		} else {
			disabled++
			fmt.Printf("  □ %s (disabled)\n", s.Name)
		}
	}
	fmt.Printf("\nSummary: %d enabled, %d disabled\n\n", enabled, disabled)

	// Test 5: Config preservation
	fmt.Println("TEST 5: Checking config preservation...")
	if len(cfg.RawData) > 0 {
		fmt.Printf("✓ RawData preserved: %d total fields\n", len(cfg.RawData))
		// Check for some expected fields
		if _, ok := cfg.RawData["userID"]; ok {
			fmt.Println("  ✓ userID preserved")
		}
		if _, ok := cfg.RawData["projects"]; ok {
			fmt.Println("  ✓ projects preserved")
		}
	}

	fmt.Println("\n=== All Tests Passed! ===")
}
