**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.ja.md)

# Todo Flow v0.2.67

列头分组标题不再被 160px 的上限截断，改用整列剩余宽度，只有真放不下才省略；同时去掉列头右侧多余的「+」。

## 问题修复

- **标题明明有空间却提前省略**：`board-column.css` 的 `.name { max-width: 160px }` 把标题限制在 160px，320px 宽的列右侧一直空着。
  - 去掉 `max-width`，改为 `flex: 1 1 auto; min-width: 0`，标题盒占满计数与菜单之外的全部剩余宽度；
  - 任务数徽标、`⋯` 菜单设为 `flex: none`，固定在右侧、不被挤压；
  - 保留 `overflow: hidden; text-overflow: ellipsis; white-space: nowrap`，只有标题真的超过可用宽度时才显示省略号；标题很短时不显示省略号。
- **去掉列头「+」**：列体第一行已经有整条「添加任务」，列头那个加号重复且占位置，已删除；列内添加任务的行为与输入框完全不变。
- 纯前端模板与样式改动，不改数据、数据库结构或同步协议。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.67-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.67-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.67-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.67-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.63–v0.2.66 升级且数据库已完成旧标签清理迁移：沿用原安装目录；v0.2.67 不新增数据迁移。
- **从 v0.2.62 或更早版本直接升级（或尚未执行旧标签清理迁移）**：首次打开旧库将清理原有标签和任务标签关联，并将按标签分组的清单改为按分组排列。

> **升级前备份（如需保留旧标签数据）**：请在 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表中对该文件点「校验」，再将生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：v0.2.67 仍未提供标签界面及标签分组；即使恢复升级前的备份，也无法在应用内使用旧标签。本说明不承诺降级或恢复路径。详见 [v0.2.63 的升级前备份说明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

**其他语言升级提醒**

- **English** — When upgrading from v0.2.63–v0.2.66 with a database that has completed the legacy tag cleanup migration, the existing install folder is reused and v0.2.67 adds no new data migration. When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run), the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping. To retain legacy tag data, use Settings → Data → “Back up now” in the old version, select “Verify” for the backup, and save an extra copy of the generated `.db` file. Restoring it into v0.2.67 will not make tags usable again. No downgrade or recovery path is promised.
- **Español** — Al actualizar desde v0.2.63–v0.2.66 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas, se reutiliza la carpeta de instalación existente y v0.2.67 no añade nuevas migraciones de datos. Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado), el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones. Para conservar estos datos, usa Ajustes → Datos → «Crear copia ahora» en la versión antigua, pulsa «Verificar» para esa copia y guarda otra copia del archivo `.db`. Restaurarla en v0.2.67 no recupera etiquetas utilizables. No se promete ninguna ruta de degradación ni de recuperación.
- **繁體中文** — 從 v0.2.63–v0.2.66 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；v0.2.67 不新增資料遷移。從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。如需保留舊標籤資料，請在舊版開啟「設定 → 資料」，點「立即備份」，對該備份點「驗證」，再將產生的 `.db` 另存一份。還原至 v0.2.67 也無法找回可用的標籤。不承諾任何降級或還原路徑。
- **日本語** — v0.2.63–v0.2.66 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎ、v0.2.67 では新しいデータ移行を追加しません。v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）：初回起動時に旧タグとタスクとの紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。旧タグデータを保存したい場合は、旧版の「設定 → データ」→「今すぐバックアップ」でバックアップし、一覧で「検証」を押して、生成された `.db` のコピーを別途保存してください。v0.2.67 に復元してもタグは利用できません。ダウングレードや復元の手順は保証しません。
- 提醒：此前版本的静默启动、打开主窗口样式、通知列任务标题等修复均包含在历史版本中，本版只调整列头。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测（320px 宽列，列左缘 60 / 右缘 380）：
  - 修复前：短标题 `.name` 盒宽 93px，最大限制 160px；列头有 1 个 `.add` 按钮。
  - 修复后：短标题 `.name` 盒宽 246px（67→313），计数 325–341，`⋯` 菜单 347–370，右缘贴合列内边距；`.col-head .add` 数量为 **0**。
  - 长标题临时注入测试：`clientWidth=246`、`scrollWidth=622`，计算样式 `text-overflow: ellipsis`，出现省略号；恢复短标题后 `scrollWidth<=clientWidth`，不省略。
- 真实窗口截图确认：长标题使用列头剩余宽度并在必要时截断；计数与菜单靠右；标题行不再有「+」；列体「添加任务」入口保留。
- `vue-tsc --noEmit`、67 个 vitest 用例、前端生产构建、`gofmt`、`go vet ./app/...`、`go test ./app/...` 全部通过；云端 CI 五个 job 全绿。
- **未验证**：不同系统缩放/极窄列宽下的视觉效果；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.67)
