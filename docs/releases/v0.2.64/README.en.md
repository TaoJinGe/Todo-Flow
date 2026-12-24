[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.ja.md)

# Todo Flow v0.2.64

Fixes "silent launch is enabled, yet the main window still pops up after boot and takes a taskbar button". With silent launch on, only the tray icon appears at login: no main window and no taskbar button.

## Fixes

- **The window still showed on a silent launch**: when the window was maximised before closing (`maximised: true` in `window-state.json`), the "restore last window state" setting asked Wails to create the window in the maximised start state. Wails restores maximisation with `ShowWindow(SW_MAXIMIZE)`, which reveals the otherwise `Hidden` window and creates a taskbar button for it.
  - when this launch hides the window (`--silent` or `launch.mode=tray`), the maximised/minimised start state is **no longer applied**;
  - your saved maximised state is not lost: it is restored the first time the window is actually opened from the tray or via a shortcut;
  - until the window has been shown at least once, the hidden window's temporary geometry no longer overwrites `window-state.json`, so quitting while still hidden will not erase your previous state.
- Tray icon, its context menu and global shortcuts behave as before.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.64-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.64-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.64-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.64-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.63 or earlier: the existing install folder is reused; data is untouched.
- To start in the tray only, enable both "Launch at startup" and "Silent launch at startup" under Settings → General / Launch. With only silent launch on and launch at startup off, no Run entry is written and the app will not start at login.
- If an existing Run entry was written without `--silent`, launching once or toggling either switch rewrites it with `--silent`.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Repro conditions: `window-state.json` with `maximised: true`, `window.restoreLastState=true`, `launch.mode=normal`, launched with `--silent`.
- Before the fix: the window became visible about 0.4s after start (`IsWindowVisible=true`, taskbar button appeared).
- After the fix: launching with `--silent` yields `MainWindowHandle=0` and `IsWindowVisible=false`; `runtime-status.json` reports `launchMode: "tray"`, `silentArg: true`, `trayReady: true`.
- First reveal: starting a second instance (single-instance focus) made the window `IsWindowVisible=true` and `IsZoomed=true` (maximised state restored); `window-state.json` stayed `maximised: true`.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: a real PC reboot (sign-in-triggered Run entry) end to end; mixed multi-monitor/DPI setups; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.64)
