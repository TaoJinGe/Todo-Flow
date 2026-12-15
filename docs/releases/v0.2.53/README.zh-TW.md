[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.ja.md)

# Todo Flow v0.2.53

修掉「點安裝什麼都沒發生」的根本原因：安裝包需要系統管理員權限，舊的啟動方式直接失敗；現在會正常彈出安裝介面。同時去掉多餘的二次確認，並說明與清理安裝包位置。

## 問題修復

- **點「安裝」後安裝介面不出現**：安裝包（NSIS）資訊清單要求提升權限才能寫入 Program Files，而舊程式碼用一般 `CreateProcess` 啟動，系統直接拒絕並回傳 `ERROR_ELEVATION_REQUIRED (740)`，介面自然不出現。
  - 現在改用 `ShellExecute` + `runas` 啟動，系統會彈 **UAC**，確認後安裝精靈正常出現；
  - 實測啟動後子行程視窗標題為「Todo Flow 安装」、控制代碼有效（可見）。
- **去掉二次確認彈窗**：點「安裝」直接拉起安裝程式。安裝精靈會自己 `taskkill` 掉目前應用再覆寫安裝，不需要應用提前退出。

## 安裝包位置與清理

- **明確告訴你檔案在哪**：更新面板會顯示完整路徑，並新增 **「開啟所在資料夾」** 按鈕。
  - 預設位置：`%LOCALAPPDATA%\TodoFlow\updates\todoflow-0.2.53-windows-amd64-setup.exe`
  - 之所以不放系統「下載」資料夾：安裝包需要校驗來源與 SHA-256，放在應用資料目錄才能保證只從可信路徑啟動。
- **自動清理**：應用每次啟動時會刪除 `updates` 目錄裡遺留的安裝包，安裝完成後不再殘留。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.53-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.53-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.53-windows-amd64-setup.exe`。
2. UAC 提示時選擇「是」（需要管理員權限寫入 Program Files）。
3. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
4. 靜默安裝：`todoflow-0.2.53-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.52 或更早版本：直接覆蓋安裝，資料不受影響。
- 應用內更新同樣會觸發 UAC（因為要寫入 Program Files），這是系統要求。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 啟動安裝包：`LaunchInstaller` 透過 `ShellExecute("runas")` 呼叫，實測行程存在且 `MainWindowTitle = "Todo Flow 安装"`、`MainWindowHandle` 非零（視窗可見）。
- 失敗路徑：未提升權限的一般 `CreateProcess` 曾回傳 `ERROR_ELEVATION_REQUIRED`，現已被 runas 取代。
- 清理邏輯：`CleanInstallers(dataDir)` 在 `NewUpdateService` 啟動時刪除 `updates` 目錄內 `.exe/.msi`。
- UI：更新面板顯示完整安裝包路徑 + 「開啟所在資料夾」按鈕；點「安裝」不再彈確認框。
- 建置：`gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實 UAC 確認後完整走完安裝精靈並重啟應用的全鏈路（本機只驗證到視窗出現）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.53)
