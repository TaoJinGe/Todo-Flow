[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.52

検索に「Enter で検索」のヒントを追加し、どこかをクリックするとハイライト解除。さらに、同時にスクロール位置を保てる列は 1 つだけになりました（別の列をスクロール・操作すると前の列は先頭へ戻ります）。

## 改善

- **入力中のフィードバック**：入力欄の右に **「Enter で検索」** の小さなピルが出て、Enter を押すと消えて `現在/総数` に切り替わります。「入力したのに何も起きない」がなくなります。
- **どこかをクリックでハイライト解除**：ヒット後はカードがハイライトされ、**検索ボックス以外のどこかをクリックすると即座に解除**されます（検索ボックス内のクリックでは解除せず、そのまま前後移動できます）。キーワードは残るので `‹ ›` も使えます。
- **次の結果へ移ると前の結果を完全にリセット**：前の結果の列（**同じ列でも**）を先頭まで戻し、前のハイライトを外してから、新しい結果を定位・ハイライトします。
- **ボード全体の「1 列だけスクロール」ルール**：
  - ある列をスクロールした後、**別の列をスクロール**すると前の列は先頭へ戻ります;
  - 別の列での**クリック / 編集 / タスク追加 / 完了**でも同じです;
  - **グループ追加**やボードの空白クリックも同様です;
  - 検索の自動スクロールもまったく同じルールで動きます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.52-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.52-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.52-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.52-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.51 以前から：上書きインストールでデータは保持されます。
- 検索のフィードバックと列スクロールの挙動のみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- Enter ヒント：`不会命中` を入力すると「按回车搜索」のピルが出て、Enter で消えてカウンタ（例 `1/1`）に切り替わることを確認。
- ハイライト解除：ヒット後 `search-hit` は 1、別の場所をクリックすると 0。
- 列間リセット（スクロール）：A 列を 300 にして B 列をスクロール → A は 0 に戻る。
- 列間リセット（クリック）：A 列を 400 にして B 列を押下 → A は 0 に戻る。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：8 列すべてが長い状態で実マウスにより連続スクロール/切り替えしたときの操作感、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.52)
