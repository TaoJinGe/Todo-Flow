[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.ja.md)

# Todo Flow v0.2.40

修掉「點安裝後軟體沒關、安裝包裝不上」的問題：現在應用內安裝會先退出應用，安裝包自己也會關掉殘留進程。

## 問題修復

- **應用內安裝時裝不上**：確認框說「安裝將關閉目前程式」，但程式碼只是啟動安裝包，**從來沒有真正退出應用**，`todoflow.exe` 一直被佔用，安裝程式無法覆寫檔案。
  - 現在 `UpdateService.Install` 啟動安裝包後會呼叫 `RequestQuit()`，讓應用正常退出（會先觸發 `app:before-quit` 儲存未落盤的正文）；
  - 安裝包啟動時也脫離應用進程，不會被一起終止。
- **安裝介面沒有關閉軟體的入口**：安裝包現在在寫入檔案之前會**自動結束仍在運行的 todoflow.exe**（`taskkill /F /IM todoflow.exe`，靜默、失敗忽略），隨後等待 600ms 再複製檔案。所以即使是手動雙擊安裝包、應用還開著，也能順利覆寫安裝。
- **提示文案更準確**：安裝後的提示從「已啟動安裝程式」改為「正在關閉應用並啟動安裝程式…」（五語言同步）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.40-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.40-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.40-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.40-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.39 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改安裝流程與文案，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 安裝包關閉殘留實例：先啟動 `todoflow.exe`（運行中 1 個），用 `/S /D=C:\Temp\tf-install-test` 靜默安裝 → 安裝器退出碼 `0`，`todoflow.exe` 進程數變為 **0**，目標目錄寫入 `todoflow.exe` 與 `uninstall.exe`；隨後用該目錄的卸載器清理乾淨。
- 安裝器啟動：`update.LaunchInstaller` 單元驗證可脫離當前進程拉起子進程（用 notepad 驗證後已結束進程）；`Install` 在其後呼叫 `RequestQuit()`。
- 五語言提示文案已同步更新，`vue-tsc` 與前端生產建置通過。
- `gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實從「軟體更新 → 下載 → 安裝」走一遍完整鏈路（需要聯網下載 9MB 安裝包，本機未執行）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.40)
