# port-watcher

<img width="141" height="215" alt="Screenshot 2025-09-03 at 7 18 19 PM" src="https://github.com/user-attachments/assets/277252b6-cdb4-4a20-b409-85aa801f7f7c" />

## Quick start

- Prereq: Go 1.21+ installed (`go version`).
- Initialize deps (fetch systray):
  - `go mod tidy`
- Run the tray app:
  - `go run ./cmd/port-watcher`
  - or `make run`
- Build a binary:
  - `go build -o bin/port-watcher ./cmd/port-watcher`
  - or `make build`
- Test (when tests exist):
  - `go test ./...`

## Layout

- `go.mod`: Module definition (`module port-watcher`).
- `cmd/port-watcher/main.go`: Application entrypoint.
- `Makefile`: Convenience targets (`run`, `build`, `test`, `tidy`, `fmt`).
- `.gitignore`: Common Go ignores and `bin/` output.
- `icons/`: Optional override PNGs for the tray icon.
- `packaging/`: Mac and Linux packaging templates.
- `scripts/`: Helper scripts for packaging/installation.

## Changing the module path

If you plan to publish, edit `go.mod` and set a fully-qualified path, e.g.:

```
module github.com/<you>/port-watcher
```

Then run `go mod tidy`.

## Tray App Notes

- Menubar/System tray: Launching starts an icon in the menubar (macOS) or system tray (Linux/Windows). Use the menu to Kill All or per-port processes.
- Icons: Place PNGs at `icons/greenTemplate.png`, `icons/redTemplate.png`, and `icons/orangeTemplate.png` to customize. If missing, built-in placeholder icons are used.
- Permissions: Uses `lsof` to detect listening ports; ensure it’s available in your PATH.

### macOS
- Run: `go run ./cmd/port-watcher` and look for the status bar icon.
- Build: `make build` then run `./bin/port-watcher`.
- Bundle as .app: `make package-macos` produces `dist/PortWatcher.app`.
- Create a zip for distribution: `make dist-macos VERSION=v0.1.0` → `dist/PortWatcher-v0.1.0-macOS-<arch>.zip`.
- Start at login (LaunchAgent):
  1) Build or package, then run:
     - `bash scripts/install_macos_launchagent.sh /absolute/path/to/PortWatcher.app/Contents/MacOS/port-watcher`
     - It installs `~/Library/LaunchAgents/dev.local.portwatcher.plist` and starts it.
  - To stop/remove:
     - `launchctl bootout gui/$(id -u)/dev.local.portwatcher` and remove the plist.
  - Notes:
     - The .app sets `LSUIElement` so there’s no Dock icon; it lives in the menu bar.
     - First run may be blocked by Gatekeeper; if needed: `xattr -dr com.apple.quarantine dist/PortWatcher.app`.

### Linux
- Requires CGO and system libraries for tray icons. On Debian/Ubuntu:
  - `sudo apt-get install -y libgtk-3-dev libayatana-appindicator3-dev` (or `libappindicator3-dev` on older distros)
- Run: `go run ./cmd/port-watcher`
- Install autostart:
  - `bash scripts/install_linux_autostart.sh /absolute/path/to/bin/port-watcher`
  - This installs both a desktop autostart entry and a `systemd --user` service.
  - View status: `systemctl --user status port-watcher`
  - Logs depend on desktop/systemd; consider running from a terminal once to verify.

### Windows
- The systray library supports Windows, but this app uses `lsof` and Unix signals; Windows is not currently supported without platform-specific code.

## CI/CD

- GitHub Actions builds macOS app bundles on tag pushes (e.g., `v0.1.0`) and attaches zips to the GitHub Release.
- Workflow: `.github/workflows/release.yml`
- Runners: both Intel (`macos-13`) and Apple Silicon (`macos-latest`) to produce separate arch zips.
- Manual trigger: You can also run it via “Run workflow” (workflow_dispatch).
