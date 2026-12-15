**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.ja.md)

# Todo Flow v0.2.52

搜索加了「按回车搜索」提示、点任意位置取消高亮；并且同一时间只允许一列停在滚动位置——滚过或操作另一列时，之前那列自动回到顶部。

## 优化改进

- **打字后有明确反馈**：输入框右侧出现 **「按回车搜索」** 小胶囊（主题色系），回车后立即消失并显示 `当前/总数`。不会再有"输入了没反应"的困惑。
- **点任意位置取消高亮**：搜索命中后卡片保持高亮，**点软件里搜索框以外的任何位置高亮立刻取消**（点搜索框内部不取消，方便继续上下切换）；关键字仍保留，`‹ ›` 可以继续找。
- **切换到下一条时上一条彻底复位**：上一条所在列（**包括同列**的情况）先滚回顶部，再取消上一条高亮，然后定位并高亮新的一条。
- **看板全局「单列滚动」规则**：
  - 只要某一列被滚动过，**滚动任何另一列**，之前那列立刻回到顶部；
  - 在另一列里**点击/编辑/加任务/勾任务**同样会让之前那列回顶部；
  - **新增分组**、点看板空白也按同样规则处理；
  - 搜索结果自动滚动完全走同一套规则，不会出现"左边那列还停在下面"的情况。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.52-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.52-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.52-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.52-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.51 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改搜索反馈与列滚动行为，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 回车提示：输入「不会命中」后出现「按回车搜索」胶囊；按 Enter 后胶囊消失、显示计数（示例 `1/1`）。
- 取消高亮：命中后 `search-hit` 数量为 1；点其它位置后变为 0。
- 跨列复位（滚轮）：A 列滚到 300 → 滚动 B 列 → A 回到 0。
- 跨列复位（点击）：A 列滚到 400 → 在 B 列按下 → A 回到 0。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实鼠标在 8 列同屏、每列都超长时连续滚动/切换的操作观感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.52)
