#!/usr/bin/env bash
set -euo pipefail

# Install a LaunchAgent for the current user to auto-start PortWatcher at login.

LABEL="dev.local.portwatcher"
PLIST_SRC="packaging/macos/launch_agent.plist"
LA_DIR="$HOME/Library/LaunchAgents"
LOG_DIR="$HOME/Library/Logs"

APP_EXEC="${1:-$HOME/Applications/PortWatcher.app/Contents/MacOS/port-watcher}"

if [[ ! -x "$APP_EXEC" ]]; then
  echo "ERROR: App executable not found or not executable: $APP_EXEC" >&2
  echo "Usage: $0 /absolute/path/to/PortWatcher.app/Contents/MacOS/port-watcher" >&2
  exit 1
fi

mkdir -p "$LA_DIR" "$LOG_DIR"

PLIST_DST="$LA_DIR/$LABEL.plist"
sed "s#__APP_EXEC__#${APP_EXEC}#g; s#__LOG_DIR__#${LOG_DIR}#g" "$PLIST_SRC" > "$PLIST_DST"

echo "Installed LaunchAgent: $PLIST_DST"
echo "Bootstrapping..."
launchctl bootstrap "gui/$(id -u)" "$PLIST_DST" || true
launchctl enable "gui/$(id -u)/$LABEL" || true
launchctl kickstart -k "gui/$(id -u)/$LABEL" || true

echo "Running. View logs at: $LOG_DIR/PortWatcher.*.log"

