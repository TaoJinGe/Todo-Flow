**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.ja.md)

# Todo Flow v0.2.69

顶部搜索更精准，重新打开主窗口更干净：搜索现在可按 **看板 / 任务 / 正文** 多选筛选，输入即自动定位；主窗口从隐藏状态重新显示时默认把看板复位到最左侧和顶部、清掉搜索状态，这个复位也能在设置里关闭。

## 新增与改进

- **三个搜索筛选按钮**：位于搜索框右侧，分别是「看板」（看板/分组列标题）、「任务」（任务标题）、「正文」（任务备注）。三个按钮可同时勾选，至少勾选一个后输入文字即可**实时搜索并自动定位到第一条命中，不需要按回车**。
- **结果按优先级排列**：同时勾选多个时，顺序固定为 **看板列标题 → 任务标题 → 任务正文**。上一条/下一条、回到第一条和计数都在筛选后的结果里循环；列标题命中会定位到对应列并高亮列标题中的匹配文字。
- **点击任意搜索区域外的位置就清空**：点击空白、任意任务卡、侧栏或其他界面，立即清空搜索框文字、取消三个筛选勾选并清除搜索高亮。
- **重新显示时复位看板**：新增设置「重新显示时复位看板」，位于 设置 → 窗口行为，**默认开启**。主窗口从隐藏状态重新显示时（全局快捷键、托盘点击等任意入口），看板横向回到最左侧、各列纵向回到顶部，并清空搜索词、筛选勾选和搜索高亮。关闭后则保留上次滚动位置和搜索状态。

## 更新说明

- 从 v0.2.63–v0.2.68 升级且数据库已完成旧标签清理迁移：沿用原安装目录；v0.2.69 不新增数据迁移。
- **从 v0.2.62 或更早版本直接升级（或尚未执行旧标签清理迁移）**：首次打开旧库将清理原有标签和任务标签关联，并将按标签分组的清单改为按分组排列。

> **升级前备份（如需保留旧标签数据）**：请在 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表中对该文件点「校验」，再将生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：v0.2.69 仍未提供标签界面及标签分组；即使恢复升级前的备份，也无法在应用内使用旧标签。本说明不承诺降级或恢复路径。详见 [v0.2.63 的升级前备份说明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

**其他语言升级提醒**

- **English** — When upgrading from v0.2.63–v0.2.68 with a database that has completed the legacy tag cleanup migration, the existing install folder is reused and v0.2.69 adds no new data migration. When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run), the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping. To retain legacy tag data, use Settings → Data → “Back up now” in the old version, select “Verify” for the backup, and save an extra copy of the generated `.db` file. Restoring it into v0.2.69 will not make tags usable again. No downgrade or recovery path is promised.
- **Español** — Al actualizar desde v0.2.63–v0.2.68 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas, se reutiliza la carpeta de instalación existente y v0.2.69 no añade nuevas migraciones de datos. Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado), el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones. Para conservar estos datos, usa Ajustes → Datos → «Crear copia ahora» en la versión antigua, pulsa «Verificar» para esa copia y guarda otra copia del archivo `.db`. Restaurarla en v0.2.69 no recupera etiquetas utilizables. No se promete ninguna ruta de degradación ni de recuperación.
- **繁體中文** — 從 v0.2.63–v0.2.68 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.69 不新增資料遷移。從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。如需保留舊標籤資料，請在舊版開啟「設定 → 資料」，點「立即備份」，對該備份點「驗證」，再將產生的 `.db` 另存一份。還原至 v0.2.69 也無法找回可用的標籤。不承諾任何降級或還原路徑。
- **日本語** — v0.2.63–v0.2.68 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎ、v0.2.69 では新しいデータ移行を追加しません。v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）：初回起動時に旧タグとタスクとの紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。旧タグデータを保存したい場合は、旧版の「設定 → データ」→「今すぐバックアップ」でバックアップし、一覧で「検証」を押して、生成された `.db` のコピーを別途保存してください。v0.2.69 に復元してもタグは利用できません。ダウングレードや復元の手順は保証しません。

- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.69-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.69-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.69-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.69-windows-amd64-setup.exe /S`。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 单测：`boardSearch` 8 个用例覆盖看板→任务→正文优先级、多选范围、标题/正文同命中两层、去子任务标记与高亮切片；`npx vitest run` 共 76 个用例通过。
- CDP 实测：未勾选筛选输入「导入」只显示「先勾选搜索范围」；仅勾「看板」得到 `1/2` 并高亮「导入清单」列标题；再勾「任务」得到 `1/4`，下一条走到第 2 个列标题、再到任务标题高亮；全选后计数重置为 `1/4` 并回到第一条；在任务卡上触发指针按下后 `input.value=''`、三个筛选全为未选、`.search-mark` 数量为 0。
- 复位实测：把 `scrollLeft` 设为 150.4、某列 `scrollTop` 设为 200，并搜索「导入」勾选「看板+任务」后触发 `app:visibility(false→true)`，结果 `scrollLeft=0`、所有列 `scrollTop=0`、搜索框空、无筛选勾选、无高亮；设置 `window.resetBoardOnShow=false` 时同一场景的滚动与搜索状态全部保留。设置页「窗口行为」可见「重新显示时复位看板」开关及说明。
- `gofmt`、`go vet ./...`、`go test ./...`、`vue-tsc --noEmit`、前端生产构建通过；云端 CI 五个 job 全绿。
- **未验证**：逐一用真实鼠标拖拽/Shift+滚轮/触控板手势制造滚动后的复位（已通过 CDP 直接设置实际 scrollLeft/scrollTop 验证复位逻辑）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.69)
