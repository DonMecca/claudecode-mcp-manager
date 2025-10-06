#!/usr/bin/env bash

#
# MCP Profile Migration Script
#
# This script migrates mcpServers from the global ~/.claude.json
# to profile-specific settings.local.json files
#

set -e

echo "========================================="
echo "MCP Profile Migration"
echo "========================================="
echo

# Check if ~/.claude.json exists and has mcpServers
if [ ! -f ~/.claude.json ]; then
    echo "Error: ~/.claude.json not found"
    exit 1
fi

# Extract mcpServers from global config
echo "Step 1: Extracting MCP config from ~/.claude.json..."
python3 << 'PYEOF'
import json

with open('/Users/YOUR_USERNAME/.claude.json') as f:
    global_config = json.load(f)

mcp_data = {
    'mcpServers': global_config.get('mcpServers', {}),
    '_mcpManagerDisabledServers': global_config.get('_mcpManagerDisabledServers', {})
}

with open('/tmp/mcp_migration.json', 'w') as f:
    json.dump(mcp_data, f, indent=2)

print(f"  Found {len(mcp_data['mcpServers'])} enabled MCPs")
print(f"  Found {len(mcp_data['_mcpManagerDisabledServers'])} disabled MCPs")
PYEOF

echo

# Migrate to each profile
for profile_dir in ~/.claude ~/.claude-glm ~/.claude-*; do
    if [ -d "$profile_dir" ]; then
        profile_name=$(basename "$profile_dir")
        settings_file="$profile_dir/settings.local.json"

        echo "Step 2: Migrating to $profile_name..."

        if [ ! -f "$settings_file" ]; then
            echo "  Creating $settings_file..."
            echo '{}' > "$settings_file"
        fi

        # Backup existing settings
        cp "$settings_file" "$settings_file.pre-migration-backup"
        echo "  Created backup: $settings_file.pre-migration-backup"

        # Merge MCP data into settings
        python3 << PYEOF2
import json

# Read MCP data
with open('/tmp/mcp_migration.json') as f:
    mcp_data = json.load(f)

# Read existing settings
with open('$settings_file') as f:
    settings = json.load(f)

# Merge MCP data (don't overwrite if already exists)
if 'mcpServers' not in settings:
    settings['mcpServers'] = mcp_data['mcpServers']
    print(f"  Added {len(mcp_data['mcpServers'])} enabled MCPs")
else:
    print(f"  Skipped (already has mcpServers)")

if '_mcpManagerDisabledServers' not in settings:
    settings['_mcpManagerDisabledServers'] = mcp_data['_mcpManagerDisabledServers']
    print(f"  Added {len(mcp_data['_mcpManagerDisabledServers'])} disabled MCPs")

# Write back
with open('$settings_file', 'w') as f:
    json.dump(settings, f, indent=2)
PYEOF2

        echo "  ✓ Migration complete for $profile_name"
        echo
    fi
done

# Cleanup
rm -f /tmp/mcp_migration.json

echo "========================================="
echo "Migration Complete!"
echo "========================================="
echo
echo "Each profile now has its own MCP configuration:"
echo "  - ~/.claude/settings.local.json (default profile)"
echo "  - ~/.claude-glm/settings.local.json (glm profile)"
echo
echo "You can now manage MCPs independently per profile!"
echo
echo "Test it:"
echo "  mcp-manager              # Manage default profile"
echo "  mcp-manager --profile glm  # Manage glm profile"
