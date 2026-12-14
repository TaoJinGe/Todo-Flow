[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.ja.md)

# Todo Flow v0.2.49

The search box moved into the middle of the title bar, so it no longer pushes the board down, and it is now properly sized.

## Improvements

- **Position**: the search box moved out of the board and into the header (the empty area between `待办` and the view/sort controls), centred with absolute positioning so it **does not add to the header height** — the board and columns sit exactly where they did without a search box (header 44px, first column top 92px, both unchanged).
- **Size and style**:
  - width `clamp(220px, 30vw, 460px)`, height 38px (was 260×30);
  - 12px radius, soft shadow, the icon turns accent-coloured on focus, plus a soft focus glow;
  - 13px input text, tabular numerals so the `1/12` counter does not jitter;
  - the prev/next buttons grew to 28×28 for easier clicking.
- **Mode aware**: only in board mode; switching to list hides it and switching back restores it (never duplicated).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.49-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.49-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.49-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.49-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.48 or earlier: install over the existing version; data is untouched.
- Only the search box position and styling changed; search logic, task data and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Layout measured: header 44px, `.scroller` top 88px, first column top 92px — identical to v0.2.47 (no search box), so the board is no longer pushed down.
- Search box measured 460×38px and lives inside `#board-search-slot` (the middle of the header).
- Mode round-trip: list mode has 0 `.board-search` elements, board mode has 1, inside the slot (no duplication).
- Search regression: searching "看板列任务" gives `1/1` and highlights the card.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: how the box avoids the right-side controls on very narrow windows (<900px); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.49)
