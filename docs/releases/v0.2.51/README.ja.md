[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.51

3 つの使い勝手を改善しました。サイレント起動が見つけやすくなり、設定検索が該当行へ移動してハイライトし、ボードの検索ボックスは左寄せでカーソルがプレースホルダーに重ならなくなりました。

## 改善

- **「起動時にサイレント起動」が見つけやすい**：設定 → 起動方法に加えて、**設定 → 一般** の「自動起動」の下にも同じスイッチを配置（同じ設定項目）。説明にも「先に自動起動を有効にしてください」と明記。
- **設定検索が実際に移動する**：「静默」で検索すると「开机时静默启动（一般）」が出て、クリックすると分類を切り替え、**該当行を中央までスクロール**し、**2px のアクセント枠 + 淡い背景 + 0.6 秒のパルス**でハイライトします。ハイライトは**どこかをクリックすると即解除**、5 秒後にも自動で消えます。
- **ボードの検索ボックスを左端へ**：ヘッダーの左パディングに合わせ、中央寄せをやめました。右側に 320px を確保するので狭いウィンドウでもコントロールと重なりません。
- **カーソルとプレースホルダーの重なりを解消**：フォント 14px・行高 22px、カーソルはアクセント色でアイコンと 2px 離し、**フォーカス時はプレースホルダーを非表示**にして空欄にカーソルが入るようにしました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.51-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.51-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.51-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.51-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.50 以前から：上書きインストールでデータは保持されます。
- 設定項目の配置・検索遷移・スタイルのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- サイレント起動の入口：一般ページの行に `general.startupSilent` があり、「先に自動起動を有効に」という説明も確認。
- 設定検索：「静默」で「开机时静默启动（常规）」が返り、クリック後 `navActive=常规`、`general.startupSilent` 行に `setting-flash` が付き `inView=true`（可視域へスクロール済み）。
- ハイライト解除：別の場所をクリック後、`setting-flash` は 0 件。
- ボード検索ボックス：1536px 幅で左端 50px を計測（以前は中央の 900px+）。
- カーソル/プレースホルダー：フォーカスで `document.activeElement` が入力欄になり、プレースホルダーは非表示（スクリーンショットで空欄＋アクセント色カーソルを確認）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：DPI スケールごとのカーソル太さの見え方、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.51)
