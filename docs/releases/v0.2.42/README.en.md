[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.ja.md)

# Todo Flow v0.2.42

Fixes the blank, "Not responding" window after clicking install: the app no longer quits itself — the installer closes it when installation starts.

## Fixes

- **Window went white and "Not responding" after clicking install**: v0.2.40 made the app call `RequestQuit()` right after launching the installer, but that quit was triggered from inside a frontend call, so the webview and the main process waited on each other and the UI froze with a spinner.
  - The app now **only starts the installer and returns immediately** (no quit, no blocking), so the UI stays responsive;
  - closing is left to the installer: when the wizard reaches the install step it runs `taskkill /F /IM todoflow.exe`, waits 600ms, then copies the files. The order is what you asked for: **installer window first → it closes the app in the background → installation continues**.
  - cancelling the wizard leaves the app running — nothing is closed prematurely.
- **Messages updated**: the confirmation now reads "The installer will start and close the app automatically before replacing files. Continue?" and the toast "Starting the installer…" (all five languages).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.42-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.42-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.42-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.42-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.41 or earlier: install over the existing version; data is untouched.
- Only the install flow and messages changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Installer behaviour: started `todoflow.exe` (1 process), then ran `/S /D=C:\Temp\tf-install-242`; the installer exited `0`, the `todoflow.exe` process count dropped to **0**, and `todoflow.exe` plus `uninstall.exe` were written to the target folder (cleaned with that folder's uninstaller afterwards).
- Code path: `UpdateService.Install` now only starts the installer and returns — it no longer calls `RequestQuit()`, so the frontend await resolves immediately and cannot hang.
- Confirmation and toast strings updated in all five languages; `vue-tsc` and the production build pass.
- `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: clicking through the real in-app "check updates → download → install" flow (needs a 9MB download, not run here); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.42)
