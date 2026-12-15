**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.ja.md)

# Todo Flow v0.2.53

修掉「点安装什么都没发生」的根本原因：安装包需要管理员权限，旧的启动方式直接失败；现在会正常弹出安装界面。同时去掉了多余的二次确认，并说明/清理安装包位置。

## 问题修复

- **点「安装」后安装界面不出现**：安装包（NSIS）清单要求提升权限才能写入 Program Files，而旧代码用普通 `CreateProcess` 启动，系统直接拒绝并返回 `ERROR_ELEVATION_REQUIRED (740)`——界面自然不出现。
  - 现在改用 `ShellExecute` + `runas` 启动，系统会弹 **UAC**，确认后安装向导正常出现；
  - 实测启动后子进程窗口标题为「Todo Flow 安装」、句柄有效（可见）。
- **去掉二次确认弹窗**：点「安装」直接拉起安装程序，不再先弹「将启动安装程序…继续？」。安装过程中向导会自己 `taskkill` 掉当前应用再覆盖安装，不需要应用提前退出。

## 安装包位置与清理

- **明确告诉你文件在哪**：更新面板会显示完整路径，并新增 **「打开所在文件夹」** 按钮。
  - 默认位置：`%LOCALAPPDATA%\TodoFlow\updates\todoflow-0.2.53-windows-amd64-setup.exe`
  - 之所以不放系统「下载」文件夹：安装包需要校验来源与 SHA-256，放在应用数据目录才能保证只从可信路径启动。
- **自动清理**：应用每次启动时会删除 `updates` 目录里遗留的安装包（安装完成后不再残留）。所以安装完新版本，旧安装包会被自动删掉。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.53-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.53-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.53-windows-amd64-setup.exe`。
2. UAC 提示时选择「是」（需要管理员权限写入 Program Files）。
3. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
4. 静默安装：`todoflow-0.2.53-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.52 及更早版本升级：直接覆盖安装，数据不受影响。
- 应用内更新同样会触发 UAC（因为要写入 Program Files），这是系统要求，不是缺陷。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 启动安装包：`LaunchInstaller` 通过 `ShellExecute("runas")` 调用，实测进程存在且 `MainWindowTitle = "Todo Flow 安装"`、`MainWindowHandle` 非零（窗口可见）。
- 失败路径：未提升权限的普通 `CreateProcess` 曾返回 `ERROR_ELEVATION_REQUIRED`，现已被 runas 取代。
- 清理逻辑：`CleanInstallers(dataDir)` 在 `NewUpdateService` 启动时删除 `updates` 目录内 `.exe/.msi`。
- UI：更新面板显示完整安装包路径 + 「打开所在文件夹」按钮；点「安装」不再弹确认框。
- 构建：`gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实 UAC 确认后完整走完安装向导并重启应用的全链路（本机测试只验证到窗口出现）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.53)
