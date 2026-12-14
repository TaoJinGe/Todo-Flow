[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.ja.md)

# Todo Flow v0.2.46

A search box now sits at the top of the board: find tasks by title or body, jump straight to that card in that column, and step through multiple matches.

## What's new

- **Top search box** (top-left blank area of the board): typing matches **task titles** and **body text** (internal `[[tf:id]]` markers are stripped before matching).
- **Automatic jump**: on a hit the board scrolls horizontally to that column and vertically to that card, highlighting it for 1.6s; a body hit also opens the detail panel so you can read that text right away.
- **Multiple matches**: shows `current/total`; use ‹ › or `Enter` / `Shift+Enter` to move between hits; `Esc` clears.
- Search only covers the columns currently visible on the board and never changes data.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.46-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.46-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.46-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.46-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.45 or earlier: install over the existing version; data is untouched.
- Only new search UI and local matching logic; task data and the sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Title hit: searching "看板列任务" showed `1/1` and the matching card got the `search-hit` highlight.
- Body hit: a temporary task was given the body "这是一段正文内容用于搜索验证"; searching "正文内容" showed `1/1`, highlighted the card and opened the detail panel automatically.
- No results: an unknown term shows `0/0` and triggers no navigation.
- The temporary task and its body were deleted and the search box cleared.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: search latency with hundreds of tasks; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.46)
