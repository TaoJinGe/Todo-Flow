**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.ja.md)

# Todo Flow v0.2.58

搜索框再往右挪 8px，左边缘与列的**卡片 / 添加任务条**严格对齐，不再凸出。

## 问题修复

- **搜索框仍比列内容靠左约 8px**：上一版对齐的是"列的盒子左缘"（`.column`），但列内部还有 8px 内边距（`col-head` 4px + `col-body` 8px 组合），所以卡片、"添加任务"条、列标题文字实际都从更靠右的位置开始。
  - 偏移量由 `left: 10px` 改为 `left: 18px`；
  - 实测搜索框左缘 = 卡片左缘 = 添加任务条左缘 = **68px**（窗口 1920 宽）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.58-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.58-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.58-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.58-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.57 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改搜索框 8px 偏移，逻辑与数据结构未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 位置实测：搜索框 68px、卡片 68px、添加任务条 68px，`aligned = true`。
- `vue-tsc`、前端生产构建、`gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：不同列宽/字号设置下的观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.58)
