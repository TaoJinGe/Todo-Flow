[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.ja.md)

# Todo Flow v0.2.39

A stack of "this feels wrong" fixes: adjustable Shift+wheel speed, hidden columns no longer coming back after an update, the tray's "Open settings" actually working, no more text selection while drag-panning, click-to-rename on column titles again, plus a new "sort by usage" mode.

## Fixes

- **Shift + wheel felt slow**: scrolling is now handled by the app, with a multiplier in Settings → Appearance → "Horizontal scroll speed" (1–4, default 2). With `deltaY 50` the board scrolls 100px.
- **A deleted Inbox came back after updating**: hidden columns were only kept in browser `localStorage`, so a new WebView data directory on upgrade lost them. They are now stored in the backend setting `board.hiddenColumns`, with a one-time migration from `localStorage`; hiding a column survives a page reload.
- **Tray "Open settings" did nothing**: the tray and global shortcut still navigated to `/settings`, a page removed in v0.2.34. A new `app:open-settings` event opens the settings overlay directly (and "Sync now" / "Check updates" land on their sections); a `/settings/:section` route remains as a fallback that opens the overlay and returns you to the page you were on.
- **Drag-panning at the edge started text selection**: panning did not disable selection, so dragging past the edge highlighted titles in blue. Panning now calls `preventDefault`, sets `user-select: none`, and clears any existing selection.
- **Clicking a column title stopped renaming**: since the pointer-based dragging in v0.2.33, pressing the title began a drag immediately. There is now a 5px threshold — press and release without moving renames, moving more than 5px starts a drag.
- **The number next to a column title was read as an index**: it is the task count. It is now a separate small pill (grey background, rounded, 6px from the title) so it no longer reads like an ordinal; hide it in Settings → Appearance → "Show task counts".

## What's new

- **Sort by usage**: Settings → Appearance → "Sort by usage". When on, columns are ordered by how often you use them — most used first, second most used second, least used last; ties keep your manual order.
  - Usage is counted when you create a task, complete one, or open a task's details, and is stored locally;
  - turning the switch off restores your manual order, and manual dragging still works.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.39-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.39-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.39-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.39-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.38 or earlier: install over the existing version; data is untouched.
- Hidden columns migrate once from the old `localStorage` key, then follow the database setting (and sync across devices).
- New settings: `appearance.wheelSpeed` (default 2), `appearance.autoSortByUsage` (default off), `board.hiddenColumns` (default empty).
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Wheel: a `wheel` event with `shiftKey` and `deltaY=20` moved `scrollLeft` by 40, and `deltaY=50` by 100 (multiplier 2), with `defaultPrevented=true` so the browser does not double-scroll.
- Hidden columns: created a temporary list → "Hide this column" → after a page reload it stayed hidden with a "Restore columns" button, and the legacy `localStorage` key was empty; the temporary list was then restored and deleted.
- Legacy settings entry: `#/settings/update` opened the overlay on "Software updates" and returned to `#/`.
- Click-to-rename: `pointerdown` + `pointerup` in place produced `.rename-input` with no floating column; moving 50px produced a floating column (drag).
- No selection while panning: `body.user-select = none` during the drag, restored afterwards, with an empty `getSelection()`.
- Usage sorting: with seeded counters and the switch on, the order followed usage descending (9 → 3 → 2 → 0); with it off and counters cleared the order returned to `[Inbox, 项目看板4978, 导入清单, 导入日历]`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: clicking the real tray icon (both the event and the route fallback are covered, but not a manual click on the tray); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.39)
