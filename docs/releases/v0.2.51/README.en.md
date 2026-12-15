[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.ja.md)

# Todo Flow v0.2.51

Three usability fixes: the silent-launch option is easier to find, settings search now locates and highlights the row, and the board search box sits on the left with a caret that no longer overlaps the placeholder.

## Improvements

- **"Silent launch at startup" is easier to find**: besides Settings → Launch, the same toggle now also appears under **Settings → General**, right below "Launch at startup" (one setting, both places work); its description states that launch-at-startup must be on first.
- **Settings search now really navigates**:
  - searching "静默" lists "Silent launch at startup (General)";
  - clicking it switches to that section, **scrolls the row to the middle**, and flashes it with a **2px accent outline + tinted background + 0.6s pulse**;
  - the highlight **clears on any click** and also after 5 seconds.
- **Board search box moved to the far left**: aligned with the title row's left padding instead of centred; 320px is reserved on the right for the view/sort controls so they never overlap on narrow windows.
- **Caret no longer sits on the placeholder**:
  - input font 13px → **14px** with a 22px line height for a bigger, clearer caret;
  - the caret uses the accent colour (`caret-color`) and has an extra 2px gap from the icon;
  - **the placeholder hides when focused** (`::placeholder` becomes transparent), so the caret lands in an empty field.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.51-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.51-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.51-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.51-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.50 or earlier: install over the existing version; data is untouched.
- Only setting placement, search navigation and styling changed; data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Silent-launch entry: the General page row carries `general.startupSilent` with the description requiring launch-at-startup.
- Settings search: "静默" returns "Silent launch at startup (General)"; clicking gives `navActive=General`, the `general.startupSilent` row has `setting-flash` and `inView=true` (scrolled into view).
- Highlight clearing: after clicking elsewhere the `setting-flash` count is 0.
- Board search box: measured left edge at 50px in a 1536px window (previously centred around 900px+).
- Caret/placeholder: focusing lands `document.activeElement` on the input and the placeholder is hidden (screenshot shows an empty field with the accent caret).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: caret thickness feel at different DPI scales; code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.51)
