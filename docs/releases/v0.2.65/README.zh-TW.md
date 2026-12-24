[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.ja.md)

# Todo Flow v0.2.65

靜默啟動現在對所有冷啟動生效；「開啟主視窗時的視窗狀態」改為按快捷鍵或點擊托盤圖示呼出時生效（未開啟靜默啟動時也用於啟動）。

## 行為調整

- **靜默啟動對每次冷啟動生效**：只要在 設定 → 一般 / 啟動方式 勾選「啟動時靜默啟動」，無論雙擊 exe、開始功能表還是開機自啟，只要軟體目前沒在執行，啟動後都只在右下角顯示托盤圖示：不彈主視窗，也不在工作列出按鈕。
  - 不再要求先開啟「開機時自動啟動」。只勾靜默啟動時，手動開啟軟體也會隱藏到托盤；兩者都勾時，開機也會靜默進托盤。
  - 軟體已經執行中時，再次雙擊 exe 仍會喚出既有主視窗（單一實例行為）。
- **「開啟主視窗時的視窗狀態」控制呼出樣式**：按快捷鍵（預設 `Ctrl+Shift+Space`）和在右下角點擊托盤圖示走同一條路徑、效果完全一致；設定項同時決定未開啟靜默啟動時的啟動樣式：
  - 一般視窗：視窗化（即使上次關閉時是最大化也還原為一般視窗）；
  - 最大化視窗：每次開啟都最大化；
  - 還原上次關閉時的樣式：依上次關閉時的狀態還原（例如最大化）；
  - 僅在系統匣執行 / 最小化視窗：作為啟動形態保留，從托盤或快捷鍵呼出時依上次視窗狀態處理。
- **關閉到托盤前會記錄狀態**：隱藏視窗前先儲存 `window-state.json`，所以「還原上次關閉時的樣式」拿到的是真正關閉時的最大化／一般視窗狀態。
- **無需重啟生效**：`launch.mode` 不再標記「需重啟」，改完後下一次開啟主視窗即依新樣式顯示。
- 任務資料、資料庫結構與同步協定未變。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.65-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.65-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.65-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.65-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.64 或更早版本：沿用原安裝目錄，資料不受影響。
- 如果之前只勾了靜默啟動、沒勾開機時自動啟動：本版本開始手動開啟軟體也會隱藏到托盤；按快捷鍵或點托盤圖示即可呼出。
- 已安裝機器若之前寫入過不帶 `--silent` 的啟動項，啟動一次或切換一次開關後會自動修正為帶 `--silent`。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 靜默啟動（手動冷啟動、無 `--silent`）：設定 `general.startupSilent=true`、`launch.mode=normal`，直接執行 `todoflow.exe`，`MainWindowHandle=0`、`IsWindowVisible=false`；`runtime-status.json` 記錄 `launchMode: "tray"`、`silentArg: false`、`trayReady: true`。
- 呼出樣式（用單一實例第二次啟動觸發 `ShowWindow`，與托盤點擊／快捷鍵共用 `ToggleWindow → ShowWindow`）：`normal` → 可見但未最大化；`maximized` → 可見且最大化；`last` 且狀態檔 `maximised:true` → 可見且最大化；`last` 且 `maximised:false` → 可見但未最大化。
- 關閉到托盤再呼出：向視窗傳送 `WM_CLOSE` 後 `IsWindowVisible=false`，`window-state.json` 儲存為 `maximised:true`；再次啟動觸發單一實例喚出後 `IsWindowVisible=true`、`IsZoomed=true`。
- 關閉靜默啟動時：直接執行 `todoflow.exe` 可見視窗；`normal` → 未最大化，`maximized` → 最大化，`last`（儲存為最大化）→ 最大化。
- 介面文案（CDP 實測）：啟動方式頁出現「開啟主視窗時的視窗狀態」「選擇按快捷鍵或點擊托盤圖示開啟主視窗時的顯示方式；靜默啟動時也依此樣式開啟」「還原上次關閉時的樣式」「啟動時靜默啟動」；一般頁也出現更新後的靜默啟動說明。
- 新增 `app/platform/window_start_test.go` 涵蓋：隱藏啟動不套用最大化 StartState、`startupSilent`/`last` 優先順序、一般視窗忽略上次最大化、`last` 還原上次最大化／一般狀態、`hiddenStart` 判定。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實重啟電腦（登入觸發登錄檔啟動項）的端到端驗證；本次自動化未實際點擊實體托盤圖示或注入全域快捷鍵（已透過共用的 `ShowWindow` 路徑與單一實例喚出驗證）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.65)
