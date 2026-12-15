**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.ja.md)

# Todo Flow v0.2.62

任务详情里恢复**标签编辑**：卡片上显示的标签（比如 `download-ebook`），现在点开任务就能看到、能加、能删。

## 问题修复

- **卡片上有标签，详情里却看不到也改不了**：极简详情重构时把标签选择器（`TagPicker.vue`）删掉了，标签只剩卡片上那一行展示，没有任何编辑入口，让人以为是个奇怪的小按钮。
  - 详情面板日期行右侧新增**标签区**：已挂标签显示成 chip，点 `×` 立即移除；
  - 「新建标签」按钮展开下拉：可直接勾选已有标签，也可以输入新名字回车**新建并挂上**；
  - 点面板外任意处或按 `Esc` 关闭下拉。

## 使用说明

1. 点开任意任务。
2. 日期胶囊右边就是标签区：空白时显示「新建标签」。
3. 输入框里输入名称 → 出现「创建标签「xxx」」→ 回车即可；或从列表里点已有标签。
4. 已挂的标签点 `×` 移除，卡片与列表同步刷新。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.62-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.62-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.62-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.62-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.61 及更早版本升级：沿用原安装目录，数据不受影响。
- 只新增前端标签编辑入口，复用既有 `TaskService.Update` / `TagService.Create`，无新增接口、无表结构变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 详情出现标签行：实测 `.tags-row` 存在，按钮文案「新建标签」。
- 新建并挂上：输入「测试标签」后出现「创建标签「测试标签」」→ 点击后详情 chip 变为 `["测试标签"]`，同一张卡片底部 `.tag` 也变为 `["测试标签"]`。
- 移除：点 chip 上的 `×` 后详情 chip 变回 `[]`。
- 关闭下拉：点正文空白处后 `.pop` 消失。
- 测试数据已清理：临时标签行已删除、任务状态与计数复原。
- `vue-tsc`、前端生产构建、`gofmt`、`go vet`、`go test ./app/...`、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：标签颜色自定义（本版新建标签不带颜色，只按名称显示）、标签排序与重命名/删除标签本体的管理页；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.62)
