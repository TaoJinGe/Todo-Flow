[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.ja.md)

# Todo Flow v0.2.56

The board search box now lines up with the first column below it instead of hugging the sidebar.

## Fixes

- **The search box sat further left than the columns**: its container used `left: 0`, while the column area (`.scroller`) has 10px of padding, so the box stuck out 10px past the column edge.
  - it now uses `left: 10px` and lines up exactly with the first column (title, add-task row, cards);
  - the 320px reserved on the right for the view/sort controls is kept, so nothing overlaps on narrow windows.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.56-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.56-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.56-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.56-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.55 or earlier: the existing install folder is reused; data is untouched.
- Only the search box's 10px left offset changed; logic and data are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Measured: search box `left = 60px`, first column `left = 60px` (1920px window), `aligned = true`.
- No overlap with the right controls: the box ends at 520px while the view switcher starts at 1374px, `overlap = false`.
- `vue-tsc`, the production build, `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: the look on very narrow windows (<900px) where columns get squeezed; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.56)
