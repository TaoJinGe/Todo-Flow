[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.ja.md)

# Todo Flow v0.2.70

修復 v0.2.69 搜尋的兩個問題：正文命中不再自動彈出詳情，改為定位並高亮任務卡；搜尋改為輸入法組合期間不跳、停止輸入 600ms 後才定位。視窗重設也改到**隱藏時完成**，再次開啟時直接就是重設後的畫面，不再先顯示舊位置再瞬間跳動。

## 問題修復

- **正文命中不再自動開啟詳情**：v0.2.69 的正文命中會呼叫 `tasks.select()` 彈出任務詳情。現在無論即時定位還是上一條／下一條，正文命中都只捲動到任務卡並加上 `.card.search-hit` 黃色命中框；**需要你自己點擊任務卡**才開啟詳情看正文。
- **輸入法／連續輸入不再逐字跳動**：輸入法組合（`compositionstart` → `compositionend`）期間不提交搜尋、不觸發定位；組合結束或最後輸入後**停止 600ms** 才自動定位第一條。Enter 仍可立即定位，不需要等；點擊搜尋區域外會取消尚未執行的計時並清空。
- **隱藏時即完成看板重設**：`window.resetBoardOnShow`（設定 → 視窗行為 →「重新顯示時重設看板」，預設開啟）的重設從「重新顯示時」改到 `ui.windowHidden` 由 false 變 true（主視窗剛隱藏）時立即執行，並同步清空搜尋／篩選／高亮、橫向回最左、各欄縱向回頂部。因此再次顯示時直接是重設後的畫面，不會再看到開啟後瞬間重設。關閉該開關仍會保留上次捲動與搜尋狀態。

## 更新說明

- 從 v0.2.63–v0.2.69 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.70 不新增資料遷移。
- **從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）**：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。

> **升級前備份（如需保留舊標籤資料）**：請在 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再將產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：v0.2.70 仍未提供標籤介面及標籤分組；即使還原升級前的備份，也無法在應用程式內使用舊標籤。本說明不承諾降級或還原路徑。詳見 [v0.2.63 的升級前備份說明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.70-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.70-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.70-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.70-windows-amd64-setup.exe /S`。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- CDP 實測（可見視窗）：僅勾「任務」輸入「导入」後 100ms 仍無高亮／命中卡，800ms 後出現 `1/2` 與命中卡；`compositionstart` 後輸入 `CSV`，100ms 與 800ms 均無查詢／高亮／定位；`compositionend` 後 100ms 仍未定位，800ms 後 `1/1` 且 `.card.search-hit` 為「导入验收 001」、詳情仍未開啟；手動 pointerdown+click 該卡後詳情才開啟並清空搜尋；Enter 觸發後 80ms 已立即定位；點擊外部後 700ms 仍保持清空（待執行計時已取消）。
- 隱藏重設：`scrollLeft` 150.4、首欄 `scrollTop` 200、搜尋「导入」勾看板+任務（`1/4`、有高亮）後，**只派發** `app:visibility(false)`：尚未派發 true 時即讀到 `scrollLeft=0`、所有欄 `scrollTop=0`、input 空、無篩選勾選、無高亮；再派發 true 後狀態保持重設。`window.resetBoardOnShow=false` 時同一場景隱藏與顯示後的捲動和搜尋狀態全部保留。
- `go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npx vitest run`（76 用例）、`npm run build`、`go test ./tools/releasecheck` 通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實輸入法候選窗（用合成 composition 事件驗證邏輯）；真實滑鼠拖曳／觸控板／Shift+滾輪手勢後的重設；真實重啟；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.70)
