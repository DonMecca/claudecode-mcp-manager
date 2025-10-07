# Cross-Scope MCP Management Fix

## Problem Statement

The original issue was that **mcp-manager was showing MCPs as enabled but they weren't appearing in the actual GLM instance**. This was caused by configuration inconsistencies between user-scope and project-scope MCP configurations.

## Root Cause Analysis

The problem occurred because:

1. **MCPs were added via different methods**:
   - Some via `claude mcp add` (project scope: `projects.*.mcpServers`)
   - Some via mcp-manager TUI (user scope: `mcpServers`)
   - Some manually (could be either scope)

2. **Configuration inconsistencies arose**:
   - MCPs appearing in both enabled AND disabled lists simultaneously
   - `glm-search` was in project scope but also in `_mcpManagerDisabledServers`
   - `glm-vision-mcp` was duplicated across scopes

3. **The original logic had flaws**:
   - `IsServerEnabled` only checked user scope
   - `EnableServer/DisableServer` only handled user scope
   - No conflict resolution for cross-scope configurations
   - No validation of configuration consistency

## Solution Implemented

### 1. Enhanced Data Structures

```go
// Added scope tracking
type McpScope string
const (
    ScopeUser    McpScope = "user"
    ScopeProject McpScope = "project"
)

type McpInfo struct {
    *McpServer
    Name      string
    Scope     McpScope
    IsEnabled bool
}

// Added caching for cross-scope awareness
type Config struct {
    // ... existing fields ...
    MergedMcpServers  map[string]*McpServer `json:"-"`
    ProjectMcpServers map[string]*McpServer `json:"-"`
}
```

### 2. Cross-Scope Aware Configuration Reading

- **Separate processing** of user-scope and project-scope MCPs
- **Proper scope caching** for efficient lookups
- **User scope precedence** for conflicts
- **Automatic conflict cleanup** for invalid states

### 3. Robust State Management

#### `IsServerEnabled()` - Now checks both scopes with disabled override priority:
```go
func (c *Config) IsServerEnabled(serverName string) bool {
    // 1. Check disabled list first (takes precedence)
    if c.DisabledMcpServers != nil {
        if _, disabled := c.DisabledMcpServers[serverName]; disabled {
            return false
        }
    }
    // 2. Check user scope
    // 3. Check project scope
}
```

#### `EnableServer()` - Handles cross-scope restoration:
```go
func (c *Config) EnableServer(serverName string) bool {
    // Remove from disabled list
    // Add to user-scope enabled
    // Update merged cache
}
```

#### `DisableServer()` - Smart cross-scope disabling:
```go
func (c *Config) DisableServer(serverName string) bool {
    // Check user scope first (remove if found)
    // For project scope: add to disabled list (override)
    // Update merged cache
}
```

### 4. Conflict Resolution

```go
func (c *Config) cleanupConflicts() {
    // Only clean user-scope conflicts
    // Allow project-scope MCPs in disabled list (intentional overrides)
}
```

### 5. Comprehensive MCP Discovery

#### `GetAllMcpInfos()` - Returns all MCPs with scope context:
- User-scope enabled MCPs
- Project-scope MCPs (with disabled override check)
- Disabled MCPs (only those not in any enabled scope)

#### `GetMcpInfo()` - Detailed information with proper precedence:
1. Disabled list (highest precedence)
2. User scope enabled
3. Project scope enabled

### 6. Updated UI Integration

Modified `mcp.ListServers()` to use the new cross-scope aware functions:
- Handles HTTP MCPs correctly (URL vs command/args)
- Proper status determination based on actual enabled state
- Consistent server representation across scopes

## Key Improvements

### ✅ **Configuration Consistency**
- Automatic detection and cleanup of invalid configurations
- No more MCPs in both enabled and disabled lists simultaneously
- Clean separation between user and project scopes

### ✅ **Cross-Scope Awareness**
- mcp-manager now recognizes MCPs regardless of how they were added
- Proper handling of CLI-added vs TUI-added vs manually-added MCPs
- Complete visibility across all scopes

### ✅ **Robust Toggle Functionality**
- Works correctly for both user-scope and project-scope MCPs
- Disabled list properly overrides project scope when needed
- State persistence across configuration reloads

### ✅ **Backward Compatibility**
- Existing user configurations work without changes
- No breaking changes to the file format
- Gradual conflict cleanup

### ✅ **HTTP MCP Support**
- Proper handling of HTTP-type MCPs (like glm-search)
- URL display instead of command/args for HTTP MCPs
- Correct status determination for all MCP types

## Test Results

Before fix:
- ❌ `glm-search` showed as enabled in mcp-manager but wasn't available in GLM
- ❌ `glm-vision-mcp` had configuration conflicts
- ❌ Toggle operations were inconsistent

After fix:
- ✅ All MCPs properly recognized regardless of addition method
- ✅ `glm-search` and `glm-vision-mcp` work correctly in GLM
- ✅ Toggle operations work for both user and project scope MCPs
- ✅ Configuration automatically cleans up inconsistencies
- ✅ HTTP MCPs display correctly with URLs

## Usage

The enhanced mcp-manager now:

1. **Automatically detects** MCPs from all scopes
2. **Shows correct enable/disable states** for all MCPs
3. **Allows toggling** of any MCP regardless of scope
4. **Maintains configuration consistency** automatically
5. **Preserves project-scoped MCPs** while allowing user overrides

Users can now confidently manage MCPs whether they were added via:
- `claude mcp add` commands
- mcp-manager TUI
- Manual configuration editing
- Project-level configurations

## Future Enhancements

Potential improvements for future versions:
1. **Visual scope indicators** in the UI (U/P badges)
2. **Scope-aware add/remove** operations
3. **Bulk operations** across scopes
4. **Configuration diff viewer** for scope changes
5. **Import/export** functionality for MCP configurations

---

**Status**: ✅ Complete and Tested
**Version**: v1.0.2 with cross-scope MCP management
**Compatibility**: Full backward compatibility maintained