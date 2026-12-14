[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.ja.md)

# Todo Flow v0.2.47

「新增任務」輸入框支援多行；沒有日期的卡片不再在標題下留一條空白。

## 問題修復

- **新增任務時不能換行**：欄內「新增任務」原本是單行 `<input>`，文字超出只會左右捲動。現在改成自動增高的多行輸入框：
  - 打字超出寬度會**自動換行**，輸入框跟著變高（最高約 8 行，再多就在框內縱向捲動）；
  - **Enter 送出**，**Shift + Enter 換行**；
  - 送出後輸入框自動清空並恢復單行高度；
  - 多行標題會原樣儲存，卡片上按換行顯示（卡片仍最多顯示 6 行，超出以省略號結尾）。
- **沒有日期的卡片底下有空白**：卡片底部那一行日期區在沒設定日期時用了 `opacity: 0` 佔位，所以雖然看不見，卻仍然佔了高度，看起來像標題下面空了一塊。
  - 現在只有在「有日期 / 有優先級 / 有標籤 / 有子任務 / 有重複 / 已置頂」時才渲染這一行；
  - 都沒有的話標題直接佔滿，不再留空白；
  - 想加日期點開卡片進詳情即可設定。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.47-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.47-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.47-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.47-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.46 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改輸入互動與卡片版面，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 多行輸入：輸入框初始 32px，填入 3 行文字後自動增高到 84px，`scrollWidth <= clientWidth`（不再橫向捲動）。
- Shift + Enter：不送出，輸入框保持開啟。
- Enter 送出：產生一張多行標題的卡片，輸入框高度恢復為 32px。
- 卡片版面：沒有日期/優先級/標籤的卡片不再渲染 `ul.meta`（`hasMeta=false`）；有日期的卡片仍正常顯示「12月6日」等。
- 測試產生的臨時任務已刪除。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：8 行以上超長輸入在框內捲動的觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.47)
