[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.57

列と列の隙間をクリックしても列が飛ばなくなりました。スクロールバーを自前描画に変更し、つまみだけがドラッグ可能で、隙間はボードの左右移動に使えます。

## 修正

- **空いた隙間を押すと列がスクロールしていた**：列は**ネイティブのスクロールバー**を使っていました。つまみを透明にしても**トラックはクリックを受け取る**ため、列の右側の隙間を押すとブラウザがその列をページスクロールし、左右ドラッグも奪われていました。
  - ネイティブのスクロールバーを無効化（`scrollbar-width: none` + `::-webkit-scrollbar { display: none }`）し、**自前描画のつまみ**に置き換えました；
  - 自前バーのコンテナは `pointer-events: none`、**イベントを受け取るのは 6px のつまみだけ**なので、隙間やトラックのクリックはボードへ届き、左右ドラッグが始まります；
  - つまみは従来どおりホバー時やスクロール時に表示され、ドラッグで列をスクロールできます。
- ネイティブのスクロールバー溝を確保していたことによる内容幅の揺れも解消（`scrollbar-gutter: stable` を削除）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.57-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.57-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.57-windows-amd64-setup.exe` を実行し、UAC を承認します。
2. 既定のフォルダーは `D:\Program Files (x86)\Todo Flow`（D がなければ C）。
3. 変更する場合は「参照」を使います。
4. サイレントインストール：`todoflow-0.2.57-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.56 以前から：既存のインストール先を引き継ぎ、データは保持されます。
- 列のスクロールバー実装とイベント透過のみの変更で、データと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- ネイティブバー無効：`.col-body` の計算値は `scrollbar-width: none`。
- 自前つまみ：非常に高い内容を入れると `.col-scrollbar` が現れ、つまみの高さは 257px（比率どおり）。
- 隙間クリック：列間の隙間で `pointerdown` を送ると `.scroller` に当たり、ボードのドラッグ（`tf-panning`）が始まり、その列の `scrollTop` は**変化なし**。
- つまみドラッグ：つまみを 120px 下げると列の `scrollTop` は 314 になり、その後もつまみは表示されたまま。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドがすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際のマウスで超長リストを連続ドラッグしたときの追従感、トラックパッド操作、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.57)
