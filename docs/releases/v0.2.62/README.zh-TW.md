[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.ja.md)

# Todo Flow v0.2.62

任務詳情恢復**標籤編輯**：卡片上顯示的標籤（例如 `download-ebook`），現在點開任務就能看到、能加、能刪。

## 問題修復

- **卡片上有標籤，詳情裡卻看不到也改不了**：極簡詳情重構時把標籤選擇器（`TagPicker.vue`）刪掉了，標籤只剩卡片上那一行展示，沒有任何編輯入口。
  - 詳情面板日期列右側新增**標籤區**：已掛標籤顯示成 chip，點 `×` 立即移除；
  - 「新增標籤」按鈕展開下拉：可直接勾選既有標籤，也可以輸入新名稱按 Enter **建立並掛上**；
  - 點面板外任意處或按 `Esc` 關閉下拉。

## 使用說明

1. 點開任意任務。
2. 日期膠囊右邊就是標籤區：空白時顯示「新增標籤」。
3. 輸入名稱 → 出現「建立標籤「xxx」」→ Enter 即可；或從清單點既有標籤。
4. 已掛的標籤點 `×` 移除，卡片與清單同步刷新。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.62-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.62-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.62-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.62-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.61 或更早版本：沿用原安裝目錄，資料不受影響。
- 只新增前端標籤編輯入口，沿用既有 `TaskService.Update` / `TagService.Create`，無新增介面、無表結構變更。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 詳情出現標籤列：實測 `.tags-row` 存在，按鈕為「新增標籤」（英文介面為 New tag）。
- 建立並掛上：輸入名稱後出現「建立標籤「…」」→ 點擊後詳情 chip 變為 `["测试标签"]`，同一張卡片底部 `.tag` 亦同步。
- 移除：點 chip 上的 `×` 後 chip 變回 `[]`。
- 關閉下拉：點正文空白處後 `.pop` 消失。
- 測試資料已清理：臨時標籤列已刪除，任務狀態與計數復原。
- `vue-tsc`、前端生產建置、`gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：標籤顏色自訂（本版新建標籤不帶顏色）、標籤管理頁（重新命名/刪除標籤本體）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.62)
