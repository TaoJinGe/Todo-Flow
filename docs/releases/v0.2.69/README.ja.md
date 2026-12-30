[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.69

検索がより正確になり、メインウィンドウの再表示もすっきりしました。検索に **ボード / タスク / 本文** の複数選択フィルターが付き、入力すると自動で最初の一致へ移動します。また、メインウィンドウが非表示から再表示されるたびにボードを最左端・先頭へ戻して検索状態を消去し、このリセットは設定でオフにできます。

## 新機能と改善

- **3 つの検索フィルターボタン**：検索ボックスの右側に「ボード」（ボード／セクションの列タイトル）、「タスク」（タスクタイトル）、「本文」（タスクのメモ）を配置。複数同時に選択でき、1 つ以上選ぶと入力中に**ライブ検索し、最初の一致へ自動で移動します（Enter 不要）**。
- **優先順位**：複数選択時は **ボードの列タイトル → タスクタイトル → タスク本文** の順。前へ／次へ、最初へ戻る、件数表示はすべて絞り込んだ結果の中を巡回します。列タイトルの一致ではその列へ移動し、タイトル内の一致文字をハイライトします。
- **検索エリア外をクリックすると消去**：空白、任意のタスクカード、サイドバー、その他の UI をクリックすると、検索語・3 つのフィルター選択・検索ハイライトがすべて即座に消えます。
- **再表示時にボードをリセット**：設定 → ウィンドウの動作に「再表示時にボードをリセット」（**既定でオン**）を追加。メインウィンドウが非表示から再表示されるたび（グローバルショートカット、トレイクリックなどどの入口でも）、ボードは最左端、各列は先頭へ戻り、検索語・フィルター選択・ハイライトが消去されます。オフにすると前回のスクロール位置と検索状態を保持します。

## アップデートについて

- v0.2.63–v0.2.68 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎます。v0.2.69 では新しいデータ移行を追加しません。
- **v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）**：初回起動時に既存のタグとタスクのタグ紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。

> **アップデート前のバックアップ（旧タグデータを残したい場合）**：v0.2.62 以前で「設定 → データ」を開き、「今すぐバックアップ」を押し、一覧でそのファイルの「検証」を押して、生成された `.db` ファイルをもう一部別の場所（別フォルダーまたはクラウド）に保存してください。
>
> **バックアップを復元してもタグは利用できません**：v0.2.69 には依然としてタグ UI やタグによるグループ化がありません。アップデート前のバックアップを復元しても、アプリ内で旧タグを利用することはできません。ダウングレードや復元の手順は保証しません。詳しくは [v0.2.63 のアップデート前バックアップ案内](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63) を参照してください。

- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.69-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.69-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.69-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.69-windows-amd64-setup.exe /S`。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 単体テスト：`boardSearch` の 8 ケースで ボード→タスク→本文 の優先順、複数選択、タイトルと本文が両方一致するタスクの 2 層、サブタスクマーカーの除去、ハイライト分割を確認。`npx vitest run` は 76 テスト成功。
- CDP 実行：「导入」を入力して未選択なら「先に検索範囲を選択」だけ表示。ボードのみで `1/2` となり「导入清单」の列タイトルがハイライト。タスクを追加すると `1/4`、次へで 2 番目の列タイトル、さらに次へでタスクタイトルのハイライト。全選択で `1/4` と最初の一致へ戻る。タスクカードで pointerdown すると `input.value`、3 フィルター、`.search-mark` がすべて消える。
- リセット検証：`scrollLeft=150.4`、1 列の `scrollTop=200`、検索語「导入」とボード+タスク選択の状態で `app:visibility(false→true)` を発生させると `scrollLeft=0`、全列 `scrollTop=0`、検索語なし、フィルターなし、ハイライトなしになった。`window.resetBoardOnShow=false` では同じ操作でスクロールと検索状態がすべて保持された。ウィンドウ設定に「再表示時にボードをリセット」の説明付きトグルが表示される。
- `gofmt`、`go vet ./...`、`go test ./...`、`vue-tsc --noEmit`、本番ビルドが成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際のマウスドラッグ／Shift+ホイール／トラックパッド操作のたびのリセット（CDP で実際の `scrollLeft`/`scrollTop` を設定してリセットを確認）；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.69)
