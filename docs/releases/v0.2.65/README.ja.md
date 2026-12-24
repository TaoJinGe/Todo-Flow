[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.65

サイレント起動がすべてのコールドスタートに適用されるようになり、「メインウィンドウを開くときの状態」が、ショートカットまたはトレイアイコンのクリックで開くときの表示方法を決めるようになりました（サイレント起動がオフのときの起動時にも適用）。

## 動作の変更

- **サイレント起動がすべてのコールドスタートに適用**：設定 → 一般 / 起動方法 の「起動時にサイレント起動」をオンにすると、exe のダブルクリック・スタートメニュー・ログイン時の自動起動のいずれでも、アプリが起動していない状態では右下のトレイアイコンだけが表示されます（メインウィンドウもタスクバーのボタンも出ません）。
  - 「自動起動」の有効化は不要になりました。サイレント起動だけをオンにしても手動起動はトレイに隠れ、両方をオンにするとログイン時もサイレント起動します。
  - すでに起動している場合は、再度 exe を起動すると既存のメインウィンドウが前面に出ます（単一インスタンス）。
- **「メインウィンドウを開くときの状態」が呼び出し時の表示を決定**：グローバルショートカット（既定 `Ctrl+Shift+Space`）とトレイアイコンのクリックは同じ経路を通り、効果は完全に同じです。サイレント起動がオフのときの起動表示もこの設定に従います：
  - 通常ウィンドウ：ウィンドウ表示（前回最大化で閉じていても通常ウィンドウに戻す）；
  - 最大化：毎回最大化で開く；
  - 前回閉じたときの状態を復元：前回閉じたときの状態（最大化など）を復元；
  - トレイのみ / 最小化：起動時の形態として残し、トレイやショートカットから開くときは前回のウィンドウ状態を復元。
- **トレイに隠す前に状態を保存**：ウィンドウを隠す前に `window-state.json` を保存するため、「前回閉じたときの状態を復元」は実際に閉じたときの最大化／通常状態を使います。
- **再起動不要**：`launch.mode` の「再起動が必要」表示を廃止しました。変更後は次にメインウィンドウを開いたときから新しい表示になります。
- タスクデータ、データベース構造、同期プロトコルは変更ありません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.65-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.65-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.65-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.65-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.64 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- これまでサイレント起動だけをオンにしていた場合（自動起動オフ）、手動でアプリを開いてもトレイに隠れるようになります。ショートカットまたはトレイアイコンのクリックで表示してください。
- 既存の Run 項目に `--silent` が付いていない場合は、一度起動するかどちらかのスイッチを切り替えると `--silent` 付きに修正されます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- サイレント起動（手動コールドスタート、`--silent` なし）：`general.startupSilent=true`、`launch.mode=normal` で `todoflow.exe` を直接起動すると `MainWindowHandle=0`、`IsWindowVisible=false`；`runtime-status.json` は `launchMode: "tray"`、`silentArg: false`、`trayReady: true`。
- 呼び出し時の状態（単一インスタンスの2回目起動で `ShowWindow` を実行。トレイクリック／ショートカットと共通）：`normal` → 表示・非最大化、`maximized` → 表示・最大化、`last` で `maximised:true` → 表示・最大化、`last` で `maximised:false` → 表示・非最大化。
- トレイに隠して再度開く：`WM_CLOSE` 後は `IsWindowVisible=false`、`window-state.json` に `maximised:true` を保存。再度起動して単一インスタンスで呼び出すと `IsWindowVisible=true`、`IsZoomed=true`。
- サイレント起動オフ時：`todoflow.exe` を実行するとウィンドウが表示され、`normal` → 非最大化、`maximized` → 最大化、`last`（最大化保存）→ 最大化。
- UI 文言（CDP で確認）：起動方法ページに「メインウィンドウを開くときの状態」「メインウィンドウを開くときの表示方法」「前回閉じたときの状態を復元」「起動時にサイレント起動」が表示され、一般ページにも更新後の説明が出ます。
- 新設の `app/platform/window_start_test.go`：非表示起動が最大化 StartState を使わないこと、`startupSilent`/`last` の優先順位、通常ウィンドウが前回の最大化を無視すること、`last` が最大化／通常を復元すること、`hiddenStart` の判定をカバー。
- `gofmt`、`go vet ./app/...`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際の PC 再起動（ログイン時の Run 項目）によるエンドツーエンド確認、本自動化では物理的なトレイクリックやグローバルショートカットの注入は行っていません（共通の `ShowWindow` 経路を単一インスタンス経由で確認）；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.65)
