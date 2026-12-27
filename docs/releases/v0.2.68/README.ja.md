[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.68

「サイレント起動を有効にしているのに、起動するとメインウィンドウが出る」問題を修正しました。**手動でアプリを開く場合**も**ログイン時の自動起動**も、「起動時にサイレント起動」を有効にしていれば右下のトレイアイコンだけを表示します。メインウィンドウはショートカットまたはトレイアイコンのクリックでのみ表示されます。

## 原因

1. **起動時に 2 回起動されることがあった**：旧バージョンは Wails の自動起動を使い、`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` に `todo-flow`（`--silent` なし）という値名で登録していました。v0.2.41 以降は独自の `Todo Flow` 値（`--silent` 付き）に書き換えましたが、古い `todo-flow` を削除していませんでした。残っているとサインイン時に 2 つのインスタンスが起動し、2 つ目の単一インスタンスコールバックが「メインウィンドウを表示」を呼んでサイレント起動を壊していました。
2. **単一インスタンスのコールバックが常にウィンドウを表示していた**：`OnSecondInstanceLaunch` が常に `ShowWindow()` を呼び、1 つ目がサイレント／トレイのみで起動してウィンドウが隠れていても表示していました。

## 修正

- **古い／重複する起動項目を整理**：自動起動設定を適用するたびに HKCU Run を走査し、`Todo Flow` 以外で本アプリ（現在の exe パス、または旧 Wails 名 `todo-flow` で `todoflow.exe` を指すもの）を指す値を削除します。自動起動をオフにするときも実行されます。旧版の残骸による二重起動を防ぎます。
- **重複起動でサイレントが壊れなくなりました**：`Desktop.HandleSecondInstance()` を追加。主インスタンスがサイレント／トレイのみの起動でメインウィンドウが隠れている場合、2 つ目のインスタンスは**メインウィンドウを表示しません**（起動項目が同時に走る場合や、アイコンを再度ダブルクリックした場合もトレイのまま）。ショートカットやトレイアイコンのクリックでは従来どおり表示されます。サイレント以外の 2 回目の起動は既存ウィンドウを前面に出します。
- **文言を明確化（5 言語）**：「起動時にサイレント起動」の説明を「手動でアプリを開いたときもログイン時の自動起動でも、トレイアイコンのみ表示してメインウィンドウを開きません。ショートカットまたはトレイアイコンのクリックで表示します」に変更。新しい設定項目は追加していません。
- タスクデータ、DB 構造、同期プロトコル、サイレントモードのウィンドウ表示ルールは変更ありません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.68-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.68-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.68-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.68-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.63–v0.2.67 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎます。v0.2.68 では新しいデータ移行を追加しません。
- **v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）**：初回起動時に既存のタグとタスクのタグ紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。

> **アップデート前のバックアップ（旧タグデータを残したい場合）**：v0.2.62 以前で「設定 → データ」を開き、「今すぐバックアップ」を押し、一覧でそのファイルの「検証」を押して、生成された `.db` ファイルをもう一部別の場所（別フォルダーまたはクラウド）に保存してください。
>
> **バックアップを復元してもタグは利用できません**：v0.2.68 には依然としてタグ UI やタグによるグループ化がありません。アップデート前のバックアップを復元しても、アプリ内で旧タグを利用することはできません。ダウングレードや復元の手順は保証しません。詳しくは [v0.2.63 のアップデート前バックアップ案内](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63) を参照してください。
- 旧版が自動起動のオン時に `todo-flow` レジストリ値を残していた場合、アップデート後の初回起動で自動的に削除されます。以後の起動は 1 回だけです。
- 確認方法：設定 → 一般 / 起動方法 で「起動時にサイレント起動」を有効にします。ログイン時に自動で起動するには「自動起動」も有効にしてください。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 再現（修正前ビルド）：`general.startupSilent=true` で `--silent` のインスタンスを起動（自動起動を模擬）し、400ms 後に引数なしのインスタンスを起動するとメインウィンドウが表示された：`IsWindowVisible=true`。
- 修正後、同じ操作で `MainWindowHandle=0`、`IsWindowVisible=false`。
- レジストリ整理：現在の exe を指す `todo-flow` と `Todo Flow Stale` を一時登録し、アプリ起動後に両方削除されることを確認。自動起動オフ時は `Todo Flow` 値も残りません。
- 実際の自動起動を模擬：`general.startAtLogin=true` + `general.startupSilent=true` で 1 回起動すると、Run 値 `"C:\...\todoflow.exe" --silent` が書き込まれました。そのコマンドで起動すると `MainWindowHandle=0`、`IsWindowVisible=false`、`runtime-status.json` は `launchMode: "tray"`、`silentArg: true`。
- 追加の単体テスト：`TestCommandExecutable`、`TestIsStaleRunValue`、`TestSecondInstanceShowsWindow`。
- 検証後は `general.startAtLogin=false`、`general.startupSilent=false`、`launch.mode=normal` に戻し、テスト用レジストリ値も削除しました。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際の再起動によるエンドツーエンド確認（Run コマンドと模擬重複起動で確認）；別の旧インストール先の残留項目；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.68)
