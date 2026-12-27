**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.ja.md)

# Todo Flow v0.2.68

修掉「勾了静默启动，开机后还是弹出主界面」的问题。现在**手动打开软件**和**开机自启**只要勾选「启动时静默启动」，都只显示右下角托盘图标；只有按快捷键或在托盘图标上点击才会显示主窗口。

## 根因

1. **开机时可能拉起两次**：旧版本使用 Wails 自带开机自启时，在注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 写入的值名是 `todo-flow`（不带 `--silent`）。v0.2.41 起改为自写的 `Todo Flow` 值（带 `--silent`），但没有清理旧的 `todo-flow`。如果旧值残留，开机时 Windows 会同时启动两个实例；第二个实例通过单实例回调执行了「显示主窗口」，于是静默启动被破坏。
2. **单实例回调无条件显示窗口**：`OnSecondInstanceLaunch` 之前一律调用 `ShowWindow()`，即使第一个实例正处于静默/仅托盘启动、窗口本来隐藏着。

## 修复

- **清理旧/重复启动项**：每次应用开机自启设置时，扫描 HKCU Run，删除除 `Todo Flow` 以外、指向本程序（当前 exe 路径，或旧 Wails 名称 `todo-flow` 且指向 `todoflow.exe`）的启动项；即使关闭开机自启也会执行清理。这样旧版残留不会再造成双启动。
- **重复启动不再破坏静默**：新增 `Desktop.HandleSecondInstance()`。如果主实例本次是静默/仅托盘启动且主窗口当前隐藏，第二个实例**不再**呼出主窗口（开机残留启动项同时拉起、或用户再次双击图标的情况都保持托盘）；按快捷键或点击托盘图标仍会正常显示主窗口。非静默启动的第二次启动仍会唤出已有主窗口。
- **文案更明确**（五语言）：「启动时静默启动」说明改为「手动打开软件或开机自启时，都只显示托盘图标，不自动弹出主窗口；按快捷键或点击托盘图标才显示主窗口」，无需新增另一个设置项。
- 不改变任务数据、数据库结构、同步协议与静默模式的窗口样式规则。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.68-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.68-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.68-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.68-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.63–v0.2.67 升级且数据库已完成旧标签清理迁移：沿用原安装目录；v0.2.68 不新增数据迁移。
- **从 v0.2.62 或更早版本直接升级（或尚未执行旧标签清理迁移）**：首次打开旧库将清理原有标签和任务标签关联，并将按标签分组的清单改为按分组排列。

> **升级前备份（如需保留旧标签数据）**：请在 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表中对该文件点「校验」，再将生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：v0.2.68 仍未提供标签界面及标签分组；即使恢复升级前的备份，也无法在应用内使用旧标签。本说明不承诺降级或恢复路径。详见 [v0.2.63 的升级前备份说明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

**其他语言升级提醒**

- **English** — When upgrading from v0.2.63–v0.2.67 with a database that has completed the legacy tag cleanup migration, the existing install folder is reused and v0.2.68 adds no new data migration. When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run), the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping. To retain legacy tag data, use Settings → Data → “Back up now” in the old version, select “Verify” for the backup, and save an extra copy of the generated `.db` file. Restoring it into v0.2.68 will not make tags usable again. No downgrade or recovery path is promised.
- **Español** — Al actualizar desde v0.2.63–v0.2.67 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas, se reutiliza la carpeta de instalación existente y v0.2.68 no añade nuevas migraciones de datos. Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado), el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones. Para conservar estos datos, usa Ajustes → Datos → «Crear copia ahora» en la versión antigua, pulsa «Verificar» para esa copia y guarda otra copia del archivo `.db`. Restaurarla en v0.2.68 no recupera etiquetas utilizables. No se promete ninguna ruta de degradación ni de recuperación.
- **繁體中文** — 從 v0.2.63–v0.2.67 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.68 不新增資料遷移。從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。如需保留舊標籤資料，請在舊版開啟「設定 → 資料」，點「立即備份」，對該備份點「驗證」，再將產生的 `.db` 另存一份。還原至 v0.2.68 也無法找回可用的標籤。不承諾任何降級或還原路徑。
- **日本語** — v0.2.63–v0.2.67 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎ、v0.2.68 では新しいデータ移行を追加しません。v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）：初回起動時に旧タグとタスクとの紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。旧タグデータを保存したい場合は、旧版の「設定 → データ」→「今すぐバックアップ」でバックアップし、一覧で「検証」を押して、生成された `.db` のコピーを別途保存してください。v0.2.68 に復元してもタグは利用できません。ダウングレードや復元の手順は保証しません。
- 如果旧版曾在「开机自动启动」开启时留下 `todo-flow` 注册表值，升级后首次启动会自动清理；之后开机只会启动一次。
- 想确认设置：设置 → 通用 / 启动方式 勾选「启动时静默启动」；要开机自动运行还需勾选「开机自动启动」。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 复现（修复前构建）：设置 `general.startupSilent=true`，先用 `--silent` 启动一个实例（模拟开机自启），400ms 后再启动一个不带参数的实例，主窗口被呼出：`IsWindowVisible=true`。
- 修复后同一场景：主窗口保持隐藏（`MainWindowHandle=0`、`IsWindowVisible=false`）。
- 注册表清理：临时写入 `todo-flow` 与 `Todo Flow Stale` 两个指向当前 exe 的值，启动应用后两者均被删除；未开启开机自启时也不会留下 `Todo Flow` 值。
- 真实开机自启模拟：`general.startAtLogin=true` + `general.startupSilent=true` 启动一次后，注册表 Run 值为 `"C:\...\todoflow.exe" --silent`；用该命令重启应用，`MainWindowHandle=0`、`IsWindowVisible=false`、`runtime-status.json` 为 `launchMode: "tray"`、`silentArg: true`。
- 单测新增：`TestCommandExecutable`、`TestIsStaleRunValue`、`TestSecondInstanceShowsWindow`。
- 测试后已还原 `general.startAtLogin=false`、`general.startupSilent=false`、`launch.mode=normal`，并清理所有测试注册表值。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实重启电脑（登录触发 Run 项）的端到端验证（已用 Run 命令与模拟重复启动验证）；不同旧安装路径的残留启动项；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.68)
