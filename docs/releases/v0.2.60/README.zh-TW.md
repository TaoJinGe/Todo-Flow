[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.ja.md)

# Todo Flow v0.2.60

搜尋只標註**目前定位到的那一條**；「回到第一條」移到翻頁按鈕最右側並帶上文字。

## 問題修復

- **所有命中項都標註了，看不出目前在哪**：v0.2.59 把關鍵字傳給了每一張卡片，所以每欄所有含關鍵字的卡片都是黃的。
  - 現在只給**目前結果所在的那一張卡片**傳關鍵字，其它命中項維持一般樣式；
  - 點 `‹` / `›` 或 `«` 切換時，標註才會跟著跳到新的那一條（實測：搜「验收」→ 只有 `导入验收 001` 的「验收」變黃；點下一條 → 標註換到另一個任務）。

## 優化改進

- **`« 第一条` 按鈕移到最右側**：順序變成 `輸入框 → 1/2 → ‹ → › → « 第一条`。
- **按鈕帶文字**：不再只有圖示；各語言為「第一条 / 第一條 / First / Primero / 最初」，滑鼠懸停還有完整提示。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.60-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.60-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.60-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.60-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.59 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改標註範圍與按鈕位置/文案，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 單條標註：搜「验收」（2 條結果）後 `.search-mark` 只有 1 個，位於 `8f09b17d…` 卡片；點「下一個」後換到 `2b9368b9…`，仍只有 1 個。
- 按鈕位置：搜尋列子元素順序為 `box → counter → icon(‹) → icon(›) → first-btn`，文案「« 第一条」。
- `vue-tsc`、前端生產建置、`gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：正文命中的文字標註（仍未實作，正文命中只開啟詳情）；窄視窗下按鈕換行；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.60)
