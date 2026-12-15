[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.60

検索のハイライトを**現在位置の 1 件だけ**に変更し、「最初へ」ボタンをページ送りの右端へテキスト付きで移動しました。

## 修正

- **すべての一致がハイライトされ、現在位置が分からない**：v0.2.59 はキーワードをすべてのカードに渡していたため、含むカードがすべて黄色になっていました。
  - 現在は**現在の結果のカードだけ**にキーワードを渡します；
  - `‹` / `›` や `«` で移動したときにだけハイライトが移ります（確認済み：「验收」で検索すると `导入验收 001` の「验收」だけが黄色、次へで別タスクへ移動）。

## 改善

- **`« 第一条` を右端へ**：順序は `入力欄 → 1/2 → ‹ → › → « 第一条`。
- **ボタンにテキスト**：アイコンだけではなく「第一条 / 第一條 / First / Primero / 最初」と表示し、ツールチップも用意。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.60-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.60-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.60-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.60-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.59 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- ハイライト範囲とボタンの位置・文言のみの変更で、データと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 単一ハイライト：「验收」（2 件）で検索すると `.search-mark` は 1 件だけ、カード `8f09b17d…` 内。次へで `2b9368b9…` に移り、やはり 1 件。
- ボタン位置：検索バーの子要素順は `box → counter → icon(‹) → icon(›) → first-btn`、ラベルは「« 第一条」。
- `vue-tsc`、本番ビルド、`gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：本文内の一致ハイライト（未実装。本文一致は詳細を開くのみ）、狭いウィンドウでのボタン折り返し、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.60)
