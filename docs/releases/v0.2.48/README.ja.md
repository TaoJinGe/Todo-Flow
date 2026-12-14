[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.48

リストモードが 900px に制限されなくなり、タスクリストがウィンドウ全体を埋めます。

## 修正

- **リストモードで右半分が空白**：`TaskRows` のコンテナに `max-width: 900px` が固定されていたため、広いウィンドウでもリストは左側だけを占め、スクロールバーも 900px の位置に留まっていました。
  - `width: 100%` に変更し、ウィンドウに合わせて広がります。
  - 日付や優先度などの右側情報はウィンドウ右端に、スクロールバーも右端に来ます。
- ボードモードは変更なし（列は元々横に並びます）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.48-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.48-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.48-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.48-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.47 以前から：上書きインストールでデータは保持されます。
- リストコンテナの幅のみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- リストモード実測：`.rows` の幅は 1486px で `.view-body` と一致（変更前は 900px に制限）。
- スクリーンショットで、リストがウィンドウを埋め、日付が右寄せ、スクロールバーが右端にあることを確認。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：2K/4K 画面で行が長すぎる場合の読みやすさ、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.48)
