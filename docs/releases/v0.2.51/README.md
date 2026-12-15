**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.ja.md)

# Todo Flow v0.2.51

三处体验问题：静默启动更好找、设置搜索会定位并高亮那一条、看板搜索框靠左且光标不再压在占位文字上。

## 优化改进

- **「开机时静默启动」现在更好找**：除了 设置 → 启动方式，**设置 → 常规** 的「开机自动启动」下面也放了这个开关（同一个设置项，两边都能开）；文字说明也标明“需先开启开机自动启动”。
- **设置搜索会真正定位**：在过去，搜索只切换分类，仍要找那一行。现在：
  - 搜「静默」→ 结果里出现「开机时静默启动（常规）」；
  - 点击后自动切到对应分类、**把那一行滚到可视区域中间**，并给它 **2px 主题色描边 + 淡色底 + 0.6s 脉冲**；
  - 高亮**点任意位置立刻取消**，5 秒后也会自动消失，不会一直挂着。
- **看板搜索框改到最左侧**：贴着标题行左内边距，不再居中；右侧给视图/排序控件留 320px 空间，窄窗口也不会重叠。
- **光标与占位文字不再重叠**：
  - 输入框字号 13px → **14px**、行高 22px，光标更大更清楚；
  - 光标用主题色（`caret-color`），并和左侧图标留出 2px 间距；
  - **聚焦后自动隐藏占位提示**（`::placeholder` 变透明），所以光标直接落在空白输入区，不再和灰字叠在一起。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.51-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.51-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.51-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.51-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.50 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改设置项位置、搜索定位与样式，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 静默启动入口：常规页设置行实测包含 `general.startupSilent`，文案「开机时静默启动 …（需先开启「开机自动启动」）」。
- 设置搜索：搜「静默」结果项为「开机时静默启动（常规）」；点击后 `navActive=常规`、`general.startupSilent` 行带 `setting-flash` 且 `inView=true`（已滚到可视区）。
- 高亮取消：点其它位置后 `setting-flash` 数量为 0。
- 看板搜索框：实测左边缘 50px（窗口宽 1536px，改前居中约 900px+）。
- 光标/占位：聚焦后输入框 `document.activeElement` 命中、占位文字隐藏（截图确认为空输入框 + 主题色光标）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：不同 DPI 缩放下光标粗细观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.51)
