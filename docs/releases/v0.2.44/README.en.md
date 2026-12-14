[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.ja.md)

# Todo Flow v0.2.44

Board card titles now show at most 6 lines, with the rest truncated and an ellipsis; open the task details to read the full title.

## Improvements

- **Long titles no longer stretch cards**: card titles clamp to **6 lines** (`-webkit-line-clamp: 6`), ending with "…" so card height stays stable and columns show more tasks at once.
- **Full text still available**: click a card to open the detail panel and read or edit the whole title; list view, the detail panel and search results are unchanged (they should show the full text).
- **Works with the font-size setting**: the limit is a line count, not a fixed height, so it is still 6 lines at larger font sizes.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.44-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.44-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.44-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.44-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.43 or earlier: install over the existing version; data is untouched.
- Only the rendered height of card titles changed; the stored title text is neither truncated nor modified, and the data model/sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- With an injected extra-long title the card title rendered **6 lines** (113px tall at 14px font / 18.9px line height) while `scrollHeight 378 > clientHeight 113`, confirming truncation with an ellipsis.
- The temporary test task was deleted; the board is back to its original 3 cards.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: how six lines look at the maximum 20px font size in a full column; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.44)
