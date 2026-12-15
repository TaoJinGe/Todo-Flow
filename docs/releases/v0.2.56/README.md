**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.ja.md)

# Todo Flow v0.2.56

看板左上角搜索框的左边缘与下方第一列对齐，不再紧贴侧边栏。

## 问题修复

- **搜索框比列更靠左、凸了出来**：搜索框所在容器原本 `left: 0`，而列区（`.scroller`）有 10px 内边距，导致搜索框比列左缘多出 10px，看起来"贴住侧边栏、凸出去一块"。
  - 现在改为 `left: 10px`，与下方第一列（列标题、添加任务条、卡片）左缘严格对齐；
  - 仍然保留右侧 320px 空间给视图切换/排序控件，窄窗口不会重叠。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.56-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.56-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.56-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.56-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.55 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改搜索框 10px 左边距，逻辑与数据结构未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 尺寸实测：搜索框 `left = 60px`，第一列 `left = 60px`（窗口 1920 宽），`aligned = true`。
- 不与右侧控件重叠：搜索框右边缘 520px，视图切换控件左边缘 1374px，`overlap = false`。
- `vue-tsc`、前端生产构建、`gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：极窄窗口（<900px）下列宽被压缩时的观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.56)
