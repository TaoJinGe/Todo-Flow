[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.53

「インストールを押しても何も起きない」の根本原因を修正しました。インストーラーは管理者権限を要求するため、従来の起動方法では失敗していました。現在は正常にインストーラーが開きます。二重確認も廃止し、保存場所の表示と後片付けも追加しました。

## 修正

- **インストーラーが表示されない**：NSIS パッケージのマニフェストが Program Files への書き込みに昇格を要求する一方、旧コードは通常の `CreateProcess` で起動していたため OS が `ERROR_ELEVATION_REQUIRED (740)` で拒否していました。
  - 現在は `ShellExecute` + `runas` で起動し、**UAC** を確認するとウィザードが表示されます;
  - 検証：子プロセスのウィンドウタイトルは「Todo Flow 安装」、`MainWindowHandle` も有効（表示されている）。
- **二重確認ダイアログを廃止**：インストールを押すと直接インストーラーを起動します。ウィザードが `taskkill` でアプリを終了してから上書きするため、アプリ側で先に終了する必要はありません。

## 保存場所と後片付け

- **保存先を明示**：更新パネルにフルパスと **「フォルダーを開く」** ボタンを追加しました。
  - 既定：`%LOCALAPPDATA%\TodoFlow\updates\todoflow-0.2.53-windows-amd64-setup.exe`
  - ダウンロードフォルダーに置かない理由：配布元と SHA-256 を検証し、信頼できるパスからのみ起動するためです。
- **自動削除**：起動のたびに `updates` に残ったインストーラーを削除します。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.53-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.53-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.53-windows-amd64-setup.exe` を実行します。
2. UAC の確認で「はい」を選びます（Program Files への書き込みに管理者権限が必要）。
3. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
4. サイレントインストール：`todoflow-0.2.53-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.52 以前から：上書きインストールでデータは保持されます。
- アプリ内更新でも UAC が出ます（Program Files の仕様）。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 起動：`LaunchInstaller` は `ShellExecute("runas")` を使用。プロセスの `MainWindowTitle = "Todo Flow 安装"`、`MainWindowHandle` 非ゼロ（表示）を確認。
- 失敗経路：非昇格の `CreateProcess` は `ERROR_ELEVATION_REQUIRED` を返していたが、runas に置き換え済み。
- 後片付け：`NewUpdateService` の構築時に `CleanInstallers(dataDir)` が `updates` 内の `.exe/.msi` を削除。
- UI：更新パネルにフルパスと「フォルダーを開く」ボタンを表示。インストール時に確認ダイアログは出ません。
- ビルド：`gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際の UAC 確認後にウィザードを最後まで進めてアプリを再起動する全経路（ローカルではウィンドウ表示までのみ確認）；コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.53)
