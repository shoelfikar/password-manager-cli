#!/usr/bin/env bash
# One-liner installer for passmanager (a CLI password manager).
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/shoelfikar/password-manager/main/scripts/passmanager.sh | sudo bash
#
# Pin a specific version:
#   curl -fsSL https://raw.githubusercontent.com/shoelfikar/password-manager/main/scripts/passmanager.sh \
#     | sudo VERSION=v1.0.2 bash
#
# Install without sudo (user-local bin on your PATH):
#   curl -fsSL https://raw.githubusercontent.com/shoelfikar/password-manager/main/scripts/passmanager.sh \
#     | BIN_DIR="$HOME/.local/bin" bash
#
# What it does:
#   1. Detect OS + arch (Linux/macOS, amd64/arm64).
#   2. Resolve the version to install (env override > latest GitHub release).
#   3. Download the matching release archive + checksums.txt.
#   4. Verify SHA-256.
#   5. Extract and install the `passmanager` binary into BIN_DIR.

set -euo pipefail

OWNER="${PM_OWNER:-shoelfikar}"
REPO="${PM_REPO:-password-manager}"
VERSION="${VERSION:-}"
BIN_DIR="${BIN_DIR:-/usr/local/bin}"
BIN_NAME="passmanager"
TMPDIR_PATH=""

log()  { printf "\033[1;36m[passmanager]\033[0m %s\n" "$*"; }
warn() { printf "\033[1;33m[passmanager]\033[0m %s\n" "$*" >&2; }
die()  { printf "\033[1;31m[passmanager]\033[0m %s\n" "$*" >&2; exit 1; }

cleanup() {
    if [ -n "$TMPDIR_PATH" ] && [ -d "$TMPDIR_PATH" ]; then
        rm -rf "$TMPDIR_PATH"
    fi
}
trap cleanup EXIT

require_cmd() {
    command -v "$1" >/dev/null 2>&1 || die "missing required command: $1"
}

# sha256 verification differs by platform: coreutils ships `sha256sum`, macOS
# ships `shasum`. Pick whichever exists and verify only our archive's line.
verify_checksum() {
    local archive="$1"
    if command -v sha256sum >/dev/null 2>&1; then
        grep " ${archive}\$" checksums.txt | sha256sum --check --status - \
            || die "checksum mismatch — archive may be corrupted or tampered with"
    elif command -v shasum >/dev/null 2>&1; then
        grep " ${archive}\$" checksums.txt | shasum -a 256 --check --status - \
            || die "checksum mismatch — archive may be corrupted or tampered with"
    else
        warn "no sha256sum/shasum found — skipping checksum verification"
    fi
}

detect_platform() {
    local os arch
    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    case "$os" in
        linux | darwin) ;;
        *) die "unsupported OS for this installer: $os (Windows: download the .zip from the releases page)" ;;
    esac

    arch=$(uname -m)
    case "$arch" in
        x86_64 | amd64) arch=amd64 ;;
        aarch64 | arm64) arch=arm64 ;;
        *) die "unsupported architecture: $arch" ;;
    esac

    PLATFORM="${os}_${arch}"
}

resolve_version() {
    if [ -n "$VERSION" ]; then
        log "using pinned version: $VERSION"
        return
    fi
    log "resolving latest release from github.com/$OWNER/$REPO ..."
    # GitHub redirects /releases/latest to /releases/tag/vX.Y.Z — grab the tag
    # from the final URL. No jq, no auth required.
    local url
    url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' \
        "https://github.com/$OWNER/$REPO/releases/latest") \
        || die "failed to query latest release"
    VERSION="${url##*/}"
    if [ -z "$VERSION" ] || [ "$VERSION" = "latest" ]; then
        die "could not resolve latest release tag (got: '$VERSION'). Set VERSION=vX.Y.Z explicitly."
    fi
    log "latest release: $VERSION"
}

download_and_verify() {
    # Archive name follows goreleaser project_name (passmanager), not the repo name.
    local archive="passmanager_${VERSION}_${PLATFORM}.tar.gz"
    local base="https://github.com/$OWNER/$REPO/releases/download/$VERSION"

    TMPDIR_PATH=$(mktemp -d)
    cd "$TMPDIR_PATH"

    log "downloading $archive ..."
    curl -fsSL -o "$archive" "$base/$archive" \
        || die "failed to download $base/$archive"

    log "downloading checksums.txt ..."
    curl -fsSL -o checksums.txt "$base/checksums.txt" \
        || die "failed to download $base/checksums.txt"

    log "verifying SHA-256 ..."
    verify_checksum "$archive"
    log "checksum OK"

    log "extracting ..."
    tar xzf "$archive"

    [ -f "$TMPDIR_PATH/$BIN_NAME" ] || die "$BIN_NAME not found in archive"
}

install_binary() {
    if [ ! -d "$BIN_DIR" ]; then
        mkdir -p "$BIN_DIR" 2>/dev/null \
            || die "cannot create $BIN_DIR — re-run with sudo or set BIN_DIR to a writable path"
    fi
    if [ ! -w "$BIN_DIR" ]; then
        die "no write permission to $BIN_DIR — re-run with sudo (curl ... | sudo bash) or set BIN_DIR=\$HOME/.local/bin"
    fi
    log "installing to $BIN_DIR/$BIN_NAME ..."
    install -m 0755 "$TMPDIR_PATH/$BIN_NAME" "$BIN_DIR/$BIN_NAME"
}

main() {
    require_cmd curl
    require_cmd tar
    require_cmd uname

    detect_platform
    resolve_version
    download_and_verify
    install_binary

    cat <<EOF

[passmanager] passmanager $VERSION installed to $BIN_DIR/$BIN_NAME
         Next: passmanager init   (creates your encrypted vault in ~/.passmanager/)
         Then: passmanager add    (store your first credential)
EOF

    if ! command -v passmanager >/dev/null 2>&1; then
        warn "$BIN_DIR is not on your PATH — add it, e.g.: export PATH=\"$BIN_DIR:\$PATH\""
    fi
}

main "$@"
