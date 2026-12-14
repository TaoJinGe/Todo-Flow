[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.41

「起動時にサイレント起動」を追加し、名前変更欄が外側クリックで閉じない問題と、起動のたびに `Inbox 0` 列が現れる問題を修正しました。

## 新機能

- **起動時のサイレント起動**：設定 → 起動方法 → 「起動時にサイレント起動」。オンにすると自動起動のレジストリ値に `--silent` が付き、サインイン時は**トレイアイコンだけが表示され、メインウィンドウは開きません**。トレイやショートカットから画面を開けます。
  - 「自動起動」（一般 → 自動起動）が前提で、どちらも設定から随時切り替え可能です。
  - オフにすると通常のコマンドラインに戻り、サインイン時にウィンドウが開きます。

## 修正

- **名前変更中に空白をクリックしても終了しない**：入力欄の枠が残っていました。ボードの空白クリックは `preventDefault` を呼ぶためフォーカスが移らず `blur` が発火しないこと、さらに親が状態を閉じても列側が反応しなかったことが原因です。入力欄以外の `pointerdown` で確定・終了し、親の状態変化でも閉じるようにしました。
- **毎回 `Inbox 0` 列が現れる**：受信トレイは組み込みリスト（リスト未指定タスクの既定の置き場所）で、データベースから本当に削除できません。そこで**空のときは列を表示しない**ようにし、タスクを追加すると自動で表示（非表示解除）されます。右クリックから手動で非表示にもできます。
- **診断**：`runtime-status.json` に `launchMode` と `silentArg` を追加しました。

## 「使用頻度順」について

v0.2.39 で実装済みで、**設定 → 外観 →「使用頻度で並べ替え」**で切り替えられます（既定はオフ）。仕組み：

1. **カウント**：列内でタスク作成・完了・詳細表示を行うと、その列の使用回数が 1 増えます。保存はローカルのみ（`localStorage["tf.listUsage"]`）で、アップロードされません。
2. **並べ替え**：オンのとき使用回数の多い順に並びます。最も使う列が左端、2 番目がその次、最少が最後。**同数なら手動で並べた順を維持**します。
3. **手動ドラッグ**：オンでも有効ですが、次に使用回数が変わると再並べ替えされます。完全に手動にしたい場合はオフにしてください。
4. カウントのリセット：専用ボタンは未実装です。必要なら追加します。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.41-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.41-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.41-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.41-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.40 以前から：上書きインストールでデータは保持されます。
- 新しい設定 `general.startupSilent`（既定オフ）。自動起動は `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo Flow` に自前で書き込み、`--silent` を付けられるようにしました。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- サイレント起動：「自動起動」と「起動時にサイレント起動」をオンにするとレジストリ値が `"...\todoflow.exe" --silent` に。`--silent` で起動すると `runtime-status.json` に `launchMode: "tray"`、`silentArg: true` が記録され、ページは `document.visibilityState = "hidden"`（ウィンドウ非表示）。検証後は両方オフに戻し、レジストリ値も削除済み。
- 名前変更：列タイトルをクリックすると `.rename-input` にフォーカス。空白をクリックすると消える。
- 受信トレイ：空のときは `inbox` 列が表示されず、タスクを追加すると非表示が解除される。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際に再起動してのサイレント自動起動、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.41)
