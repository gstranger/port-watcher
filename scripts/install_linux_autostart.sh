#!/usr/bin/env bash
set -euo pipefail

# Install autostart for desktop environments and/or systemd --user

BIN_PATH="${1:-$PWD/bin/port-watcher}"

if [[ ! -x "$BIN_PATH" ]]; then
  echo "ERROR: Binary not found or not executable: $BIN_PATH" >&2
  echo "Usage: $0 /absolute/path/to/port-watcher" >&2
  exit 1
fi

AUTOSTART_DIR="$HOME/.config/autostart"
mkdir -p "$AUTOSTART_DIR"
cp packaging/linux/port-watcher.desktop "$AUTOSTART_DIR/port-watcher.desktop"
sed -i.bak "s#__APP_EXEC__#${BIN_PATH}#g" "$AUTOSTART_DIR/port-watcher.desktop"
rm -f "$AUTOSTART_DIR/port-watcher.desktop.bak"
echo "Installed desktop autostart: $AUTOSTART_DIR/port-watcher.desktop"

SYSTEMD_USER_DIR="$HOME/.config/systemd/user"
mkdir -p "$SYSTEMD_USER_DIR"
SERVICE_FILE="$SYSTEMD_USER_DIR/port-watcher.service"
cp packaging/linux/port-watcher.service "$SERVICE_FILE"
sed -i.bak "s#__APP_EXEC__#${BIN_PATH}#g" "$SERVICE_FILE"
rm -f "$SERVICE_FILE.bak"

echo "Enabling systemd --user service..."
systemctl --user daemon-reload || true
systemctl --user enable --now port-watcher.service || true

echo "Autostart installed. Log out/in or reboot if not starting automatically."

