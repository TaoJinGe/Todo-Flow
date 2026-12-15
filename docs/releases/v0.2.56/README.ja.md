[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.56

ボード左上の検索ボックスの左端を、下の最初の列に揃えました。サイドバーに密着しません。

## 修正

- **検索ボックスが列より左にあり、はみ出していた**：コンテナが `left: 0` だった一方、列領域（`.scroller`）には 10px のパディングがあるため、検索ボックスが列の左端より 10px 外へ出ていました。
  - 現在は `left: 10px` にして、最初の列（タイトル・タスク追加行・カード）と正確に揃えています；
  - 右側の 320px は表示切替・並び替え用に確保したままで、狭いウィンドウでも重なりません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.56-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.56-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.56-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.56-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.55 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- 検索ボックスの左オフセット 10px のみの変更で、ロジックとデータは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 実測：検索ボックス `left = 60px`、最初の列 `left = 60px`（1920px 幅）、`aligned = true`。
- 右側コントロールと重ならない：検索ボックスの右端 520px、表示切替の左端 1374px、`overlap = false`。
- `vue-tsc`、本番ビルド、`gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：極端に狭いウィンドウ（<900px）で列幅が詰まったときの見え方、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.56)
