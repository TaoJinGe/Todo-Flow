[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.ja.md)

# Todo Flow v0.2.48

列表模式不再被限制在 900px 寬，任務列表鋪滿整個視窗。

## 問題修復

- **列表模式下右側半屏空白**：`TaskRows` 的容器寫死了 `max-width: 900px`，所以視窗再寬列表也只佔左邊一條，右邊全是空白，捲軸還卡在 900px 的位置。
  - 現在改為 `width: 100%`，列表隨視窗鋪滿；
  - 日期、優先級等右側資訊貼到視窗右邊緣，捲軸也在最右側，符合直覺。
- 看板模式不受影響（它本來就是橫向排列的欄）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.48-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.48-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.48-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.48-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.47 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改列表容器的寬度，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 列表模式實測：`.rows` 寬度 1486px，與 `.view-body` 寬度一致（改前被限制在 900px）。
- 截圖確認列表鋪滿、日期靠右、捲軸在最右側。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：超寬螢幕（2K/4K）下列表列過長是否影響閱讀；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.48)
