[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.ja.md)

# Todo Flow v0.2.41

新增「開機靜默啟動」開關；修掉重新命名輸入框點空白不退出、以及每次啟動都冒出 `Inbox 0` 這一列的問題。

## 新增功能

- **開機時靜默啟動**：設定 → 啟動方式 → 「開機時靜默啟動」。開啟後，寫入登錄檔啟動項的命令會帶 `--silent` 參數，開機登入時**只出現托盤圖示，不彈出主視窗**；點托盤或快捷鍵才顯示介面。
  - 依賴「開機時自動啟動」（一般 → 開機自動啟動），兩者都在設定裡可隨時開關；
  - 關閉後啟動項恢復為不帶參數，開機照常彈窗。

## 問題修復

- **點重新命名後點空白區域不退出編輯**：輸入框四周一直有高亮框。原因是點看板空白會 `preventDefault` 阻止焦點轉移，`blur` 不觸發；同時父級收起狀態時欄內也沒同步關閉輸入框。現在兩處都補上：任意 `pointerdown` 落在輸入框外即提交並收起，父級狀態變化也會同步關掉輸入框。
- **每次啟動都出現 `Inbox 0` 一欄**：收集箱是內建清單（新增任務沒有指定清單時的歸屬），不能在資料庫裡真正刪除。現在**收集箱裡沒有任務時不顯示這一欄**；一旦你往裡面加了任務，它會自動出現（並自動取消隱藏），保證任務不會「藏起來」。你也可以隨時右鍵「隱藏本欄」。
- **診斷資訊**：`runtime-status.json` 新增 `launchMode` 與 `silentArg` 兩個欄位，便於排查啟動行為。

## 關於「高頻優先排序」的說明

這個功能在 v0.2.39 已經做了，**可以在 設定 → 外觀 → 「高頻優先自動排序」手動開關**（預設關閉）。原理：

1. **計數**：你在某一欄裡「新增任務 / 勾選完成 / 開啟任務詳情」時，該欄的使用次數 +1，計數存在本機（`localStorage["tf.listUsage"]`），不上傳。
2. **排序**：開關開啟後，看板按使用次數從多到少排列 —— 最常用的欄在最左，第二常用在其右，最少用的在最後；**次數相同則保持你手動拖出來的順序**，不會亂跳。
3. **與手動拖動的關係**：開關開啟時手動拖動仍然生效，但下次使用次數變化會重新排序；想要完全手動控制，把這個開關關掉即可。
4. 計數歸零：目前沒有單獨的「重設統計」按鈕，需要可以加。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.41-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.41-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.41-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.41-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.40 或更早版本：直接覆蓋安裝，資料不受影響。
- 新增設定項 `general.startupSilent`（預設關閉）；開機啟動項從 Wails 預設實作改為自寫登錄檔項 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo Flow`，以便攜帶 `--silent`。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 靜默啟動：開啟「開機自動啟動」+「開機時靜默啟動」後，登錄檔值為 `"...\todoflow.exe" --silent`；以 `--silent` 啟動，`runtime-status.json` 記錄 `launchMode: "tray"`、`silentArg: true`，頁面 `document.visibilityState = "hidden"`（視窗未顯示）。測試後已把兩個開關關回預設並確認登錄檔項被刪除。
- 重新命名：點欄標題進入輸入框（`document.activeElement` 為 `.rename-input`），再點看板空白處，`.rename-input` 消失。
- 收集箱：空收集箱時看板不再出現 `inbox` 欄；往收集箱加任務會自動取消隱藏。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實重開機驗證開機靜默啟動；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.41)
