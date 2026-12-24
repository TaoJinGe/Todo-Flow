[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.ja.md)

# Todo Flow v0.2.64

修掉「勾了靜默啟動，開機還是彈出主視窗、還佔著工作列」的問題。開啟靜默啟動後，開機只留右下角托盤圖示，主視窗不顯示，工作列也沒有按鈕。

## 問題修復

- **靜默啟動還是會彈窗**：如果視窗在關閉前處於最大化狀態（`window-state.json` 的 `maximised: true`），啟動時依「記住上次狀態」會要求 Wails 以最大化狀態建立視窗。Wails 恢復最大化會呼叫 `ShowWindow(SW_MAXIMIZE)`，這一步會把原本 `Hidden` 的視窗直接顯示出來，並讓它在工作列出現按鈕。
  - 現在只要本次啟動最終隱藏（`--silent` 或 `launch.mode=tray`），就**不再套用最大化／最小化啟動狀態**；
  - 你上次的最大化狀態不會遺失：第一次從托盤（或按快捷鍵）開啟主視窗時再恢復最大化；
  - 視窗還沒真正顯示過之前，不會用隱藏視窗的暫存尺寸／位置覆寫 `window-state.json`，避免靜默啟動後直接退出時把上次狀態沖掉。
- 托盤圖示、右鍵選單、全域快捷鍵照舊可用。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.64-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.64-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.64-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.64-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.63 或更早版本：沿用原安裝目錄，資料不受影響。
- 想讓開機只進托盤：需同時開啟 設定 → 一般／啟動方式 的「開機時自動啟動」與「開機時靜默啟動」。若只勾了靜默啟動、沒開開機自啟，登錄檔不會寫入啟動項，開機也不會自動執行。
- 已安裝機器若之前寫入過不帶 `--silent` 的啟動項，啟動一次或切換一次這兩個開關後會自動修正為帶 `--silent`。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 重現條件：`window-state.json` 為 `maximised: true`、`window.restoreLastState=true`、`launch.mode=normal`，以 `--silent` 啟動。
- 修復前：視窗在啟動約 0.4 秒後顯示（`IsWindowVisible=true`，工作列出按鈕）。
- 修復後：`--silent` 啟動後 `MainWindowHandle=0`、`IsWindowVisible=false`；`runtime-status.json` 顯示 `launchMode: "tray"`、`silentArg: true`、`trayReady: true`。
- 首次喚出：再啟動一次觸發單實例喚出後，視窗 `IsWindowVisible=true` 且 `IsZoomed=true`（上次最大化已恢復），`window-state.json` 保持 `maximised: true`。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實重啟電腦（登入觸發登錄檔啟動項）的端到端驗證；不同多螢幕／DPI 縮放組合；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.64)
