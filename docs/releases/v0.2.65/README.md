**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.ja.md)

# Todo Flow v0.2.65

静默启动现在对所有冷启动生效；「打开主窗口时的窗口状态」改为按快捷键或点击托盘图标呼出时生效（未开启静默启动时也用于启动）。

## 行为调整

- **静默启动对每次冷启动生效**：只要在 设置 → 通用 / 启动方式 勾选「启动时静默启动」，无论双击 exe、开始菜单还是开机自启，只要软件当前没运行，启动后都只在右下角显示托盘图标：不弹主窗口，也不在任务栏出现按钮。
  - 不再要求先开启「开机自动启动」。只勾静默启动时，手动打开软件也会隐藏到托盘；两者都勾时，开机也会静默进托盘。
  - 软件已经在运行时，再次双击 exe 仍会唤出已有主窗口（单实例行为）。
- **「打开主窗口时的窗口状态」控制呼出样式**：按快捷键（默认 `Ctrl+Shift+Space`）和在右下角点击托盘图标走同一条路径、效果完全一致；设置项同时决定未开启静默启动时的启动样式：
  - 普通窗口：窗口化（即使上次关闭时是最大化也恢复为普通窗口）；
  - 最大化窗口：每次打开都最大化；
  - 恢复上次关闭时的样式：按上次关闭时的状态恢复（例如最大化）；
  - 仅在系统托盘运行 / 最小化窗口：作为启动形态保留，从托盘或快捷键呼出时按上次窗口状态处理。
- **关闭到托盘前会记录状态**：隐藏窗口前先保存 `window-state.json`，所以「恢复上次关闭时的样式」拿到的是真正关闭时的最大化/普通窗口状态。
- **无需重启生效**：`launch.mode` 不再标记“需重启”，改完后下一次打开主窗口即按新样式显示。
- 任务数据、数据库结构与同步协议未变。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.65-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.65-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.65-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.65-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.64 及更早版本升级：沿用原安装目录，数据不受影响。
- 如果之前只勾了静默启动、没勾开机自动启动：本版本开始手动打开软件也会隐藏到托盘；按快捷键或点托盘图标即可呼出。
- 已安装机器若之前写入过不带 `--silent` 的启动项，启动一次或切换一次开关后会自动修正为带 `--silent`。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 静默启动（手动冷启动、无 `--silent`）：设置 `general.startupSilent=true`、`launch.mode=normal`，直接运行 `todoflow.exe`，`MainWindowHandle=0`、`IsWindowVisible=false`；`runtime-status.json` 记录 `launchMode: "tray"`、`silentArg: false`、`trayReady: true`。
- 呼出样式（用单实例二次启动触发 `ShowWindow`，与托盘点击/快捷键共用 `ToggleWindow → ShowWindow`）：`normal` → 可见但未最大化；`maximized` → 可见且最大化；`last` 且状态文件 `maximised:true` → 可见且最大化；`last` 且 `maximised:false` → 可见但未最大化。
- 关闭到托盘再呼出：向窗口发送 `WM_CLOSE` 后 `IsWindowVisible=false`，`window-state.json` 保存为 `maximised:true`；再次启动触发单实例唤出后 `IsWindowVisible=true`、`IsZoomed=true`。
- 关闭静默启动时：直接运行 `todoflow.exe` 可见窗口；`normal` → 未最大化，`maximized` → 最大化，`last`（保存为最大化）→ 最大化。
- 界面文案（CDP 实测）：启动方式页出现「打开主窗口时的窗口状态」「选择按快捷键或点击托盘图标打开主窗口时的显示方式；静默启动时也按此样式打开」「恢复上次关闭时的样式」「启动时静默启动」；通用页也出现更新后的静默启动说明。
- 新增 `app/platform/window_start_test.go` 覆盖：隐藏启动不套用最大化 StartState、`startupSilent`/`last` 优先级、普通窗口忽略上次最大化、`last` 恢复上次最大化/普通状态、`hiddenStart` 判定。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实重启电脑（登录触发注册表启动项）的端到端验证；本次自动化未实际点击物理托盘图标或注入全局快捷键（已通过共用的 `ShowWindow` 路径和单实例唤出验证）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.65)
