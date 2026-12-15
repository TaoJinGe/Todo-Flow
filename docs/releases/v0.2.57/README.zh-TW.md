[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.ja.md)

# Todo Flow v0.2.57

點欄與欄之間的縫隙不再讓整欄跳位：捲軸換成自繪滑塊，只有滑塊本身可拖，縫隙區域可以正常左右拖看板。

## 問題修復

- **點空白縫隙時整欄突然捲動**：欄內用的是**原生捲軸**。原生捲軸即使把滑塊設成透明，它的**軌道仍然接收點擊**——你點在欄右側那條縫上，瀏覽器就按「點擊軌道翻頁」把整欄捲了，同時把左右拖曳搶走。
  - 現在關掉原生捲軸（`scrollbar-width: none` + `::-webkit-scrollbar { display: none }`），換成**自繪滑塊**；
  - 自繪捲軸容器 `pointer-events: none`，**只有滑塊（6px 寬）本身能收事件**，所以點在縫隙/軌道區域時事件直接穿到看板，正常進入左右拖曳；
  - 滑塊照舊：滑鼠移到欄上或捲動時出現，按住滑塊可拖動。
- 順帶解決了「欄內容寬度因預留捲軸槽位而抖動」的問題（去掉 `scrollbar-gutter: stable`）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.57-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.57-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.57-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.57-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.56 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改欄內捲軸實作與事件穿透，任務資料與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 原生捲軸已關閉：`.col-body` 計算樣式 `scrollbar-width: none`。
- 自繪滑塊：給一欄塞入超高內容後 `.col-scrollbar` 出現、滑塊高 257px（按比例）。
- 縫隙點擊：在欄與欄之間的縫隙派發 `pointerdown`，命中 `.scroller`，進入看板拖曳（`tf-panning`），該欄 `scrollTop` **保持不變**。
- 滑塊拖動：按住滑塊向下移動 120px，欄 `scrollTop` 變為 314，拖動結束後滑塊仍在。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實滑鼠在超長列表連續拖動的跟手感、觸控板捲動；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.57)
