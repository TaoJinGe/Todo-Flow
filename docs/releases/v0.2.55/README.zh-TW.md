[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.ja.md)

# Todo Flow v0.2.55

下載更新時右側堆一長串「下載中 0%/25%/50%…」提示——已移除，進度只在更新面板裡看。

## 優化改進

- **不再為每 25% 彈一條提示**：更新下載過程中，右下角只會在**開始時**有一條提示、**完成時**有一條提示；中間進度只在「設定 → 軟體更新」面板的進度條裡顯示。
- 之前是啟動時的全局事件監聽裡給每個 `percent % 25 === 0` 都彈 toast，一次下載會疊出 5~6 條，還會擋住看板。
- 提醒列表仍可逐條關閉，行為未變。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.55-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.55-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.55-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄預設 `D:\Program Files (x86)\Todo Flow`（無 D 槽時回退 C 槽）。
3. 想換位置點「瀏覽」。
4. 靜默安裝：`todoflow-0.2.55-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.54 或更早版本：沿用原安裝目錄，資料不受影響。
- 只改提示頻率，下載邏輯、面板進度、安裝流程均未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 程式碼檢索：`frontend/src` 中已無任何按進度彈 toast 的邏輯（原本 `useAppBootstrap.ts` 裡 `percent % 25 === 0` 那段已刪除），僅 `SettingsUpdate.vue` 更新面板進度條與「下載完成」單條提示保留。
- `vue-tsc`、前端生產建置、`gofmt`、`go vet`、`go test ./app/...`、67 個 vitest 用例全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實聯網下載 9MB 安裝包時的提示表現（本機沒有跑完整下載）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.55)
