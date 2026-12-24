**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.ja.md)

# Todo Flow v0.2.66

右下角偶尔弹出、还带「滴」一声、但看不出是哪条任务的通知，是**每天一次的逾期任务提醒**：它原来只显示「任务提醒 · N」。现在通知里直接列出具体任务标题。

## 问题修复

- **逾期提醒只报数量、不报任务**：`fireOverdueReminders` 的通知标题原来是应用名 `Todo Flow`，正文只有「任务提醒 · 3」，看不到是哪几条。
  - 标题改为「逾期任务」；
  - 正文按到期先后**逐行列出前 3 条任务标题**，超过 3 条追加「另有 N 条」；
  - 开启「隐藏通知内容」时仍按原设置只显示分类标题，不泄露任务名。
- **每日摘要（每日待办）同样具体化**：标题改为「今日待办」，正文列出当天及逾期任务的前 3 条标题，超出追加「另有 N 条」。
- 到期任务提醒（标题「任务提醒」+ 任务标题）和习惯提醒（标题「习惯提醒」+ 习惯名）原本就会带具体名称，保持不变。
- 任务数据、数据库结构和同步协议未变。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.66-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.66-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.66-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.66-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.65 及更早版本升级：沿用原安装目录，数据不受影响。
- 逾期提醒仍然是每天最多一次；升级后第一次运行会按新格式弹一次（如果当天还没弹过）。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 单测：`go test ./app/reminder` 新增并通过 `TestOverdueNotificationListsTaskTitles`（4 条逾期 → 列出 3 条 + 「另有 1 条」）、`TestDailyDigestNotificationListsTaskTitles`、`TestOverdueNotificationHidesContent`。
- 真实系统通知（Windows 通知数据库 `wpndatabase.db` 核对）：临时开启每日摘要把时间设为 00:00 并启动应用，记录到两条新 Toast——「逾期任务」正文为 `看板列任务 / 导入验收 001 / ICS导入验收`（逐行），「今日待办」正文同样列出这 3 条；XML 中为 `<text><![CDATA[逾期任务]]></text>` 与多行 CDATA 正文。测试后已恢复 `notifications.dailyDigest=false`、`dailyDigestTime=09:00`、`habitReminder=true`，删除本次写入的 `overdue:2026-12-25` / `digest:2026-12-25` 去重键并还原 `window-state.json`。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：超过 3 条逾期/摘要时的实际 Toast 排版（单测覆盖了「另有 N 条」；示例 Toast XML 已验证多行）；开启「隐藏通知内容」时的真实 Toast（单测覆盖正文脱敏）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.66)
