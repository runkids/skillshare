---
sidebar_position: 8
---

# Herdr で skillshare を使う

> エージェントの横に skillshare パネルを置き、[Herdr](https://herdr.dev) を離れずに更新や sync が必要なものを確認して、その場で対応できます。

![Herdr の skillshare パネル](/img/herdr-panel-demo.png)

## 前提条件

- Herdr 0.1.12 以降
- Herdr が接続する各マシンに skillshare がインストール済みで、`~/.local/bin`、`~/go/bin`、`/opt/homebrew/bin`、`/usr/local/bin` のいずれかにあること

## セットアップ

以下のどの方法も、今使っているレイアウトにパネルを追加するだけで、レイアウトのほかの部分は変更しません。Herdr は自身のレイアウト（Herdr、Terminals、Herdr 98）を起動のたびに置き換えるため、これらのレイアウトではパネルを一度だけ作るコピーに追加し、Herdr はそのコピーに切り替わります。

### skillshare のプラグインマネージャーを使う（推奨）

同じコンピューターで Herdr を開いた状態で、ダッシュボードの **プラグイン → プラグインを追加** を開き、[Mod パッケージ](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod) のリンクを貼り付けます。**Herdr に Skillshare パネルを表示** を選択したままプレビューを確認して適用します。ターミナルからプレビューして適用することもできます。Herdr を開いていれば、`add` はフラグなしでパネルを配置します。

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

以後、skillshare がパネルの更新と削除を行います。[ほかの Herdr mod とランチャー](#other-herdr-mods-and-launchers)を参照してください。

### Herdr 内のエージェントを使う

Herdr 内のエージェントに次のプロンプトを貼り付けます。お使いの skillshare にプラグインマネージャーがあればそれを使い、なければ Mod パッケージのレシピに従います。

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

レシピは skillshare のボタンとパネルだけを追加または再利用し、ステータスバー、CLI の使用量表示、テーマなどのカスタマイズを保ちます。

### Herdr layouts から

このパネルは [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/) にも掲載されています。Herdr 内のエージェントに次のプロンプトを貼り付けます。

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

エージェントは先にすべてのファイルを読みます。このレイアウトのレシピに従い、上記と同じく今のウィンドウにパネルを追加します。別のウィンドウとして完全なレイアウトが欲しい場合は、そのようにエージェントに頼んでください。

### 手動で

パネルは skillshare リポジトリの [`herdr/skillshare`](https://github.com/runkids/skillshare/tree/main/herdr/skillshare) にあります。

1. `mods/skillshare/` を `~/.config/herdr-app/mods/skillshare/` にコピーします。
2. フォルダの `README.md` に載っている 2 つのブロックを自分のレイアウトに追加します。先に Herdr 標準のレイアウトを複製してください。完全なレイアウトを別ウィンドウとして使う場合は、`layouts/herdr-skillshare.json` と `layouts/herdr-skillshare.png` を `~/.config/herdr-app/layouts/` にコピーし、Herdr の設定で `herdr-skillshare` に切り替えます。
3. `herdr-app check ~/.config/herdr-app/mods/skillshare` を実行します。

タブバーに **skillshare** ボタンが表示され、パネルの表示と非表示を切り替えます。space を切り替えても、パネルの開閉状態はそのまま残ります。

## パネルの更新

skillshare のプラグインマネージャーでインストールしたパネルは、`skillshare plugin update skillshare -g` で更新します。それ以外の場合、エージェントによる更新ではインストール済みの skillshare mod だけをバックアップして置き換えます。選択中のレイアウト、すべてのレイアウト、独自のステータスバー、使用量表示、設定、キー割り当て、他の mod を保ってください。レイアウトの調整が必要な場合も、完全なレイアウトを再適用せず、skillshare 自身のノードだけをマージします。

パネルは表示中、1 時間に 1 回 GitHub に最新の skillshare リリースを問い合わせます。新しいリリースが公開されると、パネルのヘッダーに **Update panel** が表示されます。まず確認を求めます。skillshare のプラグインマネージャーでインストールしたパネルは、そのあと `skillshare plugin update skillshare -g --source-ref <tag>` で更新されます。それ以外の場合は、`~/.config/herdr-app/mods/skillshare/` のファイルをそのリリースに含まれるものに置き換え、置き換えられたファイルはそのフォルダーの `.bak-update-<version>` に残ります。それらのファイルに加えた変更は引き継がれません。どちらの場合も Herdr がパネルを再読み込みし、レイアウトは変更されません。

このボタンが追加される前にインストールしたパネルは更新を確認しません。一度だけ手動で最新リリースの `mods/skillshare/` を `~/.config/herdr-app/mods/skillshare/` に上書きコピーしてください。以降の更新はボタンから行えます。

## パネルでできること

パネルは Herdr が表示している space に追従し、その space のマシン上で、フォーカス中のターミナルのフォルダで skillshare を実行します。

- **Overview** は最初に答えを示します。「Everything is in sync」、同期が必要なターゲットの数（1 つの Sync ボタン付き）、または失敗したソースチェックの数です。その下には、source にある各種類の件数と各ターゲットへの 1 行が並び、どれが待機中かがわかります。タブの残りには、対応が必要なものだけを表示します。同期待ちのもの、更新があるもの、hooks の通知、ソースが見つからない extras、そしてソースチェックに失敗した項目（`check failed`）です。`.skillshare/config.yaml` のあるプロジェクトでは、タブの横にある All · Project · Global でスコープを選べます。
- **Library** は skills、agents、MCP サーバー、plugins、hooks、extras（ファイルとフォルダーの extras）を「Need a look」（`check failed` の項目を含む）、「Needs sync」、「Update available」、「In sync」に分け、無効な項目は「Off」にまとめて表示します。メモリノートは同期状態を持たないため、extras の下に別にまとめて表示します。skills と agents では、「In sync」が同じリポジトリの項目を折りたためるグループにまとめます。List に切り替えると一覧表示になります。「In sync」は1ページに最大150件を表示します。フィルターを変更すると、全項目を検索して最初のページに戻ります。
- **行**を開くとプレビューが表示されます。skill では `SKILL.md` とファイル、MCP サーバーでは秘密の値を隠した設定、extra ではそのファイルまたはフォルダー内のファイルが見られ、プレビューの Targets タブはターゲットごとの状態を示します。skills と agents には Update、Diff、Disable（無効なものには Enable。次の sync で反映されます）、Uninstall と「Ask &lt;agent&gt; to audit…」があり、確認後にその項目を Herdr でフォーカス中のエージェントに渡します。トップレベルで宣言された hooks には Enable、Disable、Remove があり、それぞれ確認後に保存され、Sync で適用されます。
- hooks の件数には名前付きエントリと削除待ちが含まれ、診断通知は専用の行で表示されます。hooks の競合は CLI またはダッシュボードで解決するまで全種類の同期をブロックします。プランを読み取れない場合、エントリは同期状態が不明としてグループ外に表示されます。
- **Install** はリポジトリ URL や短縮表記のソースを受け取ります。パネルは `skillshare install --dry-run --json` でインストール計画をプレビューし、複数の skills を含むリポジトリでは一覧から選べます。audit ステップで一時的なシャロークローンを作成し、選択した skills に対して [`skillshare audit`](/docs/reference/commands/audit) を実行して、通過した場合だけインストールします。audit でブロックされると findings を表示し、「Install anyway」（`--force`）と「Ask &lt;agent&gt; to review…」を提示します。
- **Source** は source リポジトリの状態を表示します。ダイアログには Pull、Commit and push、Sync both ways があります。両方のマシンで変更されたファイルで pull が止まった場合は、左右の比較プレビューからファイルごとに残すバージョンを選べます。`.metadata.json` は [`skillshare pull`](/docs/reference/commands/pull) と同じくエントリごとにマージされます。
- **Machines** は Herdr の各マシンの skillshare バージョン、remote、source、ターゲットの状態と doctor の警告を表示し、Pull and sync と、新しいリリースがあれば Update を提供します。未コミットまたは未 push の変更があるマシンでは、通常の pull が拒否されるため、代わりに Sync both ways を提供します。

パネルは表示中 20 秒ごとに更新し、10 分ごとに `skillshare check` を実行します。非表示の間は何もしません。

## ほかの Herdr mod とランチャー {#other-herdr-mods-and-launchers}

[`skillshare plugin`](/docs/reference/commands/plugin#herdr-app) の `herdr-app` target で、ほかの Herdr mod や Lantern のようなランチャーアプリをインストールできます。ほかの plugin と同じく `check` と `update` で最新に保てます。

```bash
skillshare plugin add owner/herdr-mods --target herdr-app -g
```

大きなリポジトリ内の mod は、パッケージフォルダーや `mods/<id>/main.js` の GitHub リンクをダッシュボードのプラグイン追加画面に貼り付けてインストールできます。[このパネルの Mod パッケージ](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)と、同じパネルをインストールする [Layout パッケージ](https://github.com/runkids/skillshare/tree/main/herdr/skillshare) も利用できます。同じコンピューターで Herdr を開き、**Herdr に Skillshare パネルを表示**を選択したままにします（CLI は既定で配置します。配置しない場合は `--no-place`）。プレビューには、ボタンとパネルを追加するレイアウトが表示されます。今使っているレイアウト、または Herdr 標準のレイアウトから作ったコピーです。独自の dock を持つ mod も同じ方法で配置され、それぞれ専用のノードを使うため、複数の mod が 1 つのレイアウトを共有できます。mod を一時停止または削除すると、その mod 自身のノードだけが取り除かれます。

## 関連

- [Sync](/docs/reference/commands/sync)
- [Push](/docs/reference/commands/push) と [Pull](/docs/reference/commands/pull)
- [Audit](/docs/reference/commands/audit)
