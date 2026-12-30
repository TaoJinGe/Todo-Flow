[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.71

メインウィンドウを再表示したときに古いボードが一瞬見える問題を解消しました。ウィンドウが見えている状態でボードをリセットして描画を終え、フロントエンドが確認してからバックエンドが実際に非表示にします。再表示時の最初のフレームはすでにリセット済みです。

## 修正

- **原因: WebView2 はウィンドウが非表示の間は再描画しません**。v0.2.70 では非表示後に DOM のスクロール/検索は消していましたが、最後に表示したフレームは古いスクロール位置のままでした。再表示時に WebView が古いフレームを先に出してから更新するため、ちらつき／読み込み中のような見え方が残っていました。
- **修正: 非表示の前にリセットし、1 フレーム描画してから隠す**:
  1. `HideWindow` は先に `Window.Hide()` せず、`app:before-hide` を送ります。
  2. `useAppBootstrap` は受け取って `ui.requestBoardReset()` を呼び、BoardView がボードを最左/各列の先頭へ戻し、検索・フィルター・ハイライトを消します。
  3. フロントエンドは `nextTick` + 2 回の `requestAnimationFrame`（リセット後のフレームを描画）を待ち、`app:hide-ready` を返します。
  4. `ConfirmHide()` はその確認後にだけ実際に非表示にします。200ms 確認がなければフォールバックで非表示にします。
- `window.resetBoardOnShow` がオフならイベントを送らず即時非表示にし、状態を保持します。トレイへの最小化も同じ `hideWindow(false)` 経路です。設定の既定値、UI のトグル、その他の機能は変わりません。

## アップデートについて

- v0.2.63–v0.2.70 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎます。v0.2.71 では新しいデータ移行を追加しません。
- **v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）**：初回起動時に既存のタグとタスクのタグ紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。

> **アップデート前のバックアップ（旧タグデータを残したい場合）**：v0.2.62 以前で「設定 → データ」を開き、「今すぐバックアップ」を押し、一覧でそのファイルの「検証」を押して、生成された `.db` ファイルをもう一部別の場所（別フォルダーまたはクラウド）に保存してください。
>
> **バックアップを復元してもタグは利用できません**：v0.2.71 には依然としてタグ UI やタグによるグループ化がありません。アップデート前のバックアップを復元しても、アプリ内で旧タグを利用することはできません。ダウングレードや復元の手順は保証しません。詳しくは [v0.2.63 のアップデート前バックアップ案内](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63) を参照してください。

- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.71-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.71-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.71-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.71-windows-amd64-setup.exe /S`。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 実際の `HideWindow()`/`ShowWindow()`（CDP からバインディングを呼び出し、visibility イベントの模擬ではない）で `requestAnimationFrame` を記録：非表示前のフレームは古い状態（`scrollLeft≈5.6`、1 列目 `scrollTop=200`、検索語「导入」、ハイライト 1）でしたが、`document.hidden=false` のままリセット後のフレーム（`scrollLeft=0`、全列 `scrollTop=0`、検索語なし、フィルターなし、ハイライトなし）が現れ、その後非表示になりました（非表示中はフレームなし）。`ShowWindow()` 後の最初の rAF フレームはすでにリセット済みでした。
- 同じ処理を `window.resetBoardOnShow=false` で実行：リセットイベントは発行されず、非表示/再表示の前後で `scrollTop=200`、検索語、フィルター選択、ハイライトが保持されました。
- `go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npx vitest run`（76 テスト）、`npm run build`、`go test ./tools/releasecheck` が成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：DevTools/CDP を付けない状態での目視（rAF ログで非表示前の最後のフレームがリセット済みであることを確認）；実際の IME 候補ウィンドウ；実再起動；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.71)
