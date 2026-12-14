**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.ja.md)

# Todo Flow v0.2.45

去掉「隐藏列」功能：列菜单不再有「隐藏本列」，看板上也不再有「已隐藏 N 列，点这里恢复」。

## 调整

- **列菜单只剩三项**：编辑 / 清空本列 / 删除本列。
- **移除相关状态**：`hiddenLists`、`board.hiddenColumns` 设置项、恢复按钮、隐藏列对应的 i18n 文案全部删除；之前被隐藏的列会重新显示（因为功能本身没了）。
- **收集箱规则保留**：收集箱里没有任务时仍然不占一列（避免每次启动都出现 `Inbox 0`）；有任务时会自动显示。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.45-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.45-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.45-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.45-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.44 及更早版本升级：直接覆盖安装，数据不受影响。
- 数据库里遗留的 `board.hiddenColumns` 值会保留但不再读取（无害）；被隐藏过的列会重新出现。
- 删除列（含任务）的语义不变：普通清单进回收站可恢复，收集箱只清空任务。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 列右键菜单实测为 `["编辑","清空本列","删除本列"]`，不再有「隐藏本列」；页面上也没有 `.restore-columns` 按钮。
- 代码检索：`frontend/src` 内已无 `hideList` / `unhideLists` / `hiddenColumns` 引用，`app/settings/schema.go` 已移除 `board.hiddenColumns` 键。
- 收集箱空时仍不显示为列（此前的空收集箱规则保留）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.45)
