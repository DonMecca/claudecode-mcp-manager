#!/usr/bin/env bash

#
# MCP Manager Wrapper Script
#
# This script wraps mcp-manager to enable automatic profile switching.
# When you select a profile in the UI, it automatically relaunches with the new profile.
#
# Installation:
#   sudo cp scripts/mcp.sh /usr/local/bin/mcp
#   sudo chmod +x /usr/local/bin/mcp
#
# Usage:
#   mcp              # Launch with default profile
#   mcp --profile glm  # Launch with specific profile
#

set -e

# Find the mcp-manager binary
MCP_MANAGER=$(command -v mcp-manager 2>/dev/null)

if [ -z "$MCP_MANAGER" ]; then
    echo "Error: mcp-manager not found in PATH"
    echo "Install it first: cd claudecode-mcp-manager && go build && cp mcp-manager ~/.local/bin/"
    exit 1
fi

# Launch mcp-manager and capture exit behavior
while true; do
    # Run mcp-manager and capture output
    OUTPUT=$("$MCP_MANAGER" "$@" 2>&1) || true
    EXIT_CODE=$?

    # Display any output
    if [ -n "$OUTPUT" ]; then
        echo "$OUTPUT"
    fi

    # Check if output contains profile switch command
    if echo "$OUTPUT" | grep -q "Command: mcp-manager --profile"; then
        # Extract the profile name
        PROFILE=$(echo "$OUTPUT" | grep "Command: mcp-manager --profile" | sed 's/.*--profile \([^ ]*\).*/\1/')

        # Ask user if they want to switch automatically
        echo ""
        read -p "Switch to profile '$PROFILE' now? [Y/n] " -n 1 -r
        echo ""

        if [[ $REPLY =~ ^[Yy]$ ]] || [[ -z $REPLY ]]; then
            # Relaunch with new profile
            echo "Relaunching with profile: $PROFILE"
            echo ""
            exec "$0" --profile "$PROFILE"
        else
            # User declined, show manual command
            echo "To switch manually, run:"
            echo "  mcp-manager --profile $PROFILE"
            exit 0
        fi
    else
        # Normal exit
        exit $EXIT_CODE
    fi
done
