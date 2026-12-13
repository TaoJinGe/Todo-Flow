**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.ja.md)

# Todo Flow v0.2.40

修掉「点安装后软件没关、安装包装不上」的问题：现在应用内安装会先退出应用，安装包自己也会关掉残留进程。

## 问题修复

- **应用内安装时装不上**：确认框说「安装将关闭当前程序」，但代码只是启动了安装包，**从来没有真正退出应用**，`todoflow.exe` 一直被占用，安装程序无法覆盖文件。
  - 现在 `UpdateService.Install` 启动安装包后会调用 `RequestQuit()`，让应用正常退出（会先触发 `app:before-quit` 保存未落盘的正文）；
  - 安装包启动时也脱离应用进程，不会被一起终止。
- **安装界面没有关闭软件的入口**：安装包现在在写入文件之前会**自动结束仍在运行的 todoflow.exe**（`taskkill /F /IM todoflow.exe`，静默、失败忽略），随后等待 600ms 再复制文件。所以即使是手动双击安装包、应用还开着，也能顺利覆盖安装。
- **提示文案更准确**：安装后的提示从「已启动安装程序」改为「正在关闭应用并启动安装程序…」（五语言同步）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.40-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.40-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.40-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.40-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.39 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改了安装流程与文案，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 安装包关闭残留实例：先启动 `todoflow.exe`（运行中 1 个），用 `/S /D=C:\Temp\tf-install-test` 静默安装 → 安装器退出码 `0`，`todoflow.exe` 进程数变为 **0**，目标目录写入 `todoflow.exe` 与 `uninstall.exe`；随后用该目录的卸载器清理干净。
- 安装器启动：`update.LaunchInstaller` 单元验证可脱离当前进程拉起子进程（用 notepad 验证后已结束进程）；`Install` 在其后调用 `RequestQuit()`。
- 五语言提示文案已同步更新，`vue-tsc` 与前端生产构建通过。
- `gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实从「软件更新 → 下载 → 安装」走一遍完整链路（需要联网下载 9MB 安装包，本机未执行）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.40)
