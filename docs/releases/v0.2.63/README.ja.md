[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.63

ご要望どおり**タグ機能を完全に削除**しました。アップデート後、インポートしたタグは消え、タスク自体は失われません。

## 変更内容

- **カードと行**：タグのチップを表示しません。
- **タスク詳細**：タグ領域を全削除。日付チップ横の「新しいタグ」もありません。
- **クイック追加**：タイトルから `#タグ` を抽出しません。
- **インポート**（TickTick CSV など）：リスト・セクション・タスク・サブタスク・日付は従来どおり取り込みますが、**タグは作成しません**。
- **ボードのグループ化**：「タグでグループ化」を削除。
- **設定 → カードの項目**：日付 / 優先度 / サブタスク進捗のみ。
- **既存データ**：アップデート時に一度だけクリーンアップ
  - `DELETE FROM task_tags;`
  - `DELETE FROM tags;`
  - さらにタグでグループ化していたリストは「セクション」に戻します。

  **タスク・リスト・セクション・サブタスク・日付・リマインダーは影響を受けません。**

> **アップデート前のバックアップ（古いタグを残したい場合のみ）**：v0.2.62 以前のバージョンで「設定 → データ」を開き、「今すぐバックアップ」を押し、バックアップ一覧でそのファイルの「検証」を押してから、生成された `.db` ファイルをもう一部、別の場所（別フォルダーやクラウド）に保存してください。
>
> **バックアップを復元しても使えるタグは戻りません**：v0.2.63 は初回起動時に既存のタグとタスクのタグ紐付けを削除します。アップデート前のバックアップを v0.2.63 に復元しても使えるタグは戻りません。本バージョンはタグ UI とタグによるグループ化を削除したため、復元されたタグはアプリ内で表示も利用もできません。本記述はダウングレードや復元の手順を保証するものではありません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.63-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.63-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.63-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.63-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.62 以前から：既存のインストール先を引き継ぎ、タスクデータは保持されます。タグは初回起動時に削除されます。
- `tags` / `task_tags` テーブルは残します（旧クライアントと同期プロトコルの互換のため）。書き込み・表示は行いません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- マイグレーションテスト：`TestMigrationV5PurgesTags` でタグ 1 件、`task_tags` 1 件、`group_by='tag'` のリスト 1 件を作成し、再オープン後に `tags=0`、`task_tags=0`、`group_by='section'` を確認。
- UI 実測：`.card .tag` は **0**、詳細の `.tags-row` は存在せず、グループ化の選択肢は「セクション / なし / 優先度」のみ。
- `go vet ./app/...`、`go test ./app/...`、`vue-tsc`、本番ビルド、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：旧クライアント（v0.2.62 以前）と本バージョンの同期挙動、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.63)
