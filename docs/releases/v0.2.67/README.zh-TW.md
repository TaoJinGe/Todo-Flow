[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.ja.md)

# Todo Flow v0.2.67

欄頭的群組標題不再被 160px 上限截斷，改用整欄剩餘寬度，只有真的放不下時才顯示省略號；同時移除欄頭右側多餘的「+」。

## 問題修復

- **明明有空間卻提前省略**：`board-column.css` 的 `.name { max-width: 160px }` 把標題限制在 160px，320px 寬的欄右側一直空著。
  - 移除 `max-width`，改為 `flex: 1 1 auto; min-width: 0`，標題盒佔滿計數與選單之外的全部剩餘寬度；
  - 任務數徽章、`⋯` 選單設為 `flex: none`，固定在右側不被擠壓；
  - 保留 `overflow: hidden; text-overflow: ellipsis; white-space: nowrap`，只有標題真的超過可用寬度才顯示省略號；標題短時不顯示省略號。
- **移除欄頭「+」**：欄內第一行已經有整條「新增任務」，欄頭的加號重複且佔位置，已刪除；欄內新增任務的行為與輸入框完全不變。
- 只改前端模板與樣式，不改資料、資料庫結構或同步協定。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.67-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.67-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.67-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.67-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.63–v0.2.66 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.67 不新增資料遷移。
- **從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）**：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。

> **升級前備份（如需保留舊標籤資料）**：請在 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再將產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：v0.2.67 仍未提供標籤介面及標籤分組；即使還原升級前的備份，也無法在應用程式內使用舊標籤。本說明不承諾降級或還原路徑。詳見 [v0.2.63 的升級前備份說明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。
- 提醒：先前版本的靜默啟動、打開主視窗樣式、通知列出任務標題等修正均包含在各自歷史版本中，本版只調整欄頭。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- CDP 實測（320px 寬欄，欄左緣 60 / 右緣 380）：
  - 修復前：短標題 `.name` 盒寬 93px，最大限制 160px；欄頭有 1 個 `.add` 按鈕。
  - 修復後：短標題 `.name` 盒寬 246px（67→313），計數 325–341，`⋯` 選單 347–370，右緣貼齊欄內距；`.col-head .add` 數量為 **0**。
  - 長標題注入測試：`clientWidth=246`、`scrollWidth=622`，計算樣式 `text-overflow: ellipsis`，出現省略號；恢復短標題後 `scrollWidth<=clientWidth`，不省略。
- 真實視窗截圖確認：長標題使用欄頭剩餘寬度、必要時才截斷；計數與選單靠右；標題列不再有「+」；欄內「新增任務」入口保留。
- `vue-tsc --noEmit`、67 個 vitest 用例、前端生產建置、`gofmt`、`go vet ./app/...`、`go test ./app/...` 全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：其他系統縮放／極窄欄寬下的視覺效果；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.67)
