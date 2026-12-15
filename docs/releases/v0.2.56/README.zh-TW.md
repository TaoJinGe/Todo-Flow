[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.ja.md)

# Todo Flow v0.2.56

看板左上角搜尋框的左邊緣與下方第一欄對齊，不再緊貼側邊欄。

## 問題修復

- **搜尋框比欄更靠左、凸了出來**：搜尋框所在容器原本 `left: 0`，而欄區（`.scroller`）有 10px 內邊距，導致搜尋框比欄左緣多出 10px，看起來「貼住側邊欄、凸出一塊」。
  - 現在改為 `left: 10px`，與下方第一欄（欄標題、新增任務列、卡片）左緣嚴格對齊；
  - 仍保留右側 320px 空間給視圖切換/排序控件，窄視窗不會重疊。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.56-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.56-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.56-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.56-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.55 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改搜尋框 10px 左邊距，邏輯與資料結構未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 尺寸實測：搜尋框 `left = 60px`，第一欄 `left = 60px`（視窗 1920 寬），`aligned = true`。
- 不與右側控件重疊：搜尋框右緣 520px，視圖切換控件左緣 1374px，`overlap = false`。
- `vue-tsc`、前端生產建置、`gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：極窄視窗（<900px）下欄寬被壓縮時的觀感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.56)
