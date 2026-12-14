[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.44

ボードのカードタイトルは最大 6 行まで表示し、それ以上は省略記号で切り詰めます。全文はタスク詳細で確認できます。

## 改善

- **長いタイトルでカードが縦に伸びない**：カードのタイトルは **6 行**まで（`-webkit-line-clamp: 6`）にし、末尾は「…」になります。カードの高さが安定し、列でより多くのタスクが見えます。
- **全文は引き続き確認可能**：カードをクリックして詳細パネルを開けば、完全なタイトルを表示・編集できます。リスト表示・詳細パネル・検索結果は変更していません（これらは全文表示が適切です）。
- **フォントサイズ設定と両立**：固定高さではなく行数制限なので、文字を大きくしても 6 行のままです。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.44-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.44-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.44-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.44-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.43 以前から：上書きインストールでデータは保持されます。
- カードタイトルの表示高さのみの変更で、保存されているタイトル文字列は切り詰めも変更もしていません。データモデルと同期プロトコルも変更ありません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 超長タイトルを注入して確認：カードタイトルは **6 行**（14px 時で高さ 113px / 行高 18.9px）で描画され、`scrollHeight 378 > clientHeight 113` から省略記号付きの切り詰めを確認。
- 検証用の一時タスクは削除し、ボードは元の 3 枚のカードに戻りました。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：最大 20px のフォントサイズで 6 行が列を埋めたときの見た目、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.44)
