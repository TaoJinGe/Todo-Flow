[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.64

「サイレント起動を有効にしているのに、起動するとメインウィンドウが表示され、タスクバーにもボタンが出る」問題を修正しました。サイレント起動を有効にすると、起動時は通知領域のトレイアイコンだけで、メインウィンドウもタスクバーのボタンも表示されません。

## 修正

- **サイレント起動でもウィンドウが表示されていた**：閉じる前にウィンドウが最大化されていた場合（`window-state.json` の `maximised: true`）、「前回の状態を記憶」により Wails が最大化状態でウィンドウを作成します。Wails は最大化を `ShowWindow(SW_MAXIMIZE)` で復元するため、`Hidden` だったウィンドウがそのまま表示され、タスクバーにもボタンが作られていました。
  - 今回の起動で非表示になる場合（`--silent` または `launch.mode=tray`）は、**最大化／最小化の起動状態を適用しない**ようにしました；
  - 保存された最大化状態は失われません：初めてトレイやショートカットからウィンドウを開くときに最大化を復元します；
  - ウィンドウが一度も表示されていない間は、非表示ウィンドウの一時的な位置・サイズで `window-state.json` を上書きしないため、非表示のまま終了しても前回の状態は残ります。
- トレイアイコン、右クリックメニュー、グローバルショートカットは従来どおりです。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.64-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.64-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.64-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.64-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.63 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- 起動時にトレイだけにするには、設定 → 一般／起動方法 の「自動起動」と「起動時にサイレント起動」の両方を有効にしてください。サイレント起動だけ有効で自動起動が無効の場合、Run レジストリ項目は書き込まれず、ログイン時に起動しません。
- 既存の Run 項目に `--silent` が付いていない場合は、一度起動するかどちらかのスイッチを切り替えると `--silent` 付きに修正されます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 再現条件：`window-state.json` が `maximised: true`、`window.restoreLastState=true`、`launch.mode=normal`、`--silent` で起動。
- 修正前：起動約 0.4 秒後にウィンドウが表示（`IsWindowVisible=true`、タスクバーにボタンが出る）。
- 修正後：`--silent` で起動すると `MainWindowHandle=0`、`IsWindowVisible=false`；`runtime-status.json` は `launchMode: "tray"`、`silentArg: true`、`trayReady: true`。
- 初回表示：二つ目のインスタンスを起動して単一インスタンスのフォーカスを発生させると、ウィンドウは `IsWindowVisible=true` かつ `IsZoomed=true`（最大化を復元）になり、`window-state.json` は `maximised: true` のままでした。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際の PC 再起動（ログイン時の Run 項目）によるエンドツーエンド確認、マルチモニター／DPI の組み合わせ、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.64)
