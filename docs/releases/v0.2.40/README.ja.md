[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.40

「インストールを押したのにアプリが終了せず、上書きできない」問題を修正しました。アプリ内のインストールは先にアプリを終了し、インストーラー自身も残ったプロセスを終了します。

## 修正

- **アプリ内更新でインストールできない**：確認ダイアログは「インストールのためアプリを終了します」と表示していましたが、コードはインストーラーを起動するだけで**アプリを終了していませんでした**。そのため `todoflow.exe` がロックされたままでした。
  - `UpdateService.Install` はインストーラー起動後に `RequestQuit()` を呼び、アプリを正常終了させます（`app:before-quit` で未保存の本文は先に保存されます）。
  - インストーラーは独立プロセスとして起動するため、アプリ終了後も動き続けます。
- **インストーラーにアプリを閉じる手段がなかった**：ファイル書き込み前に**実行中の `todoflow.exe` を終了**し（`taskkill /F /IM todoflow.exe`、サイレント・失敗は無視）、600ms 待ってからコピーするようにしました。アプリを開いたまま手動でインストーラーを起動しても上書きできます。
- **メッセージを明確化**：完了トーストを「インストーラーを起動しました」から「アプリを終了してインストーラーを起動しています…」に変更（5 言語）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.40-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.40-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.40-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.40-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.39 以前から：上書きインストールでデータは保持されます。
- インストール手順とメッセージのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- インストーラーが残存プロセスを終了：`todoflow.exe` を起動（1 プロセス）してから `/S /D=C:\Temp\tf-install-test` で実行 → 終了コード `0`、`todoflow.exe` のプロセス数は **0**、対象フォルダーに `todoflow.exe` と `uninstall.exe` が書き込まれました（その後そのフォルダーのアンインストーラーで削除）。
- 起動処理：`update.LaunchInstaller` が独立プロセスを起動できることを単体確認（notepad で確認後に終了）。`Install` はその直後に `RequestQuit()` を呼びます。
- 5 言語のメッセージを更新し、`vue-tsc` と本番ビルドが成功。
- `gofmt`、`go vet`、`go test ./app/...`、vitest 67 テストが成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：アプリ内の「更新を確認 → ダウンロード → インストール」の完全な流れ（9MB のダウンロードが必要なため未実施）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.40)
