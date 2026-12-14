**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.ja.md)

# Todo Flow v0.2.44

看板卡片标题最多显示 6 行，超出的部分截断并加省略号；要看全文点开任务详情即可。

## 优化改进

- **长标题不再把卡片撑得很高**：卡片标题改为最多 **6 行**（`-webkit-line-clamp: 6`），超出部分以「…」结尾，卡片高度稳定、列里能一屏看到更多任务。
- **完整内容仍可查看**：点卡片打开右侧详情即可看到完整标题并编辑；列表视图、详情面板、搜索结果不受影响（这些地方本来就该完整显示）。
- 与字号设置兼容：6 行是按行数限制而不是固定高度，所以调大字号后仍然是 6 行。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.44-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.44-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.44-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.44-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.43 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改卡片标题的显示高度，任务数据结构与同步协议未变；标题文本本身没有被截断或修改。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 注入超长标题实测：卡片标题渲染为 **6 行**（字号 14px 时 113px 高 / 行高 18.9px），`scrollHeight 378 > clientHeight 113` 说明内容被截断，结尾显示省略号。
- 临时测试任务已删除，看板恢复原有 3 张卡片。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：极大字号（20px）下 6 行占满整列时的观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.44)
