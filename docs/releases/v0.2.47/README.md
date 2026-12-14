**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.ja.md)

# Todo Flow v0.2.47

「添加任务」输入框支持多行；没有日期的卡片不再在标题下留一条空白。

## 问题修复

- **添加任务时不能换行**：列内「添加任务」原来是单行 `<input>`，文字超出只会左右滚动。现在改成自动增高的多行输入框：
  - 打字超出宽度会**自动换行**，输入框跟着变高（最高约 8 行，再多就在框内纵向滚动）；
  - **Enter 提交**，**Shift + Enter 换行**；
  - 提交后输入框自动清空并恢复单行高度；
  - 多行标题会原样保存，卡片上按换行显示（卡片仍最多显示 6 行，超出以省略号结尾）。
- **没有日期的卡片底下有空白**：卡片底部那一行日期区在没设置日期时用了 `opacity: 0` 占位，所以虽然看不见，却仍然占了高度，看起来像标题下面空了一块。
  - 现在只有在「有日期 / 有优先级 / 有标签 / 有子任务 / 有重复 / 已置顶」时才渲染这一行；
  - 都没有时标题直接占满，不再留空白；
  - 想加日期点开卡片进详情即可设置。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.47-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.47-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.47-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.47-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.46 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改输入交互与卡片布局，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 多行输入：输入框初始 32px，填入 3 行文字后自动增高到 84px，`scrollWidth <= clientWidth`（不再横向滚动）。
- Shift + Enter：不提交，输入框保持打开。
- Enter 提交：生成一张多行标题的卡片，输入框高度恢复为 32px。
- 卡片布局：没有日期/优先级/标签的卡片 `ul.meta` 不再渲染（`hasMeta=false`）；有日期的卡片仍正常显示「12月6日」等。
- 测试产生的临时任务已删除。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：8 行以上超长输入在框内滚动的观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.47)
