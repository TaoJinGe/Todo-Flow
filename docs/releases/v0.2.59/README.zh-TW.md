[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.ja.md)

# Todo Flow v0.2.59

搜尋命中改為**高亮命中的那幾個字**（淺黃色底），不再給整張卡片描邊；搜尋列新增 **« 回到第一條** 按鈕。

## 優化改進

- **高亮具體文字**：以前是給整張卡片加主題色描邊，看不出到底匹配了哪幾個字。現在只把**命中片段**包成淺黃色底的 `<mark>`：
  - 卡片標題裡的命中詞會被標出（多個命中都會標）；
  - 標題裡的連結、正文、其它文字都不標註；
  - 深色主題下用更亮的黃 + 深色文字，保證可讀。
- **`«` 回到第一條**：搜尋列 `1/12 ‹ ›` 前面新增按鈕，翻亂了可以一鍵回到第一條命中；只在有結果時可用。
- 點搜尋框以外任何位置仍會**退出高亮狀態**（黃底消失），但關鍵字保留，`«`/`‹`/`›` 仍可繼續定位。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.59-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.59-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.59-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.59-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.58 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改搜尋高亮的呈現方式並新增按鈕，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 文字高亮：搜尋「看板」後出現 `<mark class="search-mark">看板</mark>`，背景色計算值 `rgba(255, 214, 10, 0.42)`；舊的整卡描邊類 `.card.search-hit` 數量為 **0**（已移除）。
- 多命中：搜尋「验收」得到 2 條結果，卡片標題裡的「验收」被標註。
- 點擊退出：點卡片後 `.search-mark` 數量變為 0。
- `«` 按鈕：計數 `1/2` → 點「下一個」變 `2/2` → 點「回到第一條」回到 `1/2`。
- `vue-tsc`、前端生產建置、`gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：正文命中的高亮（本版只標卡片標題；正文命中仍只打開詳情）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.59)
