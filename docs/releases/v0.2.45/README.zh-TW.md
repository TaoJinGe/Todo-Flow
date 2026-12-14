[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.ja.md)

# Todo Flow v0.2.45

去掉「隱藏欄」功能：欄選單不再有「隱藏本欄」，看板上也不再有「已隱藏 N 欄，點這裡恢復」。

## 調整

- **欄選單只剩三項**：編輯 / 清空本欄 / 刪除本欄。
- **移除相關狀態**：`hiddenLists`、`board.hiddenColumns` 設定項、恢復按鈕、隱藏欄對應的 i18n 文案全部刪除；之前被隱藏的欄會重新顯示（因為功能本身沒了）。
- **收集箱規則保留**：收集箱裡沒有任務時仍然不佔一欄（避免每次啟動都出現 `Inbox 0`）；有任務時會自動顯示。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.45-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.45-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.45-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.45-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.44 或更早版本：直接覆蓋安裝，資料不受影響。
- 資料庫裡遺留的 `board.hiddenColumns` 值會保留但不再讀取（無害）；被隱藏過的欄會重新出現。
- 刪除欄（含任務）的語意不變：一般清單進回收站可恢復，收集箱只清空任務。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 欄右鍵選單實測為 `["編輯","清空本欄","刪除本欄"]`，不再有「隱藏本欄」；頁面上也沒有 `.restore-columns` 按鈕。
- 程式碼檢索：`frontend/src` 內已無 `hideList` / `unhideLists` / `hiddenColumns` 引用，`app/settings/schema.go` 已移除 `board.hiddenColumns` 鍵。
- 收集箱空時仍不顯示為欄（先前的空收集箱規則保留）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.45)
