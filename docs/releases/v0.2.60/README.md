**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.ja.md)

# Todo Flow v0.2.60

搜索只高亮**当前定位到的那一条**；「回到第一条」挪到翻页按钮最右侧并带上文字。

## 问题修复

- **所有命中项都高亮了，看不出当前在哪**：v0.2.59 把关键词传给了每一张卡片，所以每列里所有含关键词的卡片都是黄的。
  - 现在只给**当前结果所在的那一张卡片**传关键词，其它命中项保持普通样式；
  - 点 `‹` / `›` 或 `«` 切换时，高亮才会跟着跳到新的那一条（实测：搜索「验收」→ 只有 `导入验收 001` 的「验收」变黄；点下一条 → 高亮换到另一个任务的「验收」）。

## 优化改进

- **`« 第一条` 按钮移到最右侧**：顺序变成 `输入框 → 1/2 → ‹ → › → « 第一条`，不再夹在翻页按钮左边。
- **按钮带文字**：不再只有图标；不同语言分别是「第一条 / 第一條 / First / Primero / 最初」，鼠标悬停还有完整提示「回到第一条」。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.60-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.60-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.60-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.60-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.59 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改高亮范围与按钮位置/文案，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 单条高亮：搜索「验收」（2 条结果）后 `.search-mark` 只有 1 个，位于 `8f09b17d…` 卡片；点「下一个」后位置变为 `2b9368b9…` 卡片，仍只有 1 个。
- 按钮位置：搜索栏子元素顺序为 `box → counter → icon(‹) → icon(›) → first-btn`，按钮文案「« 第一条」。
- `vue-tsc`、前端生产构建、`gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：正文命中的文字高亮（仍未实现，正文命中只打开详情）；窄窗口下按钮换行；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.60)
