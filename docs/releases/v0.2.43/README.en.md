[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.ja.md)

# Todo Flow v0.2.43

Holding Shift while scrolling lit up several column scrollbars at once and they lingered; they are no longer triggered.

## Fixes

- **Multiple column scrollbars appearing and lingering during Shift + wheel**: a column's vertical scrollbar shows on hover or when that column just scrolled, and "just scrolled" was remembered by a 900ms timer on the `wheel` event. Shift + wheel is meant to scroll the **whole board horizontally**, but the wheel event still lands on the column under the pointer, so every column the pointer swept over was marked as scrolling with its own 900ms timer — several bars stayed lit for a moment. Without Shift, only the hover style applies and it disappears as soon as the pointer leaves, which is why it looked instant.
  - Columns now ignore wheel events with `shiftKey`, so Shift + wheel only pans the board and never lights a column bar;
  - the normal-wheel indicator dropped from 900ms to **500ms**, so it fades quickly.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.43-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.43-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.43-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.43-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.42 or earlier: install over the existing version; data is untouched.
- Only the column scroll-hint logic changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Shift + wheel: dispatching a `wheel` event with `shiftKey: true` on a column body leaves that column **without** the `scrolling` class (no bar).
- Normal wheel: a plain `wheel` adds `scrolling`, which is removed automatically 600ms later.
- Hover behaviour unchanged: hovering a column still shows its bar, and it disappears when the pointer leaves.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel with a real mouse sweeping several columns while holding Shift (logic covered by synthetic events); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.43)
