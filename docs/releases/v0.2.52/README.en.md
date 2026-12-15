[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.ja.md)

# Todo Flow v0.2.52

Search now hints "press Enter", any click clears the highlight, and only one column may stay scrolled — scrolling or using another column snaps the previous one back to the top.

## Improvements

- **Clear feedback while typing**: a **"Press Enter to search"** pill appears on the right of the field and disappears on Enter, when the `current/total` counter shows instead. No more "I typed and nothing happened".
- **Any click clears the highlight**: after a hit the card stays highlighted, and **clicking anywhere outside the search box clears it immediately** (clicks inside the search box keep it so you can keep stepping); the keyword stays, so `‹ ›` keeps working.
- **Stepping to the next match fully resets the previous one**: the previous match's column (**even the same column**) scrolls back to the top first, its highlight is removed, then the new match is located and highlighted.
- **Board-wide "one scrolled column" rule**:
  - after a column is scrolled, **scrolling any other column** snaps the previous one back to the top;
  - **clicking / editing / adding a task / checking a task** in another column does the same;
  - **adding a group** and clicking blank board space follow the same rule;
  - search auto-scrolling uses exactly the same rule, so no column is ever left stranded mid-list.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.52-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.52-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.52-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.52-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.51 or earlier: install over the existing version; data is untouched.
- Only search feedback and column scrolling behaviour changed; data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Enter hint: typing "不会命中" shows the "按回车搜索" pill; pressing Enter hides it and shows the counter (e.g. `1/1`).
- Highlight clearing: after a hit `search-hit` count is 1; clicking elsewhere makes it 0.
- Cross-column reset (scroll): column A scrolled to 300 → scrolling column B returns A to 0.
- Cross-column reset (click): column A scrolled to 400 → pressing in column B returns A to 0.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel of continuous scrolling/stepping with a real mouse on eight overflowing columns; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.52)
