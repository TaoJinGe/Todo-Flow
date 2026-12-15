[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.ja.md)

# Todo Flow v0.2.60

Search now highlights **only the currently located match**; "back to first" moved to the far right of the pager with a text label.

## Fixes

- **Every match was highlighted, so you could not tell where you were**: v0.2.59 passed the keyword to every card, so all cards containing it turned yellow.
  - only the card of the **current result** receives the keyword now;
  - the highlight moves when you press `‹` / `›` or `«` (verified: searching "验收" highlights only "验收" in `导入验收 001`; pressing next moves the highlight to the other task).

## Improvements

- **`« 第一条` moved to the far right**: the order is now `input → 1/2 → ‹ → › → « 第一条`.
- **The button has a label**: no more bare icon; it reads "第一条 / 第一條 / First / Primero / 最初" per language, with the full tooltip "回到第一条".

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.60-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.60-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.60-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.60-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.59 or earlier: the existing install folder is reused; data is untouched.
- Only the highlight scope and the button position/label changed; data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Single highlight: searching "验收" (2 results) leaves exactly 1 `.search-mark`, inside card `8f09b17d…`; pressing next moves it to card `2b9368b9…`, still exactly 1.
- Button position: search-bar children order is `box → counter → icon(‹) → icon(›) → first-btn`, label "« 第一条".
- `vue-tsc`, the production build, `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: highlighting inside task bodies (still not implemented; body hits only open the detail panel); button wrapping on narrow windows; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.60)
