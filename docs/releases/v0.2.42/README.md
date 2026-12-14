**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.ja.md)

# Todo Flow v0.2.42

修掉「点安装后窗口变白、未响应、装不上的」的问题：应用不再自己退出，改由安装程序在开始安装时关闭它。

## 问题修复

- **点「安装」后窗口发白、标题栏变成「未响应」**：v0.2.40 让应用在启动安装包后自行 `RequestQuit()`，而这次退出是在响应前端调用的过程中触发的，网页与主进程互相等待，界面就卡成白屏 + 转圈。
  - 现在应用**只负责把安装程序拉起来，然后立刻返回**（不退出、不阻塞），界面保持可响应；
  - 真正的关闭交给安装程序：安装向导走到"开始安装"这一步时执行 `taskkill /F /IM todoflow.exe` 并等待 600ms，再复制文件。所以顺序变成你期望的：**先弹出安装界面 → 安装时后台自动关闭应用 → 继续安装**。
  - 中途取消安装，应用仍然在，不会白关。
- **提示文案同步调整**：确认框改为「将启动安装程序，安装程序会自动关闭当前应用并覆盖安装。继续？」，完成提示改为「正在启动安装程序…」（五语言）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.42-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.42-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.42-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.42-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.41 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改安装流程与文案，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 安装包行为：先启动 `todoflow.exe`（运行中 1 个），再执行 `/S /D=C:\Temp\tf-install-242`，安装器退出码 `0`，`todoflow.exe` 进程数降为 **0**，目标目录写入 `todoflow.exe` + `uninstall.exe`，随后用该目录卸载器清理干净。
- 代码路径核对：`UpdateService.Install` 现在只有「启动安装包 → 返回」，不再调用 `RequestQuit()`，前端 await 可立即返回，不会出现白屏等待。
- 五语言确认框与提示文案已更新，`vue-tsc` 与前端生产构建通过。
- `gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：在应用内真正点一次「检查更新 → 下载 → 安装」的完整交互（需要联网下载 9MB，本机未执行）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.42)
