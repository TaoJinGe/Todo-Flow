[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.ja.md)

# Todo Flow v0.2.62

Tag editing is back in the task detail: the tags shown on cards (such as `download-ebook`) can now be seen, added and removed when you open a task.

## Fixes

- **Tags appeared on cards but were invisible and uneditable in the detail panel**: the minimal-detail refactor removed the tag picker (`TagPicker.vue`), leaving only the card line — which made that chip look like a mysterious little button.
  - the date row gained a **tag area**: assigned tags render as chips, and `×` removes one immediately;
  - a **New tag** button opens a dropdown where you can pick an existing tag or type a new name and press Enter to **create and assign** it;
  - clicking outside the panel or pressing `Esc` closes the dropdown.

## How to use

1. Open any task.
2. The tag area sits to the right of the date chip; when empty it shows "New tag".
3. Type a name → "Create tag "xxx"" appears → press Enter; or click an existing tag in the list.
4. Click `×` on an assigned chip to remove it; cards and rows refresh immediately.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.62-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.62-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.62-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.62-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.61 or earlier: the existing install folder is reused; data is untouched.
- Adds a frontend tag editing entry only, reusing `TaskService.Update` / `TagService.Create`; no new endpoints, no schema changes.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Tag row renders: `.tags-row` exists and the button reads "New tag".
- Create and assign: typing a name produced "Create tag …", clicking it made the detail chips `["测试标签"]` and the same card's `.tag` list `["测试标签"]`.
- Remove: clicking `×` cleared the chips back to `[]`.
- Closing: clicking blank space in the body removed `.pop`.
- Test data cleaned up: the temporary tag row was deleted and task state/counters restored.
- `vue-tsc`, the production build, `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: custom tag colors (new tags carry no color), tag management page (rename/delete a tag itself); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.62)
