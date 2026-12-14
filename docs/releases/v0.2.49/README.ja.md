[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.49

検索ボックスをタイトルバー中央へ移動し、ボードを下に押さないようにしました。サイズも検索ボックスらしく拡大しています。

## 改善

- **位置**：検索ボックスをボード内からヘッダー（`待办` と右上の表示/並び替えコントロールの間の余白）へ移動し、絶対配置で中央に寄せて**ヘッダーの高さに影響させない**ようにしました。ボードと列の位置は検索ボックスが無かったときと完全に同じです（ヘッダー 44px、最初の列の上端 92px）。
- **サイズと見た目**：
  - 幅 `clamp(220px, 30vw, 460px)`、高さ 38px（従来 260×30）;
  - 角丸 12px、淡い影、フォーカスでアイコンがアクセント色になり、柔らかい光輪が出ます;
  - 入力文字 13px、カウンタは等幅数字で `1/12` が揺れません;
  - 前/次のボタンを 28×28 に拡大。
- **モード連動**：ボードモードのみ表示。リストに切り替えると消え、戻すと再表示（重複しません）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.49-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.49-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.49-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.49-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.48 以前から：上書きインストールでデータは保持されます。
- 検索ボックスの位置と見た目のみの変更で、検索ロジック・データ・同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- レイアウト実測：ヘッダー 44px、`.scroller` 上端 88px、最初の列の上端 92px —— v0.2.47（検索ボックス無し）と同一で、ボードを押し下げていないことを確認。
- 検索ボックスは 460×38px で `#board-search-slot`（ヘッダー中央）内に存在。
- モード往復：リストでは `.board-search` が 0、ボードでは 1 で slot 内（重複なし）。
- 検索回帰：「看板列任务」で `1/1`、カードがハイライト。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：狭いウィンドウ（<900px）で右側コントロールと重ならないか、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.49)
