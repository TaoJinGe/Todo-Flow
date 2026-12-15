[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.ja.md)

# Todo Flow v0.2.59

Search hits now **highlight the matched characters** (light yellow) instead of outlining the whole card, and the search bar gained a **« back to first match** button.

## Improvements

- **Highlight the actual text**: previously the whole card got an accent outline, so you could not tell which characters matched. Now only the **matched fragment** is wrapped in a `<mark>` with a light-yellow background:
  - matched terms in card titles are marked (all occurrences);
  - links, bodies and other text are untouched;
  - dark theme uses brighter yellow with dark text for contrast.
- **`«` back to first match**: a new button before `1/12 ‹ ›`; one click returns to the first hit. It is enabled only when there are results, like `‹`/`›`.
- Clicking outside the search box still **exits the highlight state** (the yellow backgrounds disappear) while keeping the query, so `«`/`‹`/`›` keep working.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.59-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.59-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.59-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.59-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.58 or earlier: the existing install folder is reused; data is untouched.
- Only the highlight presentation changed plus one new button; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Text highlight: searching "看板" produces `<mark class="search-mark">看板</mark>` with computed background `rgba(255, 214, 10, 0.42)`; the old whole-card class `.card.search-hit` count is **0** (removed).
- Multiple hits: searching "验收" returns 2 results and the "验收" inside card titles is marked.
- Click to exit: clicking a card reduces `.search-mark` to 0.
- `«` button: counter `1/2` → next gives `2/2` → "back to first" returns `1/2`.
- `vue-tsc`, the production build, `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: highlighting inside task bodies (this release marks card titles only; body hits still just open the detail panel); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.59)
