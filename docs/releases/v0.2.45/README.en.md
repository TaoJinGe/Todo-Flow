[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.ja.md)

# Todo Flow v0.2.45

The "hide column" feature is gone: the column menu no longer has "Hide this column", and the board no longer shows "N columns hidden, click to restore".

## Changes

- **The column menu now has three items**: Edit / Clear this column / Delete this column.
- **Related state removed**: `hiddenLists`, the `board.hiddenColumns` setting, the restore button and the hide-related translations are all deleted; columns hidden before will show again (the feature itself is gone).
- **Inbox rule kept**: an empty inbox still does not take a column (so `Inbox 0` never appears at startup) and shows up automatically once it has tasks.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.45-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.45-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.45-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.45-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.44 or earlier: install over the existing version; data is untouched.
- A leftover `board.hiddenColumns` value stays in the database but is never read (harmless); previously hidden columns reappear.
- Deleting a column keeps its meaning: normal lists go to the trash (recoverable), the inbox only has its tasks cleared.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- The column context menu measured `["编辑","清空本列","删除本列"]` — no "hide" item — and there is no `.restore-columns` button on the page.
- Code search: `frontend/src` no longer references `hideList` / `unhideLists` / `hiddenColumns`, and `app/settings/schema.go` no longer defines `board.hiddenColumns`.
- An empty inbox still renders no column (the earlier empty-inbox rule is unchanged).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.45)
