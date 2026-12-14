[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.42

インストールを押すとウィンドウが白くなり「応答なし」になる問題を修正しました。アプリは自分で終了せず、インストーラーがインストール開始時に終了させます。

## 修正

- **インストールを押すと白画面・応答なし**：v0.2.40 ではインストーラー起動後にアプリ自身が `RequestQuit()` を呼んでいましたが、その終了がフロントエンドの呼び出し処理中に走るため、WebView とメインプロセスが互いに待ち合い、UI がスピナー付きの白画面で固まりました。
  - 現在はアプリは**インストーラーを起動してすぐ戻るだけ**（終了もブロックもしない）ので、UI は応答したままです。
  - 終了はインストーラーが担当します。インストール手順に入ると `taskkill /F /IM todoflow.exe` を実行し、600ms 待ってからファイルをコピーします。順序はご希望どおり「**先にインストーラーが表示 → バックグラウンドでアプリを終了 → インストール続行**」です。
  - 途中でキャンセルすればアプリはそのまま残ります。
- **メッセージ更新**：確認ダイアログは「インストーラーを起動します。インストーラーがアプリを終了してから上書きインストールします。続けますか？」、完了トーストは「インストーラーを起動しています…」に（5 言語）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.42-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.42-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.42-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.42-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.41 以前から：上書きインストールでデータは保持されます。
- インストール手順とメッセージのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- インストーラーの動作：`todoflow.exe` を起動（1 プロセス）してから `/S /D=C:\Temp\tf-install-242` を実行 → 終了コード `0`、`todoflow.exe` のプロセス数は **0**、対象フォルダーに `todoflow.exe` と `uninstall.exe` が書き込まれました（その後アンインストーラーで削除）。
- コード経路：`UpdateService.Install` は「インストーラー起動 → 戻る」だけで、`RequestQuit()` を呼ばなくなったため、フロントの await は即座に解決しハングしません。
- 5 言語の確認ダイアログとトーストを更新し、`vue-tsc` と本番ビルドが成功。
- `gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストが成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：アプリ内の「更新を確認 → ダウンロード → インストール」を実際に通すこと（9MB のダウンロードが必要なため未実施）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.42)
