[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.ja.md)

# Todo Flow v0.2.71

Eliminates the brief flash of the old board when the main window is shown again: the board now resets and paints while the window is still visible, the frontend confirms, and only then does the backend hide the window. The first frame on reopening is already the reset state.

## Fix

- **Root cause: WebView2 does not repaint while the window is hidden.** In v0.2.70 the DOM scroll/search state was cleared after hiding, but the last presented frame still showed the old scroll position; on show, WebView presented that old frame before refreshing, so a flash or "loading" moment remained.
- **Fix: reset and paint before hiding**:
  1. `HideWindow` no longer calls `Window.Hide()` first; it emits `app:before-hide`.
  2. `useAppBootstrap` receives it and calls `ui.requestBoardReset()`; BoardView immediately scrolls to the far left/top of every column and clears search/filters/highlight.
  3. The frontend waits for `nextTick` + two `requestAnimationFrame` frames (so the reset frame is painted) and sends `app:hide-ready`.
  4. `ConfirmHide()` hides only after that ack; a 200ms fallback hides if no ack arrives.
- With `window.resetBoardOnShow` off, the window hides immediately and keeps its state; minimize-to-tray uses the same `hideWindow(false)` path. Setting defaults, UI toggle and other features are unchanged.

## Upgrade notes

- When upgrading from v0.2.63–v0.2.70 with a database that has completed the legacy tag cleanup migration: the existing install folder is reused; v0.2.71 adds no new data migration.
- **When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run)**: the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping.

> **Back up before upgrading (if you want to keep legacy tag data)**: in v0.2.62 or earlier, open Settings → Data, click "Back up now", click "Verify" on that file in the backup list, and save an extra copy of the generated `.db` file (in another folder or cloud drive).
>
> **Restoring a backup will not bring back usable tags**: v0.2.71 still has no tag UI or tag grouping; even restoring a pre-upgrade backup will not make legacy tags usable in the app, and will not make tags usable again. No downgrade or recovery path is promised. See [the v0.2.63 pre-upgrade backup notice](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.71-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.71-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.71-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.71-windows-amd64-setup.exe /S`.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Real `HideWindow()`/`ShowWindow()` (CDP bound calls, not simulated visibility events) with `requestAnimationFrame` logging: a pre-hide frame still showed the old state (`scrollLeft≈5.6`, first column `scrollTop=200`, query "导入", 1 highlight); then while `document.hidden=false` a reset frame appeared (`scrollLeft=0`, all column `scrollTop=0`, empty search, no checked filters, no highlight); no frames while hidden; the first rAF frame after `ShowWindow()` was already reset.
- Same flow with `window.resetBoardOnShow=false`: no reset event, and `scrollTop=200`, query, filter and highlight were preserved through hide and show.
- `go vet ./...`, `go test ./...`, `gofmt -l`, `vue-tsc --noEmit`, `npx vitest run` (76 tests), `npm run build`, `go test ./tools/releasecheck` pass; GitHub Actions all five jobs green.
- **Not verified**: the actual human-eye look without DevTools/CDP attached (rAF confirms the last frame before hide was already reset); a real IME candidate window; a real reboot; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.71)
