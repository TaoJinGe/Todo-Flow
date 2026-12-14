[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.45

「列を非表示」機能を廃止しました。列メニューから「この列を非表示」が消え、ボード上の「N 列を非表示中、クリックで復元」も表示されません。

## 変更

- **列メニューは 3 項目のみ**：編集 / この列を空にする / この列を削除。
- **関連する状態を削除**：`hiddenLists`、`board.hiddenColumns` 設定、復元ボタン、非表示関連の翻訳をすべて削除しました。以前に非表示にした列は再表示されます（機能自体がないため）。
- **受信トレイのルールは維持**：空の受信トレイは列を占有しません（起動時に `Inbox 0` を出さない）。タスクが入れば自動で表示されます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.45-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.45-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.45-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.45-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.44 以前から：上書きインストールでデータは保持されます。
- データベースに残る `board.hiddenColumns` の値は保持されますが読み込まれません（無害）。以前に非表示にした列は再表示されます。
- 列の削除の意味は変わりません：通常のリストはゴミ箱へ（復元可能）、受信トレイはタスクを空にするだけです。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 列の右クリックメニューは `["編集","この列を空にする","この列を削除"]` となり、非表示項目はなく、`.restore-columns` ボタンも存在しません。
- コード検索：`frontend/src` に `hideList` / `unhideLists` / `hiddenColumns` の参照はなく、`app/settings/schema.go` から `board.hiddenColumns` を削除しました。
- 空の受信トレイは列を表示しません（従来のルールを維持）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.45)
