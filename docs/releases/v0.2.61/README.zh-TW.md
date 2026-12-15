[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.ja.md)

# Todo Flow v0.2.61

點開任務查看不再計入高頻排序；只有**新增 / 勾選 / 修改 / 刪除**任務才會計數。

## 問題修復

- **只是點開看看，欄就跳到最前面**：高頻排序原本把「開啟任務詳情」也算一次使用，所以瀏覽待辦時每點開一條，該欄次數就 +1，幾次之後整欄被擠到最左邊。
  - 現在**開啟詳情完全不計數**（點多少次都一樣）；
  - 只有會改動資料的操作才 +1：**新增任務、勾選完成/取消完成、修改任務、刪除任務**；
  - 排序規則不變：使用次數從高到低、從左到右；次數相同保持你手動拖出來的順序。
- 計數實作收攏到 `composables/useListUsage.ts` 一處（之前寫在 `BoardView`，改/刪發生在別處時不方便計數），修改與刪除任務由資料層統一累加。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.61-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.61-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.61-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.61-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.60 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改使用計數觸發條件，任務資料結構與同步協定未變；本機已累積的歷史計數保留（可用「高頻優先自動排序」開關關閉排序）。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 開啟詳情不計數：點開卡片前後 `localStorage["tf.listUsage"]` 完全一致（`changedByView: false`）。
- 勾選計數：點核取方塊後該欄計數 +1（4 → 5）；測試結束後已把任務狀態與計數恢復原值。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：修改/刪除計數在「按分組/按標籤」分組下的精確歸欄（目前按任務所屬清單計數，清單分組下完全準確）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.61)
