[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.ja.md)

# Todo Flow v0.2.43

按住 Shift 滾輪橫滾時，多欄捲軸會同時亮著且遲遲不消；現在它們不會再被點亮。

## 問題修復

- **Shift + 滾輪時多欄捲軸一起出現、消失很慢**：欄的直向捲軸在「滑鼠懸停」或「這一欄剛滾過」時顯示，而「剛滾過」是靠 `wheel` 事件記 900ms 的。Shift + 滾輪本來是**橫向捲動整個看板**，但滾輪事件仍會落到指標下面的那一欄，於是滑鼠掃過的每一欄都被標記成「捲動中」，各掛一個 900ms 定時器 → 看起來好幾欄的捲軸同時亮著、過一會兒才消失。不按 Shift 時滑鼠只是劃過，懸停樣式隨指標離開立刻消失，所以看起來很快。
  - 現在欄內忽略帶 `shiftKey` 的滾輪事件，Shift + 滾輪只橫滾看板，不再點亮任何欄的捲軸；
  - 普通滾輪的提示時長從 900ms 縮短到 **500ms**，滾完很快就淡出。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.43-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.43-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.43-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.43-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.42 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改看板欄的捲動提示邏輯，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- Shift + 滾輪：對欄體派發 `shiftKey: true` 的 `wheel` 事件後，該欄**沒有** `scrolling` 類（捲軸不點亮）。
- 普通滾輪：派發普通 `wheel` 後該欄出現 `scrolling`，600ms 後自動移除。
- 懸停提示不變：滑鼠停在欄上仍會顯示捲軸，移開即消失。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實滑鼠 + Shift 連續橫掃多欄的手感（邏輯用合成事件覆蓋）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.43)
