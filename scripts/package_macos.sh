#!/usr/bin/env bash
set -euo pipefail

# Package a macOS .app bundle for PortWatcher

APP_NAME="PortWatcher"
IDENTIFIER="dev.local.portwatcher"
BIN_NAME="port-watcher"
ENTRY="./cmd/port-watcher"
DIST_DIR="dist"
APP_DIR="$DIST_DIR/$APP_NAME.app"
CONTENTS="$APP_DIR/Contents"
MACOS_DIR="$CONTENTS/MacOS"
RES_DIR="$CONTENTS/Resources"

echo "[1/3] Building binary..."
mkdir -p "$DIST_DIR"
GOOS=darwin GOARCH=$(uname -m | sed 's/x86_64/amd64/;s/arm64/arm64/') \
  go build -o "$DIST_DIR/$BIN_NAME" "$ENTRY"

echo "[2/3] Creating .app bundle..."
rm -rf "$APP_DIR"
mkdir -p "$MACOS_DIR" "$RES_DIR"
cp packaging/macos/Info.plist "$CONTENTS/Info.plist"
cp "$DIST_DIR/$BIN_NAME" "$MACOS_DIR/$BIN_NAME"
chmod +x "$MACOS_DIR/$BIN_NAME"

echo "[3/3] Done: $APP_DIR"
echo "Launch agent can point to: $APP_DIR/Contents/MacOS/$BIN_NAME"

