#!/usr/bin/env bash

#
# ClaudeCode MCP Manager - Installation Script
#
# This script installs mcp-manager on your system
# Usage: ./scripts/install.sh [options]
#

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Installation configuration
APP_NAME="mcp-manager"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
BUILD_DIR="build"

# Print colored message
print_msg() {
    local color=$1
    shift
    echo -e "${color}$*${NC}"
}

# Print step header
print_step() {
    print_msg "$BLUE" "\n▶ $*"
}

# Print success message
print_success() {
    print_msg "$GREEN" "✓ $*"
}

# Print error message
print_error() {
    print_msg "$RED" "✗ $*"
}

# Print warning message
print_warning() {
    print_msg "$YELLOW" "⚠ $*"
}

# Show usage
usage() {
    cat << EOF
Usage: $0 [OPTIONS]

Install ClaudeCode MCP Manager on your system.

OPTIONS:
    -h, --help              Show this help message
    -d, --dir DIR           Installation directory (default: /usr/local/bin)
    -l, --local             Install to ~/bin instead of /usr/local/bin
    -b, --build             Build from source before installing
    -u, --uninstall         Uninstall mcp-manager
    -c, --check             Check if mcp-manager is installed

EXAMPLES:
    # Install to /usr/local/bin (requires sudo)
    sudo $0

    # Install to ~/bin (no sudo needed)
    $0 --local

    # Build and install
    $0 --build

    # Uninstall
    sudo $0 --uninstall

    # Check installation
    $0 --check

EOF
}

# Detect OS and architecture
detect_platform() {
    local os
    local arch

    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    arch=$(uname -m)

    # Normalize OS name
    case "$os" in
        darwin) os="darwin" ;;
        linux) os="linux" ;;
        mingw*|msys*|cygwin*) os="windows" ;;
        *)
            print_error "Unsupported OS: $os"
            exit 1
            ;;
    esac

    # Normalize architecture
    case "$arch" in
        x86_64|amd64) arch="amd64" ;;
        arm64|aarch64) arch="arm64" ;;
        *)
            print_error "Unsupported architecture: $arch"
            exit 1
            ;;
    esac

    echo "${os}_${arch}"
}

# Check if Go is installed
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed"
        print_msg "$NC" "Please install Go 1.21 or higher from https://go.dev/dl/"
        return 1
    fi

    local go_version
    go_version=$(go version | awk '{print $3}' | sed 's/go//')
    print_success "Found Go version $go_version"
    return 0
}

# Build from source
build_from_source() {
    print_step "Building from source..."

    if ! check_go; then
        exit 1
    fi

    # Download dependencies
    print_msg "$NC" "Downloading dependencies..."
    go mod download
    go mod verify

    # Detect platform
    local platform
    platform=$(detect_platform)
    local output_dir="$BUILD_DIR/$platform"

    # Build
    print_msg "$NC" "Building for $platform..."
    mkdir -p "$output_dir"

    local output_name="$APP_NAME"
    if [[ "$platform" == windows* ]]; then
        output_name="$APP_NAME.exe"
    fi

    go build -ldflags="-s -w" -trimpath -o "$output_dir/$output_name" .

    if [ $? -eq 0 ]; then
        chmod +x "$output_dir/$output_name"

        # Remove macOS Gatekeeper quarantine attribute
        if [[ "$OSTYPE" == "darwin"* ]]; then
            if command -v xattr &> /dev/null; then
                xattr -d com.apple.quarantine "$output_dir/$output_name" 2>/dev/null || true
                print_success "Removed macOS quarantine attribute"
            fi
        fi

        print_success "Built $output_name"
        echo "$output_dir/$output_name"
    else
        print_error "Build failed"
        exit 1
    fi
}

# Find binary to install
find_binary() {
    local platform
    platform=$(detect_platform)

    local binary_name="$APP_NAME"
    if [[ "$platform" == windows* ]]; then
        binary_name="$APP_NAME.exe"
    fi

    # Check if binary exists in build directory
    if [ -f "$BUILD_DIR/$platform/$binary_name" ]; then
        echo "$BUILD_DIR/$platform/$binary_name"
        return 0
    fi

    # Check if binary exists in current directory
    if [ -f "./$binary_name" ]; then
        echo "./$binary_name"
        return 0
    fi

    # Binary not found
    return 1
}

# Install binary
install_binary() {
    local binary_path=$1

    print_step "Installing to $INSTALL_DIR..."

    # Create install directory if it doesn't exist
    if [ ! -d "$INSTALL_DIR" ]; then
        print_msg "$NC" "Creating directory $INSTALL_DIR..."
        mkdir -p "$INSTALL_DIR"
    fi

    # Check write permissions
    if [ ! -w "$INSTALL_DIR" ]; then
        print_error "No write permission to $INSTALL_DIR"
        print_msg "$NC" "Try running with sudo, or use --local to install to ~/bin"
        exit 1
    fi

    # Copy binary
    cp "$binary_path" "$INSTALL_DIR/$APP_NAME"
    chmod +x "$INSTALL_DIR/$APP_NAME"

    # Remove macOS Gatekeeper quarantine attribute
    if [[ "$OSTYPE" == "darwin"* ]]; then
        if command -v xattr &> /dev/null; then
            xattr -d com.apple.quarantine "$INSTALL_DIR/$APP_NAME" 2>/dev/null || true
            print_success "Removed macOS quarantine attribute"
        fi
    fi

    print_success "Installed $APP_NAME to $INSTALL_DIR"

    # Verify installation
    if command -v "$APP_NAME" &> /dev/null; then
        print_success "$APP_NAME is now available in your PATH"
    else
        print_warning "$APP_NAME installed but not found in PATH"
        print_msg "$NC" "Add $INSTALL_DIR to your PATH:"
        print_msg "$NC" "  export PATH=\"$INSTALL_DIR:\$PATH\""
    fi
}

# Uninstall binary
uninstall_binary() {
    print_step "Uninstalling $APP_NAME..."

    if [ -f "$INSTALL_DIR/$APP_NAME" ]; then
        rm "$INSTALL_DIR/$APP_NAME"
        print_success "Removed $INSTALL_DIR/$APP_NAME"
    else
        print_warning "$APP_NAME not found in $INSTALL_DIR"
    fi
}

# Check installation
check_installation() {
    print_step "Checking installation..."

    if command -v "$APP_NAME" &> /dev/null; then
        local install_path
        install_path=$(command -v "$APP_NAME")
        print_success "$APP_NAME is installed at $install_path"

        # Try to get version
        if "$APP_NAME" --version &> /dev/null; then
            "$APP_NAME" --version
        fi

        return 0
    else
        print_warning "$APP_NAME is not installed or not in PATH"
        return 1
    fi
}

# Verify dependencies
verify_dependencies() {
    print_step "Verifying dependencies..."

    # Check for Claude Code CLI
    if command -v claude &> /dev/null; then
        print_success "Claude Code CLI is installed"
    else
        print_warning "Claude Code CLI not found"
        print_msg "$NC" "Install from: https://claude.ai/download"
    fi

    # Check Claude config directory
    if [ -d "$HOME/.claude" ]; then
        print_success "Claude config directory exists: ~/.claude"
    else
        print_warning "Claude config directory not found: ~/.claude"
        print_msg "$NC" "Run Claude Code at least once to create it"
    fi
}

# Show post-installation message
show_completion_message() {
    print_msg "$GREEN" "\n┌─────────────────────────────────────────┐"
    print_msg "$GREEN" "│     Installation Complete! 🎉          │"
    print_msg "$GREEN" "└─────────────────────────────────────────┘"

    echo ""
    print_msg "$NC" "Get started:"
    print_msg "$NC" "  $APP_NAME"
    echo ""
    print_msg "$NC" "View help:"
    print_msg "$NC" "  $APP_NAME (press ? or h)"
    echo ""
    print_msg "$NC" "For full documentation, see:"
    print_msg "$NC" "  https://github.com/donmecca/claudecode-mcp-manager"
    echo ""
}

# Parse command line arguments
BUILD_FIRST=false
UNINSTALL=false
CHECK_ONLY=false

while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--help)
            usage
            exit 0
            ;;
        -d|--dir)
            INSTALL_DIR="$2"
            shift 2
            ;;
        -l|--local)
            INSTALL_DIR="$HOME/bin"
            shift
            ;;
        -b|--build)
            BUILD_FIRST=true
            shift
            ;;
        -u|--uninstall)
            UNINSTALL=true
            shift
            ;;
        -c|--check)
            CHECK_ONLY=true
            shift
            ;;
        *)
            print_error "Unknown option: $1"
            usage
            exit 1
            ;;
    esac
done

# Main installation process
main() {
    print_msg "$GREEN" "┌─────────────────────────────────────────┐"
    print_msg "$GREEN" "│  ClaudeCode MCP Manager Installation   │"
    print_msg "$GREEN" "└─────────────────────────────────────────┘"

    # Handle check-only mode
    if [ "$CHECK_ONLY" = true ]; then
        check_installation
        verify_dependencies
        exit 0
    fi

    # Handle uninstall
    if [ "$UNINSTALL" = true ]; then
        uninstall_binary
        exit 0
    fi

    # Build if requested
    if [ "$BUILD_FIRST" = true ]; then
        local binary_path
        binary_path=$(build_from_source)
        install_binary "$binary_path"
    else
        # Find existing binary
        local binary_path
        if binary_path=$(find_binary); then
            print_success "Found binary: $binary_path"
            install_binary "$binary_path"
        else
            print_error "Binary not found"
            print_msg "$NC" "Either:"
            print_msg "$NC" "  1. Build first: $0 --build"
            print_msg "$NC" "  2. Download a release from GitHub"
            exit 1
        fi
    fi

    # Verify dependencies
    verify_dependencies

    # Show completion message
    show_completion_message
}

# Run main
main
