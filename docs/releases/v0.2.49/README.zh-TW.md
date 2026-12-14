[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.ja.md)

# Todo Flow v0.2.49

搜尋框移到頂部標題列中間，不再把看板往下擠；尺寸也放大成正常的搜尋框。

## 優化改進

- **位置**：搜尋框從看板內部移到標題列（`待辦` 與右上角視圖/排序控件之間的空白區），用絕對定位居中，**不參與標題列高度計算**，所以看板和欄的位置與沒有搜尋框時完全一樣（標題列 44px、欄頂部 92px 均與改動前一致）。
- **尺寸與樣式**：
  - 寬度 `clamp(220px, 30vw, 460px)`、高度 38px（原本 260×30）；
  - 圓角 12px、淺陰影，圖示隨聚焦變成主題色，聚焦時有一圈柔光暈；
  - 輸入字級 13px，計數用等寬數字 `1/12` 對齊不跳動；
  - 上一條/下一條按鈕加大到 28×28，更好點。
- **模式聯動**：只在看板模式出現；切到列表模式會自動收起，再切回來自動出現（不會重複渲染）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.49-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.49-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.49-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.49-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.48 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改搜尋框的位置與樣式，搜尋邏輯、任務資料、同步協定均未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 版面實測：標題列高度 44px、`.scroller` 頂部 88px、首欄頂部 92px —— 與 v0.2.47（沒有搜尋框時）完全一致，表示不再擠壓看板。
- 搜尋框實測 460×38px，位於 `#board-search-slot` 內（標題列中間）。
- 模式往返：列表模式 `.board-search` 數量 0，切回看板為 1，且位於 slot 內（未重複渲染）。
- 搜尋功能回歸：搜「看板列任务」→ 計數 `1/1`、卡片高亮。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：視窗很窄（<900px）時搜尋框與右側控件的避讓觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.49)
