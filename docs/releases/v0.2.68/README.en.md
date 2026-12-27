[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.ja.md)

# Todo Flow v0.2.68

Fixes "silent launch is enabled, yet the main window still appears after boot". Now both **opening the app manually** and **launching at sign-in** show only the bottom-right tray icon when "Silent launch" is enabled; the main window appears only via the shortcut or a click on the tray icon.

## Root cause

1. **The app could be started twice at boot**: older versions used Wails' built-in autostart, which registered a Run value named `todo-flow` (without `--silent`) under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`. Since v0.2.41 the app writes its own `Todo Flow` value (with `--silent`) but never removed the old `todo-flow`. With that leftover, Windows started two instances at sign-in; the second instance's single-instance callback called "show main window", breaking silent launch.
2. **The single-instance callback always showed the window**: `OnSecondInstanceLaunch` unconditionally called `ShowWindow()`, even when the first instance had started silently/tray-only with its window hidden.

## Fixes

- **Clean up old/duplicate startup entries**: whenever autostart settings are applied, the app now scans HKCU Run and removes values other than `Todo Flow` that point at this app (the current exe path, or the legacy Wails name `todo-flow` pointing at `todoflow.exe`); the cleanup also runs when autostart is being turned off. Leftovers from older versions can no longer cause a double start.
- **Duplicate launches no longer break silent mode**: new `Desktop.HandleSecondInstance()`. If the primary instance is a silent/tray-only launch and its main window is currently hidden, a second instance **no longer** reveals the main window (covers boot entries launching together and double-clicking the icon again); the shortcut and tray click still open the main window as usual. A second launch of a non-silent instance still brings the existing window to the front.
- **Clearer wording (5 languages)**: the "Silent launch" description now reads "When you open the app manually or it starts at sign-in, only the tray icon appears…; use the shortcut or click the tray icon to open it". No extra setting is added.
- Task data, database schema, sync protocol and the window-style rules for silent mode are unchanged.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.68-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.68-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.68-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.68-windows-amd64-setup.exe /S`.

## Upgrade notes

- When upgrading from v0.2.63–v0.2.67 with a database that has completed the legacy tag cleanup migration: the existing install folder is reused; v0.2.68 adds no new data migration.
- **When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run)**: the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping.

> **Back up before upgrading (if you want to keep legacy tag data)**: in v0.2.62 or earlier, open Settings → Data, click "Back up now", click "Verify" on that file in the backup list, and save an extra copy of the generated `.db` file (in another folder or cloud drive).
>
> **Restoring a backup will not bring back usable tags**: v0.2.68 still has no tag UI or tag grouping; even restoring a pre-upgrade backup will not make legacy tags usable in the app, and will not make tags usable again. No downgrade or recovery path is promised. See [the v0.2.63 pre-upgrade backup notice](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).
- If an older version left a `todo-flow` registry value while autostart was on, the first launch after upgrading cleans it automatically; subsequent boots start only once.
- To check the settings: Settings → General / Launch mode → enable "Silent launch". For automatic startup you also need "Launch at startup".
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Reproduction (before the fix build): `general.startupSilent=true`, start one instance with `--silent` (simulating autostart), then 400ms later start another without arguments — the main window was revealed: `IsWindowVisible=true`.
- After the fix, same scenario: `MainWindowHandle=0`, `IsWindowVisible=false`.
- Registry cleanup: temporarily wrote `todo-flow` and `Todo Flow Stale` pointing at the current exe; after launching the app both were removed; with autostart off no `Todo Flow` value remains.
- Simulated real autostart: with `general.startAtLogin=true` + `general.startupSilent=true`, one launch produced the Run value `"C:\...\todoflow.exe" --silent`; starting the app via that command gave `MainWindowHandle=0`, `IsWindowVisible=false`, `runtime-status.json` with `launchMode: "tray"` and `silentArg: true`.
- New unit tests: `TestCommandExecutable`, `TestIsStaleRunValue`, `TestSecondInstanceShowsWindow`.
- Test state restored afterwards: `general.startAtLogin=false`, `general.startupSilent=false`, `launch.mode=normal`, and all test registry values removed.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: an actual reboot end to end (verified with the Run command and simulated duplicate launches); stale entries from other old install paths; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.68)
