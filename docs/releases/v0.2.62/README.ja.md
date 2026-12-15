[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.62

タスク詳細で**タグ編集**が復活しました。カードに表示されるタグ（`download-ebook` など）を、タスクを開いて確認・追加・削除できます。

## 修正

- **カードにはタグがあるのに詳細では見えず編集もできない**：ミニマル詳細への刷新でタグ選択（`TagPicker.vue`）が削除され、カード上の表示だけが残っていました。
  - 詳細の日付行に**タグ領域**を追加：付与済みタグはチップ表示、`×` で即削除；
  - 「新しいタグ」ボタンでドロップダウンを開き、既存タグを選択するか、名前を入力して Enter で**作成して付与**；
  - パネル外のクリックまたは `Esc` で閉じます。

## 使い方

1. 任意のタスクを開きます。
2. 日付チップの右がタグ領域です（空のときは「新しいタグ」）。
3. 名前を入力 → 「タグ「…」を作成」が出たら Enter。既存タグをクリックしても付与できます。
4. 付与済みチップの `×` で解除。カードと行は即時更新されます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.62-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.62-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.62-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.62-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.61 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- フロントエンドの編集入口追加のみで、既存の `TaskService.Update` / `TagService.Create` を再利用します（新規 API・スキーマ変更なし）。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- タグ行の表示：`.tags-row` が存在し、ボタンは「New tag」。
- 作成と付与：名前を入力すると作成候補が出て、クリック後は詳細のチップが `["测试标签"]`、同じカードの `.tag` も同値。
- 解除：チップの `×` で `[]` に戻る。
- 閉じる：本文の空白をクリックすると `.pop` が消える。
- テストデータは削除済み（一時タグ行を削除し、状態とカウントを復元）。
- `vue-tsc`、本番ビルド、`gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：タグ色のカスタマイズ（新規タグは色なし）、タグ管理ページ（タグ自体の改名・削除）；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.62)
