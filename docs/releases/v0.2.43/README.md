**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.ja.md)

# Todo Flow v0.2.43

按住 Shift 滚轮横滚时，多列滚动条会同时亮着且迟迟不消；现在它们不会再被点亮。

## 问题修复

- **Shift + 滚轮时多列滚动条一起出现、消失很慢**：列的竖排滚动条在「鼠标悬停」或「这一列刚滚过」时显示，而"刚滚过"是靠 `wheel` 事件记 900ms 的。Shift + 滚轮本来是**横向滚动整个看板**，但滚轮事件仍会落到指针下面的那一列，于是鼠标扫过的每一列都被标记成"滚动中"，各挂一个 900ms 定时器 → 看起来好几列的滚动条同时亮着、过一会儿才消失。不按 Shift 时鼠标只是划过，悬停样式随指针离开立刻消失，所以看起来很快。
  - 现在列内忽略带 `shiftKey` 的滚轮事件，Shift + 滚轮只横滚看板，不再点亮任何列的滚动条；
  - 普通滚轮的提示时长从 900ms 缩短到 **500ms**，滚完很快就淡出。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.43-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.43-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.43-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.43-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.42 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改看板列的滚动提示逻辑，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- Shift + 滚轮：对列体派发 `shiftKey: true` 的 `wheel` 事件后，该列**没有** `scrolling` 类（滚动条不点亮）。
- 普通滚轮：派发普通 `wheel` 后该列出现 `scrolling`，600ms 后自动移除。
- 悬停提示不变：鼠标停在列上仍会显示滚动条，移开即消失。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实鼠标 + Shift 连续横扫多列的手感（逻辑用合成事件覆盖）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.43)
