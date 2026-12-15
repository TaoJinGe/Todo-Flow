[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.61

タスクを開いて見るだけでは使用頻度の並び替えに数えなくなりました。数えるのは**作成 / 完了 / 編集 / 削除**だけです。

## 修正

- **見ただけで列が先頭に飛ぶ**：使用頻度ソートが「詳細を開く」も 1 回と数えていたため、ボードを見て回るだけでその列が加算され、数クリックで左端へ移動していました。
  - **詳細を開くのは一切カウントしません**（何回でも）;
  - データを変える操作だけ +1：**作成、完了/未完了、編集、削除**;
  - 並び順のルールは不変：使用回数の多い順に左から、同数なら手動の順序を維持。
- カウント実装を `composables/useListUsage.ts` に集約（従来は `BoardView` 内にあり、他所での編集・削除を数えにくかった）。編集と削除はデータ層で加算します。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.61-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.61-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.61-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.61-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.60 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- カウントの条件のみの変更で、データと同期プロトコルは変わりません。過去のカウントは保持されます（「使用頻度で並べ替え」をオフにできます）。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 詳細を開いてもカウントしない：カードを開く前後で `localStorage["tf.listUsage"]` が完全一致（`changedByView: false`）。
- 完了で加算：チェックボックスを押すとその列が 4 → 5 に増加。テスト後にタスク状態とカウントを元に戻しました。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：セクション／タグでグループ化した際の編集・削除の帰属（現在はタスクのリストで加算、リスト分组では正確）；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.61)
