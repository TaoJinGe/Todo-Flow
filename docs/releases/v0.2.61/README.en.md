[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.ja.md)

# Todo Flow v0.2.61

Simply opening a task no longer counts toward the usage-based sort; only **create / complete / edit / delete** do.

## Fixes

- **Just looking at a task pushed its column to the front**: usage sorting counted "opened the task details" as a use, so browsing your board incremented that column every time and it jumped to the far left after a few clicks.
  - **opening details no longer counts at all** (any number of times);
  - only data-changing actions count: **create a task, complete/uncomplete, edit a task, delete a task**;
  - the ordering rule is unchanged: most-used first, left to right; ties keep your manual order.
- Counting now lives in one place (`composables/useListUsage.ts`) instead of `BoardView`, so edits and deletes made elsewhere are counted by the data layer.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.61-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.61-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.61-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.61-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.60 or earlier: the existing install folder is reused; data is untouched.
- Only the counting trigger changed; task data and the sync protocol are unchanged. Historical counters are kept (you can turn sorting off with "Sort by usage").
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Opening details does not count: `localStorage["tf.listUsage"]` is identical before and after opening a card (`changedByView: false`).
- Completing counts: clicking a checkbox incremented that column (4 → 5); task status and counters were restored after the test.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: exact column attribution for edit/delete when grouping by section or tag (counting uses the task's list; fully accurate in list grouping); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.61)
