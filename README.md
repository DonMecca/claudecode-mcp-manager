# ClaudeCode MCP Manager

A beautiful terminal UI for managing Model Context Protocol (MCP) servers in Claude Code.

## Features

- 🎨 **Beautiful TUI** - Built with Bubble Tea for a smooth terminal experience
- 🔄 **Toggle MCPs** - Enable/disable MCPs instantly with a single keypress
- 👤 **Profile Support** - Manage different MCP sets for different Claude instances (e.g., `glm` vs `claude`)
- 💾 **Auto-Backup** - Automatic backups before every change with easy restore
- ⚡ **Real-Time Status** - See which MCPs are running, stopped, or failed
- 🎯 **Simple Interface** - Vim-style navigation, no manual needed

## Installation

### From Source

```bash
git clone https://github.com/donmecca/claudecode-mcp-manager
cd claudecode-mcp-manager
go build -o mcp-manager
sudo mv mcp-manager /usr/local/bin/
```

### Using Go Install

```bash
go install github.com/donmecca/claudecode-mcp-manager@latest
```

## Quick Start

```bash
# Launch the TUI (default profile)
mcp-manager

# Launch with specific profile
mcp-manager --profile glm

# Or switch profiles from within the app:
# 1. Launch mcp-manager
# 2. Press 'p' to view profiles
# 3. Select desired profile and press Enter
# 4. App will quit and show you the command to switch
```

## Usage

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Space` | Toggle MCP on/off |
| `a` | Add new MCP |
| `d` | Delete MCP |
| `r` | Restore from backup |
| `p` | Switch profile |
| `h` / `?` | Show help |
| `q` / `Ctrl+C` | Quit |

### Profiles

Manage different MCP configurations for different Claude Code instances:

```bash
# Method 1: Use --profile flag (recommended)
mcp-manager --profile glm

# Method 2: Set environment variable
CLAUDE_CONFIG_DIR=~/.claude-glm mcp-manager

# Method 3: Switch from within the app
# Press 'p', select profile, press Enter

# Profile naming:
# --profile default → ~/.claude
# --profile glm     → ~/.claude-glm
# --profile work    → ~/.claude-work
```

**Interactive Profile Switching:**
1. Press `p` in the app
2. Navigate to desired profile
3. Press `Enter`
4. App quits and shows command: `mcp-manager --profile <name>`
5. Run that command to switch profiles

## How It Works

The manager modifies `~/.claude/settings.local.json` (or your profile-specific path) by updating the `enabledMcpjsonServers` array:

```json
{
  "enabledMcpjsonServers": [
    "fetch-mcp",
    "brave-search",
    "perplexity-mcp"
  ]
}
```

**Toggling off** an MCP removes it from the array (saves tokens).
**Toggling on** adds it back.
**Deleting** runs `claude mcp remove` to remove it completely.

## Development

See [docs/development.md](docs/development.md) for development setup and contribution guidelines.

## Documentation

- [Architecture](docs/architecture.md) - System design and data flow
- [User Guide](docs/user-guide.md) - Detailed usage guide
- [Profiles Guide](docs/profiles.md) - Profile management and setup
- [Development](docs/development.md) - Contributing and development setup

## Requirements

- Go 1.21 or higher
- Claude Code CLI installed and configured
- macOS, Linux, or Windows

## License

MIT License - see [LICENSE](LICENSE) for details

## Credits

Built with:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components

## Support

- [Issues](https://github.com/donmecca/claudecode-mcp-manager/issues)
- [Discussions](https://github.com/donmecca/claudecode-mcp-manager/discussions)
