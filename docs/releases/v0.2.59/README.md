**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.ja.md)

# Todo Flow v0.2.59

搜索命中改为**高亮命中的那几个字**（浅黄色底），不再给整张卡片描边；搜索栏新增 **« 回到第一条** 按钮。

## 优化改进

- **高亮具体文字**：以前是给整张卡片加主题色描边，看不出到底匹配了哪几个字。现在只把**命中片段**包成浅黄色底的 `<mark>`，上下文保持原样：
  - 卡片标题里的命中词会被标出（多个命中都会标）；
  - 标题里的链接、正文、其它文字都不标注；
  - 深色主题下用更亮的黄 + 深色文字，保证可读。
- **`«` 回到第一条**：搜索栏 `1/12 ‹ ›` 前面新增按钮，翻乱了可以一键回到第一条命中；它和 `‹`/`›` 一样只在有结果时可用。
- 点搜索框以外任何位置仍会**退出高亮状态**（黄底消失），但关键字保留，`«`/`‹`/`›` 仍可继续定位。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.59-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.59-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.59-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.59-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.58 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改搜索高亮的呈现方式并新增按钮，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 文字高亮：搜索「看板」后页面出现 `<mark class="search-mark">看板</mark>`，计算背景色为 `rgba(255, 214, 10, 0.42)`；整卡描边类 `.card.search-hit` 数量为 **0**（已移除）。
- 多命中：搜索「验收」得到 2 条结果，卡片标题里的「验收」被标注。
- 点击退出：点卡片后 `.search-mark` 数量变为 0。
- `«` 按钮：计数 `1/2` → 点「下一个」变 `2/2` → 点「回到第一条」回到 `1/2`。
- `vue-tsc`、前端生产构建、`gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：正文命中的高亮（本次只标卡片标题；正文命中仍只打开详情）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.59)
