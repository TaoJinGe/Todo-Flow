[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.ja.md)

# Todo Flow v0.2.54

安裝程式預設安裝到 **D 槽**（`D:\Program Files (x86)\Todo Flow`）；沒有 D 槽（或 D 槽是光碟機/無介質）時自動回到 C 槽原本的目錄。

## 優化改進

- **預設安裝目錄改為 D 槽**：首次安裝時，如果偵測到 **D 槽是可用的固定磁碟**，預設目錄為 `D:\Program Files (x86)\Todo Flow`。
- **智慧回退**：沒有 D 槽、D 槽是光碟機或未插入介質時，自動回退到 `C:\Program Files (x86)\Todo Flow`，不會因為磁碟機代號不存在而安裝失敗。
- **判斷方式**：用 `GetDriveTypeW("D:\\")` 判斷磁碟機類型（`3` = 固定磁碟才採用），比「根目錄有沒有檔案」更準，空的 D 槽也能辨識。
- **仍可自選**：安裝精靈第二頁可以直接點「瀏覽」選到 C 槽或任意目錄。
- **升級沿用舊路徑**：已安裝過的機器會從登錄檔 `InstallLocation` 讀取上次目錄，不會被強制搬到 D 槽。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.54-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.54-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.54-windows-amd64-setup.exe`，UAC 提示選「是」。
2. 安裝目錄頁預設顯示 `D:\Program Files (x86)\Todo Flow`（有 D 槽時）或 `C:\Program Files (x86)\Todo Flow`（無 D 槽時）。
3. 想裝到別處點右側「瀏覽」選擇即可。
4. 靜默安裝：`todoflow-0.2.54-windows-amd64-setup.exe /S`（會用預設目錄）。

## 更新說明

- 從 v0.2.53 或更早版本：沿用上次安裝目錄，資料不受影響。
- 只改安裝目錄預設值，應用本體、資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 無 D 槽回退：本機 D 槽為空光碟機（`GetDriveType` = 5），靜默安裝後登錄檔 `InstallLocation = C:\Program Files (x86)\Todo Flow`，檔案寫入成功。
- D 槽分支：把判定磁碟機代號暫時改為 C 槽、目標改為 `C:\Temp\tfD\Todo Flow` 後重新打包並靜默安裝，登錄檔記錄該路徑且 `todoflow.exe` 存在 —— 證明「固定磁碟 → 自訂目錄」分支可執行。
  （本機沒有真實固定 D 槽，因此 D 槽本身未被真機驗證。）
- 兩次測試安裝均已用自帶卸載器靜默卸載，臨時目錄與臨時腳本已刪除。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實雙硬碟（C + D）機器上的預設路徑；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.54)
