**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.ja.md)

# Todo Flow v0.2.71

彻底消除重新显示主窗口时闪一下旧画面的问题：现在隐藏窗口之前，前端先完成看板复位并绘制好新画面，再回传确认让后端隐藏；再次打开的第一帧就是复位后的状态。

## 问题修复

- **根因：WebView2 在窗口隐藏期间不重绘**。v0.2.70 虽然在隐藏后清空了 DOM 的滚动/搜索，但“最后显示的一帧”仍是旧的滚动位置；重新显示时 WebView 先呈现旧帧再刷新，所以仍会闪一下或像加载了一下。
- **修复：隐藏前先复位并完成一帧绘制，再真正隐藏**：
  1. `HideWindow` 不再先 `Window.Hide()`，而是发 `app:before-hide`；
  2. 前端 `useAppBootstrap` 收到后 `ui.requestBoardReset()`，BoardView 立即把看板横向回最左、各列纵向回顶部并清空搜索/筛选/高亮；
  3. 前端等 `nextTick` + 两帧 `requestAnimationFrame`（确保新画面已绘制），回传 `app:hide-ready`；
  4. 后端 `ConfirmHide()` 收到确认后才真正保存窗口状态并隐藏；200ms 未确认会兜底隐藏。
- 设置 `window.resetBoardOnShow` 关闭时直接隐藏、保留原状态；最小化到托盘也走同一套 `hideWindow(false)` 流程。设置默认值、界面开关和其它功能不变。

## 更新说明

- 从 v0.2.63–v0.2.70 升级且数据库已完成旧标签清理迁移：沿用原安装目录；v0.2.71 不新增数据迁移。
- **从 v0.2.62 或更早版本直接升级（或尚未执行旧标签清理迁移）**：首次打开旧库将清理原有标签和任务标签关联，并将按标签分组的清单改为按分组排列。

> **升级前备份（如需保留旧标签数据）**：请在 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表中对该文件点「校验」，再将生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：v0.2.71 仍未提供标签界面及标签分组；即使恢复升级前的备份，也无法在应用内使用旧标签。本说明不承诺降级或恢复路径。详见 [v0.2.63 的升级前备份说明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

**其他语言升级提醒**

- **English** — When upgrading from v0.2.63–v0.2.70 with a database that has completed the legacy tag cleanup migration, the existing install folder is reused and v0.2.71 adds no new data migration. When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run), the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping. To retain legacy tag data, use Settings → Data → “Back up now” in the old version, select “Verify” for the backup, and save an extra copy of the generated `.db` file. Restoring it into v0.2.71 will not make tags usable again. No downgrade or recovery path is promised.
- **Español** — Al actualizar desde v0.2.63–v0.2.70 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas, se reutiliza la carpeta de instalación existente y v0.2.71 no añade nuevas migraciones de datos. Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado), el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones. Para conservar estos datos, usa Ajustes → Datos → «Crear copia ahora» en la versión antigua, pulsa «Verificar» para esa copia y guarda otra copia del archivo `.db`. Restaurarla en v0.2.71 no recupera etiquetas utilizables. No se promete ninguna ruta de degradación ni de recuperación.
- **繁體中文** — 從 v0.2.63–v0.2.70 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.71 不新增資料遷移。從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。如需保留舊標籤資料，請在舊版開啟「設定 → 資料」，點「立即備份」，對該備份點「驗證」，再將產生的 `.db` 另存一份。還原至 v0.2.71 也無法找回可用的標籤。不承諾任何降級或還原路徑。
- **日本語** — v0.2.63–v0.2.70 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎ、v0.2.71 では新しいデータ移行を追加しません。v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）：初回起動時に旧タグとタスクとの紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。旧タグデータを保存したい場合は、旧版の「設定 → データ」→「今すぐバックアップ」でバックアップし、一覧で「検証」を押して、生成された `.db` のコピーを別途保存してください。v0.2.71 に復元してもタグは利用できません。ダウングレードや復元の手順は保証しません。

- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.71-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.71-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.71-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.71-windows-amd64-setup.exe /S`。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 真实 `HideWindow()`/`ShowWindow()`（CDP 调用绑定，不是模拟 visibility 事件）记录 `requestAnimationFrame`：隐藏前有旧状态帧（`scrollLeft≈5.6`、首列 `scrollTop=200`、搜索词「导入」、1 个高亮）；随后在 `document.hidden=false` 时已经出现复位帧（`scrollLeft=0`、所有列 `scrollTop=0`、搜索框空、无筛选勾选、无高亮）；隐藏期间无新帧；`ShowWindow()` 后首个 rAF 帧即为复位状态。
- 同一流程实测：`window.resetBoardOnShow=false` 时不发复位，隐藏前后均保留 `scrollTop=200`、搜索词、筛选勾选和高亮。
- `go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npx vitest run`（76 用例）、`npm run build`、`go test ./tools/releasecheck` 通过；云端 CI 五个 job 全绿。
- **未验证**：无 DevTools/CDP 附着的真实桌面肉眼观感（rAF 日志证明隐藏前最后一帧已是复位画面）；真实输入法候选窗；真实重启；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.71)
