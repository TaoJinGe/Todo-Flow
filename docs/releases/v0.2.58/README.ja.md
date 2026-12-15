[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.58

検索ボックスをさらに 8px 右へ移動し、左端を列の**カード／タスク追加行**に揃えました。

## 修正

- **まだ列の中身より約 8px 左にあった**：前版は列の外枠（`.column`）に合わせていましたが、列には内部パディング（`col-head` 4px + `col-body` 8px）があるため、カード・追加行・タイトルはより右から始まります。
  - オフセットを `left: 10px` から `left: 18px` に変更；
  - 実測：検索ボックス左端 = カード左端 = 追加行左端 = **68px**（1920px 幅）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.58-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.58-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.58-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.58-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.57 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- 検索ボックスの 8px オフセットのみの変更で、ロジックとデータは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 実測：検索ボックス 68px、カード 68px、追加行 68px、`aligned = true`。
- `vue-tsc`、本番ビルド、`gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：列幅やフォントサイズ設定が異なる場合の見え方、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.58)
