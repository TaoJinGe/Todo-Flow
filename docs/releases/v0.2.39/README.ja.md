[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.39

「使いにくいところ」をまとめて修正しました。Shift + ホイールの速度を調整可能に、非表示にした列が更新後に復活しない、トレイの「設定を開く」が反応する、端までドラッグしても文字が選択されない、列タイトルのクリックで再び名前を変えられる、そして「使用頻度順」の自動並べ替えを追加しました。

## 修正

- **Shift + ホイールが遅い**：アプリ側で横スクロールを処理するようにし、設定 → 外観 →「横スクロール速度」で倍率を変更できます（1〜4、既定 2）。`deltaY 50` で 100px スクロールします。
- **削除した受信トレイが更新後に復活**：非表示の列はブラウザの `localStorage` にしか保存されておらず、更新で WebView のデータフォルダーが変わると失われていました。現在はバックエンド設定 `board.hiddenColumns` に保存し、旧 `localStorage` から一度だけ移行します。
- **トレイの「設定を開く」が無反応**：v0.2.34 で削除した `/settings` ページへ遷移していました。新しい `app:open-settings` イベントで設定ウィンドウを直接開きます（「今すぐ同期」「更新を確認」もそれぞれの分類へ）。`/settings/:section` ルートはフォールバックとして残し、元のページへ戻します。
- **端でのドラッグがテキスト選択になる**：平行移動中に選択を無効化していなかったため、端を越えてドラッグするとタイトルが青く選択されました。`preventDefault`、`user-select: none`、既存選択のクリアを追加しました。
- **列タイトルをクリックしても名前を変えられない**：v0.2.33 のポインタードラッグ以降、押した時点でドラッグが始まっていました。5px のしきい値を設け、動かさずに離すと名前変更、5px 以上動かすとドラッグになります。
- **列タイトル横の数字が「番号」に見える**：実際はタスク数です。独立した小さなピル（グレー背景・角丸・6px の間隔）に変更しました。不要なら 設定 → 外観 →「タスク数を表示」で隠せます。

## 新機能

- **使用頻度順の自動並べ替え**：設定 → 外観 →「使用頻度で並べ替え」。オンにすると列が使用回数順になります。最も使う列が左端、2 番目がその次、最も使わない列が最後。同数なら手動順を維持します。
  - 使用回数はタスクの作成・完了・詳細を開く操作で加算され、ローカルに保存されます。
  - オフにすると手動順に戻り、手動ドラッグも引き続き使えます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.39-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.39-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.39-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.39-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.38 以前から：上書きインストールでデータは保持されます。
- 非表示の列は旧 `localStorage` から一度だけ移行し、以後はデータベースの設定に従います（端末間で同期）。
- 新しい設定：`appearance.wheelSpeed`（既定 2）、`appearance.autoSortByUsage`（既定オフ）、`board.hiddenColumns`（既定は空）。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- ホイール：`shiftKey` 付き `wheel` で `deltaY=20` → `scrollLeft` が 40 増加、`deltaY=50` → 100 増加（倍率 2）、`defaultPrevented=true`。
- 非表示の列：一時リストを作成して非表示にし、再読み込み後も非表示のまま「列を復元」ボタンが出ること、旧 `localStorage` が空であることを確認。その後リストを復元して削除。
- 旧設定入口：`#/settings/update` で「ソフトウェア更新」を開いた設定ウィンドウが表示され、`#/` に戻る。
- クリックで名前変更：その場で `pointerdown` → `pointerup` で `.rename-input` が出て浮遊列は出ない。50px 動かすと浮遊列が出る。
- 平行移動中の選択なし：ドラッグ中 `body.user-select = none`、離すと戻り、`getSelection()` は空。
- 使用頻度の並べ替え：カウンターを用意してオンにすると 9 → 3 → 2 → 0 の順、オフにして統計を消すと `[Inbox, 项目看板4978, 导入清单, 导入日历]` に戻る。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：実際のトレイアイコンのクリック（イベントとルートの両経路は確認済みですが手動クリックは未実施）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.39)
