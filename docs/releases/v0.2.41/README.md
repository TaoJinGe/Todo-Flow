**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.ja.md)

# Todo Flow v0.2.41

新增「开机静默启动」开关；修掉重命名输入框点空白不退出、以及每次启动都冒出 `Inbox 0` 这一列的问题。

## 新增功能

- **开机时静默启动**：设置 → 启动方式 → 「开机时静默启动」。开启后，写入注册表启动项的命令会带 `--silent` 参数，开机登录时**只出现托盘图标，不弹出主窗口**；点托盘或快捷键才显示界面。
  - 依赖「开机自动启动」（常设 → 开机自动启动），两者都在设置里可随时开关；
  - 关闭后启动项恢复为不带参数，开机照常弹窗。

## 问题修复

- **点重命名后点空白区域不退出编辑**：输入框四周一直有高亮框。原因是点击看板空白会 `preventDefault` 阻止焦点转移，`blur` 不触发；同时父级收起状态时列内也没同步关闭输入框。现在两处都补上：任意 `pointerdown` 落在输入框外即提交并收起，父级状态变化也会同步关掉输入框。
- **每次启动都出现 `Inbox 0` 一列**：收集箱是内置清单（新建任务没有指定清单时的归属），不能在数据库里真正删除。现在**收集箱里没有任务时不显示这一列**；一旦你往里面加了任务，它会自动出现（并自动取消隐藏），保证任务不会"藏起来"。你也可以随时右键「隐藏本列」。
- **诊断信息**：`runtime-status.json` 新增 `launchMode` 与 `silentArg` 两个字段，便于排查启动行为。

## 关于「高频优先排序」的说明

这个功能在 v0.2.39 已经做了，**可以在 设置 → 外观 → 「高频优先自动排序」手动开关**（默认关闭）。原理：

1. **计数**：你在某一列里「新建任务 / 勾选完成 / 打开任务详情」时，该列的使用次数 +1，计数存在本机（`localStorage["tf.listUsage"]`），不上传。
2. **排序**：开关打开后，看板按使用次数从多到少排列 —— 最常用的列在最左，第二常用在其右，最少用的在最后；**次数相同则保持你手动拖出来的顺序**，不会乱跳。
3. **与手动拖动的关系**：开关打开时手动拖动仍然生效，但下次使用次数变化会重新排序；想要完全手动控制，把这个开关关掉即可。
4. 计数清零：目前没有单独的"重置统计"按钮，需要的话我可以加。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.41-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.41-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.41-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.41-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.40 及更早版本升级：直接覆盖安装，数据不受影响。
- 新增设置项 `general.startupSilent`（默认关闭）；开机启动项从 Wails 默认实现改为自写注册表项 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo Flow`，以便携带 `--silent`。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 静默启动：开启「开机自动启动」+「开机时静默启动」后，注册表值为 `"...\todoflow.exe" --silent`；以 `--silent` 启动，`runtime-status.json` 记录 `launchMode: "tray"`、`silentArg: true`，页面 `document.visibilityState = "hidden"`（窗口未显示）。测试后已把两个开关关回默认并确认注册表项被删除。
- 重命名：点列标题进入输入框（`document.activeElement` 为 `.rename-input`），再点看板空白处，`.rename-input` 消失。
- 收集箱：空收集箱时看板不再出现 `inbox` 列；往收集箱加任务会自动取消隐藏。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实重启电脑验证开机静默启动；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.41)
