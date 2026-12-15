[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.ja.md)

# Todo Flow v0.2.52

搜尋加了「按 Enter 搜尋」提示、點任意位置取消高亮；並且同一時間只允許一欄停在捲動位置——捲過或操作另一欄時，之前那欄自動回到頂部。

## 優化改進

- **打字後有明確回饋**：輸入框右側出現 **「按 Enter 搜尋」** 小膠囊，按 Enter 後立即消失並顯示 `目前/總數`。不會再有「輸入了沒反應」的困惑。
- **點任意位置取消高亮**：搜尋命中後卡片保持高亮，**點軟體裡搜尋框以外的任何位置高亮立刻取消**（點搜尋框內部不取消，方便繼續上下切換）；關鍵字仍保留，`‹ ›` 可以繼續找。
- **切換到下一條時上一條徹底復位**：上一條所在欄（**包括同一欄**的情況）先捲回頂部，再取消上一條高亮，然後定位並高亮新的一條。
- **看板全域「單欄捲動」規則**：
  - 只要某一欄被捲動過，**捲動任何另一欄**，之前那欄立刻回到頂部；
  - 在另一欄裡**點擊/編輯/加任務/勾任務**同樣會讓之前那欄回頂部；
  - **新增群組**、點看板空白也按同樣規則處理；
  - 搜尋結果自動捲動完全走同一套規則。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.52-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.52-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.52-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.52-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.51 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改搜尋回饋與欄捲動行為，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- Enter 提示：輸入「不会命中」後出現「按回车搜索」膠囊；按 Enter 後膠囊消失、顯示計數（示例 `1/1`）。
- 取消高亮：命中後 `search-hit` 數量為 1；點其它位置後變為 0。
- 跨欄復位（捲動）：A 欄捲到 300 → 捲動 B 欄 → A 回到 0。
- 跨欄復位（點擊）：A 欄捲到 400 → 在 B 欄按下 → A 回到 0。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實滑鼠在 8 欄同屏、每欄都超長時連續捲動/切換的操作觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.52)
