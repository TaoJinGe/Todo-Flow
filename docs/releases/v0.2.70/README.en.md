[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.ja.md)

# Todo Flow v0.2.70

Fixes two v0.2.69 search issues: content matches no longer open the task details automatically — they locate and highlight the task card; search no longer jumps while an IME composition is active and locates only after 600ms of no input. The board reset now runs **while the window is hidden**, so reopening shows the reset view immediately without a visible flash.

## Fixes

- **Content matches no longer open details automatically**: in v0.2.69 a content match called `tasks.select()` and opened the task details. Now both live location and previous/next only scroll to the task card and add a yellow `.card.search-hit` frame; **you click the task card yourself** to open the details and read the content.
- **No more jumping on every character / during IME**: while an input-method composition is active (`compositionstart` → `compositionend`) no search is submitted and nothing moves; after the composition ends or the last input, it waits 600ms before locating the first match. Enter still locates immediately; clicking outside the search area cancels any pending timer and clears the search.
- **Board reset completes while hidden**: the reset for `window.resetBoardOnShow` (Settings → Window behavior → "Reset board when shown again", default on) now runs when `ui.windowHidden` changes from false to true (the moment the main window is hidden): search/filters/highlight are cleared, horizontal scroll goes to the far left and every column to the top. Reopening therefore already shows the reset state — no post-open flash. Turning the setting off still preserves the previous scroll and search state.

## Upgrade notes

- When upgrading from v0.2.63–v0.2.69 with a database that has completed the legacy tag cleanup migration: the existing install folder is reused; v0.2.70 adds no new data migration.
- **When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run)**: the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping.

> **Back up before upgrading (if you want to keep legacy tag data)**: in v0.2.62 or earlier, open Settings → Data, click "Back up now", click "Verify" on that file in the backup list, and save an extra copy of the generated `.db` file (in another folder or cloud drive).
>
> **Restoring a backup will not bring back usable tags**: v0.2.70 still has no tag UI or tag grouping; even restoring a pre-upgrade backup will not make legacy tags usable in the app, and will not make tags usable again. No downgrade or recovery path is promised. See [the v0.2.63 pre-upgrade backup notice](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.70-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.70-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.70-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.70-windows-amd64-setup.exe /S`.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP (visible window): typing "导入" with Tasks only shows no highlight/hit card at 100ms and shows `1/2` with a hit card at 800ms; after `compositionstart`, typing `CSV` shows no query/highlight/location at 100ms or 800ms; 100ms after `compositionend` it is still not located, and at 800ms it is `1/1` with `.card.search-hit` = "导入验收 001" while details remain closed; a manual pointerdown+click opens the details and clears the search; Enter locates within 80ms; clicking outside leaves the search cleared after 700ms (pending timer cancelled).
- Hide reset: with `scrollLeft` 150.4, first column `scrollTop` 200, query "导入" and Boards+Tasks checked (`1/4`, highlighted), **only dispatching** `app:visibility(false)` already reads `scrollLeft=0`, all column `scrollTop=0`, empty input, no filters, no highlight; after also dispatching true the state stays reset. With `window.resetBoardOnShow=false`, the same scenario preserves all scroll and search state after hide and show.
- `go vet ./...`, `go test ./...`, `gofmt -l`, `vue-tsc --noEmit`, `npx vitest run` (76 tests), `npm run build`, `go test ./tools/releasecheck` pass; GitHub Actions all five jobs green.
- **Not verified**: a real IME candidate window (composition events were synthesized); reset after real mouse-drag / trackpad / Shift+wheel gestures; a real reboot; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.70)
