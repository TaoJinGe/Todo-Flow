[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.ja.md)

# Todo Flow v0.2.53

Fixes the root cause of "clicking install does nothing": the installer needs administrator rights and the old launch call simply failed. It now opens properly; the redundant second confirmation is gone and the installer's location is shown and cleaned up.

## Fixes

- **The installer never appeared**: the NSIS package's manifest requires elevation to write into Program Files, while the old code used a plain `CreateProcess`, which the OS rejects with `ERROR_ELEVATION_REQUIRED (740)` — so no window.
  - it now launches through `ShellExecute` with `runas`, so Windows shows **UAC** and the wizard appears after you confirm;
  - verified: the child process window title is "Todo Flow 安装" with a valid, visible window handle.
- **The second confirmation dialog is gone**: clicking Install starts the installer directly. The wizard closes the running app with `taskkill` before overwriting files, so the app no longer needs to quit early.

## Where the installer lives, and cleanup

- **The exact path is shown**: the update panel now displays the full path plus an **"Open containing folder"** button.
  - default: `%LOCALAPPDATA%\TodoFlow\updates\todoflow-0.2.53-windows-amd64-setup.exe`
  - it is not in the system Downloads folder on purpose: the app verifies origin and SHA-256 and only launches installers from its own trusted directory.
- **Automatic cleanup**: on every start the app deletes leftover installers in the `updates` directory, so nothing accumulates after an update.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.53-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.53-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.53-windows-amd64-setup.exe`.
2. Accept the UAC prompt (administrator rights are required for Program Files).
3. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
4. Silent install: `todoflow-0.2.53-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.52 or earlier: install over the existing version; data is untouched.
- In-app updates also trigger UAC (Program Files requires it); that is the OS requirement, not a defect.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Launching: `LaunchInstaller` uses `ShellExecute("runas")`; the process ran with `MainWindowTitle = "Todo Flow 安装"` and a non-zero `MainWindowHandle` (visible window).
- Failure path: a non-elevated `CreateProcess` returned `ERROR_ELEVATION_REQUIRED`, now replaced by runas.
- Cleanup: `CleanInstallers(dataDir)` removes `.exe/.msi` from the `updates` directory when `NewUpdateService` is constructed.
- UI: the panel shows the full installer path with an "Open containing folder" button; Install no longer asks for confirmation.
- Build: `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: completing the whole wizard after a real UAC prompt and relaunching the app (local testing only reached the window appearing); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.53)
