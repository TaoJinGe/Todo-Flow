[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.50

「グループを追加」欄がクリックできず入力できなかった問題を修正。検索は Enter で実行、次へ移動すると前の列は先頭に戻り、ヒットしたカードがはっきり強調されます。

## 修正

- **最後の列の「グループを追加」が押せず入力できない**：ボードの空白ドラッグ判定が「列の外にある要素はすべて空白扱い」だったため、入力欄を押しても `preventDefault()` でドラッグが始まり、フォーカスが入りませんでした。
  - 入力欄・ボタン・リンク・列追加エリア・検索欄・列メニューなどの操作要素は空白扱いしないようにしました。
  - 本当の空白でドラッグしてボードを動かす動作は維持。

## 検索の改善

- **Enter で検索**：入力中はジャンプしません（以前は 1 文字ごとに再検索してスクロールしていました）。**Enter** で確定し最初の結果へ移動、入力を空にすると検索状態を解除します。
- **前の列を先頭に戻す**：次の結果へ移ると、**前の結果がある列は先頭までスクロールし直します**。
- **ヒット強調**：移動して消えるだけではなくなりました。
  - **3px のアクセント枠 + 6px の光 + 淡い背景**を、次の結果へ移るか解除するまで**保持**します。
  - 最初のヒット時は 0.7 秒の軽い拡大/発光で、どのカードかすぐ分かります。
- `Enter` 確定、`‹ ›` で移動、`Esc` で解除。Shift+Enter は Enter と同じ動作になりました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.50-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.50-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.50-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.50-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.49 以前から：上書きインストールでデータは保持されます。
- 動作と見た目の変更のみで、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- グループ追加：「グループを追加」を押すと `.group-input` にフォーカスが入り（`document.activeElement` 一致）、中国語「测试分组」を入力でき、Esc で閉じてグループも作成されないことを確認。
- 検索タイミング：「看板」を入力しても `0/0` のままで強調なし、Enter で `1/1` になりカードが強調されることを確認。
- 強調の持続：数秒後も `.card.search-hit` が残存（1.6 秒で消えない）。
- 列の復帰：「验收」で検索（2 件・2 列）して次へ進むと、前の列の `.col-body` に `scrollTo({ top: 0 })` が記録されることを確認。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際のマウスで「次へ」を連続クリックしたときのスクロール感、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.50)
