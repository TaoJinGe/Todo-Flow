[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.ja.md)

# Todo Flow v0.2.58

搜尋框再往右挪 8px，左邊緣與欄的**卡片 / 新增任務列**嚴格對齊，不再凸出。

## 問題修復

- **搜尋框仍比欄內容靠左約 8px**：上一版對齊的是「欄的外框左緣」（`.column`），但欄內部還有 8px 內邊距（`col-head` 4px + `col-body` 8px），所以卡片、「新增任務」列、欄標題文字實際都從更靠右的位置開始。
  - 偏移量由 `left: 10px` 改為 `left: 18px`；
  - 實測搜尋框左緣 = 卡片左緣 = 新增任務列左緣 = **68px**（視窗 1920 寬）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.58-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.58-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.58-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.58-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.57 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改搜尋框 8px 偏移，邏輯與資料結構未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 位置實測：搜尋框 68px、卡片 68px、新增任務列 68px，`aligned = true`。
- `vue-tsc`、前端生產建置、`gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：不同欄寬/字級設定下的觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.58)
