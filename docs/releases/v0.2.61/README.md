**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.ja.md)

# Todo Flow v0.2.61

点开任务查看不再计入高频排序；只有**新建 / 勾选 / 修改 / 删除**任务才会计数。

## 问题修复

- **只是点开看看，列就跳到最前面**：高频排序原本把「打开任务详情」也算一次使用，所以你浏览待办时每点开一条，那一列的次数就 +1，几次之后整列就被挤到最左边。
  - 现在**打开详情完全不计数**（点多少次都一样）；
  - 只有会改动数据的操作才 +1：**新建任务、勾选完成/取消完成、修改任务、删除任务**；
  - 排序规则不变：使用次数从高到低、从左到右；次数相同保持你手动拖出来的顺序。
- 计数实现收拢到 `composables/useListUsage.ts` 一处（之前写在 `BoardView` 里，改/删发生在别处时不方便计数），修改与删除任务由数据层统一累加。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.61-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.61-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.61-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.61-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.60 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改使用计数触发条件，任务数据结构与同步协议未变；本机已累积的历史计数保留（可通过「高频优先自动排序」开关关闭排序）。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 打开详情不计数：点开一张卡片前后 `localStorage["tf.listUsage"]` 完全一致（`changedByView: false`）。
- 勾选计数：点复选框后该列计数 +1（4 → 5）；测试结束后已把任务状态与计数恢复原值。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：修改/删除计数在「按分组/按标签」分组下的精确归列（当前按任务所属清单计数，清单分组下完全准确）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.61)
