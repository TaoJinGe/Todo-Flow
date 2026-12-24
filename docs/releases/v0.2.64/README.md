**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.ja.md)

# Todo Flow v0.2.64

修掉「勾了静默启动，开机还是弹出主窗口、还占着任务栏」的问题。开启静默启动后，开机只留右下角托盘图标，主窗口不显示、任务栏也没有按钮。

## 问题修复

- **静默启动还是会弹窗**：如果你的窗口在关闭前处于最大化状态（`window-state.json` 里 `maximised: true`），启动时按「记住上次状态」会请求 Wails 以最大化状态创建窗口。Wails 恢复最大化会调用 `ShowWindow(SW_MAXIMIZE)`，这一步会把本来 `Hidden` 的窗口直接显示出来，并让它在任务栏出现按钮。
  - 现在只要本次启动最终隐藏（`--silent` 或 `launch.mode=tray`），就**不再套用最大化/最小化启动状态**；
  - 你上次的最大化状态不会丢：首次点托盘（或按快捷键）打开主窗口时再恢复最大化；
  - 窗口还没真正显示过之前，不会用隐藏窗口的临时尺寸/位置去覆盖 `window-state.json`，避免静默启动后直接退出时把上次状态冲掉。
- 托盘图标、右键菜单、全局快捷键照旧可用。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.64-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.64-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.64-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.64-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.63 及更早版本升级：沿用原安装目录，数据不受影响。
- 想让开机只进托盘：需要同时开启 设置 → 通用/启动方式 里的「开机自动启动」和「开机时静默启动」。若只勾了静默启动、没开开机自启，注册表里不会写入启动项，开机也不会自动运行。
- 已安装机器若之前写入过不带 `--silent` 的启动项，启动一次或切换一次这两个开关后会自动修正为带 `--silent`。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 复现条件：`window-state.json` 为 `maximised: true`、`window.restoreLastState=true`、`launch.mode=normal`，启动参数 `--silent`。
- 修复前：窗口在启动约 0.4s 后被显示（`IsWindowVisible=true`，任务栏出现按钮）。
- 修复后：`--silent` 启动后 `MainWindowHandle=0`、`IsWindowVisible=false`；`runtime-status.json` 显示 `launchMode: "tray"`、`silentArg: true`、`trayReady: true`。
- 首次唤出：再启动一次触发单实例唤出后，窗口 `IsWindowVisible=true` 且 `IsZoomed=true`（上次最大化已恢复），`window-state.json` 保持 `maximised: true`。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实重启电脑（登录触发注册表启动项）的端到端验证；不同多显示器/DPI 缩放组合；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.64)
