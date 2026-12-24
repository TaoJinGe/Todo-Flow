[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.ja.md)

# Todo Flow v0.2.66

The occasional toast in the bottom-right corner with a "ding" that didn't say which task it was about is the **once-a-day overdue reminder**: it used to show only "Task reminder · N". It now lists the actual task titles.

## Fixes

- **Overdue reminder only showed a count, not the tasks**: `fireOverdueReminders` used the app name `Todo Flow` as title and only "任务提醒 · 3" as body, so you couldn't tell which tasks were overdue.
  - the title is now "Overdue tasks";
  - the body lists **up to three task titles, one per line**, in due-date order, followed by "{n} more" when there are additional tasks;
  - with "Hide notification content" enabled, it still shows only the category title and hides task names as before.
- **Daily digest made specific too**: the title is now "Today" and the body lists up to three titles of tasks due today or overdue, followed by "{n} more" when there are more.
- Due task reminders ("Task reminder" + task title) and habit reminders ("Habit reminder" + habit name) already included names and are unchanged.
- Task data, the database schema and the sync protocol are unchanged.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.66-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.66-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.66-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.66-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.65 or earlier: the existing install folder is reused; data is untouched.
- The overdue reminder still fires at most once a day; after upgrading, the first run uses the new format (if it hasn't fired today yet).
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Unit tests: `go test ./app/reminder` includes the new `TestOverdueNotificationListsTaskTitles` (4 overdue → 3 titles + "{1} more"), `TestDailyDigestNotificationListsTaskTitles`, and `TestOverdueNotificationHidesContent`, all passing.
- Real system notification check (via Windows notification database `wpndatabase.db`): temporarily enabled the daily digest at 00:00 and launched the app; two new toasts were recorded — "逾期任务" (Overdue tasks) with body `看板列任务 / 导入验收 001 / ICS导入验收` (one per line), and "今日待办" (Today) with the same three titles. The XML contained `<text><![CDATA[逾期任务]]></text>` and a multi-line CDATA body. Afterwards `notifications.dailyDigest=false`, `dailyDigestTime=09:00`, `habitReminder=true` were restored, the test-only `overdue:2026-12-25` / `digest:2026-12-25` dedupe keys were deleted, and `window-state.json` was restored.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: actual toast layout with more than three tasks (unit test covers "{n} more"; multi-line toast XML was verified); actual toast with "Hide notification content" on (unit test covers body masking); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.66)
