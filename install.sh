#!/usr/bin/env bash
# Reflect — One-click installer
# Usage: curl -fsSL https://raw.githubusercontent.com/slashexx/reflect/main/install.sh | bash
#
# Detects OS and architecture, downloads the latest release binary,
# and installs it to /usr/local/bin (or ~/.local/bin as fallback).

set -euo pipefail

REPO="slashexx/reflect"
BINARY_NAME="reflect"
INSTALL_DIR="/usr/local/bin"

# --- Helpers ---------------------------------------------------------------

log()   { printf "\033[1;34m==>\033[0m %s\n" "$*"; }
ok()    { printf "\033[1;32m==>\033[0m %s\n" "$*"; }
warn()  { printf "\033[1;33mWARN:\033[0m %s\n" "$*"; }
err()   { printf "\033[1;31mERROR:\033[0m %s\n" "$*" >&2; exit 1; }

need_cmd() {
    command -v "$1" >/dev/null 2>&1 || err "Required command not found: $1"
}

# --- Detect OS -------------------------------------------------------------

detect_os() {
    local os
    os="$(uname -s)"
    case "$os" in
        Linux*)   echo "linux" ;;
        Darwin*)  echo "darwin" ;;
        MINGW*|MSYS*|CYGWIN*) echo "windows" ;;
        *)        err "Unsupported OS: $os" ;;
    esac
}

# --- Detect Architecture ---------------------------------------------------

detect_arch() {
    local arch
    arch="$(uname -m)"
    case "$arch" in
        x86_64|amd64)   echo "amd64" ;;
        aarch64|arm64)  echo "arm64" ;;
        armv7l|armhf)   echo "armv7" ;;
        i386|i686)      echo "386" ;;
        *)              err "Unsupported architecture: $arch" ;;
    esac
}

# --- Resolve install directory ---------------------------------------------

resolve_install_dir() {
    if [ -w "$INSTALL_DIR" ]; then
        echo "$INSTALL_DIR"
        return
    fi

    # Try with sudo
    if command -v sudo >/dev/null 2>&1; then
        echo "$INSTALL_DIR"
        return
    fi

    # Fallback to user-local directory
    local fallback="$HOME/.local/bin"
    mkdir -p "$fallback"
    warn "Cannot write to $INSTALL_DIR — installing to $fallback"
    warn "Make sure $fallback is in your PATH."
    echo "$fallback"
}

# --- Fetch latest version --------------------------------------------------

get_latest_version() {
    local url="https://api.github.com/repos/${REPO}/releases/latest"

    if command -v curl >/dev/null 2>&1; then
        curl -fsSL "$url" | grep '"tag_name"' | head -1 | sed -E 's/.*"([^"]+)".*/\1/'
    elif command -v wget >/dev/null 2>&1; then
        wget -qO- "$url" | grep '"tag_name"' | head -1 | sed -E 's/.*"([^"]+)".*/\1/'
    else
        err "Neither curl nor wget found. Install one and try again."
    fi
}

# --- Download and install --------------------------------------------------

download_and_install() {
    local version="$1" os="$2" arch="$3" dest_dir="$4"

    # Strip leading 'v' for filename convention
    local ver_stripped="${version#v}"

    local ext="tar.gz"
    if [ "$os" = "windows" ]; then
        ext="zip"
    fi

    local filename="${BINARY_NAME}_${ver_stripped}_${os}_${arch}.${ext}"
    local url="https://github.com/${REPO}/releases/download/${version}/${filename}"

    local tmpdir
    tmpdir="$(mktemp -d)"
    trap 'rm -rf "$tmpdir"' EXIT

    log "Downloading ${filename}..."

    if command -v curl >/dev/null 2>&1; then
        curl -fsSL -o "${tmpdir}/${filename}" "$url" || err "Download failed. Check that release ${version} has asset ${filename} at:\n  ${url}"
    else
        wget -q -O "${tmpdir}/${filename}" "$url" || err "Download failed. Check that release ${version} has asset ${filename} at:\n  ${url}"
    fi

    log "Extracting..."

    if [ "$ext" = "zip" ]; then
        need_cmd unzip
        unzip -q "${tmpdir}/${filename}" -d "${tmpdir}/extract"
    else
        tar -xzf "${tmpdir}/${filename}" -C "${tmpdir}" 2>/dev/null || \
        tar -xf "${tmpdir}/${filename}" -C "${tmpdir}"
    fi

    # Find the binary (may be at top level or inside a directory)
    local bin_path
    bin_path="$(find "$tmpdir" -name "$BINARY_NAME" -type f ! -path '*/\.*' | head -1)"

    if [ -z "$bin_path" ]; then
        # On Windows the binary has .exe extension
        bin_path="$(find "$tmpdir" -name "${BINARY_NAME}.exe" -type f | head -1)"
    fi

    if [ -z "$bin_path" ]; then
        err "Binary not found in downloaded archive."
    fi

    chmod +x "$bin_path"

    # Install — use sudo if needed
    if [ -w "$dest_dir" ]; then
        mv "$bin_path" "${dest_dir}/${BINARY_NAME}"
    else
        log "Installing to ${dest_dir} (requires sudo)..."
        sudo mv "$bin_path" "${dest_dir}/${BINARY_NAME}"
    fi
}

# --- Build from source (fallback) -----------------------------------------

build_from_source() {
    log "No release found. Building from source..."

    need_cmd go

    local go_version
    go_version="$(go version | grep -oE '[0-9]+\.[0-9]+' | head -1)"

    log "Using Go ${go_version}"
    go install "github.com/${REPO}/cmd/reflect@latest"

    local gobin="${GOBIN:-$(go env GOPATH)/bin}"
    ok "Installed via 'go install' to ${gobin}/reflect"
    ok "Make sure ${gobin} is in your PATH."
    exit 0
}

# --- Main ------------------------------------------------------------------

main() {
    log "Reflect Installer"
    echo ""

    local os arch version dest_dir
    os="$(detect_os)"
    arch="$(detect_arch)"

    log "Detected: ${os}/${arch}"

    version="$(get_latest_version 2>/dev/null || true)"

    if [ -z "$version" ]; then
        warn "Could not fetch latest release (no releases yet or GitHub API unavailable)."
        build_from_source
    fi

    log "Latest version: ${version}"

    dest_dir="$(resolve_install_dir)"

    download_and_install "$version" "$os" "$arch" "$dest_dir"

    echo ""
    ok "Reflect ${version} installed to ${dest_dir}/${BINARY_NAME}"
    echo ""

    # Verify
    if command -v "$BINARY_NAME" >/dev/null 2>&1; then
        echo "  $($BINARY_NAME version 2>/dev/null || echo "${BINARY_NAME} ${version}")"
    else
        warn "${BINARY_NAME} is not in your PATH."
        echo "  Add this to your shell profile:"
        echo "    export PATH=\"${dest_dir}:\$PATH\""
    fi

    echo ""
    echo "  Get started:"
    echo "    reflect record -t http://localhost:8080"
    echo "    reflect generate -i .reflect/sessions/<name> -o tests/"
    echo "    reflect replay -t tests/ --target http://localhost:8080"
    echo ""
}

main "$@"
