[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.ja.md)

# Todo Flow v0.2.65

Silent launch now applies to every cold start, and the "window state when opening the main window" setting now governs how the window appears when summoned with the shortcut or by clicking the tray icon (and at startup when silent launch is off).

## Behavior changes

- **Silent launch now applies to any cold start**: as long as "Silent launch" is checked under Settings → General / Launch mode, launching the app from the exe, the Start menu or the sign-in auto-start shows only the tray icon in the bottom-right corner — no main window and no taskbar button.
  - "Launch at startup" is no longer required. With only silent launch on, opening the app manually still hides it to the tray; with both on, sign-in starts silently too.
  - If the app is already running, starting it again still brings the existing main window to the front (single instance).
- **"Window state when opening" controls the summoned window**: the global shortcut (default `Ctrl+Shift+Space`) and clicking the tray icon use the same path and give identical results; the setting also decides the startup style when silent launch is off:
  - Normal window: windowed, even if the last close was maximized;
  - Maximized: always opens maximized;
  - Restore last-closed state: restores what it was when last closed (e.g. maximized);
  - Tray only / Minimized: kept as startup modes; when summoned from the tray or shortcut they restore the last window state.
- **State is saved before hiding to tray**: `window-state.json` is written before the window is hidden, so "restore last-closed state" reflects the real maximized/normal state at close time.
- **No restart needed**: `launch.mode` no longer carries a "restart required" badge; the next time the main window opens it uses the new style.
- Task data, the database schema and the sync protocol are unchanged.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.65-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.65-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.65-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.65-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.64 or earlier: the existing install folder is reused; data is untouched.
- If only silent launch was enabled before (launch at startup off), manually opening the app now also hides it to the tray; use the shortcut or click the tray icon to open it.
- If an existing Run entry was written without `--silent`, launching once or toggling either switch rewrites it with `--silent`.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Silent launch (manual cold start, no `--silent`): with `general.startupSilent=true` and `launch.mode=normal`, running `todoflow.exe` directly gives `MainWindowHandle=0`, `IsWindowVisible=false`; `runtime-status.json` records `launchMode: "tray"`, `silentArg: false`, `trayReady: true`.
- Open styles (second-instance launch invokes the same `ShowWindow` path as tray clicks / shortcuts): `normal` → visible, not maximized; `maximized` → visible and maximized; `last` with `maximised:true` → visible and maximized; `last` with `maximised:false` → visible, not maximized.
- Close to tray then reopen: after `WM_CLOSE`, `IsWindowVisible=false` and `window-state.json` stores `maximised:true`; a second launch brings it back with `IsWindowVisible=true`, `IsZoomed=true`.
- With silent launch off: running `todoflow.exe` shows the window; `normal` → not maximized, `maximized` → maximized, `last` (saved maximized) → maximized.
- UI copy (verified via CDP): the Launch page shows "Window state when opening", the new description, "Restore last-closed state" and "Silent launch"; the General page shows the updated silent-launch description.
- New `app/platform/window_start_test.go` covers hidden starts never using maximized StartState, `startupSilent`/`last` precedence, normal ignores last maximized, `last` restores maximized/normal, and `hiddenStart` decisions.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: a real PC reboot (Run entry at sign-in) end to end; this automation did not physically click the tray icon or inject the global shortcut (the shared `ShowWindow` path was verified through single-instance reveal); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.65)
