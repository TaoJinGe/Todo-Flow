[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.ja.md)

# Todo Flow v0.2.39

這版集中修「用起來彆扭的地方」：Shift+滾輪速度可調、隱藏的欄升級後不會再冒出來、托盤「開啟設定」有反應了、貼邊拖動不再劃藍文字、點欄標題又能直接改名，並新增「高頻優先」自動排列。

## 問題修復

- **Shift + 滾輪偏慢**：現在由程式接管捲動，倍率可在 設定 → 外觀 → 「滾輪橫向速度」調整（1～4，預設 2）。實測 `deltaY 50` 預設捲動 100px。
- **刪掉的收集箱升級後又出現**：隱藏欄原本只存在瀏覽器 `localStorage`，升級/重裝換了 WebView 資料目錄就會丟。現在改存後端設定 `board.hiddenColumns`，並自動遷移舊的 `localStorage` 值；實測隱藏後重新載入頁面依舊隱藏。
- **托盤選單「開啟設定」點了沒反應**：托盤與全域快捷鍵仍在跳轉 `/settings`，而該頁面在 v0.2.34 已移除。現在新增 `app:open-settings` 事件直接彈出設定懸浮窗，「手動同步」「檢查更新」也各自定位到對應分類；同時保留 `/settings/:section` 路由兜底，任何舊連結都會彈窗並回到原頁面。
- **貼邊拖動會進入劃選模式**：平移時沒有停用文字選取，指標到邊緣後繼續拖就把標題刷藍了。現在平移期間 `preventDefault` + `user-select: none` 並清空既有選取。
- **點欄標題不能改名了**：v0.2.33 改成指標拖拽後，一按下就進入拖動。現在加了 5px 門檻——按下不動直接放手＝單擊標題進入重新命名，移動超過 5px 才開始拖動。
- **欄標題旁的數字被當成「序號」**：那其實是該欄的任務數。現在改成獨立小膠囊樣式（灰底、圓角、與標題留 6px 間距）；不需要可在 設定 → 外觀 → 「顯示任務數」關閉。

## 新增功能

- **高頻優先自動排序**：設定 → 外觀 → 「高頻優先自動排序」。開啟後依每欄使用次數排序——最常用的排最左、第二常用排第二，最不常用的在最後；次數相同時保持你手動拖出來的順序。
  - 使用次數在「新增任務、勾選完成、開啟詳情」時累計，保存在本機；
  - 關閉開關立即恢復手動順序，手動拖動仍然有效。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.39-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.39-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.39-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.39-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.38 或更早版本：直接覆蓋安裝，資料不受影響。
- 隱藏欄會從舊 `localStorage` 自動遷移一次，之後以資料庫設定為準（多端同步）。
- 新增設定項：`appearance.wheelSpeed`（預設 2）、`appearance.autoSortByUsage`（預設關閉）、`board.hiddenColumns`（預設空）。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 滾輪：`shiftKey` 的 `wheel` 事件 `deltaY=20` → `scrollLeft` 增加 40；`deltaY=50` → 增加 100（倍率 2），且 `defaultPrevented=true`。
- 隱藏欄：新建臨時清單 → 「隱藏本欄」→ 重新載入頁面後仍隱藏、出現「恢復欄」按鈕，`localStorage` 舊鍵為空；隨後恢復並刪除該臨時清單。
- 舊設定入口：`#/settings/update` → 彈出設定懸浮窗並定位到「軟體更新」，隨後回到 `#/`。
- 點標題改名：`pointerdown` + 原地 `pointerup` → 出現 `.rename-input`，無浮起欄；移動 50px 後出現浮起欄。
- 平移不選字：拖動中 `body.user-select = none`，放手後恢復且 `getSelection()` 為空。
- 高頻排序：構造使用計數後開啟開關，欄序變為按次數降序（9 → 3 → 2 → 0）；關閉並清空統計後恢復 `[Inbox, 项目看板4978, 导入清单, 导入日历]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實托盤圖示的點擊（事件與路由兩條路徑都覆蓋了，但未在真實托盤上手動點一次）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.39)
