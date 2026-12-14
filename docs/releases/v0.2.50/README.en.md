[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.ja.md)

# Todo Flow v0.2.50

Fixes the dead "add group" input; search now runs on Enter, the previous column scrolls back to the top when you step through matches, and the hit card gets an obvious highlight.

## Fixes

- **The last column's "add group" could not be clicked or typed into**: the board's blank-area panning treated every element outside a column as empty canvas, so pressing an input called `preventDefault()` and started panning, leaving the input unfocused forever.
  - interactive elements (input / textarea / select / button / a / add-column area / search box / column menu) are no longer treated as blank;
  - drag-to-pan on genuinely blank space still works.

## Search improvements

- **Search on Enter only**: typing no longer jumps around (previously every keystroke re-ran the search and scrolled the board). Type, press **Enter**, and it jumps to the first result; clearing the field leaves search mode immediately.
- **Previous column resets**: moving to the next match scrolls the **previous match's column back to the top**, so it never stays where you last looked.
- **Hit highlight**: no longer "scroll and gone". The matched card gets:
  - a **3px accent outline + 6px glow + tinted background** that **stays** until you go to another match or clear the search;
  - a one-off 0.7s scale/glow pulse so your eye catches which card it is.
- `Enter` submits, `‹ ›` step, `Esc` clears; Shift+Enter now behaves the same as Enter.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.50-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.50-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.50-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.50-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.49 or earlier: install over the existing version; data is untouched.
- Only behaviour and styling changed; data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Add group: clicking "add group" focuses `.group-input` (`document.activeElement` matches), Chinese text "测试分组" can be typed, and Esc closes it without creating a group.
- Search timing: typing "看板" keeps `0/0` with no highlight; pressing Enter gives `1/1` and a highlighted card.
- Highlight persistence: `.card.search-hit` is still present seconds later (no longer disappears after 1.6s).
- Column reset: searching "验收" (2 matches across two columns) then clicking next recorded `scrollTo({ top: 0 })` on the previous column's `.col-body`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the scrolling feel with a real mouse clicking "next" repeatedly; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.50)
