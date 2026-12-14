**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.ja.md)

# Todo Flow v0.2.49

搜索框挪到顶部标题栏中间，不再把看板往下挤；尺寸也放大成正常的搜索框。

## 优化改进

- **位置**：搜索框从看板内部移到标题栏（`待办` 与右上角视图/排序控件之间的空白区），用绝对定位居中，**不参与标题栏高度计算**，所以看板和列的位置与没有搜索框时完全一样（标题栏 44px、列顶部 92px 均与改动前一致）。
- **尺寸与样式**：
  - 宽度 `clamp(220px, 30vw, 460px)`、高度 38px（原来 260×30）；
  - 圆角 12px、浅阴影，图标随聚焦变成主题色，聚焦时有一圈柔和光晕；
  - 输入字号 13px，计数用等宽数字 `1/12` 对齐不跳动；
  - 上一条/下一条按钮加大到 28×28，更好点。
- **模式联动**：只在看板模式出现；切到列表模式会自动收起，再切回来自动出现（不会重复渲染）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.49-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.49-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.49-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.49-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.48 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改搜索框的位置与样式，搜索逻辑、任务数据、同步协议均未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 布局实测：标题栏高度 44px、`.scroller` 顶部 88px、首列顶部 92px —— 与 v0.2.47（没有搜索框时）完全一致，说明不再挤压看板。
- 搜索框实测 460×38px，位于 `#board-search-slot` 内（标题栏中间）。
- 模式往返：列表模式 `.board-search` 数量 0，切回看板为 1，且位于 slot 内（未重复渲染）。
- 搜索功能回归：搜「看板列任务」→ 计数 `1/1`、卡片高亮。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：窗口很窄（<900px）时搜索框与右侧控件的避让观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.49)
