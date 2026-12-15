[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.ja.md)

# Todo Flow v0.2.51

三處體驗問題：靜默啟動更好找、設定搜尋會定位並高亮那一條、看板搜尋框靠左且游標不再壓在佔位文字上。

## 優化改進

- **「開機時靜默啟動」現在更好找**：除了 設定 → 啟動方式，**設定 → 一般** 的「開機自動啟動」下面也放了這個開關（同一個設定項，兩邊都能開）；文字說明也標明「需先開啟開機自動啟動」。
- **設定搜尋會真正定位**：
  - 搜「靜默」→ 結果裡出現「開機時靜默啟動（一般）」；
  - 點擊後自動切到對應分類、**把那一列捲到可視區域中間**，並給它 **2px 主題色描邊 + 淡色底 + 0.6s 脈衝**；
  - 高亮**點任意位置立刻取消**，5 秒後也會自動消失。
- **看板搜尋框改到最左側**：貼著標題列的左內邊距，不再置中；右側給視圖/排序控件留 320px 空間，窄視窗也不會重疊。
- **游標與佔位文字不再重疊**：
  - 輸入框字級 13px → **14px**、行高 22px，游標更大更清楚；
  - 游標用主題色（`caret-color`），並和左側圖示留出 2px 間距；
  - **聚焦後自動隱藏佔位提示**（`::placeholder` 變透明），游標直接落在空白輸入區。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.51-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.51-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.51-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.51-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.50 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改設定項位置、搜尋定位與樣式，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 靜默啟動入口：一般頁設定列實測包含 `general.startupSilent`，文案「開機時靜默啟動 …（需先開啟開機自動啟動）」。
- 設定搜尋：搜「靜默」結果項為「開機時靜默啟動（一般）」；點擊後 `navActive=一般`、`general.startupSilent` 列帶 `setting-flash` 且 `inView=true`。
- 高亮取消：點其它位置後 `setting-flash` 數量為 0。
- 看板搜尋框：實測左邊緣 50px（視窗寬 1536px，改前置中約 900px+）。
- 游標/佔位：聚焦後 `document.activeElement` 命中、佔位文字隱藏（截圖確認為空輸入框 + 主題色游標）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：不同 DPI 縮放下游標粗細觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.51)
