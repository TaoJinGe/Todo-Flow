[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.55

更新のダウンロード中に右側へ「ダウンロード中 0% / 25% / 50%…」が積み上がる問題を修正しました。進捗は更新パネルのみに表示します。

## 改善

- **25% ごとのトーストを廃止**：ダウンロード中は**開始時**と**完了時**に 1 件ずつだけ表示し、途中の進捗は「設定 → ソフトウェア更新」のプログレスバーだけに表示します。
- これまでは起動時のグローバルリスナーが `percent % 25 === 0` ごとにトーストを出しており、1 回のダウンロードで 5〜6 枚積み上がってボードを覆っていました。
- トーストは従来どおり 1 件ずつ閉じられます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.55-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.55-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.55-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C に戻ります）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.55-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.54 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- トーストの頻度のみの変更で、ダウンロード・進捗バー・インストール手順は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- コード検索：`frontend/src` に進捗トーストのロジックは残っていません（`useAppBootstrap.ts` の `percent % 25 === 0` ブロックを削除）。残るのはパネルのプログレスバーと「ダウンロード完了」の 1 件のみ。
- `vue-tsc`、本番ビルド、`gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際に 9MB をダウンロードしたときの表示（本機では完全なダウンロードを実行していません）、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.55)
