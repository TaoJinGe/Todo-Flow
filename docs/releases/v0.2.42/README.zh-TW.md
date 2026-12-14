[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.ja.md)

# Todo Flow v0.2.42

修掉「點安裝後視窗變白、未回應、裝不上」的問題：應用不再自己退出，改由安裝程式在開始安裝時關閉它。

## 問題修復

- **點「安裝」後視窗發白、標題列變成「未回應」**：v0.2.40 讓應用在啟動安裝包後自行 `RequestQuit()`，而這次退出是在回應前端呼叫的過程中觸發的，網頁與主行程互相等待，介面就卡成白屏加轉圈。
  - 現在應用**只負責把安裝程式拉起來，然後立刻返回**（不退出、不阻塞），介面保持可回應；
  - 真正的關閉交給安裝程式：安裝精靈走到「開始安裝」這一步時執行 `taskkill /F /IM todoflow.exe` 並等待 600ms，再複製檔案。順序變成你期望的：**先彈出安裝介面 → 安裝時背景自動關閉應用 → 繼續安裝**。
  - 中途取消安裝，應用仍在，不會白關。
- **提示文案同步調整**：確認框改為「將啟動安裝程式，安裝程式會自動關閉目前應用並覆寫安裝。繼續？」，完成提示改為「正在啟動安裝程式…」（五語言）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.42-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.42-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.42-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.42-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.41 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改安裝流程與文案，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 安裝包行為：先啟動 `todoflow.exe`（運行中 1 個），再執行 `/S /D=C:\Temp\tf-install-242`，安裝器退出碼 `0`，`todoflow.exe` 進程數降為 **0**，目標目錄寫入 `todoflow.exe` 加 `uninstall.exe`，隨後用該目錄卸載器清理乾淨。
- 程式路徑核對：`UpdateService.Install` 現在只有「啟動安裝包 → 返回」，不再呼叫 `RequestQuit()`，前端 await 可立即返回，不會出現白屏等待。
- 五語言確認框與提示文案已更新，`vue-tsc` 與前端生產建置通過。
- `gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：在應用內真正點一次「檢查更新 → 下載 → 安裝」的完整互動（需要聯網下載 9MB，本機未執行）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.42)
