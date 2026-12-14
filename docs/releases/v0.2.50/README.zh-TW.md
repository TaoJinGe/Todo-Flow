[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.ja.md)

# Todo Flow v0.2.50

修掉「新增分組」輸入框點了沒反應；搜尋改成按 Enter 才搜，切換結果時上一條的欄會復位到頂部，並且命中卡片有醒目的高亮。

## 問題修復

- **最後一欄「新增分組」點不進去、打不了字**：看板的空白區拖動邏輯把「任何不在欄裡的元素」都當成空白畫布，於是按在輸入框上也會 `preventDefault()` 進入拖動，焦點永遠進不到輸入框。
  - 現在互動元素（input / textarea / select / button / a / 新增欄區域 / 搜尋框 / 欄選單）一律不算空白區，點擊正常聚焦；
  - 空白處按住左右拖動看板的行為保持不變。

## 搜尋體驗改進

- **Enter 才搜尋**：打字過程中不再即時跳轉（之前每輸入一個字就重新搜尋並捲動一次，畫面來回跳）。現在輸入完按 **Enter** 才提交並跳到第一個結果；清空輸入框立刻退出搜尋狀態。
- **上一條欄復位**：切換到下一條結果時，**上一條所在的欄會自動捲回頂部**，不會停在你上次看的位置。
- **命中高亮**：不再是「捲過去就沒了」。命中的卡片會：
  - 保留 **3px 主題色描邊 + 6px 光暈 + 淡色背景**，並且**一直保持**到你切下一條或清空搜尋；
  - 首次命中還有一次 0.7s 的輕微縮放/光暈脈衝，眼睛能立刻抓到是哪一張。
- `Enter` 提交、`‹ ›` 上/下一條、`Esc` 清空；Shift+Enter 不再有特殊行為（統一為提交）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.50-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.50-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.50-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.50-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.49 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改互動與樣式，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 新增分組：點「新增分組」→ `.group-input` 取得焦點（`document.activeElement` 命中）、可輸入中文「测试分组」、Esc 取消後輸入框消失且未建立分組。
- 搜尋時機：輸入「看板」後計數保持 `0/0`、無高亮；按 Enter 後變為 `1/1` 且卡片帶高亮。
- 高亮持續：數秒後 `.card.search-hit` 仍在（不再 1.6s 後消失）。
- 欄復位：搜尋「验收」（2 條命中，跨兩欄）後點下一條，捕獲到上一條所在 `.col-body` 執行 `scrollTo({ top: 0 })`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實滑鼠連續點「下一條」時的捲動觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.50)
