# 旧标签清理迁移升级提醒（五语共享模板）

> 适用范围：v0.2.63 及之后的每一个正式版本。无论本版本是否新增数据库迁移，五份 Release 说明的「更新说明 / Upgrade notes」都必须包含对应语言的提醒。
>
> 填写方式：把 `{{VERSION}}` 换成当前版本（如 `v0.2.68`），`{{PREVIOUS_VERSION}}` 换成上一个版本（如 `v0.2.67`）。简体中文 `README.md` 是 GitHub Release 正文，还需保留下方「其他语言升级提醒」四条；其余四个语言文件写各自语言段落即可。
>
> 为什么必须保留：迁移 v5 只对尚未记录执行过的旧库执行一次（`app/db/migrate.go`、`schemaV5PurgeTags`）。v0.2.63 及以后、已完成旧标签清理迁移的库不会重复执行；v0.2.62 及以前或未迁移的旧库首次打开会删除 `task_tags` / `tags` 并把 `group_by='tag'` 的清单重置为 `section`。备份恢复复制数据表但保留当前 `schema_migrations`（`app/backup/backup.go`），不能据此承诺找回可见、可用的标签或降级路径。
>
> 禁止写法：`从 v0.2.X 及更早版本升级：沿用原安装目录，数据不受影响`、`From ... or earlier: ... data is untouched`、`Desde ... o anterior: ... los datos no se tocan`、`從 ... 或更早版本 ... 資料不受影響`、`v0.2.X 以前から ... データは保持されます` 等不区分是否已完成迁移的整体数据安全声明。

## 简体中文

- 从 v0.2.63–{{PREVIOUS_VERSION}} 升级且数据库已完成旧标签清理迁移：沿用原安装目录；{{VERSION}} 不新增数据迁移。
- **从 v0.2.62 或更早版本直接升级（或尚未执行旧标签清理迁移）**：首次打开旧库将清理原有标签和任务标签关联，并将按标签分组的清单改为按分组排列。

> **升级前备份（如需保留旧标签数据）**：请在 v0.2.62 或更早版本打开「设置 → 数据」，点「立即备份」，在备份列表中对该文件点「校验」，再将生成的 `.db` 备份文件另存一份（复制到其他目录或网盘）。
>
> **恢复备份找不回可用的标签**：{{VERSION}} 仍未提供标签界面及标签分组；即使恢复升级前的备份，也无法在应用内使用旧标签。本说明不承诺降级或恢复路径。详见 [v0.2.63 的升级前备份说明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

**其他语言升级提醒**

- **English** — When upgrading from v0.2.63–{{PREVIOUS_VERSION}} with a database that has completed the legacy tag cleanup migration, the existing install folder is reused and {{VERSION}} adds no new data migration. When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run), the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping. To retain legacy tag data, use Settings → Data → “Back up now” in the old version, select “Verify” for the backup, and save an extra copy of the generated `.db` file. Restoring it into {{VERSION}} will not make tags usable again. No downgrade or recovery path is promised.
- **Español** — Al actualizar desde v0.2.63–{{PREVIOUS_VERSION}} con una base de datos que ha completado la migración de limpieza de etiquetas antiguas, se reutiliza la carpeta de instalación existente y {{VERSION}} no añade nuevas migraciones de datos. Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado), el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones. Para conservar estos datos, usa Ajustes → Datos → «Crear copia ahora» en la versión antigua, pulsa «Verificar» para esa copia y guarda otra copia del archivo `.db`. Restaurarla en {{VERSION}} no recupera etiquetas utilizables. No se promete ninguna ruta de degradación ni de recuperación.
- **繁體中文** — 從 v0.2.63–{{PREVIOUS_VERSION}} 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；{{VERSION}} 不新增資料遷移。從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。如需保留舊標籤資料，請在舊版開啟「設定 → 資料」，點「立即備份」，對該備份點「驗證」，再將產生的 `.db` 另存一份。還原至 {{VERSION}} 也無法找回可用的標籤。不承諾任何降級或還原路徑。
- **日本語** — v0.2.63–{{PREVIOUS_VERSION}} から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎ、{{VERSION}} では新しいデータ移行を追加しません。v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）：初回起動時に旧タグとタスクとの紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。旧タグデータを保存したい場合は、旧版の「設定 → データ」→「今すぐバックアップ」でバックアップし、一覧で「検証」を押して、生成された `.db` のコピーを別途保存してください。{{VERSION}} に復元してもタグは利用できません。ダウングレードや復元の手順は保証しません。

## English — README.en.md 的 Upgrade notes

- When upgrading from v0.2.63–{{PREVIOUS_VERSION}} with a database that has completed the legacy tag cleanup migration: the existing install folder is reused; {{VERSION}} adds no new data migration.
- **When upgrading directly from v0.2.62 or earlier (or with a database whose legacy tag cleanup has not run)**: the first launch removes legacy tags and task-tag links, and resets tag-based grouping to section grouping.

> **Back up before upgrading (if you want to keep legacy tag data)**: in v0.2.62 or earlier, open Settings → Data, click "Back up now", click "Verify" on that file in the backup list, and save an extra copy of the generated `.db` file (in another folder or cloud drive).
>
> **Restoring a backup will not bring back usable tags**: {{VERSION}} still has no tag UI or tag grouping; even restoring a pre-upgrade backup will not make legacy tags usable in the app, and will not make tags usable again. No downgrade or recovery path is promised. See [the v0.2.63 pre-upgrade backup notice](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

## Español — README.es.md 的 Notas de actualización

- Al actualizar desde v0.2.63–{{PREVIOUS_VERSION}} con una base de datos que ha completado la migración de limpieza de etiquetas antiguas: se reutiliza la carpeta de instalación existente; {{VERSION}} no añade nuevas migraciones de datos.
- **Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado)**: el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones.

> **Copia de seguridad antes de actualizar (si quieres conservar los datos de etiquetas antiguas)**: en v0.2.62 o anterior, abre Ajustes → Datos, pulsa «Crear copia ahora», pulsa «Verificar» para esa copia en la lista y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia de seguridad no recupera etiquetas utilizables**: {{VERSION}} aún no ofrece interfaz de etiquetas ni agrupación por etiquetas; aunque restaures una copia anterior a la actualización, las etiquetas antiguas no se podrán usar en la aplicación. Esta nota no promete ninguna ruta de degradación ni de recuperación. Consulta [la nota de copia de seguridad previa a la actualización de v0.2.63](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

## 繁體中文 — README.zh-TW.md 的更新說明

- 從 v0.2.63–{{PREVIOUS_VERSION}} 升級且資料庫已完成舊標籤清理遷移：沿用原安裝目錄；{{VERSION}} 不新增資料遷移。
- **從 v0.2.62 或更早版本直接升級（或尚未執行舊標籤清理遷移）**：首次開啟舊資料庫將清除原有標籤及任務標籤關聯，並將按標籤分組改為按分組排列。

> **升級前備份（如需保留舊標籤資料）**：請在 v0.2.62 或更早版本開啟「設定 → 資料」，點「立即備份」，在備份清單中對該檔案點「驗證」，再將產生的 `.db` 備份檔另存一份（複製到其他目錄或雲端）。
>
> **還原備份找不回可用的標籤**：{{VERSION}} 仍未提供標籤介面及標籤分組；即使還原升級前的備份，也無法在應用程式內使用舊標籤。本說明不承諾降級或還原路徑。詳見 [v0.2.63 的升級前備份說明](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63)。

## 日本語 — README.ja.md のアップデートについて

- v0.2.63–{{PREVIOUS_VERSION}} から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎます。{{VERSION}} では新しいデータ移行を追加しません。
- **v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）**：初回起動時に既存のタグとタスクのタグ紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。

> **アップデート前のバックアップ（旧タグデータを残したい場合）**：v0.2.62 以前で「設定 → データ」を開き、「今すぐバックアップ」を押し、一覧でそのファイルの「検証」を押して、生成された `.db` ファイルをもう一部別の場所（別フォルダーまたはクラウド）に保存してください。
>
> **バックアップを復元してもタグは利用できません**：{{VERSION}} には依然としてタグ UI やタグによるグループ化がありません。アップデート前のバックアップを復元しても、アプリ内で旧タグを利用することはできません。ダウングレードや復元の手順は保証しません。詳しくは [v0.2.63 のアップデート前バックアップ案内](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63) を参照してください。
