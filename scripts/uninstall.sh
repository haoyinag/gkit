#!/usr/bin/env sh
# Uninstaller for gkit on macOS and Linux.
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/haoyinag/gkit/master/scripts/uninstall.sh | sh -s -- --purge
set -eu

INSTALL_DIR="${GKIT_INSTALL_DIR:-$HOME/.local/bin}"
PURGE=0

for arg in "$@"; do
    case "$arg" in
        --purge) PURGE=1 ;;
        *)
            echo "[error] Unknown argument: $arg (supported: --purge)" >&2
            exit 1
            ;;
    esac
done

BIN_PATH="$INSTALL_DIR/gkit"
GKIT_CMD=""
if [ -x "$BIN_PATH" ]; then
    GKIT_CMD="$BIN_PATH"
elif command -v gkit >/dev/null 2>&1; then
    GKIT_CMD="$(command -v gkit)"
fi

if [ -n "$GKIT_CMD" ]; then
    echo "[step] Removing gkit shell integration..."
    "$GKIT_CMD" setup --remove --all || true
fi

if [ -f "$BIN_PATH" ]; then
    rm -f "$BIN_PATH"
    echo "[ok] Removed binary: $BIN_PATH"
else
    echo "[info] Binary not found at $BIN_PATH (if installed via Homebrew, run: brew uninstall gkit)."
fi

CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/gkit"
if [ "$PURGE" = "1" ]; then
    if [ -d "$CONFIG_DIR" ]; then
        rm -rf "$CONFIG_DIR"
        echo "[ok] Purged config directory: $CONFIG_DIR"
    fi
else
    if [ -f "$CONFIG_DIR/commands.json" ]; then
        echo "[info] Preserved custom commands: $CONFIG_DIR/commands.json (pass --purge to remove)."
    fi
fi

echo "[ok] Uninstall complete. Restart your terminal to clear active shell functions."
