[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.ja.md)

# Todo Flow v0.2.67

Column group titles are no longer cut off by a 160px cap: they now use the column's full remaining width and only show an ellipsis when they truly don't fit. The redundant "+" in the column header is gone.

## Fixes

- **Titles were truncated even with plenty of space**: `board-column.css` had `.name { max-width: 160px }`, leaving a wide empty area on the right of a 320px column.
  - `max-width` is removed and replaced with `flex: 1 1 auto; min-width: 0`, so the title box takes all remaining width after the count badge and menu;
  - the task-count pill and `⋯` menu are `flex: none`, staying pinned to the right and never squeezed;
  - `overflow: hidden; text-overflow: ellipsis; white-space: nowrap` remain, so an ellipsis only appears when the title really exceeds the available width; short titles are never ellipsized.
- **Header "+" removed**: the column body already has a full "Add task" row; the header plus was duplicate and took space. Adding tasks inside a column works exactly as before.
- Frontend template and CSS only; data, database schema and sync protocol are unchanged.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.67-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.67-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.67-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.67-windows-amd64-setup.exe /S`.

## Upgrade notes

- When upgrading from v0.2.63–v0.2.66 with a database that has completed the legacy tag cleanup migration: the existing install folder is reused; v0.2.67 adds no new data migration.
- **When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run)**: the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping.

> **Back up before upgrading (if you want to keep legacy tag data)**: in v0.2.62 or earlier, open Settings → Data, click "Back up now", click "Verify" on that file in the backup list, and save an extra copy of the generated `.db` file (in another folder or cloud drive).
>
> **Restoring a backup will not bring back usable tags**: v0.2.67 still has no tag UI or tag grouping; even restoring a pre-upgrade backup will not make legacy tags usable in the app, and will not make tags usable again. No downgrade or recovery path is promised. See [the v0.2.63 pre-upgrade backup notice](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).
- Note: earlier fixes (silent launch, window style when opening, task titles in notifications) are already in their respective versions; this release only changes the column header.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP measurements (320px-wide column, left 60 / right 380):
  - Before: short-title `.name` box was 93px wide with a 160px cap; the header had 1 `.add` button.
  - After: `.name` box is 246px (67→313), count 325–341, `⋯` menu 347–370, right-aligned with the column padding; `.col-head .add` count is **0**.
  - Injected long title: `clientWidth=246`, `scrollWidth=622`, computed `text-overflow: ellipsis`, ellipsis shown; restoring the short title leaves `scrollWidth<=clientWidth` with no ellipsis.
- Real window screenshot confirms: a long title fills the header's available width and truncates only when needed, count and menu sit at the right, no "+" in the title row, and the column's "Add task" entry is intact.
- `vue-tsc --noEmit`, 67 vitest tests, the production build, `gofmt`, `go vet ./app/...` and `go test ./app/...` pass; GitHub Actions all five jobs green.
- **Not verified**: rendering under other display scales / very narrow columns; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.67)
