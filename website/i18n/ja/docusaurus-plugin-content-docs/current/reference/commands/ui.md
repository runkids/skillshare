---
sidebar_position: 1
---

# ui

視覚的な Skill 管理のための Web ダッシュボードを起動します。

リモート検索（`GET /api/search`）とインストールのプレビュー（`GET /api/preview`）は変更操作と同じ origin チェックを使い、別サイトからのブラウザー要求は取得前に拒否します。ブラウザーの origin/fetch ヘッダーを持たない直接クライアントは引き続き対応します。GitHub API の認証情報は HTTPS の `api.github.com` と `raw.githubusercontent.com`（既定ポートまたは 443）に限定され、別 origin へのリダイレクト時は認証情報を削除します。

```bash
skillshare ui                  # フォアグラウンドで実行
skillshare ui start            # バックグラウンドサーバーを起動（既存があれば再利用）
skillshare ui stop             # バックグラウンドサーバーを停止
```

デフォルトブラウザで `http://127.0.0.1:19420` を開きます。

## モード

| モード | 動作 |
|------|------|
| `skillshare ui`（デフォルト） | UI サーバーをフォアグラウンドで実行。`Ctrl+C` で停止 |
| `skillshare ui start` | UI をバックグラウンドで起動します。プロジェクトまたはグローバル設定と信頼するオリジンが一致する場合のみ、正常なサーバーを再利用します。それ以外は別の `--port` を指定するか、既存のサーバーを停止してください。 |
| `skillshare ui stop` | `skillshare ui start` で起動したバックグラウンド UI サーバーを停止 |

## 使うタイミング

- Skill、Target、sync を視覚的な Web インターフェースで管理したい
- CLI フラグを覚えずに Skill を閲覧・インストールしたい
- 視覚的な検出結果レポート付きでセキュリティ監査を実行したい
- CLI に不慣れなチームメンバーとダッシュボードビューを共有したい

## フラグ

| フラグ | デフォルト | 説明 |
|------|---------|-------------|
| `-p`, `--project` | | Project mode で実行（`.skillshare/` を使用） |
| `-g`, `--global` | | グローバルモードで実行（`~/.config/skillshare/` を使用） |
| `--port <port>` | `19420` | HTTP サーバーのポート |
| `--host <host>` | `127.0.0.1` | バインドアドレス（Docker の場合は `0.0.0.0` を使用） |
| `-b`, `--base-path <path>` | | リバースプロキシ用のサブパス（例: `/skillshare`） |
| `--trusted-origin <url>` | | ダッシュボードが応答するもう 1 つのアドレス。リバースプロキシ（[reverse proxy](#reverse-proxy)）の背後なら `https://tools.example.com` など。複数指定する場合は繰り返します |
| `--no-open` | `false` | ブラウザを自動的に開かない |
| `--app` | `false` | 可能な場合、ダッシュボードをデスクトップ風の Chromium アプリウィンドウとして開く（`start` モードのみ） |
| `--clear-cache` | | フォアグラウンド形式の場合: キャッシュされた UI アセットをクリアして終了。`start` と組み合わせた場合: キャッシュをクリアしてからバックグラウンドで起動 |

:::tip 自動検出
カレントディレクトリに `.skillshare/config.yaml` が存在する場合、ダッシュボードは自動的に Project mode で起動します。グローバルモードを強制するには `-g` を使用してください。
:::

## 例

```bash
# デフォルト: localhost:19420 でブラウザを開く（フォアグラウンド）
skillshare ui

# Project mode（.skillshare/ の Skill を管理）
skillshare ui -p

# カスタムポート
skillshare ui --port 8080

# Docker / リモートアクセス
skillshare ui --host 0.0.0.0 --no-open

# バックグラウンドで起動し、シェルに制御を戻す
skillshare ui start

# デスクトップ風のクロームレスアプリウィンドウとして起動
skillshare ui start --app

# バックグラウンドサーバーを停止（記憶されている host/port を使用）
skillshare ui stop

# キャッシュされた UI アセットをクリアしてからバックグラウンドで新規起動
skillshare ui start --clear-cache
```

## ダッシュボードのページ

サイドバーはページをタスクごとにグループ化します: sync すること、管理しているもの、同期先、メンテナンス。名前の下の行にはモードとそのフォルダ（例: `Global · ~/.config/skillshare`）が表示されます。

一部のページは、対応が必要な場合にサイドバーに件数を表示します。この件数は、ダッシュボードのタブが開いている間、15 秒ごとに更新されます。

- **Sync**: sync によって適用される変更
- **Git Sync**: 未コミットのファイル、またはツリーがクリーンな場合はまだプッシュされていないコミット
- **Audit**: 直近のスキャンでブロックされた Skill と Agent（スキャンを実行した後に表示）

| ページ | 説明 |
|------|-------------|
| **Dashboard** | Skill、Agent、Extras、MCP サーバー、Hook、Plugin、Target の件数、および対応が必要な項目。コミットされていない変更がある、または git ステータスを読み取れない tracked repo をアンインストールすると、理由を示して再確認し、repo をそのままゴミ箱へ移動します（`uninstall --force` と同じ）。metadata に記録されているがこのマシンに clone されていない tracked repo には **このマシンにチェックアウトはありません** と表示され、アンインストールしてもその記録と監査の承認だけが削除され、ゴミ箱には何も移動しません。確認前にチェックアウトが現れた場合はその旨が表示され、もう一度 **アンインストール** を選択します。**バージョン状態** には CLI と組み込みスキルのバージョンが表示され、`.skillignore` でスキルが無効になっている場合は sync が symlink mode 以外のどの target にも配置しないため **無効** と表示されます。**関連図** タブは、source から各 Target へ何が行くか（Skill、Agent、Extras、MCP サーバー、Hook、Plugin）を図で示します。カードをクリックするとその関連が強調され、種類ごとの虫眼鏡で 1 つの項目の行き先を確認できます。**Skills** の虫眼鏡では **一部のターゲットにないもの** だけに絞り込め、それぞれにある Target またはない Target が並びます。ほかの Target のフォルダーから読む Skill も「ある」と数えます。ほかの Target の Skills フォルダーも読む Target には、そこで追加で見つかる Skill の数が表示され（例：**Skills オフ · 19 個読む**）、そのフォルダーを持つ Target のロゴが並びます。選ぶと、その Target のカードから矢印が引かれます。線の上のラベルから、Target の Skill のオン・オフ、sync mode の変更、Skill や Agent 1 つのフィルターへの追加と除外、MCP サーバーの接続ができます。プロジェクトのカードは表示のみで、そのプロジェクトのページへリンクします。変更は **保存** で `config.yaml` に書き込むまで下書きです。**Skills** をオフにした場合は、保存と同時にその Target のリンクも削除されます。続いて **同期** が変更内容を一覧表示し、すべての部分を sync します。行き先が 7 つを超えると、設定が同じ Target は 1 枚のカードにまとまります。ドラッグまたは 2 本指スクロールで移動、ピンチまたはマウスホイールで拡大・縮小します |
| **Sync** | 書き込む前に、Target ごとにすべての変更をプレビュー。各部分（Skills、Agents、Extras、MCP、Hooks）にはそれぞれセクションがあり、sync するものがあるときはチェックボックスも付く。外した部分は変更の件数だけが表示され、sync はされない。Target 内で編集されたファイルは、**Force** がオンでない限り保持される。**Force** は **Sync** の横のメニューにあり、編集されたファイルを持つ Target があるときか、**Force** で解決できる理由で同期が失敗したときに表示される。Target にのみ存在する項目は、ここから Source に collect し戻せる。別のツールが Target にリンクした Skill は **another tool** タグ付きで表示され、sync と collect は触れない。各 sync は最初に Target フォルダをバックアップする。Target が失敗しても他の Target は sync される。失敗した Target は、その部分（Skills、Agents、Extras、Config）とエラーとともに他の警告より上に一覧表示され、よくある原因（別の場所を指す symlink、権限不足、読み取り専用のファイルシステム、存在しないファイルやフォルダー、無効な Target 設定）にはわかりやすい説明も付き、別の場所を指す Skills の symlink と、ローカルの編集を残すために停止した symlink mode への切り替えには **Force をオンにする** が表示され、変更一覧でもその Target に印が付く。すべての Target が失敗した場合も、同じように一覧表示される。タイトルの下の行には、保留中の変更数、skills と agents を前回同期した日時と成功したかどうか、ログとバックアップへのリンクが表示され、失敗した場合は失敗した Target をカードで示す。各変更は 1 回だけ、受け取るすべての Target のロゴとともに一覧表示され、Skill はフォルダごとにまとめられる。プロジェクトの Target はグローバルの後ろに、フォルダアイコン付きのピルにまとめて表示され、ツールはそれぞれ 1 回だけ並び、複数のプロジェクトが変更を受け取るときはその数も出る。どちら側にカーソルを合わせても、その Target がプロジェクトごとに表示される。Target の絞り込みでは 1 つの Target、またはグローバルか 1 つのプロジェクトだけに一覧を狭められるが、**同期** が書き込む内容は変わらない。コピーを置く Target（copy モード、またはファイルリンクを作れない環境の merge モード）では、Source のファイルが変わった skill や agent の名前を開くと、同期で変わる内容を確認できる。Target のコピーと同期で書き込む内容のファイルごとの差分で、Target ごとにコピーが異なる場合は切り替えて見られる。Source と異なる extra のファイルも、**Force** がオフのままでも同じ画面で開ける。MCP や hooks の行を開くと、同期でそのファイルに書き込むサーバー項目や hooks のイベントだけを、env や header の値などの秘密情報を隠して表示する。隠した値が変わった場合は末尾に `*` が付く。**Discard all** は確認のあと、まだどの Target にも届いていない Skill をゴミ箱に移す。Target の `include` フィルターがどの Skill にも一致しないときは、その Target に Skill が届かないことを知らせる通知が表示され、**Edit filter** でそのフィルターを設定している場所を開ける。Git Sync でも pull のあとに同じ通知が表示される。結果には、sync が Agent の設定に設定・変更・削除した Skill 一覧キーが表示される。読み取りまたは書き込みできないキーがあると sync は失敗し、ページには同期された内容と並べて失敗が表示される |
| **Git Sync** | Source リポジトリのコミットとプッシュ、remote にまだないコミットのプッシュ、プルを実行。ページを開くと remote から fetch するため、**Pull** には remote にあるコミット数が表示される。両方のコンピューターに新しいコミットがある場合は、**Pull and merge** で両方の履歴を保持してからプッシュする。コミットされていない変更があり remote も更新されている場合は、**Commit and pull** が先に変更を保存する。プルはリポジトリのスコープ（`skills`、`agents`、`extras`、または `root`）が保持するものを sync する。詳細は [`pull`](/docs/reference/commands/pull) を参照。**Sync both ways** はローカルの変更をコミットし、プルしてマージし、target を sync してからプッシュする（[`push --pull`](/docs/reference/commands/push#push-and-pull-together) と同じ）。コンフリクトが発生した場合はプッシュ前に停止する。コンフリクトしたファイルはバージョン比較が開く。ファイルごとに全体のローカル版かリモート版を選び（すべてローカル、すべてリモートを一括で選ぶこともできる）、**Apply choices and pull** を実行する。キャンセルするとファイルは変わらない。最初のプルが remote とマージできない場合、remote ブランチでローカルファイルを置き換える force pull を提案する。pull 後の sync が Skill 一覧の上限のキーを読み書きできない場合は、その sync の結果と並べて警告として表示する |
| **Hubs** | スキル ページから移動。内蔵の hub、保存済みの hub、自分の Hub（**自分の**）を一覧表示し、選ぶとその Skill を絞り込んでインストールできる。**Hub を追加・作成** は既存の hub の追加、新しい Hub の作成、`skillshare-hub.json` の読み込みを行う。自分の Hub は **編集** で変更し、**共有** でインデックスをダウンロードして `hub add` コマンドを作る。保存済みと内蔵の hub は **更新** で、2 分間のキャッシュを待たずに一覧を読み直す。[`hub`](/docs/reference/commands/hub) を参照 |
| **Skills** / **Agents** | インストール済みの項目、**Updates** タブ、**Trash** タブ。**Install** は GitHub を検索するか、URL やパスからインストールする。空のソース欄をクリックするか、その欄で ↓ を押すと、インストール済みの項目の取得元が repo とブランチごとに 1 行で一覧表示され、ローカルフォルダは別にまとめられる。入力すると一覧が絞り込まれる。行を選ぶと、ソースとインストール時のブランチが入力され、どちらも編集できる。貼り付けたソースでは何も入力されない。メニューには作成ウィザードを開く **New skill** と **Link folder** もある。config にまだインストールされていないエントリがあるときは、**Updates** タブとインストールダイアログに **Install all** が表示される。各ページは自分の種類だけをインストールし、引数なしの [`install`](/docs/reference/commands/install) は両方をインストールする。チェックのあと、ソース repo から削除された Skill が **Prune** と **Prune all** 付きで表示され、ゴミ箱に移せる。複数の Skill を含めてインストールしたフォルダは 1 行で表示され、更新すると中の Skill が削除されたり元に戻ったりする場合、**すべて更新** は[フォルダをそのまま残し](/docs/reference/commands/update#folders-skipped-by---all)、その行に理由を示す。**Link folder** は [`link`](/docs/reference/commands/link) と同様にフォルダを Skill の source にリンクする。パス（この欄には、まずリンク済みのフォルダが表示され、入力してから編集できる。続いて Skill のインストール元のローカルフォルダが表示される）、任意のリンク名、`follow_source_links` が無効の間はそれを有効にするチェックボックスを受け付け、拒否されたフォルダにはコマンドと同じ理由を表示する。リンクしたフォルダはリンクアイコンとリンク先フォルダ付きの独立したグループとして表示される。その行のアイコンボタン（ホバーするとリンクアイコンがリンク解除アイコンに変わる）は確認後、[`unlink`](/docs/reference/commands/unlink) と同様にリンクを解除する。フォルダ自体には触れず、リンクは **Trash** タブから復元できる。リンクしたフォルダ内の Skill は個別にアンインストールでき、そのフォルダから trash へ移動される。リンクしたフォルダには **Update repo** と **Uninstall repo** はない。一覧とカードビューは **Folder**（tracked repo、`frontend/react` のようなフォルダ、または **Root**）でフィルタでき、**Folder** でグループ化もできる。Root が先頭で、残りのフォルダは名前の A→Z 順。ソース別にグループ化すると、同じ GitHub リポジトリからインストールしたスキルは、そのリポジトリ名（`owner/repo`）の 1 つのグループにまとまり、各グループの見出しにはスキルの数とそのうち無効なものの数が表示される。**Set targets** は target ごとに 1 つのスイッチを開き、それぞれがスキルのいくつを受け取るかを示す。開く場所は、グループ見出し（リストとカードビューの **N/M targets** ボタン）、スキルの右クリックメニュー、選択バー、tree ビューの詳細。target をオフにすると確認が出て、そのスキルがその target の `exclude` リストに追加され、次の sync でそこから削除され、同じスキルフォルダーに書き込む target も一緒に切り替わるので、それらのフィルターは同じままになる。オンにするとそれらのエントリが外れ、`include` リストに含まれていないスキルはそこに追加される。スイッチが削除するのは、そのスキルだけに一致するエントリだけなので、自分で書いたそのほかのパターンは残り、パターンがまだ除外しているスキルの数は通知で知らせる。symlink モードの target はすべてのスキルを受け取り、スキル自身の `targets` フィールドが除外している target はオンにできず、どちらもロック表示になる。一部のスキルだけがそのフィールドで target を除外している場合、その target の件数は行のロゴと同じくそれらも数え、スイッチは残りのスキルを切り替える。target の下には[プロジェクト](/docs/reference/commands/project)ごとのスイッチもあり、その上に **All projects** がある。同じルールでそのプロジェクト自身の skills フィルターを、すべてのツールに対してまとめて変更し、プロジェクトを宣言しているファイルに書き込む。symlink モードのプロジェクト、スキルがオフのプロジェクト、フォルダーが見つからないプロジェクトはロックされる。ロックされた行のアイコンにポインターを合わせると理由が表示される。スイッチ下部の **Remove the targets limit** は、そのフィールドを持つスキルから削除し（インストール済みのスキルや tracked repo 内のスキルでは `.metadata.json` に空のリストを保存し）、フィルターが許可するすべての target に届くようにする。無効なスキルはどこにも sync されないため、切り替える target はなく、スイッチはそれらのフィルターに手を加えない。グループ見出し（ソース別またはフォルダ別）のチェックボックスは、そのグループで検索とフィルタに一致するスキルを、後のページや折りたたまれた行にあるものも含めてすべて選択し、ほかで選択済みの項目はそのまま残す。リストビューでは、別のスキルのフォルダ内にあるスキルはそのスキルの下に表示されます。パッケージ名の後ろにある件数ボタンで、そのスキルが下に開き、淡いツリー線でパッケージとつながります（パッケージは最初は折りたたまれています）。さらに深いパッケージはもう一段インデントされます。検索中は一致を含むパッケージが開き、`1 / 3` のような件数を表示し、名前の一致部分を強調します。検索中に閉じたパッケージは検索が変わると再び開き、それ以前に開いていたパッケージはそのまま残ります。ページ送りは最上位の行だけを数えます。各行には frontmatter の `description` が 1 行で表示され、行にキーボードフォーカスがあるときは全文が表示されます。**グループと並び順** → **表示** → **説明** で非表示にできます。**すべて展開** / **すべて折りたたむ** はパッケージも開閉し、選択バーは選択中で表示されていない項目の数を示します。詳細ページを開くのは名前のクリックだけです。パッケージをアンインストールすると、そのフォルダ内のスキルも trash に移動され、確認ダイアログにその数が表示されます。**tree** ビューは左に source のフォルダ、右に詳細を表示する。フォルダや Skill をクリックして選択し、Cmd/Ctrl クリックで選択に追加、Shift クリックで範囲選択、Skill をダブルクリックで開く。右側では、選択したものすべてを 1 つのスイッチで有効・無効にし（`.skillignore.local` の `!` ルールが有効のまま保つ項目は、理由とともに失敗として報告されます）、同じ target スイッチを開き、各 Skill を個別のスイッチ付きで一覧する。tracked repo では **Update repo** と **Uninstall repo** も使える。`disable-model-invocation: true` を持つ Skill は、一覧・タイル・詳細ページで **manual only** タグが付く。これは [`list`](/docs/reference/commands/list) で `m` キーが切り替えるのと同じ状態。リモートの既定ブランチ以外から入れた skill や agent（`install --branch`）は、一覧、タイル、**Updates** タブにそのブランチがタグで表示される。frontmatter に `metadata.version` がある skill と agent は、一覧、タイル、ツリービューの詳細、**Updates** タブにそれを `v1.2.0` のようなタグで表示する。**Updates** の tracked repo の行は複数の skill をまとめているため表示しない。詳細ページでは **Version** に表示され、その下の **Commit** はインストール時の commit を示す。リモートソースから入れた skill の詳細ページ（tracked repo は除く。こちらは **Git Sync** でブランチを切り替える）では、**Branch** にソースのブランチが並ぶ。ホストを問わず、どの Git リモート（HTTPS でも SSH でも）でも使える。ブランチを選ぶと確認のうえ、update と同じセキュリティ監査とローカル変更チェックを通してそのブランチから再インストールする。そのブランチにこの skill がなければ、現在のインストールはそのまま残る。プロジェクトでは、切り替えに成功するとそのブランチが `.skillshare/config.yaml` にも記録され、チームメイトもそのブランチからインストールする。Skill エディタでは、**Add field** が各フロントマターフィールドの説明を表示する。**Sync skills** / **Sync agents** はプレビューしてから、その種類だけをすべての Target に sync する。update、アンインストール、collect の後に表示される **Sync Now** からも同じダイアログが開く。ファイルブラウザーは、たどられた source リンク自体が Skill のルートである場合も、そのリンクを通して `SKILL.md` と添付ファイルを一覧表示します。 同じ repo・同じパスから複数回インストールされた skill には **Duplicate** タグが付き、一覧の上の通知から **Choose which to keep…** を開けます。各 skill のコピーを一つ残し（フォルダ内のもの、トップレベルのもの、最新のもの、または自分で選んだもの）、**Compare** で二つのコピーをファイルごとに左右に並べて比較でき、残りのコピーは [`doctor`](/docs/reference/commands/doctor#duplicate-installs) の提案どおり無効化されます。Dashboard の **Needs attention** と Doctor ページからも同じダイアログが開きます。GitHub の source グループには所有者のアバターが表示され、ブラウザーが `avatars.githubusercontent.com` から読み込む。 |
| **Extras** | **フォルダー**: Skill と一緒に sync される rules、commands、その他のフォルダ。**Edit target** で Target のフォルダ、ファイル名、モード、flatten、[ファイルフィルター](./extras.md#choosing-files)をプレビューしながら変更できる。**Edit extra** で Extra の名前を変えたり、別のソースフォルダを指定したりできる。global モードでは、一覧に [`projects`](/docs/reference/targets/configuration#projects) で project が宣言した extras も `<project>@<extra>` として表示され、project を開くタグが付く。ここと **Sync** で sync され、そのメニューから project の **Extras** タブが開き、そこで編集する。このページの **Add extra** はトップレベルの extra を追加する。**関連図** は各 extra の sync 先 Target を図で示し、sync が必要なものに印を付ける。extra や Target を選ぶと、つながっている相手が分かる。対象はトップレベルの extras で、project の extras には project の **Extras** タブに専用の図がある。[project の Extras](./extras.md#project-extras) を参照。**AGENTS.md**: global モードでは共有 `AGENTS.md` と、それを使う Target。Project では Project の `./AGENTS.md` と、各 Target がそれを読み込めるか。[1 つの AGENTS.md をツール間で共有する](../../how-to/daily-tasks/sharing-instructions.md)を参照  **Memory**: [メモリ共有ガイド](../../how-to/daily-tasks/sharing-memory.md)（英語スクリーンショット）。ノートの検索、プレビュー、編集、削除、INDEX リンク、**関連図** でのノート間のリンクとインデックスから届かないノートの確認、競合時の下書き保持、ファイルのバックアップ履歴と復元、**接続 → N ファイルを変更**。設定状態は読み取り済みを示しません |
| **MCP** | サーバーごとに 1 行表示され、行のカウントボタンに sync 先の Agent のロゴが並び、そのボタンでそれらのトグルを開く。**デフォルトのターゲット** に従う場合、どの Agent にも同期しない場合、Pi がツールを使う方法が既定と異なる場合は、名前の下に 1 行の説明が表示される。トグルの **デフォルトのターゲットに戻す** を押すとサーバー独自のリストが削除される。サーバーのダイアログでは **Target** の横に **デフォルトのターゲットを使用** または **カスタム** と表示され、同じリンクがある。**MCP を追加** は URL、コマンド、貼り付けたスニペット、またはファイルを受け付ける。**target からインポート** はインストール済みの Agent が既に持っているものを読み込む。サーバーのダイアログは左側にセクションを一覧表示し、それぞれに現在の内容を示す。**接続**（必須なのはこれだけで、**コマンドまたは URL** は入力内容から接続方式を決める）、**読み込む場所**、**ツール**、**Target**、続いてチェックした Agent、またはチェックを外していてもフィールドが設定されている Agent ごとにそのネイティブフィールド用のセクションが並ぶ。project では **読み込む場所** を省き、`skillshare mcp serve` には **ツール** がなく、オフのスイッチは名前と **Target** だけの短いフォーム 1 つになる。各サーバーのメニューには **各 Agent に書き込まれる設定を表示** があり、source とすべての Agent のファイルを一覧表示し、選んだものを未保存の編集を含めて表示する。コンフリクトでは **その Agent からインポート** か **ソースで上書き** を選べる。サーバーのダイアログの **ツール** セクションでは [ツールポリシー](./mcp.md#tool-policy) を設定する。保存済みかどうかに関係なくダイアログの現在の設定でサーバーを一度起動し、ツールをチェックできる一覧にする **ツールを読み込む**、`*` パターン用の **除外ルール** の行がある。ポリシーの一部を適用しない選択中の Agent がそれぞれ表示され、ポリシーを設定すると行にタグが付く。Pi サーバーでは、ダイアログに [Pi の内蔵 MCP](./mcp.md#pi) の設定もあり、説明、Pi がツールを使う方法、その他の Pi 設定を扱い、後者は [`piOptions`](./mcp.md#pi-options) を JSON で受け付ける。説明は情報アイコンのツールチップに表示される。**デフォルトのターゲット** は `mcp.targets` を編集する。Sync ボックスの **Sync MCP** は保留中の変更を一覧表示し、MCP の設定ファイルだけを書き込み、それぞれのバックアップを保存する。その下では [**チェック**](./mcp.md#check-servers-before-an-agent-starts-them) がサーバーをチェックし、**バックアップと復元** でそれらのバックアップをプレビューして復元できる。 サーバーダイアログの **読み込む場所** で **すべてのプロジェクト** か **指定したプロジェクト** を選ぶ。後者は[共有サーバー](./mcp.md#share-a-server-with-chosen-projects)になり、そうしたサーバーがあるとサーバー一覧は **グローバル** と **指定したプロジェクトのみ** に分かれ、その行には **N 件のプロジェクト** が表示される。その行を展開するか、ダイアログで **指定したプロジェクト** を選ぶと、読み込むプロジェクトをチェックでき、**フォルダーを追加…** で一覧にないプロジェクトを追加できる。それを使う各プロジェクトには、その[上書き](./mcp.md#override-a-shared-server)（継承している場合は Pi がツールを使う方法）が表示される。行ではボタンでそのプロジェクト向けの **上書き** ダイアログが開く。同じ名前のサーバーを独自に持つプロジェクトには **独自の … あり** と表示される。各プロジェクトの矢印は、チェックとダイアログの項目が保存または破棄されてから、そのプロジェクトの **MCP** タブを開く。プロジェクトが [Pi 向けに上書き](./mcp.md#override-a-global-server)したグローバルサーバーには **N 件の上書き** が表示され、その行には該当プロジェクトと変更内容が並ぶ。プロジェクトのリンクは、チェックが保存または破棄されてから、その **MCP** タブを開く。そのサーバーを削除すると、それらのプロジェクトのファイルも変更一覧に並び、**指定したプロジェクト** を選ぶと、チェックしたプロジェクトも含めて上書きが保存時に消えることが警告される。 |
| **Plugins** | Plugin ごとに 1 行表示され、その Agent がトグルとして並ぶ。行を展開すると、そのソースが対応する他の Agent も一覧され、いずれかにチェックを入れるとインストールのプレビューが表示される。行のメニューから sync、update、削除ができ、Skillshare がレビューしたローカルコピーを読み取り専用で閲覧する **View files** も開ける。同じソースから追加した plugin は 1 行にまとめられ、そのメニューはすべてに作用する。行の先頭のボックスでその行を選択でき、**すべて選択** でセクション全体を選択でき、下部のバーから選択した項目の Sync の開始・一時停止、更新、削除ができる。**Share** は、チェックした plugin を HTTPS ソースから追加し、チェックした npm の Pi パッケージを Pi にインストールさせるコマンドを 1 つコピーする。**config.yaml** ボタンは **Settings → Files** を `plugins:` セクションの位置で開きます。 **Add plugin** から **Skills and MCP servers** タブ（検出後）を開くと、Agent Plugin を[unpack](./plugin.md#unpack)できる。plugin の skill と MCP サーバー、サーバーの書き込み先 Agent、保存する名前、skill 用のフォルダーを選び、**Review changes**、**Apply changes** の順に進む。レビューには audit によるブロックと、実行または受け取る内容が変わるサーバーが示され、**Add anyway** でそのバージョンの検出を承認できる。**A plugin** タブは、代わりにネイティブ plugin としてインストールする。unpack した plugin は他の plugin と並んで一覧され、**Unpacked** タグ、バージョン、更新状態が付く。行を展開すると追加した skill とサーバーが表示され、メニューには **Check for updates**、**Update**、**Choose skills and MCP servers…**、**Remove** がある。**Remove** は skill を trash に移し、編集した skill は残す。サーバーを追加する更新や、サーバーが実行または受け取る内容が変わる更新では、先に確認を求める。dashboard には `--force`、`--skip-audit`、しきい値のオプションはないため、それらは CLI を使う。それらの skill とサーバーは、plugin 名が付いた読み取り専用で Skills ページと MCP ページに残る。 [Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins) を参照 |
| **Targets** | ステータス付きの Target 一覧。**ターゲットを追加** では **別のアカウント** も選べます。すでに使っている Agent の 2 つ目の config フォルダです。**カスタムターゲット** は一覧にないツール用です。どちらも、skillshare が sync するものをツールがどこから読むかを表示します。各 Target のページで include/exclude フィルタを編集し、ローカルのみの Skill を Source に collect し戻せる。アカウント Target には、一覧とそのページの両方にターミナルのボタンがあり、[`skillshare run`](/docs/reference/commands/run) のコマンドをコピーできる。右側の列はフィルタの要約で、**フィルターを編集**（フィルタがないときは **フィルターを設定**）でダイアログが開き、ルールとそれが通す行が並ぶ。ダイアログではパターンに一致する行数が付き、何にも一致しないルールはそう表示され、入力すると名前とパターンが候補に出る。先頭が同じルールが 3 つ以上あれば 1 つのパターンにまとめられ、各行のスイッチで除外したり戻したりできる。変更はすぐページに反映され、**キャンセル** でダイアログを開いたときのルールに戻り、ページの **保存** で書き込まれる。ルールにポインターを合わせると一致する行が強調され、行に合わせると **除外**、**含める**、**除外を解除** が出る。変更で結果が変わった行は少しの間色が付く。フィルタのプレビュー上部の検索ボックスで行を名前で絞り込み、一致した部分を強調表示できる。変わるのは表示だけで、フィルタ自体は変わらない。Project のページと Extras の **Edit target** ダイアログも同じプレビューと検索を使う。**Syncing** 列には各 Target が受け取るものがリンクとして並ぶ。**Skills**、**Agents**、**MCP**、**Hooks** とその数、Pi の **Extensions**、そして共有 `AGENTS.md` が接続済みの Target の指示ファイルで、クリックすると Target ページの該当タブが開く。MCP 設定ファイルを持つ Target には **MCP** タブがあり、サーバーごとに 1 行で選ぶ。クリックするとすぐ保存され、**Sync all targets** ですべての Target の MCP ファイルに書き込まれる。各 Target には、そのファイル名のタブ（**CLAUDE.md**、**GEMINI.md**、**AGENTS.md** など）もあり、読み込み順を表示し、ファイルを編集し、`AGENTS.md` に変換できる。Agent に [Skill 一覧の上限](/docs/reference/commands/sync#skill-listing-limits)がある Target のページには、Skill 一覧が上限のどれだけを使っているかと、上限を超えているかが表示される。また、Agent 自身の単位で [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) を設定または解除できる。次の sync がまだ上限を書き込んでいないときや、skillshare の外で設定された値のために適用されないときは、その旨が表示される。エディターがあるのは global モードで、sync が設定を書き込む Agent (Claude Code と Codex) の場合だけである。ほかの Agent と project モードでは、設定済みの上限を解除することだけができる。管理対象 project の Target では、エディターなしで上限だけが表示される |
| **Projects** | global mode のみ。global config が sync する project フォルダーで、`config.yaml` の [`projects`](/docs/reference/targets/configuration#projects)、このマシンだけに保存された project（**このマシン** と表示）、[`mcp.projects`](./mcp.md#projects-in-the-dashboard) から一覧される。同じ project はターミナルから [`skillshare project`](./project.md) でも管理できる。**プロジェクトを追加** はフォルダー、その target、sync する内容を指定し、ダイアログ下部の **保存先** で **このマシンのみ** を選ばない限り `config.yaml` に保存する（[`projects_storage`](/docs/reference/targets/configuration#projects-storage) が `machine-local` のときはこちらが既定）。**中の Git repo をすべてプロジェクトにする** は [`project add --scan`](./project.md#scan) と同じ動作です。**探す場所** に `.worktrees` などのフォルダーを並べ、**確認** で各フォルダーが Added、Kept、Skipped のどれかと理由を保存前に表示します。MCP と Hooks を選んだ場合は、追加された各 project に設定します。編集は project が保存されている場所に保存される。保存済みの project を移すには `skillshare project localize` または `share` を使う。このマシンが上書きしている project を削除すると、このマシンのコピーだけを削除するか、`config.yaml` 側も削除するかを確認する。削除した project の `mcp.projects` と `hooks.projects` のエントリーは残るため、フォルダーは一覧に残る。もう一度削除するとそれらも消える。各 project には **Skills** と **Agents** タブがあり、フィルター、プレビュー、書き込まれるフォルダーを表示する。**MCP** タブでは、そのフォルダー内で global サーバーをオフにしたり、その project 独自のサーバーを追加したりでき、それらのサーバー用の **チェック** もある。**Sync project** はプレビューしてから、その project の skills、agents、extras、MCP だけを sync する。すでに project フォルダーを指している Target は変換できる。project の **MCP** タブでは **オプトインの MCP** で[共有サーバー](./mcp.md#share-a-server-with-chosen-projects)をオンにでき、鉛筆ボタンでそのプロジェクトの[上書き](./mcp.md#override-a-shared-server)内容を変更でき、上書きしたサーバーには **上書き済み** タグが付く。Pi が読み込む global サーバーの行にも同じ鉛筆ボタンがあり、[そのプロジェクトでの Pi の exposure](./mcp.md#override-a-global-server) を変更できる。**読み込みの流れ** はサーバーの出どころと、global サーバーも含めてどの Agent が読み込むかを図で示す。ボックスにポインターを合わせるかフォーカスすると、そのサーバーの一覧が表示される。**Skills** と **Agents** タブには、ターゲット、**同期したファイルを git status に表示しない**（project の [`git_exclude`](./project.md#git-exclude)。保存したときに適用される）、スイッチ、同期されるものとスキップされるものを分けて見られるプレビュー付きのフィルター、書き込まれるフォルダー、同期モードが表示される。**Extras** タブにはその project が宣言する extras が一覧表示され、追加、編集、削除ができる。Target のパスは project フォルダーからの相対パスで、**Edit extra** は名前の変更のみ、**Remove** は extra が配置したファイルをフォルダーから取り除くこともできる。**Hooks** タブにはその project の hook が並び、**ここでの hook の管理をやめる** はフォルダーを `hooks.projects` から外す。次の sync で Skillshare がそこに書いた hook が削除される |
| **Context** | **Maintain** の下、**Audit** の上。**Skills** タブは、選んだ Skill の Target（`?target=`）について、各 Skill が Target のコンテキストに追加するトークン数を [`analyze`](./analyze.md) のように見積もり、その Target の Skill 一覧が Agent 自身の上限を超えていると警告する（[Skill 一覧の上限](./sync.md#skill-listing-limits)）。Skill は前回の使用回数（あれば）とともにすぐに表示され、その間にセッションログを読んで回数を更新する。**MCP** タブ（`?tab=mcp&agent=<target>`、project では `<root>@<target>`）には Agent セレクターがあり、数えたトークン数を [`warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget) と比較して、ツール数、数えたサーバーの数、予算超過の警告、サーバーごとのバーを表示する。ライブチェックがまだ数えていないサーバーには **not counted** のタグが付く。サーバー、ツール、Tokens の列見出しを選ぶと並べ替えられ、同じ見出しをもう一度選ぶと昇順と降順が切り替わる。ツール数またはトークン数で並べ替えると、未計測のサーバーは常に末尾に並ぶ。**Check live** は [`mcp check --live`](./mcp.md#count-tool-tokens) を実行し、すべてのサーバーを起動してカウントを更新する。**Sync** ページは sync の後、予算を超えた MCP Target ごとに警告し、**Open Context** を表示する。**MCP** ページの右レールには、トークン数が最も多い global Target（サーバーを読み込むのが project だけなら、最も重い project の Target）の **Context cost** カードがある |
| **Audit** | Skill と Agent のセキュリティスキャン。重大度別の検出結果を表示。[たどる source link](/docs/reference/targets/configuration#follow_source_links) を読み取れなかった場合は、Skills / Agents タブの横に **スキャン未完了** と表示され、部分的なスキャンが完全なスキャンと誤認されないようになる。このときスキャン後は問題なしではなく警告を表示し、ダッシュボードの **Needs attention** にも表示される。**Rules** タブでは、カテゴリごとにすべてのルールを閲覧できる: ルールをオフにする、重大度を変更する、カテゴリ全体に重大度を適用する、スキャンプロファイル（`default`、`strict`、`permissive`。`strict` を選ぶと、より緩いブロックしきい値も `HIGH` になる）を選ぶ、カスタム `audit-rules.yaml` のエディタを開く、のいずれかができる |
| **Settings** | タブ分け: **General**（Source パス、sync モード、更新の確認、[組み込みの監査ルール](./audit-rules.md#builtin-rules)、監査のしきい値、ログの件数、[plugin の古いコピー](./plugin.md#prune-copies)の整理）、**Appearance**（スタイル、モード、言語、カスタムテーマエディタ）、**Backup**（Target フォルダのスナップショット、`AGENTS.md` などのファイルの以前のバージョン、MCP 設定のバックアップ。[`backup`](./backup.md#dashboard) を参照）、**Log**（操作履歴）、**Health**（[`doctor`](/docs/reference/commands/doctor) と同じチェック）、**Extensions**（sync 時のファイル変換。**View files** で extensions フォルダをページ内に読み取り専用で表示し、**Open directory** でファイルマネージャーで開く）、**Files**（`config.yaml`、`.skillignore`、`.agentignore` の直接編集。`.skillignore.local` または `.agentignore.local` がある場合は、ファイルの後に適用されて上書きできるため、エディタの上にそのルールを表示します） |

サイドバー下部のコンパスボタンを押すと **使い方を見る** が開きます。はじめての人向けの短いクリップです。上の 6 本は、1 つの設定をすべてのツールで使う、新しいパソコンでも同じ skill を使うなど、Skillshare でできることを紹介します。その下には操作方法のクリップがページごとに並んでいます。選ぶと再生され、下のバーで一時停止や場面の移動ができ、矢印で一覧に戻ります。動きを減らす設定がオンのときは、動かずに場面だけが切り替わります。

まだ何もないページと、repo の追跡や project の追加のように想像しにくい選択肢では、短い例が一度再生されます。**リプレイ** でもう一度再生できます。設定ページの例は、別の sync モードを選ぶまで再生されません。動きを減らす設定がオンのときは、例の最後だけが表示されます。

変更一覧の横の **変更を破棄** は、確認後に選択した Git スコープ内の追跡中のファイルとステージング領域を最後のコミットに戻し、未追跡のファイルとフォルダーを削除します。Git に無視されたファイル、入れ子になった Git リポジトリ、残ったフォルダー、`root` スコープの `config.yaml` は保持されます。コミット履歴の変更やリモートへのプッシュは行わず、この操作は元に戻せません。**ドライラン** はファイルを変更せずプレビューします。変更を破棄するには、リポジトリに最初のコミットが必要です。

Git の競合比較ではファイル全体のバージョンを選びます。ファイルごとにローカルかリモートを選ぶか、**すべてローカルを保持**／**すべてリモートを保持**で一括選択し、適用前に個別の選択を変更できます。削除された側を選ぶと、そのファイルはマージで削除されます。両方のコミット履歴は保持され、キャンセルしてもファイルは変わりません。

**Updates** タブでは、プログレスバーに更新の進行状況が表示され、更新中の行が示されます。ブロックされた更新や失敗した更新は検索ボックスの下の別のセクションに表示され、検索とフィルターは一覧と同じくこのセクションも絞り込みます。その行の一部が隠れているときは、隠れている件数と **Clear filters** が表示されます。同じリポジトリの skill は 1 回の取得でまとめて更新され、それらの行は一緒に更新中と示されて一緒に完了します。upstream で変更のない skill はそのまま残り、最新と表示されます。更新が成功すると、その種類の同期に未反映の変更があるか確認します。**Sync Now** は適用する変更がある場合にだけ表示され、変更がなければ同期不要と表示されます。既存の symlink は更新された source の内容をすでに読み取れます。同期の確認に失敗した場合は、最新状態と表示する代わりにエラーと **Retry** が表示されます。 たどられた Git チェックアウトは、リンク名とターゲットパスを含む情報行として表示されます。`skillshare update --all` と同様、このタブではチェック、更新、強制再試行を行いません。チェックアウトは自分で管理するか、CLI で名前を指定して更新してください。 **Check for updates** は、インストール済みの skill、agent、追跡リポジトリをチェックします。Skills タブで行にチェックを入れると **Check N selected** が表示され、選んだ skill と追跡リポジトリだけをチェックします。ほかの行は前回の結果を保ちます。 検索ボックスにはテキストまたは `pr-*` のような glob を入力でき、名前とフォルダと照合されます（glob でない文字列は source とも照合されます）。**Source**、**Status**、**Folder** フィルターで一覧を絞り込めます。各オプションには、選ぶと残る行数が表示されます。検索やステータスフィルターを設定していない間、最新の行は **Show N up to date** にまとめて折りたたまれます。**Update all** は前回のチェックで最新だった行と、上流で削除された行（**Prune** で扱います）を除外します。まだチェックしていない行、チェックに失敗した行、ローカルで編集した項目は引き続き対象になります。チェックに失敗した行には、名前の下に理由が表示され、タブの見出しの下にある失敗件数をクリックすると、それらの行だけに絞り込まれます。Skills タブでは、Git の source から更新のある行に **Preview** があり、実行前に取り込まれる内容を表示します。skill の場合は、変更されたファイルごとに、インストール済みのコミットと最新のコミットとの diff を表示し、追跡リポジトリの場合は、新しいコミットとそれらが触れるファイルを表示します。ローカルで編集した skill には **View changes** があり、その編集内容を表示して、**Merge** または **Force overwrite local edits** を選べます。各行の `⋯` メニューには、その行に当てはまる操作として **Check for updates**（skill のみ）、**Update**、そして GitHub、GitLab、Bitbucket 上の source では **Open on GitHub**（または GitLab、Bitbucket）があります。リンクは source が追うブランチを開きます。ブランチを指定せずにインストールした source では、チェックでリモートのデフォルトブランチがわかると、そのブランチ名で開きます。チェック前は `HEAD` を開きます。 完全な **Check for updates** では、前回インストールまたは更新した後にソースリポジトリへ追加された skill も **New upstream** セクションに一覧表示されます。**Install** と **Install all** は `skillshare install` と同じセキュリティ監査を実行し、その結果も同じ形で表示します。監査でブロックされた skill は検出内容とともに **Security threats detected** を開き、**Force install** を選べます。しきい値未満の検出内容は **Installed with warnings** を開きます。ブロックされた行は最初の検出内容を保持し、**Retry** を表示します。

Skills タブの**まだ更新されません**には、[Skillshare が認識する CLI](/docs/reference/commands/update#cli-skills) に付属し、ソースの記録がない Skill と、このコンピューターでコマンドがまだ承認されていない Skill が並びます。**更新を設定**は、実行するコマンドまたは GitHub フォルダを表示してから**同意して更新**に進みます。コマンドで更新する Skill には、チェック結果の代わりに**更新時に確認**と表示されます。コマンドが失敗すると、行から CLI のメッセージと新しいコマンドの入力欄を開けます。インストールダイアログのソース欄にはインストールコマンドも入力でき、収集ダイアログではこのような Skill の更新を設定できます。新しいコマンドを実行できるのは、dashboard を動かしているコンピューターで、リバースプロキシを通さずに開いたときだけです。 プロジェクトに記載されたこのような Skill が未インストールの場合、**不足分をインストール**は先にコマンドを表示します。

`/collect`、`/install`、`/search`、`/trash`、`/backup`、`/log`、`/doctor` などの古いリンクは新しい場所にリダイレクトされ、`/analyze` と `/skills?tab=analyze` は `target` を保ったまま `/context` の **Context** ページにリダイレクトされます。

**Files** タブでは、エディタの横（幅の狭いウィンドウでは下）にパネルが表示されます。`config.yaml` の場合、カーソル位置のフィールドが何をするか、ファイルの構造、未保存の変更が表示されます。ignore ファイルの場合、現在のパターンが何を隠しているかが一覧表示されます。`Cmd+S` / `Ctrl+S` で保存します。開いた後に `config.yaml` が変更されていた場合（たとえばターミナルで Target が追加された場合）、保存しても何も書き込まれず、入力したテキストは残り、現在のファイルを再読み込みできます。保存に成功すると、置き換えられたバージョンが[ファイル履歴](./backup.md#file-history)に残ります。**Audit -> Rules -> Edit YAML** のルールエディタには同じパネルに加え、貼り付けた行に対してルールの正規表現を実行する **Test** タブがあります。

### テーマシステム

ダッシュボードには 3 つのスタイルと 3 つのカラーモードがあり、サイドバーの **Theme** ボタンまたは **Settings -> Appearance** で切り替えられます。

| 設定 | 選択肢 | デフォルト |
|---------|---------|---------|
| **Style** | `Clean`（落ち着いた高密度のデザイン。デスクトップ幅ではページがインセットパネルの上に載ります）、`Playful`（インク色のアウトライン、オフセットシャドウ、手書き風の見出し）、`Custom`（Clean または Playful をベースにした独自の配色） | Clean |
| **Mode** | `Light`、`Dark`、`System`（OS の設定に従う） | Light |

**Custom** を選ぶと、**Settings -> Appearance** にテーマエディタが開きます。14 種類のプリセット（Clean 用 10、Playful 用 4）から始めることも、ベースのスタイル、アクセントカラー、背景の色合い、角の丸み、フォントを自分で選ぶこともできます。ベースが Clean の場合は、ページにドットのテクスチャを加えたり、カードやリストの浮き上がり具合を設定したりもできます。**Advanced** では別指定のリンクカラーを、ベースが Clean の場合はさらにレイアウト、見出しとボタンのスタイル、枠線とアイコンの太さ、ガラスの範囲を設定できます：**Floating**（メニューと固定ツールバー）、**Everywhere**（カード、リスト、サイドバーも含め、ページの後ろに柔らかな光を置く）、**Solid**（ガラスなし）。ダークモードの色は、ダーク用のアクセントを自分で設定しない限り、アクセントカラーから自動で導出されます。すべてのテキストカラーは、載っている面に対して 4.5:1 以上のコントラストで読めるまで調整され、選んだ色を調整した場合はエディタがその旨を表示します。フォントが変えるのは英字と数字だけで、日本語・中国語・韓国語の文字はシステムフォントのままです。表示言語がこれらの場合はスイッチが表示され、オンにすると対応する Noto Sans も読み込みます。System 以外のフォントは Google Fonts から読み込まれます。エディタ上部のプレビューは、オプションを変更している間も常に表示され、変更が影響する部分を一瞬ハイライトします。編集したプリセットには変更ありと表示され、もう一度選ぶと元に戻ります。各カラーコード欄からはシステムのカラーピッカーも開けます。

**Share** では、テーマを小さな JSON ファイルとしてエクスポートしたり、JSON ファイルをインポートしたり、リンクをコピーしたりできます。リンクを開くと **Settings -> Appearance** が開き、テーマを適用するか確認されます。リンクは、コピーしたときと同じダッシュボードのアドレスで開きます。

テーマの設定（カスタムテーマを含む）は、このブラウザーの localStorage に保持されます。ダッシュボードの URL に `?style=clean|playful|custom` や `?mode=light|dark` を付けると、そのブラウザーでのスタイルやモードを指定できます。

### Project mode の違い

Project mode（`-p`）で実行すると、ダッシュボードは以下のように適応します。

- **サイドバー** に名前の下に `Project · <project path>` が表示される
- **Git Sync ページ** は非表示（Project の Skill は Project 自体の git を使用するため）
- **Sync** は `skillshare sync -p` と同様、Agent の Target フォルダのみバックアップする
- **Backup タブ** は Settings 内で非表示（代わりにバージョン管理を使用すること）
- **Tracked Repos セクション** は Dashboard から非表示（該当しないため）
- **Settings -> Files** は、グローバル版の代わりに `.skillshare/config.yaml` と Project レベルの `.skillignore` を表示する
- Dashboard の **バージョン状態** は、組み込みスキルがインストールされているグローバル source のものを **グローバル** と付けて表示する
- **Available targets** は Project レベルの Target（例: プロジェクトルートからの相対パス `.claude/skills/`）を一覧する
- **Targets** は Project の MCP サーバーを数えて切り替え、Project 自身のファイル（`.mcp.json` など）に書き込む。Claude Code、OpenCode、Kilo Code、Pi では **MCP** タブに、グローバルサーバーをこの Project でオフにするスイッチも表示される
- **Install** は Project 設定の `skills:` エントリを自動的に整合させる
- **Extras -> AGENTS.md** は共有ファイルではなく Project の `./AGENTS.md` を編集し、自身のファイルしか読まない Target 向けに小さな修正を提案する

## UI プレビュー

<div style={{display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '1rem'}}>
  <img src="/img/web-install-demo.png" alt="インストールの流れ" />
  <img src="/img/web-dashboard-demo.png" alt="ダッシュボードの関連図" />
  <img src="/img/web-skills-demo.png" alt="スキル一覧" />
  <img src="/img/web-skill-detail-demo.png" alt="スキルの詳細画面" />
  <img src="/img/web-sync-demo.png" alt="同期操作" />
  <img src="/img/web-search-skills-demo.png" alt="GitHub の検索画面" />
  <img src="/img/web-projects-demo.png" alt="プロジェクトフォルダーを一覧表示する Projects ページ" />
</div>

## REST API

Web ダッシュボードは `/api/` に REST API を公開しています。すべてのエンドポイントは JSON を返します。

| メソッド | パス | 説明 |
|--------|------|-------------|
| GET | `/api/overview` | Skill/Target の件数、モード、バージョン、設定フォルダ（`configDir`） |
| GET | `/api/resources?kind=skill` | メタデータ付きですべての Skill を一覧 |
| GET | `/api/resources/{name}` | Skill の詳細 + SKILL.md の内容 |
| GET | `/api/resources/templates` | Skill 作成に利用可能なパターンとカテゴリを取得 |
| POST | `/api/resources` | 新しい Skill を作成（name、pattern、category、scaffoldDirs） |
| DELETE | `/api/resources/{name}` | Skill をアンインストール |
| GET | `/api/targets` | ステータス、include/exclude フィルタ、Target ごとの想定件数、`skillListing`（各 Target の Agent が適用する Skill 一覧の上限、その出どころ、Target の `listing_budget` の状態）付きで Target を一覧 |
| POST | `/api/targets` | Target を追加 |
| DELETE | `/api/targets/{name}` | Target を削除。`warnings` には、その Target を名指ししたままの MCP と hooks の設定と、同期した Skill のコピーがフォルダーに残る場合にそのフォルダーを読み続ける Target が入ります |
| PATCH | `/api/targets/{name}` | Target の設定とフィルターを更新。`listing_budget` は `skills.listing_budget` を設定し、`0` で解除 |
| POST | `/api/targets/exclude` | スキルを 1 つ以上の target の `exclude` リストに追加する、またはそこから外す（`targets`、`names`、`exclude`）。各名前はリテラルのパターンとして書き込まれ、削除されるのもそのエントリだけ。オンにすると、`include` リストに含まれていない名前も追加される。同じスキルフォルダーに書き込む target はまとめて書き込まれる。`kept` は、名前を指定したスキルのうちパターンがまだ除外しているものの数を target ごとに数える。symlink モードの target、スキルがオフの target、project の target は拒否される。プロジェクトには `/api/projects/exclude` を使う |
| POST | `/api/projects/exclude` | 1 つ以上のプロジェクトの skills フィルターに同じ操作をする（`projects` は root で指定、ほかに `names`、`exclude`）。それぞれ、そのプロジェクトを宣言しているファイルに書き込む。`kept` はプロジェクトの root ごとに数える。symlink モードまたはスキルがオフのプロジェクトは拒否され、その場合は何も書き込まれない。global mode のみ |
| POST | `/api/sync` | sync を実行（`dryRun`、`force`、`kind`、`project` に対応。`project` は宣言済みの project ルートで、sync をその project の Target に限定する）。`dryRun` が指定されていない限り、まず Target をバックアップする。読み取りまたは書き込みできない Skill 一覧キーがあると 500 を返し、本文に sync の結果と `listing_error` が含まれる |
| POST | `/api/git/commit` | Source リポジトリからプッシュせずにローカル git commit を作成 |
| POST | `/api/git/discard` | 設定された Git スコープ内の未コミットの変更を破棄（グローバルモードのみ。リポジトリに最初のコミットが必要）。`dryRun` に対応。Git に無視されたファイル、入れ子になった Git リポジトリ、残ったフォルダー、`root` スコープの `config.yaml` を保持 |
| GET | `/api/git/status` | まだプッシュされていないコミット（`ahead`）と、最後の fetch 時点でまだプルしていない upstream のコミット（`behind`）を含む、Source リポジトリの状態。fetch は行わない |
| POST | `/api/push` | 変更をコミットしてからプッシュ。初回プッシュ時は upstream を設定する。remote にこのリポジトリにないコミットがある場合、`409` とエラーコード `push_rejected` で失敗する。プルしてから再度プッシュする |
| POST | `/api/pull` | プルしてから、リポジトリのスコープが保持するものを sync する。分岐した履歴はマージされる。`.gitignore` の管理ブロックと `.metadata.json` の競合は自動で解決される。その他の競合ではマージを取り消し、`409 pull_conflict` と `error_params` に `localHash`、`remoteHash`、双方のプレビューを含む `files` を返す。`resolution: { localHash, remoteHash, choices }` で再試行し、`choices` で各パスに `local` または `remote` を指定する。選択が古いか不完全な場合は新しいプレビューを返す。`dryRun` に対応。最初のプルがマージできない場合、エラーコード `merge_failed` で失敗する。`force: true` で再試行すると、remote ブランチでローカルファイルを置き換える。`alwaysSync: true` を指定すると、新しく取得したものがなくても target を sync する。ブランチのない remote では `400 remote_empty` を返す |
| GET | `/api/diff` | Source と Target 間の差分 |
| GET | `/api/diff/changes?kind=&name=&target=&file=` | コピーされた skill、agent、extra のファイル（`kind`。extra の `target` はそのパス、`file` はそのファイルの 1 つ）について、各 Target のコピーと同期で書き込む内容のファイルごとの差分。差分が同じ Target はまとめて返す |
| GET | `/api/mcp/changes?path=&project=` | `path` の Agent ファイルに同期で書き込む MCP サーバー項目ごとの差分。秘密情報は隠す。`project` は Claude Code のプロジェクトごとのオフリストを選ぶ |
| GET | `/api/hooks/changes?path=` | `path` の Agent ファイルに同期で書き込む hooks イベントごとの差分。秘密情報は隠す |
| GET | `/api/search?q=` | GitHub で Skill を検索 |
| POST | `/api/install` | ソースから Skill をインストール |
| GET | `/api/audit` | すべての Skill をセキュリティ脅威についてスキャン。たどる source link を読み取れなかった場合は、`audit --format json` と同じく `warnings` と `incomplete: true` を加える。以前に承認した検出結果は `acknowledged: true` を持ち、重大度ではなく `summary.accepted` に数える |
| POST | `/api/audit/accept` | 1 つの Skill または agent の検出結果 1 件を承認、または承認を取り消す（`{"kind": "skill", "path": "…", "key": "…", "accepted": true}`。`path` と `key` はスキャン結果の `scanTarget` と `acceptKey`）。検出結果がもうない場合は `finding_changed` を付けて `409` |
| GET | `/api/audit/rules` | カスタム監査ルールの YAML を取得 |
| PUT | `/api/audit/rules` | カスタム監査ルールを保存（正規表現を検証） |
| POST | `/api/audit/rules` | スターター用の audit-rules.yaml を作成 |
| GET | `/api/audit/rules/compiled` | 組み込みルールとカスタムルールをマージした後のすべてのルール、有効なプロファイル、適用中のブロックしきい値、および組み込みルールが実行されるかどうか |
| POST | `/api/audit/rules/builtin` | すべての組み込みルールをオフまたはオンに戻す（`{"enabled": false}`） |
| POST | `/api/audit/rules/toggle` | ルールまたはパターン全体を有効化・無効化・再評価 |
| POST | `/api/audit/rules/reset` | カスタムルールを削除し、組み込みのデフォルトに戻す |
| PATCH | `/api/audit/policy` | `blockThreshold`、`profile`、またはその両方を設定。`profile` だけを送ると、その profile のしきい値のほうが厳しい場合はそれも保存する。適用されるポリシーを返す |
| GET | `/api/log` | オプションのフィルタ付きでログエントリを一覧 |
| GET | `/api/config` | 設定を YAML として取得。内容そのものに対応する `revision` 付き |
| PUT | `/api/config` | 設定 YAML を更新。`GET` で得た `revision` を送ると、その後ファイルが変更されていた場合に `409` とエラーコード `config_changed` で保存を拒否する。送らない場合は、現在の内容をそのまま置き換える |
| GET | `/api/skillignore` | `.skillignore` の内容、ある場合は `.skillignore.local` の内容、ignore の統計を取得 |
| PUT | `/api/skillignore` | `.skillignore` の内容を更新。`/api/config` と同じく `GET` の `revision` を送れる |
| GET | `/api/doctor` | すべてのヘルスチェックを実行（JSON） |
| GET | `/api/doctor/stream` | すべてのヘルスチェックを Server-Sent Events で実行。チェックが見つかるたびに `check` イベントを送る。時間のかかるチェックはまず状態 `pending` で届き、同じ名前の後続の `check` イベントで置き換えられる。その結果を必要としないチェックは先に届く。最後に `/api/doctor` と同じ JSON を `done` で送る |
| GET | `/api/health` | 死活監視プローブ。サーバーの準備ができると `200` を返す |
| GET | `/api/version` | 現在/最新バージョン、アップグレードの可否（直近の自動チェックで結果を得られなければ `cliCheckFailed` が true）、Nix、PyPI、pixi でのインストールでは CLI を更新するコマンド（`nixUpgradeCommand`、`pypiUpgradeCommand`、`pixiUpgradeCommand`）。`.skillignore` で組み込みスキルが無効なら `skillDisabled` が true |
| POST | `/api/upgrade` | `skillshare upgrade` をその場で実行（バイナリが開発ビルドの場合は `devMode: true` を返し、Nix、PyPI、pixi でのインストールで新しい CLI が待機中の場合はコード `upgrade.nix`、`upgrade.pypi`、`upgrade.pixi` の `409` を返す） |
| POST | `/api/restart` | ローカル UI サーバーを再起動。任意の `{ "clearCache": true }` ボディでキャッシュされた UI アセットを先にクリア |

## インプレースアップグレード

ダッシュボードが新しい CLI リリースが利用可能であることを検出すると、**Update** ダイアログと **Settings → General** の **Updates** セクションの両方に **Update now** ボタンが表示されます。

1. UI が `POST /api/upgrade` を呼び出し、ホスト上で `skillshare upgrade` を実行します。
2. 新しいバイナリが配置されると、UI が `POST /api/restart` を呼び出してローカルサーバーを再起動します。
3. ブラウザは `GET /api/health` をポーリングし、新しいサーバーの準備ができ次第、自動的にリロードします。

skillshare を Nix でインストールしている場合も、エンドポイントは組み込みの skillshare Skill を更新しますが、CLI の更新は Nix に任せます。新しい CLI がある場合は `409`（`upgrade.nix`）を返し、ダイアログに Nix での更新方法が表示されます。クリックする前から、ダイアログには Nix で CLI を更新する方法が表示されます。`nix profile` でのインストールでは `nix profile upgrade skillshare`、それ以外では Nix 設定の再ビルドです。[upgrade](./upgrade.md#nix-users) を参照してください。

`skillshare-cli` を uv、pipx、pip、pixi でインストールした場合も同様です。エンドポイントは組み込みの Skill を更新し、新しい CLI がある場合は `409`（`upgrade.pypi`）を返します。ダイアログはクリックの前後に `uv tool upgrade skillshare-cli` のようなインストーラーのコマンドを表示します。[upgrade](./upgrade.md#pypi-users) を参照してください。

pixi でインストールした `skillshare` conda パッケージも同様に `409`（`upgrade.pixi`）を返し、`pixi global update skillshare` または `pixi upgrade skillshare` を案内します。[upgrade](./upgrade.md#pixi-users) を参照してください。

実行中のバイナリが開発ビルド（`version == "dev"`）である場合、upgrade エンドポイントは `devMode: true` を返し、UI はディスク上の何も変更せずに再起動をシミュレートします。

自動リロードが完了しない場合、ダイアログは `skillshare ui start` を実行してバックグラウンドサーバーを復旧するよう案内します。

## リバースプロキシ {#reverse-proxy}

プロキシを使わずに、SSH や Tailscale などのプライベートネットワーク経由で自分の別のマシンのダッシュボードを開くには、[プライベートネットワーク上のマシン](/docs/how-to/sharing/private-network) を参照してください。

共有サーバー（ホームラボ、社内ツールプラットフォームなど）でダッシュボードを実行し、リバースプロキシの背後に置く場合は、ブラウザで開くアドレスを `--trusted-origin` で渡し、`--base-path` を使って他のサービスと並ぶサブパスの下で配信できます。

```bash
skillshare ui --base-path /skillshare --host 0.0.0.0 --trusted-origin https://tools.example.com --no-open
```

または環境変数を使う場合:

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

ダッシュボードが応答するのは、`localhost`、`http://192.168.1.20:19420` のような IP アドレス、`--host` で指定した名前、そして各 trusted origin のみです。それ以外のドメイン名は 403 になります。DNS rebinding 攻撃は、攻撃者が管理するドメイン名をあなたのマシンに向けるためです。各 origin はスキームとホスト、既定以外のポートならポートも含めて指定します（例: `https://tools.example.com`、`http://nas.local:8080`）。`--trusted-origin` を繰り返すか、`SKILLSHARE_UI_TRUSTED_ORIGINS` にカンマ区切りで指定します。trusted なアドレスに到達できる人は、Agent が実行するコマンドを書き込む MCP、Hooks、Plugins ページを含むダッシュボード全体を使えます。自分で管理しているアドレスだけを列挙し、プロキシで到達できる相手を制限してください。

### Nginx

```nginx
location /skillshare/ {
    proxy_pass http://127.0.0.1:19420;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 600s;
}
```

### Caddy

```
handle /skillshare/* {
    reverse_proxy 127.0.0.1:19420
}

redir /skillshare /skillshare/
```

両方の例のように、ブラウザの `Host` ヘッダーをポートも含めてそのまま渡してください。ダッシュボードは `Host` を trusted origin と照合し、リクエストの `Origin` が `Host` と一致しない場合、ダッシュボードは変更を拒否します。これにより、他の Web サイトがブラウザ経由で変更を行うことを防ぎます。Caddy はデフォルトで `Host` を保持します。`header_up Host` で書き換えないでください。

低速なネットワークで大きなリポジトリからインストールや更新を行う場合や、大量のリソースを同期する場合は、数分かかることがあります。Nginx はデフォルトで 60 秒経つとリクエストを打ち切るため、例では `proxy_read_timeout` を 600 秒に引き上げています。Caddy はデフォルトで完了まで待ちます。

:::tip
`--base-path` を使わない場合、ダッシュボードは従来どおり動作します — `localhost:19420` への直接アクセスに追加の設定は不要です。
:::

## Docker での使用

Docker 内で Web UI を使うには（初回の UI ダウンロードにネットワークアクセスが必要）:

```bash
make playground

# コンテナ内で:
skillshare ui --host 0.0.0.0 --no-open
```

その後、ホストマシンで `http://localhost:19420` を開きます（ポート 19420 は自動的にマッピングされます）。

## Project mode

Web ダッシュボードは Project レベルの Skill を完全にサポートしています。

```bash
cd my-project
skillshare ui -p
```

または `.skillshare/config.yaml` が存在する場合は、単に `skillshare ui`（自動検出）でも構いません。

ダッシュボードは `.skillshare/config.yaml` を読み書きし、Project ローカルの Target に sync し、インストール後にリモートの Skill エントリを整合させます — CLI と同様です。

## ランタイム UI ダウンロード

`skillshare ui` は、初回起動時に対応する GitHub Release からビルド済みの UI アセットを自動的にダウンロードします。アセットは `~/.cache/skillshare/ui/<version>/`（`XDG_CACHE_HOME` を尊重）にキャッシュされるため、以降の起動は即座かつオフラインで行われます。

- **初回実行** には UI アセット（約 2 MB）をダウンロードするためのインターネット接続が必要です
- **以降の実行** はキャッシュされたアセットを使用します — ネットワーク不要
- **アップグレード時**、`skillshare upgrade` は新しい UI を事前ダウンロードし、新しいバージョンとアップグレード前のバージョンのキャッシュを保持します。それ以外のキャッシュ済みバージョンはクリーンアップされます
- **キャッシュを手動でクリアする** には `skillshare ui --clear-cache` を実行してください

## Homebrew に関する補足

すべてのインストール方法（Homebrew、Nix、PyPI、インストーラースクリプト、手動バイナリ）はランタイム UI ダウンロードを使用します。`skillshare ui` を実行すると、初回起動時に GitHub から UI アセットが自動的にダウンロードされます。以降はキャッシュされたアセットがオフラインで使用されます。

ダウンロード済みの UI キャッシュをクリアするには:

```bash
skillshare ui --clear-cache
```

## アーキテクチャ

Web UI は、対応する GitHub Release からランタイムにダウンロードされ、ディスクキャッシュ（`~/.cache/skillshare/ui/<version>/`）から配信される単一ページの React アプリケーションです。

```
skillshare ui
  ├── Go HTTP server (net/http)
  │   ├── /api/*    → REST API handlers
  │   └── /*        → Cached React SPA (runtime download)
  └── Browser opens http://127.0.0.1:19420
```

## 関連項目

- [status](/docs/reference/commands/status) — CLI のステータスチェック
- [sync](/docs/reference/commands/sync) — CLI の sync コマンド
- [Project Setup](/docs/how-to/sharing/project-setup) — Project mode のセットアップガイド
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) — Docker で UI を実行
