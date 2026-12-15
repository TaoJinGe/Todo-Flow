[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.ja.md)

# Todo Flow v0.2.54

The installer now defaults to **drive D** (`D:\Program Files (x86)\Todo Flow`) and falls back to the previous C location when there is no usable D drive.

## Improvements

- **Default folder moved to D**: on a first install, if **D is an available fixed disk**, the default is `D:\Program Files (x86)\Todo Flow`.
- **Smart fallback**: with no D drive, or a D drive that is a CD-ROM / has no media, it falls back to `C:\Program Files (x86)\Todo Flow` — a missing letter never breaks the install.
- **How it is detected**: `GetDriveTypeW("D:\\")` (only `3` = fixed disk is accepted), which is more accurate than "are there files in the root" and also handles an empty D drive.
- **Still selectable**: the wizard's directory page lets you browse to C or any folder; only users who want a different location need to touch it.
- **Upgrades keep the old path**: an existing installation is read from the registry `InstallLocation` and is not force-migrated to D.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.54-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.54-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.54-windows-amd64-setup.exe` and accept the UAC prompt.
2. The directory page defaults to `D:\Program Files (x86)\Todo Flow` (with a D drive) or `C:\Program Files (x86)\Todo Flow` (without).
3. Use Browse if you want another location.
4. Silent install: `todoflow-0.2.54-windows-amd64-setup.exe /S` (uses the default folder).

## Upgrade notes

- From v0.2.53 or earlier: the previous install folder is reused; data is untouched.
- Only the default install directory changed; the app, data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Fallback without D: on this machine D is an empty CD-ROM (`GetDriveType` = 5); a silent install recorded `InstallLocation = C:\Program Files (x86)\Todo Flow` and wrote the files.
- D branch: with the checked letter temporarily changed to C and the target to `C:\Temp\tfD\Todo Flow`, a rebuilt installer recorded `C:\Temp\tfD\Todo Flow` in the registry and `todoflow.exe` was present — the "fixed disk → custom folder" branch executes.
  (No real fixed D drive exists here, so an actual D drive was not verified on hardware.)
- Both test installs were removed with their own uninstallers; temporary folders and scripts were deleted.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the default path on a real two-disk (C + D) machine; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.54)
