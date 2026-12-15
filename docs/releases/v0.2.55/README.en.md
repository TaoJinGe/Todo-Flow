[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.ja.md)

# Todo Flow v0.2.55

The column of "Downloading 0% / 25% / 50%…" toasts during an update download is gone; progress is only shown in the update panel.

## Improvements

- **No more toast every 25%**: while downloading an update you now get one toast when it **starts** and one when it **finishes**; intermediate progress lives only in the progress bar of Settings → Software update.
- It used to toast for every `percent % 25 === 0` from the global startup listener, stacking 5–6 cards per download and covering the board.
- Individual toasts can still be dismissed one by one; that behaviour is unchanged.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.55-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.55-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.55-windows-amd64-setup.exe` and accept the UAC prompt.
2. The default folder is `D:\Program Files (x86)\Todo Flow` (falls back to C without a D drive).
3. Use Browse to change it.
4. Silent install: `todoflow-0.2.55-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.54 or earlier: the existing install folder is reused; data is untouched.
- Only the toast frequency changed; downloading, the panel progress bar and the install flow are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Code search: no progress-toast logic remains in `frontend/src` (the `percent % 25 === 0` block in `useAppBootstrap.ts` is removed); only the panel progress bar and the single "downloaded" toast remain.
- `vue-tsc`, the production build, `gofmt`, `go vet`, `go test ./app/...` and 67 vitest tests pass; GitHub Actions all five jobs green.
- **Not verified**: the toast behaviour during a real 9MB download (no full download was run here); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.55)
