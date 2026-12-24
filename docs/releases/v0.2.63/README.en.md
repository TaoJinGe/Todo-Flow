[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.ja.md)

# Todo Flow v0.2.63

The tag feature is **removed entirely** as requested: after upgrading, imported tags are simply gone and no task is lost.

## What changed

- **Cards and rows**: tag chips are no longer rendered.
- **Task detail**: the whole tag area is gone; no "New tag" next to the date chip.
- **Quick add**: no longer extracts `#tag` from titles.
- **Import** (TickTick CSV etc.): still imports lists, sections, tasks, subtasks and dates, but **no longer creates tags**.
- **Board grouping**: the "group by tag" option is gone.
- **Settings → Card fields**: only date / priority / subtask progress remain.
- **Existing data**: a one-time upgrade cleanup runs
  - `DELETE FROM task_tags;`
  - `DELETE FROM tags;`
  - and lists still grouped by tag fall back to "by section".

  **Tasks, lists, sections, subtasks, dates and reminders are untouched.**

> **Back up before upgrading (only needed if you want to keep the old tag data)**: open Settings → Data in v0.2.62 or earlier, click "Back up now", click "Verify" on that file in the backup list, then save another copy of the generated `.db` backup somewhere else (another folder or cloud drive).
>
> **Restoring a backup will not bring usable tags back**: on first launch v0.2.63 purges existing tags and the tag links on tasks; restoring a pre-upgrade backup into v0.2.63 cannot recover usable tags either — this version removed the tag UI and tag grouping, so restored tags are neither visible nor usable in the app. This note does not promise any downgrade or recovery path.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.63-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.63-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.63-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.63-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.62 or earlier: the install folder is reused and task data is untouched; tag data is cleared on first launch.
- The `tags` / `task_tags` tables are kept (compatibility with older clients and the sync protocol); they are just never written or displayed anymore.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Migration unit test: `TestMigrationV5PurgesTags` seeds 1 tag, 1 `task_tags` row and 1 list with `group_by='tag'`; after reopening the DB, `tags=0`, `task_tags=0`, `group_by='section'`.
- UI: `.card .tag` count is **0**; `.tags-row` no longer exists in the detail; the grouping dropdown only offers "Section / None / Priority".
- `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, the production build and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: sync behaviour between old clients (≤ v0.2.62, still reporting tag entities) and this version; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.63)
