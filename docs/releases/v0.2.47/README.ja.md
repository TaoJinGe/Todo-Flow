[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.47

「タスクを追加」欄が複数行に対応し、日付のないカードのタイトル下に空白が残らなくなりました。

## 修正

- **タスク追加時に改行できない**：列の「タスクを追加」は 1 行の `<input>` だったため、長い文字列は横スクロールするだけでした。自動で伸びる複数行の欄に変更しました。
  - 幅を超えると**自動で折り返し**、欄が縦に伸びます（最大 8 行程度、それ以上は欄内で縦スクロール）。
  - **Enter で追加**、**Shift + Enter で改行**。
  - 追加後は入力が消え、1 行の高さに戻ります。
  - 複数行のタイトルはそのまま保存され、カードでも改行どおりに表示されます（カードは最大 6 行で省略）。
- **日付のないカードの下に空白**：日付行が `opacity: 0` のプレースホルダだったため、見えないまま高さだけ取っていました。
  - 日付・優先度・タグ・サブタスク・繰り返し・ピンのいずれかがある場合のみ描画します。
  - 何もなければタイトルがカード全体を使います。
  - 日付を付けたいときはカードを開いて詳細から設定してください。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.47-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.47-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.47-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.47-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.46 以前から：上書きインストールでデータは保持されます。
- 入力操作とカードのレイアウトのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 複数行入力：欄は 32px から始まり、3 行入力で 84px に伸び、`scrollWidth <= clientWidth`（横スクロールなし）を確認。
- Shift + Enter：追加されず、欄は開いたまま。
- Enter：複数行タイトルのカードが作成され、欄は 32px に戻りました。
- カード：日付・優先度・タグのないカードは `ul.meta` を描画しません（`hasMeta=false`）。日付のあるカードは「12月6日」などを従来どおり表示します。
- 検証用の一時タスクは削除済みです。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：8 行を超えたときの欄内スクロールの見え方、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.47)
