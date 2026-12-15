[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.59

検索のヒットを**一致した文字**のハイライト（淡い黄色の背景）に変更し、カード全体の枠線は廃止しました。検索バーには **« 最初の結果へ戻る** ボタンを追加しています。

## 改善

- **文字そのものをハイライト**：以前はカード全体をアクセント色で囲んでいたため、どの文字が一致したか分かりませんでした。現在は**一致部分だけ**を `<mark>` で囲み、淡い黄色の背景を付けます。
  - カードタイトル内の一致語をすべてマーク；
  - リンク・本文・その他の文字は変更しません；
  - ダークテーマでは明るい黄色 + 濃い文字でコントラストを確保。
- **`«` 最初の結果へ**：`1/12 ‹ ›` の前に新しいボタンを追加。1 クリックで最初のヒットへ戻ります（結果があるときのみ有効）。
- 検索バー以外をクリックすると従来どおり**ハイライト状態を解除**（黄色が消える）し、キーワードは残ります。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.59-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.59-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.59-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.59-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.58 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- ハイライト表示とボタン追加のみの変更で、データと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 文字ハイライト：「看板」で検索すると `<mark class="search-mark">看板</mark>` が生成され、背景色は `rgba(255, 214, 10, 0.42)`。旧来のカード枠クラス `.card.search-hit` は **0 件**（削除済み）。
- 複数一致：「验收」で 2 件、カードタイトル内の「验收」がマークされる。
- クリックで解除：カードをクリックすると `.search-mark` は 0 になる。
- `«` ボタン：カウンタ `1/2` → 次へで `2/2` → 「最初へ」で `1/2` に戻る。
- `vue-tsc`、本番ビルド、`gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：本文内の一致ハイライト（今回はカードタイトルのみ。本文一致は詳細を開くだけ）；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.59)
