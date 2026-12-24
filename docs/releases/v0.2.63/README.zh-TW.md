[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.ja.md)

# Todo Flow v0.2.63

依你的要求**徹底移除標籤功能**：升級後匯入的標籤直接消失，任務本身一則不少。

## 變更說明

- **卡片與清單列**：不再顯示標籤小方塊。
- **任務詳情**：標籤區整個移除，日期膠囊右邊不再有「新增標籤」。
- **快速新增**：不再從標題擷取 `#標籤`。
- **匯入**（滴答清單 CSV 等）：仍匯入清單、分組、任務、子任務與日期，但**不再建立標籤**。
- **看板分組**：下拉選單不再有「按標籤分組」。
- **設定 → 卡片欄位**：只剩日期 / 優先級 / 子任務進度。
- **歷史資料**：升級時一次性清理
  - `DELETE FROM task_tags;`
  - `DELETE FROM tags;`
  - 並把仍按標籤分組的清單回落為「按分組」

  **任務、清單、分組、子任務、日期、提醒都不受影響**。

> **升級前備份（只有想保留舊標籤資料才需要）**：請先用 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再把產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：v0.2.63 首次開啟舊資料庫會清除原有標籤與任務的標籤關聯；把升級前的備份還原到 v0.2.63 也無法找回可用的標籤——本版本已移除標籤介面與標籤分組，還原後的標籤在應用程式裡既看不到、也用不上。本說明不承諾任何降級或還原路徑。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.63-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.63-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.63-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.63-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.62 或更早版本：沿用原安裝目錄，任務資料不受影響；標籤資料在首次啟動時清理。
- 資料庫未刪除 `tags` / `task_tags` 兩張表（保持與舊版用戶端、伺服器同步協定相容），只是不再寫入與顯示。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 遷移單測：`TestMigrationV5PurgesTags` 造 1 個標籤 + 1 條 `task_tags` + 1 個 `group_by='tag'` 的清單，重開資料庫後 `tags=0`、`task_tags=0`、`group_by='section'`。
- UI 實測：`.card .tag` 數量 **0**；詳情 `.tags-row` 不存在；分組下拉只剩「分組 / 不分組 / 按優先級」。
- `go vet ./app/...`、`go test ./app/...`、`vue-tsc`、前端生產建置、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：舊版用戶端（v0.2.62 及以前）與本版本之間的同步行為；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.63)
