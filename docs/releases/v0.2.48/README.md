**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.ja.md)

# Todo Flow v0.2.48

列表模式不再被限制在 900px 宽，任务列表铺满整个窗口。

## 问题修复

- **列表模式下右侧半屏空白**：`TaskRows` 的容器写死了 `max-width: 900px`，所以窗口再宽列表也只占左边一条，右边全是空白，滚动条还卡在 900px 的位置。
  - 现在改为 `width: 100%`，列表随窗口铺满；
  - 日期、优先级等右侧信息贴到窗口右边缘，滚动条也在最右侧，符合直觉。
- 看板模式不受影响（它本来就是横向排列的列）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.48-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.48-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.48-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.48-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.47 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改列表容器的宽度，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 列表模式实测：`.rows` 宽度 1486px，与 `.view-body` 宽度一致（改前被限制在 900px）。
- 截图确认列表铺满、日期靠右、滚动条在最右侧。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：超宽屏（2K/4K）下列表行过长是否影响阅读；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.48)
