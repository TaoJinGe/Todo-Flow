[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.ja.md)

# Todo Flow v0.2.40

Fixes "I clicked install but the app stayed open so the installer could not replace it": the in-app install now quits the app first, and the installer closes any leftover process itself.

## Fixes

- **In-app update could not install**: the confirmation said "the app will close to install the update", but the code only started the installer and **never actually quit**, so `todoflow.exe` stayed locked and the files could not be replaced.
  - `UpdateService.Install` now calls `RequestQuit()` after launching the installer, so the app exits normally (the `app:before-quit` hook still flushes unsaved note text first);
  - the installer is started detached, so it survives the app's exit.
- **The installer had no way to close the app**: before writing files it now **terminates any running `todoflow.exe`** (`taskkill /F /IM todoflow.exe`, silent, failures ignored) and waits 600ms before copying. Manually double-clicking the installer while the app is open therefore works too.
- **Clearer message**: the post-install toast changed from "Installer started" to "Closing the app and starting the installer…" (all five languages).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.40-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.40-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.40-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.40-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.39 or earlier: install over the existing version; data is untouched.
- Only the install flow and messages changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Installer closes leftovers: started `todoflow.exe` (1 process), then ran `/S /D=C:\Temp\tf-install-test`; the installer exited `0`, the `todoflow.exe` process count dropped to **0**, and `todoflow.exe` plus `uninstall.exe` were written to the target folder (cleaned afterwards with that folder's uninstaller).
- Launcher: a unit check confirmed `update.LaunchInstaller` spawns a detached child (verified with notepad, process then terminated); `Install` calls `RequestQuit()` right after.
- The toast text was updated in all five languages; `vue-tsc` and the production build pass.
- `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: the full "check updates → download → install" flow inside the app (requires downloading the 9MB installer over the network, not run here); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.40)
