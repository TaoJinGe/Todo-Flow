[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.70

v0.2.69 検索の 2 つの問題を修正しました。本文の一致で詳細が自動で開かなくなり、タスクカードを特定してハイライトするだけになりました。検索は IME の変換中には移動せず、入力停止から 600ms 後に移動します。ボードのリセットも**非表示になった時点**で完了するようにしたため、再度表示すると既にリセット済みの画面がそのまま現れ、ちらつきません。

## 修正

- **本文一致で詳細を自動的に開かなくなりました**：v0.2.69 では本文一致が `tasks.select()` を呼び、タスク詳細を開いていました。現在はライブ移動でも前/次でも、タスクカードまでスクロールし `.card.search-hit` の黄色い枠を付けるだけです。**カードを自分でクリック**してから詳細を開き、本文を確認してください。
- **IME／連続入力で 1 文字ごとに飛ばなくなりました**：IME の変換中（`compositionstart` → `compositionend`）は検索を送信せず、移動もしません。変換終了または最後の入力から **600ms 停止**してから最初の結果へ移動します。Enter は従来どおり即時移動できます。検索エリア外をクリックすると待機中のタイマーを取消し、検索を消去します。
- **ボードのリセットは非表示時に完了**：`window.resetBoardOnShow`（設定 → ウィンドウの動作 →「再表示時にボードをリセット」、既定オン）のリセットは、`ui.windowHidden` が false から true になった時（メインウィンドウが非表示になった直後）に実行され、検索・フィルター・ハイライトを消し、横スクロールを最左、各列を先頭へ戻します。再表示時には既にリセット済みの画面がそのまま現れ、開いてから一瞬で移動する現象は起きません。設定をオフにすると従来どおり前回のスクロールと検索状態を保持します。

## アップデートについて

- v0.2.63–v0.2.69 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎます。v0.2.70 では新しいデータ移行を追加しません。
- **v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）**：初回起動時に既存のタグとタスクのタグ紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。

> **アップデート前のバックアップ（旧タグデータを残したい場合）**：v0.2.62 以前で「設定 → データ」を開き、「今すぐバックアップ」を押し、一覧でそのファイルの「検証」を押して、生成された `.db` ファイルをもう一部別の場所（別フォルダーまたはクラウド）に保存してください。
>
> **バックアップを復元してもタグは利用できません**：v0.2.70 には依然としてタグ UI やタグによるグループ化がありません。アップデート前のバックアップを復元しても、アプリ内で旧タグを利用することはできません。ダウングレードや復元の手順は保証しません。詳しくは [v0.2.63 のアップデート前バックアップ案内](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63) を参照してください。

- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.70-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.70-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.70-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.70-windows-amd64-setup.exe /S`。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP 実測（表示中のウィンドウ）：タスクのみ選択して「导入」を入力すると、100ms ではハイライト/一致カードなし、800ms で `1/2` と一致カード；`compositionstart` 後に `CSV` を入力すると 100ms/800ms ともクエリ/ハイライト/移動なし；`compositionend` 後 100ms はまだ移動せず、800ms で `1/1`、`.card.search-hit` は「导入验收 001」、詳細は開いたまま；手動で pointerdown+click すると詳細が開き検索が消える；Enter は 80ms 以内に移動；外をクリックすると 700ms 後も検索は空のまま（タイマー取消済み）。
- 非表示時リセット：`scrollLeft` 150.4、1 列目 `scrollTop` 200、クエリ「导入」とボード+タスク選択（`1/4`、ハイライト）の状態で **`app:visibility(false)` だけ**を発行すると、true を発行する前に `scrollLeft=0`、全列 `scrollTop=0`、input 空、フィルターなし、ハイライトなしになった。続けて true を発行してもリセット状態を維持。`window.resetBoardOnShow=false` では同じ操作で非表示・再表示後もスクロールと検索状態を保持した。
- `go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npx vitest run`（76 テスト）、`npm run build`、`go test ./tools/releasecheck` が成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際の IME 候補ウィンドウ（合成 composition イベントで検証）；実際のマウスドラッグ／トラックパッド／Shift+ホイール操作後のリセット；実再起動；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.70)
