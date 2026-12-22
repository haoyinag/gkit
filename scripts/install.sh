#!/usr/bin/env sh
# One-line installer for gkit on macOS and Linux.
# Usage: curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/install.sh | sh
set -eu

REPO="haoyinag/gkit"
VERSION="${GKIT_VERSION:-latest}"
INSTALL_DIR="${GKIT_INSTALL_DIR:-$HOME/.local/bin}"
WITH_G="${GKIT_WITH_G:-1}"

detect_os() {
    case "$(uname -s)" in
        Linux*)  echo "linux" ;;
        Darwin*) echo "darwin" ;;
        *)       echo "Unsupported OS: $(uname -s)" >&2; exit 1 ;;
    esac
}

detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64)  echo "amd64" ;;
        arm64|aarch64) echo "arm64" ;;
        *)             echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
    esac
}

OS="$(detect_os)"
ARCH="$(detect_arch)"

if [ "$VERSION" = "latest" ]; then
    TAG="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
else
    TAG="$VERSION"
fi

if [ -z "$TAG" ]; then
    echo "[error] Could not resolve a release tag for $REPO." >&2
    echo "[info] Install from source instead: go install github.com/$REPO/cmd/gkit@latest" >&2
    exit 1
fi

VER_NO_V="${TAG#v}"
ASSET="gkit_${VER_NO_V}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/$REPO/releases/download/$TAG/$ASSET"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "[step] Downloading $URL..."
curl -fsSL "$URL" -o "$TMP_DIR/$ASSET"

echo "[step] Extracting to $INSTALL_DIR..."
mkdir -p "$INSTALL_DIR"
tar -xzf "$TMP_DIR/$ASSET" -C "$TMP_DIR"
install -m 0755 "$TMP_DIR/gkit" "$INSTALL_DIR/gkit"

echo "[ok] Installed $INSTALL_DIR/gkit ($TAG)."

case ":$PATH:" in
    *":$INSTALL_DIR:"*) ;;
    *)
        echo "[warn] $INSTALL_DIR is not in your PATH. Add this to your shell profile:" >&2
        echo "       export PATH=\"$INSTALL_DIR:\$PATH\"" >&2
        ;;
esac

if [ "${GKIT_SKIP_SETUP:-0}" != "1" ]; then
    if [ "$WITH_G" = "1" ]; then
        "$INSTALL_DIR/gkit" setup --with-g
    else
        "$INSTALL_DIR/gkit" setup
    fi
fi

echo "[ok] Done. Restart your terminal to start using gkit and gk."
