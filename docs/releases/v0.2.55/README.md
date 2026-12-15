**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.ja.md)

# Todo Flow v0.2.55

下载更新时右侧堆一长串「下载中 0%/25%/50%…」提示——已去掉，进度只在更新面板里看。

## 优化改进

- **不再为每 25% 弹一条提示**：更新下载过程中，右下角只会在**开始时**有一条提示、**完成时**有一条提示；中间进度只在「设置 → 软件更新」面板的进度条里显示。
- 之前是启动时的全局事件监听里给每个 `percent % 25 === 0` 都弹 toast，一次下载会叠出 5~6 条，还会挡住看板。
- 提醒列表仍可逐条关闭，行为未变。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.55-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.55-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.55-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘时回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.55-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.54 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改提示频率，下载逻辑、面板进度、安装流程均未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 代码检索：`frontend/src` 中已无任何按进度弹 toast 的逻辑（原来 `useAppBootstrap.ts` 里 `percent % 25 === 0` 的那段已删除），仅 `SettingsUpdate.vue` 更新面板进度条与「下载完成」单条提示保留。
- `vue-tsc`、前端生产构建、`gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实联网下载 9MB 安装包时的提示表现（本机没有跑完整下载）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.55)
