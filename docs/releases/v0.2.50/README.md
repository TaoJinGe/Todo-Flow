**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.ja.md)

# Todo Flow v0.2.50

修掉「添加分组」输入框点了没反应；搜索改成回车才搜，切换结果时上一条的列会复位到顶部，并且命中卡片有醒目的高亮。

## 问题修复

- **最后一列「添加分组」点不进去、打不了字**：看板的空白区拖动逻辑把「任何不在列里的元素」都当成空白画布，于是按在输入框上也会 `preventDefault()` 进入拖动，焦点永远进不到输入框。
  - 现在交互元素（input / textarea / select / button / a / 添加列区域 / 搜索框 / 列菜单）一律不算空白区，点击正常聚焦；
  - 空白处按住左右拖动看板的行为保持不变。

## 搜索体验改进

- **回车才搜索**：打字过程中不再实时跳转（之前每输入一个字就重新搜索并滚动一次，画面来回跳）。现在输入完按 **Enter** 才提交并跳到第一个结果；清空输入框立刻退出搜索状态。
- **上一条列复位**：切换到下一条结果时，**上一条所在的列会自动滚回顶部**，不会停在你上次看的位置。
- **命中高亮**：不再是"滚过去就没了"。命中的卡片会：
  - 保留 **3px 主题色描边 + 6px 光晕 + 淡味背景**，并且**一直保持**到你切下一条或清空搜索；
  - 首次命中还有一次 0.7s 的轻微缩放/光晕脉冲，眼睛能立刻抓到是哪一张。
- `Enter` 提交、`‹ ›` 上/下一条、`Esc` 清空；按住 Shift 点 Enter 不再有特殊行为（统一为提交）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.50-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.50-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.50-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.50-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.49 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改交互与样式，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 添加分组：点「添加分组」→ `.group-input` 获得焦点（`document.activeElement` 命中）、可输入中文「测试分组」、Esc 取消后输入框消失且未创建分组。
- 搜索时机：输入「看板」后计数保持 `0/0`、无高亮；按 Enter 后变为 `1/1` 且卡片带高亮。
- 高亮持续：数秒后 `.card.search-hit` 仍在（不再 1.6s 后消失）。
- 列复位：搜索「验收」（2 条命中，跨两列）后点下一条，捕获到上一条所在 `.col-body` 执行 `scrollTo({ top: 0 })`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实鼠标连续点「下一条」时的滚动观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.50)
