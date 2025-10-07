# GitHub Repository Description (Under 280 chars)
A powerful terminal UI for managing Claude Code MCP servers. Toggle, organize, and optimize your Model Context Protocol servers across profiles to save context tokens and boost productivity.

# Full Description for README Enhancement
---

## 🚀 **ClaudeCode MCP Manager - Terminal UI for Claude Code MCP Servers**

A beautifully designed terminal application that gives you complete control over your Model Context Protocol (MCP) servers in Claude Code. Save valuable context tokens, manage multiple profiles, and optimize your AI workflow with an intuitive Vim-inspired interface.

### ✨ **Why You Need This**

- **🎯 Context Management**: MCP servers consume precious context tokens. Toggle them on/off based on your current task to save costs and improve response quality.
- **🔄 Multi-Profile Support**: Manage different MCP sets for different projects (e.g., development vs. production workflows).
- **⚡ Lightning Fast**: Enable/disable MCPs instantly with a single keypress - no more manual JSON editing.
- **🛡️ Safe Operations**: Automatic backups before every change with one-click restore.

### 🌟 **Key Features**

- **🎨 Beautiful TUI**: Built with Bubble Tea framework for a smooth, responsive terminal experience
- **🔄 Cross-Scope Management**: Seamlessly manage MCPs added via CLI (`claude mcp add`) or manual configuration
- **📊 Real-Time Status**: Visual indicators showing which MCPs are connected, disconnected, or failed
- **💾 Auto-Backup**: Every change creates timestamped backups before modification
- **🎮 Vim Navigation**: hjkl navigation, intuitive keyboard shortcuts
- **🔧 Profile Switching**: Easy switching between different Claude Code instances
- **🌐 HTTP & STDIO Support**: Manage both traditional STDIO and modern HTTP-based MCP servers

### 🚀 **Perfect For**

- **👨‍💻 Developers** managing multiple Claude Code projects with different MCP requirements
- **🔬 Researchers** needing to toggle specialized tools on/off for different experiments
- **🏢 Teams** standardizing MCP configurations across development environments
- **💰 Cost-Conscious Users** optimizing context window usage to reduce API costs
- **⚡ Power Users** who want maximum control over their AI toolchain

### 🛠️ **Supported MCP Types**

- ✅ **STDIO Servers**: Traditional command-line MCPs (fetch, brave-search, etc.)
- ✅ **HTTP Servers**: Modern API-based MCPs (Z.AI GLM search, etc.)
- ✅ **Mixed Environments**: Handle both transport types seamlessly
- ✅ **Environment Variables**: Full support for API keys and configuration

### 📦 **Quick Start**

```bash
# Clone and install
git clone https://github.com/DonMecca/claudecode-mcp-manager
cd claudecode-mcp-manager
chmod +x scripts/install.sh && ./scripts/install.sh

# Launch manager
mcp-manager

# Manage specific profile
mcp-manager --profile glm
```

### 🎮 **Controls**

- **↑/↓ or j/k**: Navigate MCP list
- **Space/Enter**: Toggle MCP on/off
- **a**: Add new MCP server
- **d**: Delete MCP server
- **r**: Restore from backup
- **p**: Switch profiles
- **?**: Show help
- **q**: Quit

---

**🔥 Stop wasting context tokens! Start managing your MCP servers efficiently today.**

**Built with ❤️ using Go, Bubble Tea, and Lip Gloss**