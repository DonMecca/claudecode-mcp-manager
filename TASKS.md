# ClaudeCode MCP Manager - Development Tasks

## Project Status
- **Started**: 2025-10-03
- **Current Phase**: Phase 1 - Core Infrastructure
- **Overall Progress**: 8/89 tasks completed (9%)

## Active Notes

### Current Work
- ✅ Phase 0 completed successfully!
- Starting Phase 1: Config Management implementation
- Building config.go for settings.local.json operations

### Decisions Made
- Using Bubble Tea for TUI framework (proven, mature, great docs)
- Using Lip Gloss for styling (integrates perfectly with Bubble Tea)
- Go 1.21+ for modern language features
- Storing backups in `~/.claude/backups/` and `~/.claude-glm/backups/`
- TASKS.md as single source of truth for project progress

### To Remember
- Must test with both `claude` and `glm` profiles
- Backup before every config write
- Parse `claude mcp list` output carefully (format may vary)
- `CLAUDE_CONFIG_DIR` env var enables profile isolation

---

## Phase 0: Project Setup (8 tasks)

**Status**: ✅ COMPLETE

- [x] Create project directory structure
- [x] Create TASKS.md (this file!)
- [x] Initialize Git repository
- [x] Create .gitignore
- [x] Initialize Go module (go mod init)
- [x] Install dependencies (Bubble Tea, Lip Gloss, Bubbles)
- [x] Create README.md skeleton
- [x] Create LICENSE (MIT)

**Phase 0 Notes:**
- Directory structure created successfully
- Following standard Go project layout
- All dependencies installed (Bubble Tea v1.3.10, Lip Gloss v1.1.0, Bubbles v0.21.0)
- Git repository initialized
- README and LICENSE created

**Phase 0 Completion**: 2025-10-03

---

## Phase 1: Core Infrastructure (24 tasks)

**Status**: ⏳ In Progress

### 1.1 Config Management (`internal/config/config.go`) - 8 tasks
- [ ] Define Config struct for settings.local.json
- [ ] Implement ReadConfig() - parse JSON file
- [ ] Implement WriteConfig() - atomic write with temp file
- [ ] Implement getConfigPath() - resolve profile-specific paths
- [ ] Implement getEnabledServers() - extract array
- [ ] Implement setEnabledServers() - update array
- [ ] Implement isServerEnabled() - check if server in array
- [ ] Add comprehensive error handling

### 1.2 Backup System (`internal/config/backup.go`) - 8 tasks
- [ ] Define Backup struct with timestamp, path, metadata
- [ ] Implement CreateBackup() - create timestamped backup
- [ ] Implement ListBackups() - find all .bak files
- [ ] Implement RestoreBackup() - restore from specific backup
- [ ] Implement CleanupOldBackups() - keep last 10 only
- [ ] Implement getBackupPath() - construct backup filename
- [ ] Implement parseBackupTimestamp() - extract timestamp from filename
- [ ] Add backup validation (check JSON integrity)

### 1.3 Profile Management (`internal/config/profiles.go`) - 3 tasks
- [ ] Define Profile struct (Name, Path, Active)
- [ ] Implement ListProfiles() - discover ~/.claude* directories
- [ ] Implement GetActiveProfile() - check CLAUDE_CONFIG_DIR env

### 1.4 MCP Integration (`internal/mcp/`) - 5 tasks
- [ ] Define MCPServer struct (Name, Command, Args, Enabled, Connected)
- [ ] Implement ListServers() - execute `claude mcp list`, parse output
- [ ] Implement AddServer() - execute `claude mcp add`
- [ ] Implement RemoveServer() - execute `claude mcp remove`
- [ ] Implement CheckStatus() - parse connection status from list output

**Phase 1 Notes:**
[Will be filled as work progresses]

**Phase 1 Completion**: --

---

## Phase 2: TUI Foundation (18 tasks)

**Status**: ⬜ Not Started

### 2.1 Core TUI Structure (`internal/ui/`) - 6 tasks
- [ ] Create model.go - define main Model struct
- [ ] Implement Init() method - initial command
- [ ] Implement Update() method - handle messages
- [ ] Implement View() method - render UI
- [ ] Create styles.go - define all Lip Gloss styles
- [ ] Create keys.go - define key bindings

### 2.2 Main List View (`internal/ui/views/list.go`) - 7 tasks
- [ ] Create ListModel struct
- [ ] Implement renderServerList() - display MCPs with status
- [ ] Implement renderCursor() - show selection
- [ ] Implement renderStatusIndicator() - ✓ □ ● ○ indicators
- [ ] Handle navigation (up/down/j/k)
- [ ] Handle toggle (space)
- [ ] Update model state on toggle

### 2.3 Components (`internal/ui/components/`) - 5 tasks
- [ ] Create statusbar.go - bottom stats bar
- [ ] Implement renderStats() - total/enabled/running counts
- [ ] Implement renderLastBackup() - show backup timestamp
- [ ] Implement renderProfileName() - show active profile
- [ ] Create help.go - keyboard shortcuts overlay

**Phase 2 Notes:**
[Will be filled as work progresses]

**Phase 2 Completion**: --

---

## Phase 3: Main Features (15 tasks)

**Status**: ⬜ Not Started

### 3.1 Toggle Functionality - 4 tasks
- [ ] Implement toggleServer() - add/remove from enabledMcpjsonServers
- [ ] Create backup before toggle
- [ ] Update config file atomically
- [ ] Refresh UI after toggle

### 3.2 Add MCP Form (`internal/ui/views/add.go`) - 6 tasks
- [ ] Create AddModel struct with text inputs
- [ ] Implement form rendering (Name, Command, Args fields)
- [ ] Handle tab navigation between fields
- [ ] Handle Enter to submit
- [ ] Validate inputs before adding
- [ ] Execute `claude mcp add` and update config

### 3.3 Delete Confirmation (`internal/ui/views/delete.go`) - 5 tasks
- [ ] Create DeleteModel struct
- [ ] Implement confirmation dialog rendering
- [ ] Handle y/n input
- [ ] Execute `claude mcp remove` on confirm
- [ ] Update config and refresh UI

**Phase 3 Notes:**
[Will be filled as work progresses]

**Phase 3 Completion**: --

---

## Phase 4: Advanced Features (15 tasks)

**Status**: ⬜ Not Started

### 4.1 Backup/Restore UI (`internal/ui/views/restore.go`) - 6 tasks
- [ ] Create RestoreModel struct
- [ ] Implement renderBackupList() - show available backups
- [ ] Handle navigation through backup list
- [ ] Show backup preview (timestamp, MCP count)
- [ ] Handle Enter to restore
- [ ] Create backup before restore (safety!)

### 4.2 Profile Switcher (`internal/ui/views/profiles.go`) - 5 tasks
- [ ] Create ProfileModel struct
- [ ] Implement renderProfileList() - show available profiles
- [ ] Handle navigation through profiles
- [ ] Handle Enter to switch profile
- [ ] Reload config after profile switch

### 4.3 Error Handling - 4 tasks
- [ ] Create error display component
- [ ] Handle MCP command failures gracefully
- [ ] Handle config read/write errors
- [ ] Handle backup failures

**Phase 4 Notes:**
[Will be filled as work progresses]

**Phase 4 Completion**: --

---

## Phase 5: Polish & Documentation (10 tasks)

**Status**: ⬜ Not Started

### 5.1 Testing - 3 tasks
- [ ] Test with real `claude` command
- [ ] Test profile switching (default ↔ glm)
- [ ] Test backup/restore full cycle

### 5.2 Documentation - 4 tasks
- [ ] Complete README.md with installation, usage, examples
- [ ] Write docs/architecture.md
- [ ] Write docs/development.md
- [ ] Write docs/user-guide.md
- [ ] Write docs/profiles.md

### 5.3 Build & Distribution - 3 tasks
- [ ] Create scripts/build.sh for cross-platform builds
- [ ] Create scripts/install.sh for easy installation
- [ ] Test binary on macOS

**Phase 5 Notes:**
[Will be filled as work progresses]

**Phase 5 Completion**: --

---

## Completed Tasks Archive

### Phase 0 (Completed 2025-10-03)
- ✅ Created project directory structure
- ✅ Created TASKS.md master tracker
- ✅ Initialized Git repository
- ✅ Created .gitignore
- ✅ Initialized Go module
- ✅ Installed all dependencies
- ✅ Created README.md
- ✅ Created LICENSE

---

## Issues & Blockers

### Active Issues
_None currently_

### Resolved Issues
_None yet_

---

## Progress Tracking

### By Phase
- Phase 0: 8/8 tasks (100%) ✅
- Phase 1: 0/24 tasks (0%) ⏳
- Phase 2: 0/18 tasks (0%)
- Phase 3: 0/15 tasks (0%)
- Phase 4: 0/15 tasks (0%)
- Phase 5: 0/10 tasks (0%)

### Overall
**8/89 tasks completed (9%)**

---

## Next Steps

1. ✅ Phase 0 Complete!
2. ⏳ Implement config.go - Config struct and file operations
3. ⏭️ Implement backup.go - Backup/restore system
4. ⏭️ Implement profiles.go - Profile management
5. ⏭️ Implement MCP integration (mcp.go, server.go, status.go)
