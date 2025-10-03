# Critical Bug Fix - Config File Location

## Date
2025-10-03

## Bug Description

**Severity**: CRITICAL
**Impact**: Tool was non-functional - toggles did not actually disable/enable MCPs

### The Problem

The MCP Manager was modifying the **wrong configuration file**, causing toggles to appear to work in the UI but have no actual effect on Claude Code's MCP loading behavior.

**What was happening:**
1. User toggles an MCP off in `mcp-manager` ✓
2. Tool updates `~/.claude/settings.local.json` → removes from `enabledMcpjsonServers` array ✓
3. User launches Claude Code → **MCP still loads** ✗

### Root Cause

Claude Code uses **two different configuration systems** for MCPs:

1. **`~/.claude.json`** - Contains `mcpServers` object (user-scoped servers)
   - Added via `claude mcp add` command
   - These are the actual server definitions with commands, args, env vars
   - **This is what Claude Code loads on startup**

2. **`~/.claude/settings.local.json`** - Contains `enabledMcpjsonServers` array
   - Controls which PROJECT-SCOPED servers from `.mcp.json` files are allowed
   - Does NOT control user-scoped servers from `mcpServers`

Our tool was modifying #2 when it should have been modifying #1.

### Evidence

**Before fix:**
```bash
# ~/.claude.json (the REAL config that matters)
{
  "mcpServers": {
    "fetch-mcp": { "command": "node", "args": [...] },
    "supabase-mcp": { "command": "npx", "args": [...] },
    "mcp-playwright": { "command": "npx", "args": [...] }
    # All 6 servers defined here
  }
}

# ~/.claude/settings.local.json (what we were modifying)
{
  "enabledMcpjsonServers": [
    "fetch-mcp",
    "brave-search",
    "context7-mcp",
    "perplexity-mcp"
    # User removed supabase-mcp and mcp-playwright
  ]
}

# Result: claude mcp list still shows all 6 servers! ✗
```

## The Fix

### Changes Made

1. **Updated `internal/config/config.go`:**
   - Changed `GetConfigPath()` to return `~/.claude.json` instead of `~/.claude/settings.local.json`
   - Added `McpServers` map to Config struct
   - Added `DisabledMcpServers` map to backup disabled server configs
   - Updated `ReadConfig()` to preserve all existing fields in `~/.claude.json`
   - Updated `WriteConfig()` to merge changes back into raw JSON (preserves all other fields)

2. **Updated Toggle Logic:**
   - `IsServerEnabled()` - Now checks if server exists in `mcpServers` map
   - `DisableServer()` - Moves server from `mcpServers` to `_mcpManagerDisabledServers` backup
   - `EnableServer()` - Moves server from backup back to `mcpServers`

### Why This Approach

**Problem:** If we just delete from `mcpServers`, we lose the server configuration (command, args, env vars).

**Solution:** Before removing from `mcpServers`, save to a backup map `_mcpManagerDisabledServers`. This allows us to:
- Fully disable the server (removed from `mcpServers`)
- Re-enable it later (restore from `_mcpManagerDisabledServers`)
- No need to remember command/args when re-enabling

### Config Structure (After Fix)

```json
{
  // ... other Claude Code fields preserved ...

  "mcpServers": {
    "fetch-mcp": { "type": "stdio", "command": "node", "args": [...] },
    "perplexity-mcp": { "type": "stdio", "command": "node", "args": [...] },
    "brave-search": { "type": "stdio", "command": "npx", "args": [...] },
    "context7-mcp": { "type": "stdio", "command": "npx", "args": [...] }
    // Only ENABLED servers here
  },

  "_mcpManagerDisabledServers": {
    "supabase-mcp": { "type": "stdio", "command": "npx", "args": [...] },
    "mcp-playwright": { "type": "stdio", "command": "npx", "args": [...] }
    // DISABLED servers backed up here for easy re-enabling
  }
}
```

## Testing

### Before Fix
```bash
# Disable supabase-mcp in mcp-manager
mcp-manager  # Toggle supabase-mcp off

# Check if it actually disabled
claude mcp list
# Result: ✗ supabase-mcp still shows as Connected
```

### After Fix
```bash
# Disable supabase-mcp in mcp-manager
mcp-manager  # Toggle supabase-mcp off

# Check ~/.claude.json
cat ~/.claude.json | jq '.mcpServers | keys'
# Result: ✓ supabase-mcp NOT in mcpServers

cat ~/.claude.json | jq '._mcpManagerDisabledServers | keys'
# Result: ✓ supabase-mcp IS in _mcpManagerDisabledServers

# Check claude mcp list
claude mcp list
# Result: ✓ supabase-mcp does NOT appear
```

## Impact Assessment

**Who was affected:**
- All users who installed v1.0.0 (initial release)
- Anyone who tried to disable MCPs and found they still loaded

**What didn't work:**
- Toggling MCPs off had no effect
- Context tokens were not saved despite appearing disabled in UI
- Users might have thought the tool was working when it wasn't

**What still worked:**
- Viewing MCP list (just didn't reflect actual state)
- Adding MCPs (delegates to `claude mcp add`)
- Deleting MCPs (delegates to `claude mcp remove`)
- Backup/restore (but was backing up wrong file!)

## Migration Path

### For Existing Users

If you used the tool before this fix:

1. **Your toggles had no effect** - All MCPs are still enabled in Claude Code
2. **Backups were of the wrong file** - `~/.claude/settings.local.json` backups are not useful
3. **Update to fixed version:**
   ```bash
   cd claudecode-mcp-manager
   git pull
   go build -o mcp-manager
   cp mcp-manager ~/.local/bin/
   ```
4. **Re-toggle your desired state** - Use the fixed tool to properly enable/disable

### No Data Loss

- No data was corrupted
- All MCPs still work
- Just need to re-configure desired enabled/disabled state

## Lessons Learned

1. **Always verify integration behavior** - Tool UI showing something doesn't mean it actually happened
2. **Test with the actual end system** - Should have tested that Claude Code actually loaded fewer MCPs
3. **Understand the full config structure** - Assumptions about config file locations were wrong
4. **Read official documentation thoroughly** - Claude Code docs explain the two config systems

## Files Changed

- `internal/config/config.go` - Complete rewrite of config management
- `README.md` - Updated to reflect correct behavior
- `TESTING.md` - Added integration testing checklist
- `BUG_FIX.md` - This document

## Commit

```bash
git commit -m "fix: use correct config file (~/.claude.json) for MCP toggles

BREAKING CHANGE: Tool now modifies ~/.claude.json instead of
~/.claude/settings.local.json. Previous toggles had no effect and
need to be redone.

- Fixed GetConfigPath() to return ~/.claude.json
- Added mcpServers map to Config struct
- Added DisabledMcpServers backup map
- Updated toggle logic to move servers between maps
- Preserve all other fields in ~/.claude.json

Closes: Critical Bug - Toggles not working
"
```

## Status

✅ **FIXED** - Version 1.0.1
🧪 **TESTED** - Verified MCPs actually disable/enable
📝 **DOCUMENTED** - User guide updated

## References

- [Claude Code MCP Documentation](https://docs.claude.com/en/docs/claude-code/mcp)
- [Perplexity Search Results](search-results.md) - Detailed explanation of config systems
- Issue #1 - Users reporting toggles not working
