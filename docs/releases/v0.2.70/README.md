**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.ja.md)

# Todo Flow v0.2.70

修复 v0.2.69 搜索的两个问题：正文命中不再自动弹详情，改成定位并高亮任务卡；搜索改为输入法组合期间不跳、停止输入 600ms 后才定位。窗口复位也改到**隐藏时完成**，再次打开时直接就是复位后的画面，不再先显示旧位置再瞬间跳动。

## 问题修复

- **正文命中不再自动打开详情**：v0.2.69 的正文命中会调用 `tasks.select()` 弹出任务详情。现在无论实时定位还是上一条/下一条，正文命中都只滚动到任务卡并给它加 `.card.search-hit` 黄色命中框；**需要你自己点击任务卡**才打开详情看正文。
- **输入法/连续输入不再逐字跳动**：输入法组合（`compositionstart` → `compositionend`）期间不提交搜索、不触发定位；组合结束或最后输入后**停止 600ms** 才自动定位第一条。Enter 仍可立即定位，不需要等；点击搜索区域外会取消尚未执行的计时并清空。
- **隐藏时即完成看板复位**：`window.resetBoardOnShow`（设置 → 窗口行为 →「重新显示时复位看板」，默认开启）的复位从“重新显示时”改到 `ui.windowHidden` 由 false 变 true（主窗口刚隐藏）时立即执行，并同步清空搜索/筛选/高亮、横向回最左、各列纵向回顶部。因此再次显示时直接是复位后的画面，不会再看到打开后瞬间复位。关闭该开关仍会保留上次滚动与搜索状态。

## 更新说明

- 从 v0.2.63–v0.2.69 升级且数据库已完成旧标签清理迁移：沿用原安装目录；v0.2.70 不新增数据迁移。
- **从 v0.2.62 或更早版本直接升级（或尚未执行旧标签清理迁移）**：首次打开旧库将清理原有标签和任务标签关联，并将按标签分组的清单改为按分组排列。

> **升级前备份（如需保留旧标签数据）**：请在 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表中对该文件点「校验」，再将生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：v0.2.70 仍未提供标签界面及标签分组；即使恢复升级前的备份，也无法在应用内使用旧标签。本说明不承诺降级或恢复路径。详见 [v0.2.63 的升级前备份说明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

**其他语言升级提醒**

- **English** — When upgrading from v0.2.63–v0.2.69 with a database that has completed the legacy tag cleanup migration, the existing install folder is reused and v0.2.70 adds no new data migration. When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run), the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping. To retain legacy tag data, use Settings → Data → “Back up now” in the old version, select “Verify” for the backup, and save an extra copy of the generated `.db` file. Restoring it into v0.2.70 will not make tags usable again. No downgrade or recovery path is promised.
- **Español** — Al actualizar desde v0.2.63–v0.2.69 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas, se reutiliza la carpeta de instalación existente y v0.2.70 no añade nuevas migraciones de datos. Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado), el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones. Para conservar estos datos, usa Ajustes → Datos → «Crear copia ahora» en la versión antigua, pulsa «Verificar» para esa copia y guarda otra copia del archivo `.db`. Restaurarla en v0.2.70 no recupera etiquetas utilizables. No se promete ninguna ruta de degradación ni de recuperación.
- **繁體中文** — 從 v0.2.63–v0.2.69 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.70 不新增資料遷移。從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。如需保留舊標籤資料，請在舊版開啟「設定 → 資料」，點「立即備份」，對該備份點「驗證」，再將產生的 `.db` 另存一份。還原至 v0.2.70 也無法找回可用的標籤。不承諾任何降級或還原路徑。
- **日本語** — v0.2.63–v0.2.69 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎ、v0.2.70 では新しいデータ移行を追加しません。v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）：初回起動時に旧タグとタスクとの紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。旧タグデータを保存したい場合は、旧版の「設定 → データ」→「今すぐバックアップ」でバックアップし、一覧で「検証」を押して、生成された `.db` のコピーを別途保存してください。v0.2.70 に復元してもタグは利用できません。ダウングレードや復元の手順は保証しません。

- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.70-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.70-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.70-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.70-windows-amd64-setup.exe /S`。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测（可见窗口）：仅勾「任务」输入「导入」后 100ms 仍无高亮/命中卡，800ms 后出现 `1/2` 与命中卡；`compositionstart` 后输入 `CSV`，100ms 与 800ms 均无查询/高亮/定位；`compositionend` 后 100ms 仍未定位，800ms 后 `1/1` 且 `.card.search-hit` 为「导入验收 001」、详情仍未打开；手动 pointerdown+click 该卡后详情才打开并清空搜索；Enter 触发后 80ms 已立即定位；点击外部后 700ms 仍保持清空（待执行计时已取消）。
- 隐藏复位：`scrollLeft` 150.4、首列 `scrollTop` 200、搜索「导入」勾看板+任务（`1/4`、有高亮）后，**只派发** `app:visibility(false)`：尚未派发 true 时即读到 `scrollLeft=0`、所有列 `scrollTop=0`、input 空、无筛选勾选、无高亮；再派发 true 后状态保持复位。`window.resetBoardOnShow=false` 时同一场景隐藏与显示后的滚动和搜索状态全部保留。
- `go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npx vitest run`（76 用例）、`npm run build`、`go test ./tools/releasecheck` 通过；云端 CI 五个 job 全绿。
- **未验证**：真实输入法候选窗（用合成 composition 事件验证逻辑）；真实鼠标拖拽/触控板/Shift+滚轮手势后的复位；真实重启；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.70)
