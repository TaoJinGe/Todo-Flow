[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.ja.md)

# Todo Flow v0.2.58

The search box moved another 8px right so its left edge lines up with the column's **cards and add-task row** instead of sticking out.

## Fixes

- **The box was still ~8px left of the column content**: the previous build aligned to the column's outer box (`.column`), but the column has inner padding (`col-head` 4px + `col-body` 8px), so cards, the add-task row and the title text all start further right.
  - the offset changed from `left: 10px` to `left: 18px`;
  - measured: search box left = card left = add-task row left = **68px** (1920px window).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.58-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.58-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.58-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.58-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.57 or earlier: the existing install folder is reused; data is untouched.
- Only the search box's 8px offset changed; logic and data are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Measured: search box 68px, card 68px, add-task row 68px, `aligned = true`.
- `vue-tsc`, the production build, `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: the look with different column widths / font sizes; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.58)
