[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.46

ボード上部に検索ボックスを追加しました。タイトルまたは本文でタスクを探し、その列のそのカードへ直接ジャンプでき、複数の一致は前後に切り替えられます。

## 新機能

- **上部の検索ボックス**（ボード左上の余白）：入力すると**タイトル**と**本文**を照合します（本文中の `[[tf:id]]` 内部マーカーは除去してから比較）。
- **自動ジャンプ**：一致すると横方向にその列へ、縦方向にそのカードへスクロールし、1.6 秒ハイライトします。本文一致の場合は詳細パネルも開き、その文をすぐ読めます。
- **複数一致の切り替え**：`現在/総数` を表示し、‹ › または `Enter` / `Shift+Enter` で移動、`Esc` でクリア。
- 検索対象は現在ボードに表示されている列のみで、データは変更しません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.46-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.46-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.46-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.46-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.45 以前から：上書きインストールでデータは保持されます。
- 検索 UI とローカル照合ロジックの追加のみで、タスクデータと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- タイトル一致：「看板列任务」で検索すると `1/1` と表示され、該当カードに `search-hit` のハイライトが付きました。
- 本文一致：一時タスクの本文に「这是一段正文内容用于搜索验证」を設定し、「正文内容」で検索すると `1/1`、カードがハイライトされ、詳細パネルが自動で開きました。
- 一致なし：存在しない語では `0/0` となり、ジャンプは発生しません。
- 一時タスクと本文は削除し、検索ボックスもクリア済みです。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：数百件規模での検索遅延、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.46)
