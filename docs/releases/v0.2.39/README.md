**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.ja.md)

# Todo Flow v0.2.39

这一版集中修「用起来别扭的地方」：Shift+滚轮速度可调、隐藏的列升级后不会再冒出来、托盘「打开设置」有反应了、贴边拖动不再划蓝文字、点列标题又能直接改名，并新增「高频优先」自动排列。

## 问题修复

- **Shift + 滚轮偏慢**：现在由程序接管滚动，倍率可在 设置 → 外观 → 「滚轮横向速度」里调（1～4，默认 2）。实测 `deltaY 50` 默认滚动 100px。
- **删掉的收集箱（Inbox）升级后又出现**：隐藏列原本只存在浏览器 `localStorage`，升级/重装换了 WebView 数据目录就会丢。现在改存后端设置 `board.hiddenColumns`，并自动把旧的 `localStorage` 值迁移过来；实测隐藏后刷新页面依旧隐藏。
- **托盘菜单「打开设置」点了没反应**：托盘/全局快捷键还在跳转 `/settings`，而那个页面在 v0.2.34 已经删掉。现在新增 `app:open-settings` 事件直接弹设置悬浮窗，「手动同步」「检查更新」也分别定位到对应分类；同时保留 `/settings/:section` 路由兜底，任何旧链接都会弹窗并回到原页面。
- **贴边拖动会进入划选模式**：拖动平移时没有禁用文本选择，指针到边缘后继续拖就把标题刷蓝了。现在平移期间 `preventDefault` + `user-select: none` 并清空已有选区，贴边后继续拖不再有任何选中反应。
- **点列标题不能改名了**：v0.2.33 改成指针拖拽后，一按下就进入拖动。现在加了 5px 阈值——按下不动直接松手 = 单击标题进入重命名，移动超过 5px 才开始拖动。
- **列标题旁的数字被当成"序号"**：那其实是该列的任务数。现在改成独立的小胶囊样式（灰色底、圆角、与标题留 6px 间距），不再和标题黏在一起误读；不需要它可在 设置 → 外观 → 「显示任务数」关掉。

## 新增功能

- **高频优先自动排序**：设置 → 外观 → 「高频优先自动排序」。开启后按每一列的使用次数排序——最常用的排最左、第二常用的排第二，最不常用的在最后；次数相同时保持你手动拖出来的顺序。
  - 使用次数在「新建任务、勾选完成、打开详情」时累计，保存在本机；
  - 关闭开关立即恢复手动顺序，手动拖动仍然有效。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.39-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.39-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.39-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.39-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.38 及更早版本升级：直接覆盖安装，数据不受影响。
- 隐藏列会从旧 `localStorage` 自动迁移一次，之后以数据库设置为准（多端同步）。
- 新增设置项：`appearance.wheelSpeed`（默认 2）、`appearance.autoSortByUsage`（默认关闭）、`board.hiddenColumns`（默认空）。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 滚轮：`shiftKey` 的 `wheel` 事件 `deltaY=20` → `scrollLeft` 增加 40；`deltaY=50` → 增加 100（倍率 2），且 `defaultPrevented=true`（不再叠加浏览器默认滚动）。
- 隐藏列：新建临时清单 → 「隐藏本列」→ 刷新页面后仍隐藏、出现「恢复列」按钮，`localStorage` 旧键为空；随后恢复并删除该临时清单。
- 旧设置入口：`#/settings/update` → 弹出设置悬浮窗且定位到「软件更新」，随后回到 `#/`。
- 点标题改名：`pointerdown` + 原地 `pointerup` → 出现 `.rename-input`，无浮起列；移动 50px 后 → 出现浮起列（拖拽）。
- 平移不选区：拖动中 `body.user-select = none`，松手后恢复且 `getSelection()` 为空。
- 高频排序：构造使用计数后开启开关，列顺序变为按次数降序（9 → 3 → 2 → 0）；关闭并清空统计后恢复 `[Inbox, 项目看板4978, 导入清单, 导入日历]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实托盘图标的点击（事件与路由两条路径都已覆盖，但未在真实托盘上手动点一次）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.39)
