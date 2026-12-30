[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.ja.md)

# Todo Flow v0.2.69

頂部搜尋更精準，重新開啟主視窗更乾淨：搜尋現在可以用 **看板 / 任務 / 正文** 多選篩選，輸入就自動定位；主視窗從隱藏狀態重新顯示時，預設把看板復位到最左側與頂部並清掉搜尋狀態，這個復位也可以在設定裡關閉。

## 新增與改進

- **三個搜尋篩選按鈕**：位在搜尋框右側，分別是「看板」（看板／分組欄標題）、「任務」（任務標題）、「正文」（任務備註）。三個按鈕可以同時勾選；至少勾一個之後輸入文字即可**即時搜尋並自動定位到第一筆命中，不需要按 Enter**。
- **結果按優先順序排列**：同時勾選多個時，順序固定為 **看板欄標題 → 任務標題 → 任務正文**。上一個／下一個、回到第一條和計數都在篩選後的結果裡循環；欄標題命中會定位到對應欄並高亮欄標題中的匹配文字。
- **點擊搜尋區域以外的任何位置就清空**：點空白、任意任務卡、側欄或其他介面，立即清空搜尋框文字、取消三個篩選勾選並清除搜尋高亮。
- **重新顯示時重設看板**：新增設定「重新顯示時重設看板」，位於 設定 → 視窗行為，**預設開啟**。主視窗從隱藏狀態重新顯示時（全域快捷鍵、托盤點擊等任意入口），看板橫向回到最左側、各欄縱向回到頂部，並清空搜尋字、篩選勾選和搜尋高亮。關閉後則保留上次捲動位置和搜尋狀態。

## 更新說明

- 從 v0.2.63–v0.2.68 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.69 不新增資料遷移。
- **從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）**：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。

> **升級前備份（如需保留舊標籤資料）**：請在 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再將產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：v0.2.69 仍未提供標籤介面及標籤分組；即使還原升級前的備份，也無法在應用程式內使用舊標籤。本說明不承諾降級或還原路徑。詳見 [v0.2.63 的升級前備份說明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.69-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.69-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.69-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.69-windows-amd64-setup.exe /S`。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 單測：`boardSearch` 的 8 個用例涵蓋看板→任務→正文優先序、多選範圍、標題與正文同時命中的兩層、去除子任務標記與高亮切片；`npx vitest run` 共 76 個用例通過。
- CDP 實測：未勾選篩選輸入「导入」只顯示「先勾選搜尋範圍」；只勾「看板」得到 `1/2` 並高亮「导入清单」欄標題；再勾「任務」得到 `1/4`，下一條走到第 2 個欄標題、再到任務標題高亮；全選後計數重置為 `1/4` 並回到第一條；在任務卡上觸發指標按下後 `input.value=''`、三個篩選全部未選、`.search-mark` 數量為 0。
- 復位實測：把 `scrollLeft` 設為 150.4、某欄 `scrollTop` 設為 200，並搜尋「导入」勾選「看板+任務」後觸發 `app:visibility(false→true)`，結果 `scrollLeft=0`、所有欄 `scrollTop=0`、搜尋框空、無篩選勾選、無高亮；設定 `window.resetBoardOnShow=false` 時同一場景的捲動與搜尋狀態全部保留。設定頁「視窗行為」可見「重新顯示時重設看板」開關及說明。
- `gofmt`、`go vet ./...`、`go test ./...`、`vue-tsc --noEmit`、前端生產建置通過；雲端 CI 五個 job 全綠。
- **未驗證**：逐一用真實滑鼠拖曳／Shift+滾輪／觸控板手勢製造捲動後的復位（已透過 CDP 直接設定實際 scrollLeft/scrollTop 驗證復位邏輯）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.69)
