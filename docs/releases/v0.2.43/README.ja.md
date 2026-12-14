[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.43

Shift + ホイールで横スクロール中、複数列のスクロールバーが同時に点灯してなかなか消えませんでした。現在は点灯しません。

## 修正

- **Shift + ホイールで複数列のバーが同時に出て消えにくい**：列の縦スクロールバーは「ホバー」または「その列がスクロールした直後」に表示され、"直後" は `wheel` イベントで 900ms 覚えていました。Shift + ホイールは本来**ボード全体の横スクロール**ですが、イベントはポインタ下の列にも届くため、通過した各列が「スクロール中」と記録され、それぞれ 900ms のタイマーが動いて複数のバーがしばらく残っていました。Shift なしではホバー表示のみでポインタが離れれば即消えるため速く見えていました。
  - 列は `shiftKey` 付きの `wheel` を無視するようにし、Shift + ホイールはボードの横スクロールだけを行います。
  - 通常ホイールの表示時間は 900ms から **500ms** に短縮しました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.43-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.43-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.43-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.43-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.42 以前から：上書きインストールでデータは保持されます。
- 列のスクロール表示ロジックのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- Shift + ホイール：`shiftKey: true` の `wheel` を列に送っても、その列に `scrolling` クラスは付きません（バー非表示）。
- 通常ホイール：通常の `wheel` で `scrolling` が付き、600ms 後に自動で外れます。
- ホバーは従来どおり：列にマウスを乗せるとバーが表示され、離れると消えます。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際のマウスで Shift を押しながら複数列を掃引したときの操作感（ロジックは合成イベントで確認）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.43)
