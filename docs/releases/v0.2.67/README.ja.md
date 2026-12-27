[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.67

列ヘッダーのグループ名が 160px の上限で途中から省略されなくなりました。列の残り幅いっぱいまで表示し、本当に入りきらないときだけ省略します。あわせて、列ヘッダー右側の不要な「+」を削除しました。

## 修正

- **余白があるのに早く省略されていた**：`board-column.css` の `.name { max-width: 160px }` がタイトルを 160px に制限していたため、320px 幅の列の右側が空いていました。
  - `max-width` を削除し `flex: 1 1 auto; min-width: 0` に変更。タイトルは件数バッジとメニューを除く残り全幅を使います；
  - 件数バッジと `⋯` メニューは `flex: none` にして右側に固定し、詰められないようにしました；
  - `overflow: hidden; text-overflow: ellipsis; white-space: nowrap` は維持。タイトルが利用可能幅を本当に超えたときだけ省略され、短いタイトルは省略されません。
- **ヘッダーの「+」を削除**：列内の先頭行に「タスクを追加」の行がすでにあるため、ヘッダーの加号は重複して場所を取っていました。列内でのタスク追加の動作と入力欄は変わりません。
- フロントエンドのテンプレートと CSS のみの変更で、データ、データベース構造、同期プロトコルは変わりません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.67-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.67-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.67-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.67-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.63–v0.2.66 から、旧タグのクリーンアップ移行が完了しているデータベースでアップデートする場合：既存のインストール先を引き継ぎます。v0.2.67 では新しいデータ移行を追加しません。
- **v0.2.62 以前から直接アップデートする場合（または旧タグのクリーンアップ移行が未実行のデータベースを使う場合）**：初回起動時に既存のタグとタスクのタグ紐付けを削除し、タグによるグループ化をセクションによるグループ化に変更します。

> **アップデート前のバックアップ（旧タグデータを残したい場合）**：v0.2.62 以前で「設定 → データ」を開き、「今すぐバックアップ」を押し、一覧でそのファイルの「検証」を押して、生成された `.db` ファイルをもう一部別の場所（別フォルダーまたはクラウド）に保存してください。
>
> **バックアップを復元してもタグは利用できません**：v0.2.67 には依然としてタグ UI やタグによるグループ化がありません。アップデート前のバックアップを復元しても、アプリ内で旧タグを利用することはできません。ダウングレードや復元の手順は保証しません。詳しくは [v0.2.63 のアップデート前バックアップ案内](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63) を参照してください。
- お知らせ：以前の修正（サイレント起動、メインウィンドウを開くときの状態、通知でのタスク名表示）はそれぞれのバージョンに含まれています。本バージョンは列ヘッダーのみの変更です。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP 実測（320px 幅の列、左 60 / 右 380）：
  - 修正前：短いタイトルの `.name` ボックス幅は 93px、上限 160px。ヘッダーに `.add` ボタンが 1 個。
  - 修正後：`.name` ボックス幅は 246px（67→313）、件数 325–341、`⋯` メニュー 347–370 で列の右内側余白に揃う。`.col-head .add` は **0**。
  - 長いタイトルを注入して確認：`clientWidth=246`、`scrollWidth=622`、計算値 `text-overflow: ellipsis` で省略表示。短いタイトルに戻すと `scrollWidth<=clientWidth` で省略なし。
- 実際のウィンドウのスクリーンショットで、長いタイトルがヘッダーの余り幅を使い必要なときだけ省略されること、件数とメニューが右寄せであること、タイトル行に「+」がなく列内の「タスクを追加」が残っていることを確認。
- `vue-tsc --noEmit`、vitest 67 テスト、本番ビルド、`gofmt`、`go vet ./app/...`、`go test ./app/...` がすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：異なる表示スケール／極端に狭い列幅での見た目、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.67)
