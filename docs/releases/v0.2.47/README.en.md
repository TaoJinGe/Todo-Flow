[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.ja.md)

# Todo Flow v0.2.47

The "add task" field now supports multiple lines, and cards without a date no longer leave an empty strip under the title.

## Fixes

- **No way to wrap lines while adding a task**: the column's "add task" was a single-line `<input>`, so long text just scrolled horizontally. It is now a growing multi-line field:
  - typing past the width **wraps automatically** and the field grows (up to about 8 lines, then scrolls vertically inside);
  - **Enter submits**, **Shift + Enter inserts a line break**;
  - after submitting the field clears and returns to one line;
  - multi-line titles are stored as typed and rendered with the line breaks (cards still clamp to 6 lines with an ellipsis).
- **Empty strip under titles of cards without a date**: the date row used `opacity: 0` as a placeholder, so it was invisible but still took height.
  - the row is now rendered only when there is a date, priority, tag, subtask, repeat rule or pin;
  - otherwise the title takes the full card;
  - to set a date, open the card details.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.47-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.47-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.47-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.47-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.46 or earlier: install over the existing version; data is untouched.
- Only input behaviour and card layout changed; data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Multi-line input: the field starts at 32px, grew to 84px after three lines, and `scrollWidth <= clientWidth` (no horizontal scrolling).
- Shift + Enter: does not submit, the field stays open.
- Enter: creates a card with a multi-line title and the field returns to 32px.
- Card layout: cards without date/priority/tags no longer render `ul.meta` (`hasMeta=false`); cards with a date still show e.g. "12月6日".
- The temporary test task was deleted.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: how input beyond eight lines scrolls inside the field; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.47)
