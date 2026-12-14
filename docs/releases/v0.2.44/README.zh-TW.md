[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.ja.md)

# Todo Flow v0.2.44

看板卡片標題最多顯示 6 行，超出的部分截斷並加省略號；要看全文點開任務詳情即可。

## 優化改進

- **長標題不再把卡片撐得很高**：卡片標題改為最多 **6 行**（`-webkit-line-clamp: 6`），超出部分以「…」結尾，卡片高度穩定、欄裡能一屏看到更多任務。
- **完整內容仍可查看**：點卡片打開右側詳情即可看到完整標題並編輯；列表視圖、詳情面板、搜尋結果不受影響（這些地方本來就該完整顯示）。
- 與字級設定相容：6 行是按行數限制而不是固定高度，所以調大字級後仍然是 6 行。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.44-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.44-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.44-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.44-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.43 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改卡片標題的顯示高度，任務資料結構與同步協定未變；標題文字本身沒有被截斷或修改。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 注入超長標題實測：卡片標題渲染為 **6 行**（字級 14px 時 113px 高 / 行高 18.9px），`scrollHeight 378 > clientHeight 113` 說明內容被截斷，結尾顯示省略號。
- 臨時測試任務已刪除，看板恢復原有 3 張卡片。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：極大字級（20px）下 6 行佔滿整欄時的觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.44)
