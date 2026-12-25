#!/usr/bin/env sh
# One-line installer & updater for gkit on macOS and Linux.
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

CURL_RETRY_FLAGS="--retry 3 --retry-delay 2"

download_file() {
    url="$1"
    dest="$2"
    if ! curl $CURL_RETRY_FLAGS -fsSL "$url" -o "$dest"; then
        echo "[error] Failed to download: $url" >&2
        echo "[info] Check network/proxy settings (http_proxy/https_proxy) or install from source: go install github.com/$REPO/cmd/gkit@latest" >&2
        exit 1
    fi
}

resolve_latest_tag() {
    # Prefer HTTP redirect to avoid unauthenticated GitHub API rate limits.
    loc="$(curl $CURL_RETRY_FLAGS -fsSI "https://github.com/$REPO/releases/latest" 2>/dev/null | tr -d '\r' | sed -n 's/^[Ll]ocation:[[:space:]]*//p' | head -n 1 || true)"
    case "$loc" in
        */tag/*)
            printf '%s\n' "${loc##*/tag/}"
            return 0
            ;;
    esac
    curl $CURL_RETRY_FLAGS -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
        | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' \
        | head -n 1
}

verify_sha256() {
    file="$1"
    expected="$2"
    if command -v sha256sum >/dev/null 2>&1; then
        actual="$(sha256sum "$file" | awk '{print $1}')"
    elif command -v shasum >/dev/null 2>&1; then
        actual="$(shasum -a 256 "$file" | awk '{print $1}')"
    else
        echo "[warn] Neither sha256sum nor shasum found; skipping SHA256 verification." >&2
        return 0
    fi
    if [ "$(printf '%s' "$actual" | tr '[:upper:]' '[:lower:]')" != "$(printf '%s' "$expected" | tr '[:upper:]' '[:lower:]')" ]; then
        echo "[error] SHA256 mismatch for $file (expected $expected, got $actual)." >&2
        exit 1
    fi
    echo "[ok] SHA256 checksum verified."
}

OS="$(detect_os)"
ARCH="$(detect_arch)"

PREV_VER=""
if [ -x "$INSTALL_DIR/gkit" ]; then
    PREV_VER="$("$INSTALL_DIR/gkit" version 2>/dev/null | awk '{print $2}' || true)"
fi

if [ "$VERSION" = "latest" ]; then
    TAG="$(resolve_latest_tag)"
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
BASE_URL="https://github.com/$REPO/releases/download/$TAG"
URL="$BASE_URL/$ASSET"
CHECKSUM_URL="$BASE_URL/checksums.txt"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "[step] Downloading checksums.txt and $ASSET ($TAG)..."
download_file "$CHECKSUM_URL" "$TMP_DIR/checksums.txt"
download_file "$URL" "$TMP_DIR/$ASSET"

EXPECTED_HASH="$(awk -v asset="$ASSET" '$2 == asset || $2 == "*"asset {print $1; exit}' "$TMP_DIR/checksums.txt")"
if [ -z "$EXPECTED_HASH" ]; then
    echo "[error] Could not find checksum entry for $ASSET in checksums.txt." >&2
    exit 1
fi
verify_sha256 "$TMP_DIR/$ASSET" "$EXPECTED_HASH"

echo "[step] Extracting to $INSTALL_DIR..."
mkdir -p "$INSTALL_DIR"
tar -xzf "$TMP_DIR/$ASSET" -C "$TMP_DIR"
install -m 0755 "$TMP_DIR/gkit" "$INSTALL_DIR/gkit.new.$$"
mv -f "$TMP_DIR/gkit" "$INSTALL_DIR/gkit.new.$$" 2>/dev/null || true
chmod 0755 "$INSTALL_DIR/gkit.new.$$"
mv -f "$INSTALL_DIR/gkit.new.$$" "$INSTALL_DIR/gkit"

if [ -n "$PREV_VER" ]; then
    echo "[ok] Updated $INSTALL_DIR/gkit ($PREV_VER -> $TAG)."
else
    echo "[ok] Installed $INSTALL_DIR/gkit ($TAG)."
fi

case ":$PATH:" in
    *":$INSTALL_DIR:"*) ;;
    *)
        echo "[warn] $INSTALL_DIR is not in your PATH. Add this to your shell profile:" >&2
        echo "       export PATH=\"$INSTALL_DIR:\$PATH\"" >&2
        ;;
esac

if [ "${GKIT_SKIP_SETUP:-0}" != "1" ]; then
    if [ -n "$PREV_VER" ] && { [ -f "$HOME/.config/gkit/init.zsh" ] || [ -f "$HOME/.config/gkit/init.bash" ]; }; then
        "$INSTALL_DIR/gkit" setup --refresh
    elif [ "$WITH_G" = "1" ]; then
        "$INSTALL_DIR/gkit" setup --with-g
    else
        "$INSTALL_DIR/gkit" setup
    fi
fi

echo "[info] Useful commands: gkit list | gkit doctor | gkit upgrade | gkit setup --remove"
if [ "$WITH_G" = "1" ] && [ -z "$PREV_VER" ]; then
    echo "[info] Short alias 'g' is enabled by default. To disable it anytime, run: gkit setup"
fi
echo "[ok] Done. Restart your terminal to activate."
