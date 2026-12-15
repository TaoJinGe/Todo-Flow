[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.ja.md)

# Todo Flow v0.2.57

Clicking the gap between columns no longer jumps a column: the scrollbar is now custom-drawn, only the thumb is draggable, and the gap pans the board as it should.

## Fixes

- **Clicking a blank gap scrolled a whole column**: columns used the **native scrollbar**. Even with a transparent thumb, the native **track still takes clicks** — pressing the gap at a column's right edge made the browser page that column and swallow the drag, so you could only pan by finding a column with empty space at the bottom.
  - native scrolling UI is now disabled (`scrollbar-width: none` + `::-webkit-scrollbar { display: none }`) and replaced by a **custom-drawn thumb**;
  - the custom scrollbar container is `pointer-events: none` and **only the 6px thumb receives events**, so clicks in the gap/track pass through to the board and start panning;
  - the thumb still appears on hover or while scrolling and can be dragged to scroll the column.
- Also removes the content-width jitter caused by reserving a native scrollbar gutter (`scrollbar-gutter: stable` dropped).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.57-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.57-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.57-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.57-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.56 or earlier: the existing install folder is reused; data is untouched.
- Only the column scrollbar implementation and event pass-through changed; data and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Native scrollbar disabled: `.col-body` computes `scrollbar-width: none`.
- Custom thumb: with over-tall content a `.col-scrollbar` appears and the thumb measures 257px (proportional).
- Gap click: dispatching `pointerdown` in the gap between columns hits `.scroller`, starts board panning (`tf-panning`) and leaves that column's `scrollTop` **unchanged**.
- Thumb drag: dragging the thumb down 120px moved the column's `scrollTop` to 314 and the thumb remained afterwards.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: drag feel with a real mouse over very long lists, trackpad scrolling; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.57)
