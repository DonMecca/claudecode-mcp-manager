#!/usr/bin/env bash

#
# ClaudeCode MCP Manager - Build Script
#
# This script builds binaries for multiple platforms
# Usage: ./scripts/build.sh [options]
#

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Build configuration
APP_NAME="mcp-manager"
VERSION="${VERSION:-dev}"
BUILD_DIR="build"
DIST_DIR="dist"

# Supported platforms
PLATFORMS=(
    "darwin/amd64"
    "darwin/arm64"
    "linux/amd64"
    "linux/arm64"
    "windows/amd64"
)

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

Build ClaudeCode MCP Manager for multiple platforms.

OPTIONS:
    -h, --help          Show this help message
    -v, --version VER   Set version number (default: dev)
    -p, --platform OS   Build for specific platform only
                        Options: darwin, linux, windows, all
    -c, --clean         Clean build artifacts before building
    -d, --dev           Development build (faster, no optimizations)
    --ldflags FLAGS     Additional ldflags to pass to go build

EXAMPLES:
    # Build for all platforms
    $0

    # Build for macOS only
    $0 --platform darwin

    # Build with version number
    $0 --version 1.0.0

    # Clean build
    $0 --clean

    # Development build (faster)
    $0 --dev

EOF
}

# Clean build artifacts
clean() {
    print_step "Cleaning build artifacts..."
    rm -rf "$BUILD_DIR" "$DIST_DIR"
    print_success "Cleaned build directories"
}

# Verify Go installation
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed. Please install Go 1.21 or higher."
        exit 1
    fi

    local go_version
    go_version=$(go version | awk '{print $3}' | sed 's/go//')
    print_success "Found Go version $go_version"
}

# Get git commit hash
get_commit_hash() {
    if git rev-parse --git-dir > /dev/null 2>&1; then
        git rev-parse --short HEAD
    else
        echo "unknown"
    fi
}

# Get build timestamp
get_build_time() {
    date -u '+%Y-%m-%dT%H:%M:%SZ'
}

# Build for a specific platform
build_platform() {
    local platform=$1
    local goos=${platform%/*}
    local goarch=${platform#*/}

    local output_name="$APP_NAME"
    if [ "$goos" = "windows" ]; then
        output_name="$APP_NAME.exe"
    fi

    local output_dir="$BUILD_DIR/${goos}_${goarch}"
    local output_path="$output_dir/$output_name"

    print_step "Building for $goos/$goarch..."

    # Create output directory
    mkdir -p "$output_dir"

    # Build flags
    local commit_hash
    local build_time
    commit_hash=$(get_commit_hash)
    build_time=$(get_build_time)

    local ldflags="-s -w"
    ldflags="$ldflags -X main.Version=$VERSION"
    ldflags="$ldflags -X main.CommitHash=$commit_hash"
    ldflags="$ldflags -X main.BuildTime=$build_time"

    if [ -n "$CUSTOM_LDFLAGS" ]; then
        ldflags="$ldflags $CUSTOM_LDFLAGS"
    fi

    if [ "$DEV_BUILD" = "true" ]; then
        # Development build: faster, no optimizations
        GOOS=$goos GOARCH=$goarch go build \
            -o "$output_path" \
            .
    else
        # Production build: optimized
        GOOS=$goos GOARCH=$goarch go build \
            -ldflags="$ldflags" \
            -trimpath \
            -o "$output_path" \
            .
    fi

    if [ $? -eq 0 ]; then
        local size
        size=$(du -h "$output_path" | cut -f1)
        print_success "Built $output_name ($size) → $output_path"

        # Make executable (except Windows)
        if [ "$goos" != "windows" ]; then
            chmod +x "$output_path"
        fi

        # Clear ALL macOS extended attributes on Darwin builds (includes quarantine)
        if [ "$goos" = "darwin" ]; then
            if command -v xattr &> /dev/null; then
                xattr -cr "$output_path" 2>/dev/null || true
                print_success "Cleared macOS extended attributes"
            fi
        fi

        return 0
    else
        print_error "Failed to build for $goos/$goarch"
        return 1
    fi
}

# Create distribution archives
create_archives() {
    print_step "Creating distribution archives..."

    mkdir -p "$DIST_DIR"

    for platform_dir in "$BUILD_DIR"/*; do
        if [ -d "$platform_dir" ]; then
            local platform_name
            platform_name=$(basename "$platform_dir")

            local archive_name="${APP_NAME}_${VERSION}_${platform_name}"

            # Copy README and LICENSE to platform dir
            cp README.md "$platform_dir/" 2>/dev/null || true
            cp LICENSE "$platform_dir/" 2>/dev/null || true

            # Create archive
            if [[ "$platform_name" == windows* ]]; then
                # ZIP for Windows
                (cd "$BUILD_DIR" && zip -q -r "../$DIST_DIR/${archive_name}.zip" "$(basename "$platform_dir")")
                print_success "Created $DIST_DIR/${archive_name}.zip"
            else
                # tar.gz for Unix-like systems
                tar -czf "$DIST_DIR/${archive_name}.tar.gz" -C "$BUILD_DIR" "$(basename "$platform_dir")"
                print_success "Created $DIST_DIR/${archive_name}.tar.gz"
            fi
        fi
    done
}

# Generate checksums
generate_checksums() {
    print_step "Generating checksums..."

    local checksum_file="$DIST_DIR/checksums.txt"

    if command -v sha256sum &> /dev/null; then
        (cd "$DIST_DIR" && sha256sum *.{tar.gz,zip} 2>/dev/null > checksums.txt)
    elif command -v shasum &> /dev/null; then
        (cd "$DIST_DIR" && shasum -a 256 *.{tar.gz,zip} 2>/dev/null > checksums.txt)
    else
        print_warning "Neither sha256sum nor shasum found, skipping checksums"
        return
    fi

    if [ -f "$checksum_file" ]; then
        print_success "Generated checksums → $checksum_file"
        cat "$checksum_file"
    fi
}

# Display build summary
show_summary() {
    print_step "Build Summary"

    echo ""
    echo "Version:     $VERSION"
    echo "Commit:      $(get_commit_hash)"
    echo "Build Time:  $(get_build_time)"
    echo ""

    if [ -d "$BUILD_DIR" ]; then
        echo "Binaries:"
        find "$BUILD_DIR" -type f -name "$APP_NAME*" -exec ls -lh {} \; | awk '{print "  " $9 " (" $5 ")"}'
    fi

    echo ""

    if [ -d "$DIST_DIR" ]; then
        echo "Archives:"
        find "$DIST_DIR" -type f \( -name "*.tar.gz" -o -name "*.zip" \) -exec ls -lh {} \; | awk '{print "  " $9 " (" $5 ")"}'
    fi

    echo ""
    print_success "Build complete! 🎉"
}

# Parse command line arguments
CLEAN=false
DEV_BUILD=false
SPECIFIC_PLATFORM=""
CUSTOM_LDFLAGS=""

while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--help)
            usage
            exit 0
            ;;
        -v|--version)
            VERSION="$2"
            shift 2
            ;;
        -p|--platform)
            SPECIFIC_PLATFORM="$2"
            shift 2
            ;;
        -c|--clean)
            CLEAN=true
            shift
            ;;
        -d|--dev)
            DEV_BUILD=true
            shift
            ;;
        --ldflags)
            CUSTOM_LDFLAGS="$2"
            shift 2
            ;;
        *)
            print_error "Unknown option: $1"
            usage
            exit 1
            ;;
    esac
done

# Main build process
main() {
    print_msg "$GREEN" "┌─────────────────────────────────────────┐"
    print_msg "$GREEN" "│  ClaudeCode MCP Manager Build Script   │"
    print_msg "$GREEN" "└─────────────────────────────────────────┘"

    # Clean if requested
    if [ "$CLEAN" = true ]; then
        clean
    fi

    # Check Go installation
    check_go

    # Download dependencies
    print_step "Downloading dependencies..."
    go mod download
    go mod verify
    print_success "Dependencies verified"

    # Determine which platforms to build
    local platforms_to_build=()

    if [ -n "$SPECIFIC_PLATFORM" ]; then
        case $SPECIFIC_PLATFORM in
            darwin)
                platforms_to_build=("darwin/amd64" "darwin/arm64")
                ;;
            linux)
                platforms_to_build=("linux/amd64" "linux/arm64")
                ;;
            windows)
                platforms_to_build=("windows/amd64")
                ;;
            all)
                platforms_to_build=("${PLATFORMS[@]}")
                ;;
            *)
                print_error "Unknown platform: $SPECIFIC_PLATFORM"
                print_msg "$NC" "Supported platforms: darwin, linux, windows, all"
                exit 1
                ;;
        esac
    else
        # Build for all platforms by default
        platforms_to_build=("${PLATFORMS[@]}")
    fi

    # Build for each platform
    local build_count=0
    local total_platforms=${#platforms_to_build[@]}

    for platform in "${platforms_to_build[@]}"; do
        build_count=$((build_count + 1))
        print_msg "$BLUE" "\n[$build_count/$total_platforms]"

        if build_platform "$platform"; then
            :  # Success, continue
        else
            print_error "Build failed for $platform"
            exit 1
        fi
    done

    # Create distribution archives
    if [ "$DEV_BUILD" != "true" ]; then
        create_archives
        generate_checksums
    else
        print_warning "Skipping archives creation (dev build)"
    fi

    # Show summary
    show_summary
}

# Run main
main
