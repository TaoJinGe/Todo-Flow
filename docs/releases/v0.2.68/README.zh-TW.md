[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.ja.md)

# Todo Flow v0.2.68

修掉「勾了靜默啟動，開機後還是彈出主視窗」的問題。現在**手動開啟軟體**和**開機自啟**只要勾選「啟動時靜默啟動」，都只顯示右下角托盤圖示；只有按快捷鍵或在托盤圖示上點擊才會顯示主視窗。

## 根因

1. **開機時可能拉起兩次**：舊版本使用 Wails 內建開機自啟時，在登錄檔 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 寫入的值名是 `todo-flow`（不帶 `--silent`）。v0.2.41 起改為自寫的 `Todo Flow` 值（帶 `--silent`），但沒有清理舊的 `todo-flow`。如果舊值殘留，開機時 Windows 會同時啟動兩個實例；第二個實例透過單實例回呼執行「顯示主視窗」，於是靜默啟動被破壞。
2. **單實例回呼無條件顯示視窗**：`OnSecondInstanceLaunch` 之前一律呼叫 `ShowWindow()`，即使第一個實例正處於靜默／僅托盤啟動、視窗本來隱藏著。

## 修復

- **清理舊／重複啟動項**：每次套用開機自啟設定時，掃描 HKCU Run，刪除除 `Todo Flow` 以外、指向本程式（目前 exe 路徑，或舊 Wails 名稱 `todo-flow` 且指向 `todoflow.exe`）的啟動項；即使關閉開機自啟也會執行清理。舊版殘留不會再造成雙啟動。
- **重複啟動不再破壞靜默**：新增 `Desktop.HandleSecondInstance()`。如果主實例本次是靜默／僅托盤啟動且主視窗目前隱藏，第二個實例**不再**呼出主視窗（開機殘留啟動項同時拉起、或使用者再次雙擊圖示都保持托盤）；按快捷鍵或點擊托盤圖示仍會正常顯示主視窗。非靜默啟動的第二次啟動仍會喚出既有主視窗。
- **文案更明確**（五語言）：「啟動時靜默啟動」說明改為「手動開啟軟體或開機自啟時，都只顯示托盤圖示，不自動彈出主視窗；按快捷鍵或點擊托盤圖示才顯示主視窗」，不新增另一個設定項。
- 不改變任務資料、資料庫結構、同步協定與靜默模式的視窗樣式規則。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.68-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.68-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.68-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.68-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.63–v0.2.67 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.68 不新增資料遷移。
- **從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）**：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。

> **升級前備份（如需保留舊標籤資料）**：請在 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再將產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：v0.2.68 仍未提供標籤介面及標籤分組；即使還原升級前的備份，也無法在應用程式內使用舊標籤。本說明不承諾降級或還原路徑。詳見 [v0.2.63 的升級前備份說明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。
- 如果舊版曾在「開機自動啟動」開啟時留下 `todo-flow` 登錄檔值，升級後首次啟動會自動清理；之後開機只會啟動一次。
- 想確認設定：設定 → 一般／啟動方式 勾選「啟動時靜默啟動」；要開機自動執行還需勾選「開機自動啟動」。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 重現（修復前建置）：`general.startupSilent=true`，先用 `--silent` 啟動一個實例（模擬開機自啟），400ms 後再啟動一個不帶參數的實例，主視窗被呼出：`IsWindowVisible=true`。
- 修復後同一場景：主視窗保持隱藏（`MainWindowHandle=0`、`IsWindowVisible=false`）。
- 登錄檔清理：暫時寫入 `todo-flow` 與 `Todo Flow Stale` 兩個指向目前 exe 的值，啟動應用後兩者皆被刪除；未開啟開機自啟時也不會留下 `Todo Flow` 值。
- 真實開機自啟模擬：`general.startAtLogin=true` + `general.startupSilent=true` 啟動一次後，登錄檔 Run 值為 `"C:\...\todoflow.exe" --silent`；用該命令重啟應用，`MainWindowHandle=0`、`IsWindowVisible=false`、`runtime-status.json` 為 `launchMode: "tray"`、`silentArg: true`。
- 單測新增：`TestCommandExecutable`、`TestIsStaleRunValue`、`TestSecondInstanceShowsWindow`。
- 測試後已還原 `general.startAtLogin=false`、`general.startupSilent=false`、`launch.mode=normal`，並清理所有測試登錄檔值。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實重啟電腦（登入觸發 Run 項）的端到端驗證（已用 Run 命令與模擬重複啟動驗證）；不同舊安裝路徑的殘留啟動項；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.68)
