[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.ja.md)

# Todo Flow v0.2.69

Search is more precise and reopening the main window is cleaner: search now has multi-select **boards / tasks / content** filters and locates matches as you type; the board resets to the far left and top and clears search when the main window reappears, and this reset can be turned off in settings.

## New & improved

- **Three search filter buttons** to the right of the search box: "Boards" (board/section column titles), "Tasks" (task titles), and "Content" (task notes). Multiple filters can be checked at once; once at least one is checked, typing searches live and automatically jumps to the first match — no Enter required.
- **Priority order**: with several filters checked, results are ordered **board column titles → task titles → task content**. Previous/next, back to first and the counter all work inside the filtered results; a column match scrolls to the column and highlights matching text in its title.
- **Click outside the search area to clear**: clicking blank space, any task card, the sidebar or any other UI instantly clears the search box, unchecks all three filters and removes the search highlight.
- **Reset board when shown again**: new setting "Reset board when shown again" under Settings → Window behavior, **on by default**. Whenever the main window reappears after being hidden (global shortcut, tray click, any entry), the board scrolls horizontally to the far left, each column scrolls to the top, and the search query, filter checks and highlight are cleared. Turn it off to keep the previous scroll position and search state.

## Upgrade notes

- When upgrading from v0.2.63–v0.2.68 with a database that has completed the legacy tag cleanup migration: the existing install folder is reused; v0.2.69 adds no new data migration.
- **When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run)**: the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping.

> **Back up before upgrading (if you want to keep legacy tag data)**: in v0.2.62 or earlier, open Settings → Data, click "Back up now", click "Verify" on that file in the backup list, and save an extra copy of the generated `.db` file (in another folder or cloud drive).
>
> **Restoring a backup will not bring back usable tags**: v0.2.69 still has no tag UI or tag grouping; even restoring a pre-upgrade backup will not make legacy tags usable in the app, and will not make tags usable again. No downgrade or recovery path is promised. See [the v0.2.63 pre-upgrade backup notice](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.69-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.69-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.69-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.69-windows-amd64-setup.exe /S`.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Unit tests: 8 `boardSearch` cases cover board→task→content priority, multi-select filters, a task matching both title and content in separate tiers, subtask-marker stripping and highlight splitting; `npx vitest run` passes 76 tests.
- CDP run: typing "导入" with no filter shows only "Select a search scope first"; with only "Boards" the counter is `1/2` and the "导入清单" column title is highlighted; adding "Tasks" gives `1/4`, next goes to the second column title and then to a task-title highlight; checking all filters resets the counter to `1/4` and returns to the first match; a pointerdown on a task card clears `input.value`, all three filters and all `.search-mark` elements.
- Reset test: with `scrollLeft=150.4`, one column `scrollTop=200`, query "导入" and Boards+Tasks checked, an `app:visibility(false→true)` event gave `scrollLeft=0`, all column `scrollTop=0`, empty search, no checked filters and no highlight; with `window.resetBoardOnShow=false` the same step kept all scroll and search state. The "Reset board when shown again" toggle and description are visible in Window settings.
- `gofmt`, `go vet ./...`, `go test ./...`, `vue-tsc --noEmit` and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: resetting after each real mouse-drag / Shift+wheel / trackpad gesture (the reset logic was verified by setting actual `scrollLeft`/`scrollTop` via CDP); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.69)
