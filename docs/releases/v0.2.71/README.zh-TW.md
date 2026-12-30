[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.ja.md)

# Todo Flow v0.2.71

徹底消除重新顯示主視窗時閃一下舊畫面的問題：現在會在視窗仍可見時先完成看板重設並繪製好新畫面，前端確認後後端才真正隱藏；再次開啟的第一幀就是重設後的狀態。

## 問題修復

- **根因：WebView2 在視窗隱藏期間不會重繪**。v0.2.70 雖然在隱藏後清空 DOM 的捲動／搜尋，但「最後顯示的一幀」仍是舊的捲動位置；重新顯示時 WebView 先呈現舊幀再刷新，所以仍會閃一下或像載入了一下。
- **修復：隱藏前先重設並完成一幀繪製，再真正隱藏**：
  1. `HideWindow` 不再先 `Window.Hide()`，而是發 `app:before-hide`；
  2. 前端 `useAppBootstrap` 收到後呼叫 `ui.requestBoardReset()`，BoardView 立即把看板橫向回最左、各欄縱向回頂部並清空搜尋／篩選／高亮；
  3. 前端等 `nextTick` + 兩幀 `requestAnimationFrame`（確保新畫面已繪製），回傳 `app:hide-ready`；
  4. 後端 `ConfirmHide()` 收到確認後才真正儲存視窗狀態並隱藏；200ms 未確認會兜底隱藏。
- `window.resetBoardOnShow` 關閉時直接隱藏、保留原狀態；最小化到托盤也走同一套 `hideWindow(false)` 流程。設定預設值、介面開關和其它功能不變。

## 更新說明

- 從 v0.2.63–v0.2.70 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.71 不新增資料遷移。
- **從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）**：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。

> **升級前備份（如需保留舊標籤資料）**：請在 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再將產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：v0.2.71 仍未提供標籤介面及標籤分組；即使還原升級前的備份，也無法在應用程式內使用舊標籤。本說明不承諾降級或還原路徑。詳見 [v0.2.63 的升級前備份說明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.71-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.71-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.71-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.71-windows-amd64-setup.exe /S`。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 真實 `HideWindow()`/`ShowWindow()`（透過 CDP 呼叫綁定，不是模擬 visibility 事件）記錄 `requestAnimationFrame`：隱藏前仍有舊狀態幀（`scrollLeft≈5.6`、首欄 `scrollTop=200`、搜尋詞「导入」、1 個高亮）；隨即在 `document.hidden=false` 時已出現重設幀（`scrollLeft=0`、所有欄 `scrollTop=0`、搜尋框空、無篩選勾選、無高亮）；隱藏期間無新幀；`ShowWindow()` 後第一個 rAF 幀即為重設狀態。
- 同一流程實測 `window.resetBoardOnShow=false`：不發重設事件，隱藏與顯示前後均保留 `scrollTop=200`、搜尋詞、篩選勾選和高亮。
- `go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npx vitest run`（76 用例）、`npm run build`、`go test ./tools/releasecheck` 通過；雲端 CI 五個 job 全綠。
- **未驗證**：無 DevTools/CDP 附著時的真實肉眼觀感（rAF 日誌證明隱藏前最後一幀已重設）；真實輸入法候選窗；真實重啟；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.71)
