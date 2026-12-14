[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.ja.md)

# Todo Flow v0.2.48

List mode is no longer capped at 900px — the task list now fills the whole window.

## Fixes

- **Half the window blank in list mode**: the `TaskRows` container had a hard-coded `max-width: 900px`, so on a wider window the list occupied only the left part, with the scrollbar stuck at 900px.
  - it is now `width: 100%` and follows the window;
  - dates and other right-side info sit at the window's right edge and the scrollbar is at the far right.
- Board mode is unaffected (it lays columns out horizontally).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.48-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.48-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.48-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.48-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.47 or earlier: install over the existing version; data is untouched.
- Only the list container width changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- List mode measured: `.rows` is 1486px wide, identical to `.view-body` (it used to be capped at 900px).
- Screenshot confirms the list fills the window, dates are right-aligned and the scrollbar is at the far right.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: how very long rows read on 2K/4K screens; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.48)
