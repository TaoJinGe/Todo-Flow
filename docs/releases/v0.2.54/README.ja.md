[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.54

インストーラーの既定のインストール先を **D ドライブ**（`D:\Program Files (x86)\Todo Flow`）に変更しました。D ドライブがない場合（または光学ドライブ・メディアなし）は従来の C ドライブへ自動で戻ります。

## 改善

- **既定のフォルダーを D に変更**：初回インストール時、**D が使用可能な固定ディスク**なら `D:\Program Files (x86)\Todo Flow` を既定にします。
- **賢いフォールバック**：D がない、光学ドライブ、メディア未挿入の場合は `C:\Program Files (x86)\Todo Flow` に戻るため、ドライブ文字の不在でインストールが失敗しません。
- **判定方法**：`GetDriveTypeW("D:\\")`（`3` = 固定ディスクのみ採用）。「ルートにファイルがあるか」より正確で、空の D ドライブも判定できます。
- **選択は可能**：ウィザードのフォルダーページで「参照」から C や任意のフォルダーを選べます。
- **アップデートは既存パスを維持**：インストール済みの場合はレジストリ `InstallLocation` を読み、D へ強制移行しません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.54-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.54-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.54-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. フォルダーページは既定で `D:\Program Files (x86)\Todo Flow`（D あり）または `C:\Program Files (x86)\Todo Flow`（D なし）。
3. 別の場所にしたい場合は「参照」で選択します。
4. サイレントインストール：`todoflow-0.2.54-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.53 以前から：前回のインストール先を引き継ぎ、データは保持されます。
- 既定のインストール先のみの変更で、アプリ本体・データ・同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- D なしのフォールバック：本機の D は空の光学ドライブ（`GetDriveType` = 5）。サイレントインストール後、レジストリは `InstallLocation = C:\Program Files (x86)\Todo Flow` を記録し、ファイルも書き込まれました。
- D 分岐：判定ドライブを一時的に C、対象を `C:\Temp\tfD\Todo Flow` に変えて再パッケージしサイレントインストールすると、そのパスが記録され `todoflow.exe` も存在しました（「固定ディスク → 任意フォルダー」分岐が動作することを確認）。
  （本機に実在の固定 D ドライブがないため、実際の D ドライブでの確認は未実施です。）
- 2 回のテストインストールは同梱のアンインストーラーで削除し、一時フォルダーと一時スクリプトも削除しました。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実機の 2 台構成（C + D）での既定パス、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.54)
