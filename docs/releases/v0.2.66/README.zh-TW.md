[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.ja.md)

# Todo Flow v0.2.66

右下角偶爾彈出、還「滴」一聲、但看不出是哪條任務的通知，是**每天一次的逾期任務提醒**：原本只顯示「任務提醒 · N」。現在通知會直接列出具體任務標題。

## 問題修復

- **逾期提醒只報數量、不報任務**：`fireOverdueReminders` 的通知標題原本是應用程式名 `Todo Flow`，正文只有「任务提醒 · 3」，看不到是哪幾條。
  - 標題改為「逾期任務」；
  - 正文依到期先後**逐行列出前 3 條任務標題**，超過 3 條追加「另有 N 條」；
  - 開啟「隱藏通知內容」時仍依原設定只顯示分類標題，不洩露任務名。
- **每日摘要（每日待辦）同樣具體化**：標題改為「今日待辦」，正文列出當天及逾期任務的前 3 條標題，超出追加「另有 N 條」。
- 到期任務提醒（標題「任務提醒」+ 任務標題）與習慣提醒（標題「習慣提醒」+ 習慣名）本來就帶具體名稱，保持不變。
- 任務資料、資料庫結構與同步協定未變。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.66-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.66-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.66-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.66-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.65 或更早版本：沿用原安裝目錄，資料不受影響。
- 逾期提醒仍然每天最多一次；升級後第一次執行會依新格式彈一次（若當天尚未彈過）。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 單測：`go test ./app/reminder` 新增並通過 `TestOverdueNotificationListsTaskTitles`（4 條逾期 → 列出 3 條 +「另有 1 條」）、`TestDailyDigestNotificationListsTaskTitles`、`TestOverdueNotificationHidesContent`。
- 真實系統通知（以 Windows 通知資料庫 `wpndatabase.db` 核對）：暫時開啟每日摘要並把時間設為 00:00 後啟動應用，記錄到兩條新 Toast——「逾期任務」正文為 `看板列任务 / 导入验收 001 / ICS导入验收`（逐行），「今日待办」正文同樣列出這 3 條；XML 中為 `<text><![CDATA[逾期任务]]></text>` 與多行 CDATA 正文。測試後已還原 `notifications.dailyDigest=false`、`dailyDigestTime=09:00`、`habitReminder=true`，刪除本次寫入的 `overdue:2026-12-25` / `digest:2026-12-25` 去重鍵，並還原 `window-state.json`。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：超過 3 條逾期／摘要時的實際 Toast 排版（單測涵蓋「另有 N 條」；範例 Toast XML 已驗證多行）；開啟「隱藏通知內容」時的真實 Toast（單測涵蓋正文脫敏）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.66)
