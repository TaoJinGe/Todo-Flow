[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.ja.md)

# Todo Flow v0.2.46

看板頂部新增搜尋框：可以按標題或正文找任務，直接跳到那一欄的那張卡片，多個結果能前後切換。

## 新增功能

- **頂部搜尋框**（看板左上角空白處）：輸入關鍵字後自動比對**任務標題**與**正文內容**（正文裡的 `[[tf:id]]` 內部標記會先被剔除再比對）。
- **自動定位**：命中後橫向捲到那一欄、縱向捲到那張卡片，並高亮 1.6 秒；命中正文時還會順手打開右側詳情，直接看到那段文字。
- **多結果切換**：有多個命中時顯示 `目前/總數`，點 ‹ › 或按 `Enter` / `Shift+Enter` 上下條；`Esc` 清空。
- 搜尋只在目前看板可見的欄裡進行，不改變任何資料。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.46-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.46-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.46-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.46-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.45 或更早版本：直接覆蓋安裝，資料不受影響。
- 僅新增搜尋介面與本地比對邏輯，任務資料與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 標題命中：搜尋「看板列任务」→ 計數顯示 `1/1`，對應卡片出現 `search-hit` 高亮。
- 正文命中：給臨時任務寫入正文「这是一段正文内容用于搜索验证」，搜尋「正文内容」→ 計數 `1/1`、卡片高亮，並自動打開右側詳情。
- 無結果：搜尋不存在的詞 → 計數 `0/0`，不產生任何跳轉。
- 臨時測試任務與正文已刪除，搜尋框已清空。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：數百條任務規模下的搜尋延遲；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.46)
