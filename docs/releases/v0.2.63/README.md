**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.ja.md)

# Todo Flow v0.2.63

按你的要求**彻底移除标签功能**：升级后导入进来的标签直接消失，任务本身一条不少。

## 变更说明

- **卡片与列表行**：不再显示标签小方块。
- **任务详情**：标签区整体移除，日期胶囊右边不再有「新建标签」。
- **快速添加**：不再从标题里提取 `#标签` 并建标签。
- **导入**（滴答清单 CSV 等）：仍然导入清单、分组、任务、子任务与日期，但**不再创建标签**。
- **看板分组**：下拉里没有「按标签分组」了。
- **设置 → 卡片字段**：只剩日期 / 优先级 / 子任务进度。
- **历史数据**：升级时一次性清理，执行
  - `DELETE FROM task_tags;`
  - `DELETE FROM tags;`
  - 并把仍按标签分组的清单回落为「按分组」

  **任务、清单、分组、子任务、日期、提醒都不受影响**。

> **升级前备份（只有想保留旧标签数据才需要）**：请先用 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表里对该文件点「校验」，再把生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：v0.2.63 首次打开旧库会清理原有标签和任务的标签关联；把升级前的备份恢复到 v0.2.63 也无法找回可用的标签——本版本已移除标签界面与标签分组，恢复后的标签在应用里既看不到、也用不上。本说明不承诺任何降级或恢复路径。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.63-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.63-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.63-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.63-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.62 及更早版本升级：沿用原安装目录，任务数据不受影响；标签数据在首次启动时被清理。
- 数据库结构未删除 `tags` / `task_tags` 两张表（保持与旧版本客户端、服务器同步协议兼容），只是不再写入与展示。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 迁移单测：`TestMigrationV5PurgesTags` 造 1 个标签 + 1 条 `task_tags` + 1 个 `group_by='tag'` 的清单，重开数据库后 `tags=0`、`task_tags=0`、`group_by='section'`。
- UI 实测：`.card .tag` 数量 **0**；详情 `.tags-row` 不存在；分组下拉只剩「分组 / 不分组 / 按优先级」。
- `go vet ./app/...`、`go test ./app/...`、`vue-tsc`、前端生产构建、67 个 vitest 用例全部通过；云端 CI 五个 job 全绿。
- **未验证**：旧版客户端（v0.2.62 及以前）与本版本之间的同步行为（旧客户端仍会上报 tag 实体，新端忽略即可）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.63)
