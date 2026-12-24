[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.66

右下にたまに表示され「ピッ」と鳴るものの、どのタスクか分からない通知は**1 日 1 回の期限切れリマインダー**でした。これまでは「任务提醒 · N」と件数だけを表示していましたが、今回の修正で具体的なタスク名を表示します。

## 修正

- **期限切れリマインダーが件数だけでタスク名を出していなかった**：`fireOverdueReminders` の通知はタイトルがアプリ名 `Todo Flow`、本文が「任务提醒 · 3」だけでした。
  - タイトルを「逾期任务（期限切れのタスク）」に変更；
  - 本文に期限順で**最大 3 件のタスク名を 1 行ずつ**表示し、4 件目以降は「他 N 件」を追加；
  - 「通知内容を隠す」がオンの場合は従来どおりカテゴリ名のみで、タスク名は表示しません。
- **毎日の要約も具体化**：タイトルを「今日待办（今日）」にし、当日・期限切れタスクの上位 3 件のタイトルを列挙し、それ以上は「他 N 件」を追加します。
- 期限付きタスクのリマインダー（「タスクのリマインダー」＋タスク名）と習慣リマインダー（「習慣のリマインダー」＋習慣名）は元から名前が入っており変更ありません。
- タスクデータ、データベース構造、同期プロトコルは変更ありません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.66-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.66-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.66-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.66-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.65 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- 期限切れリマインダーは引き続き 1 日最大 1 回です。アップデート後の初回起動で新形式の通知が出ます（その日まだ出ていない場合）。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 単体テスト：`go test ./app/reminder` に `TestOverdueNotificationListsTaskTitles`（期限切れ 4 件 → 3 件の名前 +「他 1 件」）、`TestDailyDigestNotificationListsTaskTitles`、`TestOverdueNotificationHidesContent` を追加し、すべて成功。
- 実際のシステム通知（Windows の通知データベース `wpndatabase.db` で確認）：一時的に日次要約を有効にし時刻を 00:00 にして起動したところ、新しい Toast が 2 件記録されました。「逾期任务」の本文は `看板列任务 / 导入验收 001 / ICS导入验收`（1 行ずつ）、「今日待办」の本文も同じ 3 件。XML には `<text><![CDATA[逾期任务]]></text>` と複数行の CDATA 本文が含まれます。テスト後は `notifications.dailyDigest=false`、`dailyDigestTime=09:00`、`habitReminder=true` を復元し、今回書き込んだ `overdue:2026-12-25` / `digest:2026-12-25` の重複防止キーを削除し、`window-state.json` も元に戻しました。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：4 件以上ある場合の実際の Toast レイアウト（単体テストで「他 N 件」を確認、複数行 XML は検証済み）、「通知内容を隠す」オンの実際の Toast（単体テストで本文マスクを確認）、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.66)
