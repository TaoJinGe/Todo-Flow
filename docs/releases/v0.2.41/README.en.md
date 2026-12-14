[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.ja.md)

# Todo Flow v0.2.41

Adds a "silent launch at startup" option, and fixes the rename box not closing on an outside click plus the `Inbox 0` column reappearing on every start.

## What's new

- **Silent launch at startup**: Settings → Launch → "Silent launch at startup". When on, the registry autostart entry carries a `--silent` argument, so signing in shows **only the tray icon, no main window**; open the UI from the tray or a shortcut.
  - It depends on "Launch at startup" (General → Launch at startup); both can be toggled at any time;
  - turning it off restores a plain command line so the window opens at login again.

## Fixes

- **Renaming did not exit when clicking blank space**: the input kept a highlight border. Clicking blank board space calls `preventDefault`, so focus never moved and `blur` never fired; and the column did not react when the parent cleared the renaming state. Both are fixed: any `pointerdown` outside the input commits and closes it, and a parent state change closes it too.
- **`Inbox 0` appearing on every start**: the inbox is a built-in list (the default target when a task has no list) and cannot be truly deleted. Now the inbox column **is not shown while it has no tasks**; as soon as you add a task it appears (and unhides itself) so nothing is hidden from you. You can still hide it from the context menu.
- **Diagnostics**: `runtime-status.json` now records `launchMode` and `silentArg` to make startup behaviour easier to debug.

## About "sort by usage"

This already shipped in v0.2.39 and can be toggled in **Settings → Appearance → "Sort by usage"** (off by default). How it works:

1. **Counting**: creating a task, completing one, or opening a task's details in a column adds 1 to that column's usage counter, stored locally (`localStorage["tf.listUsage"]`); it is never uploaded.
2. **Ordering**: with the switch on, columns are sorted by usage descending — most used at the far left, second next, least used last; **ties keep the manual order you dragged**, so nothing jumps around.
3. **Manual dragging**: still works while the switch is on, but the next usage change re-sorts; turn it off for pure manual control.
4. Resetting counters: there is no "reset statistics" button yet; ask and I will add one.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.41-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.41-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.41-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.41-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.40 or earlier: install over the existing version; data is untouched.
- New setting `general.startupSilent` (off by default); autostart now writes its own registry value `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo Flow` so it can carry `--silent`.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Silent launch: with "Launch at startup" and "Silent launch" on, the registry value was `"...\todoflow.exe" --silent`; starting with `--silent` recorded `launchMode: "tray"` and `silentArg: true` in `runtime-status.json`, and the page reported `document.visibilityState = "hidden"` (window not shown). Both switches were turned back off afterwards and the registry value removed.
- Renaming: clicking a column title focused `.rename-input`; clicking blank board space then removed it.
- Inbox: with an empty inbox the board no longer renders the `inbox` column; adding a task to it unhides the column.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: an actual reboot to confirm silent autostart; code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.41)
