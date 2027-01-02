---
sidebar_position: 4
---

# plugin

対応ツール全体で完全な native plugin を管理します。Capability チェックは、インストール対応とフォーマット検出を区別します。まずは [Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins) から始めてください。

```bash
skillshare plugin                         # インタラクティブマネージャー
skillshare plugin add                     # Source → plugin → targets → review
skillshare plugin discover ./my-plugin --json
skillshare plugin add ./my-plugin --target claude --target codex --no-tui
skillshare plugin add ./my-plugin --no-tui   # Skillshare で管理だけして、target は後で選ぶ
skillshare plugin import review@team --from claude --no-tui
skillshare plugin list --json
skillshare plugin inspect review --json
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run --json
skillshare sync plugins --no-tui
skillshare plugin enable review --target codex --no-tui
skillshare plugin check review --json
skillshare plugin update review --target claude --no-tui
skillshare plugin update --all --no-tui
skillshare plugin remove review --no-tui
skillshare plugin prune --dry-run
skillshare plugin prune --target omp --dry-run
skillshare plugin unpack owner/repo --skills review,lint --mcp docs   # 一部の skill とサーバーのみ
```

`enable` と `disable` は **Skillshare の sync 選択**を変更するものであり、Agent 側のネイティブな enabled 状態を変更するものではありません。Target の選択を外すとその選択が保存されます。次の `sync plugins` で、定義自体は残したままその管理下インストールが削除されます。再び選択すると、次の sync で再インストールできるようになります。管理外の plugin には影響しません。target を追加することはなく、パッケージにバインディングのない target を指定すると、それを追加する `plugin add` コマンドを示して失敗します。

`--target` なしの `add`（またはインタラクティブな選択で何も選ばない場合）は、plugin をどこにもインストールせずに Skillshare で管理します。後から同じ source と `--name` で target を追加するか、dashboard でその plugin の行から選べます。その時点の source がインストールされます。このような plugin は最後の target を外しても管理下に残ります。`--target` なしの `remove NAME` で Skillshare から削除します。

### このマシンだけ {#machine-local}

```bash
skillshare plugin disable review --target codex --machine-local --no-tui
```

`--machine-local` は、選択を共有設定ではなくこのマシンの plugin 状態に保存するため、ほかのマシンは共有設定の選択のままです。このマシンでは `sync plugins`、`update --all`、`check` がこの選択に従い、`list` と `inspect` は target に `enabled on this machine only` または `disabled on this machine only` と表示します。共有設定がすでに選んでいる内容を選んだ場合（たとえば、すでに有効な target への `enable --machine-local`）は、この上書きが解除されます。共有設定も変更する通常の `enable` や `disable` でも同様です。target や package を削除したときも解除されます。ほかのマシンが共有設定から削除した場合は、このマシンの次の sync やほかの変更のときに解除されます。

## Pi Roam {#pi-roam}

グローバルモードの **プラグイン → プラグインを追加** に Git リポジトリまたはローカルフォルダーを入力します。Pi Roam のマニフェストスキーマまたは `@earendil-works/pi-roam` のピア依存関係を検出し、Pi Roam 専用ならインストールのプレビューを自動表示します。`npm:` は対象一覧から Pi Roam を選ぶか、`pi-roam plugin install npm:@scope/package` を貼り付けてください。

ローカルで稼働中の Pi Roam 1.12.x の default インスタンスの所有者が対象です。macOS と Linux では警告を確認し、有効にするプラグインを選んでインストールします。Pi Roam はソース全体をインストールするため、既定で有効なプラグインは未選択でも無効化前に実行されることがあります。Pi Roam 専用欄にインストール済みのソースが並びます。画面からのインストール後は自動で管理されます。その他のソースは「Skillshare で管理」を選び、確認してください。再インストールや有効状態の変更はありません。リモートソースも更新チェックに含まれます。更新前にバージョンまたはコミットと対象の全プラグインを確認してください。Windows では CLI でインストールします。以前の Pi アカウントが `pi-roam` なら先に名前と参照を変更してください。

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

`enable` と `disable` にはプラグイン名、`inspect`、`update`、`retry`（失敗時）、`unimport`（関連付け解除）、`remove` にはソースキーを指定します。削除は無効なものを含む全プラグインに影響します。依存関係とロックは Roam で確認します。`check` はネットワークで更新を確認します。

## コマンド

| コマンド | 動作 |
|---|---|
| `list` | 設定済みのバインディングとネイティブインストール状態。ターミナルではインタラクティブマネージャー |
| `discover SOURCE` | ローカルフォルダー、`owner/repo`、HTTPS Git リポジトリ、GitHub のパッケージフォルダーや Herdr mod のリンクを検査 |
| `add [SOURCE]` | plugin 全体とその target アダプタを選択してインストール。または Pi・Oh My Pi 経由で `npm:` パッケージをインストール |
| `import [NATIVE-ID]` | 再インストールや有効化を行わずに既存のインストールを取り込む |
| `unimport NAME` | 指定したターゲットのローカル import をアンインストールし、共有ソース宣言を保持 |
| `inspect NAME` | 管理下の 1 つの package を検査 |
| `sync [NAME]` | 選択済みの target を整合させ、未完了のネイティブ操作を再試行 |
| `check [NAME]` | Source の内容を記録済みのダイジェストと、または npm パッケージのバージョンを npm の最新と比較。更新は行わない |
| `update [NAME \| --all]` | Source の変更を確認し、対応するネイティブ更新操作を使用 |
| `enable / disable [NAME]` | 次の sync に target を含める / 除外する |
| `remove [NAME]` | 管理下のバインディングをアンインストールし、その定義を削除 |
| `unpack SOURCE` | [Agent Plugin を unpack](#unpack) し、plugin としてインストールする代わりに、選んだ skill と MCP サーバーを単独のリソースとして取り込む |
| `prune` | 更新や削除のあとに残り、どこからも使われていない [plugin の古いコピー](#prune-copies)をゴミ箱に移動 |
| `prune --target omp` | 以前の更新が残した、どこからも使われていない [OMP のマーケットプレイスと cache](#omp-prune) を削除（OMP アカウントのストアはアカウント名を指定） |

引数なしのコマンドはターミナルで不足している入力をプロンプトします。非インタラクティブな変更コマンドには明示的な入力が必要です。`sync` と `check` はすべての package を対象に動作でき、`update` は `--all`（`-a`）を指定するとすべての管理下 package を更新します。1 つの package を複数の Agent で更新する場合（`--target` なし、または 2 つ以上）も Agent ごとに同じように動作します。失敗した Agent は理由とともに報告され、ほかの Agent は更新され、コマンドは 0 以外で終了します。ほかに更新する Agent がない場合や、`--target` を 1 つだけ指定した場合は、更新はブロックされます。`sync --all` は plugin を含み**ません**。`sync plugins` を明示的に使うか、`--plugins` を付けて（`sync --all --plugins`）plugin sync を最後のステップとして実行してください。

プラグインのソースにアクセスできない場合、パッケージ名を省略した `plugin check` と `plugin sync` は失敗したプラグイン名を表示し、残りの処理を続けてからゼロ以外の終了コードを返します。置き換え先のソースを取得できない場合は、既存のインストールを維持します。

`check` と更新のプレビューは、各 plugin に含まれるものを一覧にします。インストール済みのバージョンになかったもの（hooks など）が新しいバージョンに加わると、完了した更新の結果も含めて `new since the installed version` の後に表示します（`check` と `update --dry-run` の `--json` では `addedComponents`）。

`sync` は、この環境に CLI がインストールされていない Agent をスキップします。共有 config が一部の環境にしかない Agent に package をバインドしていても動作します。スキップした Agent ごとに `skipped: omp (not installed here)` のような行を 1 行表示し、残りを適用して終了コードは 0 のままです。`--json` では `skippedTargets` に一覧されます。スキップした binding は宣言、レシート、保留中の削除を保持するため、CLI をインストールした後の次の sync で完了します。その source は取得しないため、この環境に存在しなくてもかまいません。そのような環境で `sync --target omp` を指定した場合、インストール済みでも失敗する CLI、ほかのすべてのアクションは、これまでどおりブロックされます。

Claude marketplace の `git-subdir` は同じ GitHub リポジトリ内のフォルダを指定できます。`discover` はリポジトリ、フォルダ、ref を表示します。`add` はそこでマニフェストを読み、`check` と `update` 用にフォルダと ref を保存します。ブランチが消えてもインストール済みのコピーは残ります。Claude ID が変わる場合、プレビューは両方の ID を表示し、重複インストールを防ぎます。設定は自動で引き継がれません。

フックを宣言する Codex プラグインのインストールや更新に成功すると、Skillshare は `/hooks` での確認を促します。開いているセッションに以前のエラーが残る場合は、そのセッションを再開してください。

## オプション

| オプション | 意味 |
|---|---|
| `--target TARGET` | 繰り返し指定可能な選択: `claude`、`codex`、`cursor`、`antigravity`（エイリアス `agy`）、`antigravity-cli`、`copilot`、`grok`、`muse`、`pi`、`omp`、`opencode`、`herdr-app`、または [Agent の別のアカウント](#accounts)の名前。下の capability 表を参照 |
| `--plugin NAME` | source のマーケットプレイスから 1 つの plugin を選択 |
| `--name NAME` | 追加またはインポート時の論理的な package 名 |
| `--from TARGET` | Claude、Codex、Antigravity CLI、Copilot、Grok、Muse、Pi、OMP のマーケットプレイス、OpenCode、または [Agent の別のアカウント](#accounts)からインポート |
| `--share` | インポートした plugin の[ネイティブ ID と marketplace](#native-ids) を共有設定に記録し、他のマシンが Agent の marketplace からインストールできるようにします（Claude または Codex からの `import`） |
| `--accept-native` | 共有設定が宣言する[ネイティブ ID](#native-ids) を、Agent 自身の marketplace から `sync` または `update` でインストールすることを許可します。ターミナルやダッシュボードで承認できない場合に必要です |
| `--machine-local` | `enable` または `disable` を共有設定ではなく、[このマシンだけ](#machine-local)の plugin 状態に保存 |
| `--all`, `-a` | すべての管理下 plugin を更新（`update` のみ。package 名や `--source-ref` とは併用不可） |
| `--dry-run`, `-n` | Skillshare または Agent の設定を変更せずにプレビュー |
| `--source-ref REF` | `discover`、`add`、`update` 用の git ブランチ、タグ、またはコミット。リモート source のみ |
| `--entry PATH` | package ルートからの相対パスで明示的にビルド済みの OpenCode JS/TS エントリ、または [Herdr ランチャー](#herdr-app)の実行ファイルを指定（`discover` と `add`） |
| `--place` | mod のパネルを使用中の Herdr レイアウトへ必ず追加し、追加できない場合は失敗にする（`--target herdr-app` での mod 1 つの `add`。[Herdr app](#herdr-app) を参照） |
| `--no-place` | Herdr mod のファイルだけを追加し、パネルはレイアウトに追加しない（`add` のみ） |
| `--revision ID` | プレビュー以降に source、設定、またはネイティブインベントリが変わっていた場合に適用を拒否 |
| `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` | `unpack` が残す skill を選択（`--include-skills` は `--skills` の別名）。[unpack する内容の選択](#unpack-selection)を参照 |
| `--mcp`, `--exclude-mcp`, `--all-mcp`, `--no-mcp` | MCP サーバーについて同様（`--include-mcp` は `--mcp` の別名） |
| `--into DIR` | unpack した skill を受け取る skills source のサブディレクトリ（`unpack`） |
| `--force`, `-f` | `unpack`: plugin が所有していない skill とサーバーを置き換え、ローカルでの編集を上書きする。unpack 済み plugin の `update` と `remove`: ローカルでの編集も上書き・削除する。置き換えられた skill や削除された skill は trash に移る。[所有権](#unpack-ownership)を参照 |
| `--accept-audit`, `--skip-audit`, `--audit-threshold LEVEL`（`--threshold`, `-T`） | unpack した skill の audit オプション（`unpack`、unpack 済み plugin の `update`）。[audit](#unpack-audit)を参照 |
| `--yes`, `-y` | MCP サーバーを確認なしで追加または変更（`unpack`、unpack 済み plugin の `update`） |
| `--json` | 機械可読な出力。TUI を無効化。失敗時は 0 以外で終了します。出力済みのプラン・結果がその失敗を示し、無効な設定などその他の失敗では `{"error": "..."}` を出力します |
| `--no-tui` | インタラクティブメニューを無効化。`tui: false` でも同様 |
| `--global`, `-g` | global Skillshare config とネイティブユーザースコープ |
| `--project`, `-p` | project config。Claude、Antigravity、Pi、OMP、または OpenCode（global へのフォールバックはなし） |

JSON 出力には source パスとネイティブ識別子が含まれます。source URL に認証情報を含めないでください。ある変更操作が失敗しても、target 単位では成功した結果が返る場合があります。いずれかの target が失敗すると CLI は非ゼロ終了コードを返します。再試行する前に結果を確認してください。

## Agent Plugin を unpack する {#unpack}

`unpack` は、[Agent Plugin](https://agent-plugins.org/specification)（ルートに `plugin.json` があるソース）から skill と移植可能な MCP サーバーを取り出し、単独のリソースとして保持します。skill は skills source に、MCP サーバーは `mcp.servers` に置かれるため、通常の `skillshare sync` で設定済みのすべての Agent に書き込まれます。ネイティブ plugin としてはインストールされず、hook、command、agent、移植できないサーバーは unpack されません。結果ではスキップしたものとして一覧されます。

```bash
skillshare plugin unpack owner/repo --dry-run --json              # plugin の内容を一覧表示
skillshare plugin unpack owner/repo --skills review,lint --mcp docs
skillshare plugin unpack owner/repo --exclude-skills draft --all-mcp --target claude --target cursor
skillshare plugin unpack ./my-plugin --no-mcp --into my-plugin --name my-plugin -p
skillshare sync --all                                            # Agent に届ける
```

`SOURCE` は既存のディレクトリ、`owner/repo`、HTTPS Git URL、または GitHub の `tree` リンクです。`--source-ref REF` でブランチ、タグ、コミットを固定できます。ソースに複数の plugin がある場合は `--plugin NAME` で 1 つ選びます。`--name NAME` は Skillshare が記録する名前を設定します（デフォルトは plugin の名前）。同じ plugin を同じ名前で再度 unpack すると選択が変わりますが、その名前で別の plugin を unpack することは拒否されます。

選択フラグがない場合、`unpack` はターミナルで確認します。`--no-tui`、`--json`、またはターミナルがない場合は失敗し、plugin の skill とサーバーを出力します。`--dry-run` ではその一覧を出力して終了します。選択と一緒に `--dry-run` を指定すると、config、skill、サーバーを書き込まずに項目をプレビューします。`--json` は結果（`bundle`、`items`、`skipped`、`warnings`）を出力します。

### unpack する内容の選択 {#unpack-selection}

skill と MCP サーバーは別々に選びます。それぞれ、次のうち多くても 1 つを指定します。

| フラグ | 意味 | plugin が後から追加する項目 |
|---|---|---|
| `--skills a,b` / `--mcp a,b` | 指定した項目のみ（include リスト） | `new upstream ... (not selected)` と報告され、追加されない |
| `--exclude-skills a,b` / `--exclude-mcp a,b` | 指定した項目以外のすべて | 次の `update` で追加される。サーバーは[確認](#unpack-ownership)が必要 |
| `--all-skills` / `--all-mcp` | すべて（空の exclude リスト） | 次の `update` で追加される。サーバーは[確認](#unpack-ownership)が必要 |
| `--no-skills` / `--no-mcp` | この種類は何も選ばない | 追加されない |

2 種類のうち少なくとも 1 つは選択する必要があり、include に指定した名前が plugin にない場合はエラーです。別の選択で `unpack` を再実行すると、新しい項目が追加され、選択から外れた項目は削除されます。

`--target AGENT`（繰り返し指定またはカンマ区切り）は、unpack した MCP サーバーの書き込み先 Agent を設定します。`--target none` はどの Agent にも書き込みません。指定しない場合、サーバーは MCP のデフォルトに従います。skill は、source にある他の skill と同様、常にすべての target に届きます。`--into DIR` は skill を skills source の `DIR/<skill>` に置くため、すでにある skill と衝突しません。`DIR` が skill や tracked repo そのもの、またはその内側にある場合は、`--force` や `--dry-run` を付けても拒否されます。

### 所有権とローカルでの編集 {#unpack-ownership}

unpack した plugin は、自分が書き込んだ skill とサーバーを所有します。skill は skill のメタデータに、サーバーはこのマシンの plugin 状態に印が付きます（plugin のものと同一の project サーバーは、新しい clone でも所有されているものと認識されます）。

- plugin が所有していない同名の skill またはサーバーがあると、`unpack` は停止します。`--force` で置き換えられ、置き換えられた skill は先に trash に移るため復元できます。
- plugin が書き込んだ後に編集された skill やサーバーは、`update` でスキップされ、`modified` と報告されます。`update --force` で上書きされ、編集された skill は先に trash に移ります。
- サーバーを追加する更新や、サーバーが実行または受け取る内容（command、args、URL、`env`、headers、bearer token）が変わる更新は、確認するまで停止します。`unpack` は選択したサーバーを確認なしで追加します。ただし、前回の unpack 以降に plugin が追加したサーバーは、`--mcp` で名前を指定しない限り確認します。ターミナルでは Skillshare が確認し、それ以外では `--yes` を付けて再実行します。確認は表示されたコミットに対して有効なため、ソースが先に進んでいた場合は拒否されます。
- CI や定期実行スクリプトのようにターミナルがない場合や、`--json` を使う場合、Skillshare は確認を求められません。このとき確認が必要な `update` や `unpack` は 0 以外で終了し、その plugin には何も書き込みません。`update --all` はほかの plugin を引き続き更新します。`skillshare plugin update --all --yes` は誰も内容を見ないまま変更を受け入れるため、先に `skillshare plugin update --all --dry-run` で一覧を確認してください。
- `skillshare uninstall`、`move`、skill 単位の `update`、dashboard の SKILL.md エディターは、unpack された skill を拒否し、ここへ誘導します。削除するには、`unpack` で選択を変更してください。
- `skillshare mcp remove` と dashboard の MCP 削除ダイアログは、バンドルが所有するサーバーを拒否してここへ誘導します。外すには `unpack` で選択を変更してください。`plugin remove` はバンドルの skill とサーバーをまとめて削除します。

### Audit {#unpack-audit}

すべての skill は書き込み前に audit されます。ブロックしきい値以上の検出があると、何も書き込まれる前に unpack（または update）全体が停止します。しきい値は `--audit-threshold`（`critical`、`high`、`medium`、`low`、`info`、または `c|h|m|l|i`）、なければ `install` と同じ値です。つまり `audit.block_threshold`、なければ `audit.profile` のレベル、それもなければデフォルトです。プロジェクトで設定していない項目はグローバル config の値を使います。`--accept-audit` は処理を続行し、レビューしたコミットについて検出を承認済みとして記録するため、以降の update で再び止まることはありません。`--skip-audit` はスキャンを省略します。この 2 つは別のフラグです。承認は記録を残し、スキップは残しません。

### スコープと `bundles` の記録 {#unpack-bundles}

`unpack` は `-g` と `-p` に従います。どちらもない場合、カレントディレクトリに project config があれば project モード、なければ global を使います。unpack した plugin は、そのスコープの `config.yaml` の `bundles:` に記録され（[`bundles`](../targets/configuration.md#bundles) を参照）、書き込んだ内容はこのマシンの state ディレクトリで追跡されます。

skill の保存先がプロジェクト内にある場合、unpack した skill と `.metadata.json` は `.gitignore` に追加されるため、Git には表示されません。プロジェクト内のローカル plugin のソースはプロジェクトルートからの相対パスで記録されます。`--config local` を使う場合やローカル plugin がプロジェクト外にある場合は、メタデータのみが無視され、skill をコミットできます。すでにコミットした unpack 済みの skill も、Git に表示されたままです。新しく clone した後は `skillshare plugin update --all -p` で skill を復元します。plugin のソースにアクセスできる必要があります。`plugin remove` や選択の変更で残された編集済みの skill はローカル skill になり、Git に表示されます。

### 日常のコマンド {#unpack-commands}

| コマンド | unpack 済み plugin に対する動作 |
|---|---|
| `plugin list`, `plugin inspect NAME` | 追加した skill とサーバーとともに **Unpacked plugins (bundles)** の下に一覧される。`--json` には `bundles` キーがある。`plugins:` でネイティブにもインストールされている plugin には、Agent が重複して読み込む可能性があるため印が付く |
| `plugin check [NAME]` | `up_to_date`、`update_available`、`conflict`、`modified` と、新しい upstream の項目を報告する。何も変更しない。同名のネイティブ plugin がある場合、`NAME --target` はそちらを確認する |
| `plugin update NAME` または `--all` | ソースを読み直し、audit して、変更を書き込む。`--dry-run`、`--source-ref`、`--force`、`--accept-audit`、`--skip-audit`、`--yes`、`--audit-threshold` を受け付ける。`--all` はネイティブ plugin とともに unpack 済み plugin も更新する。同名のネイティブ plugin がある場合、`NAME --target` はそちらを更新する |
| `plugin remove NAME` | plugin の skill を trash に移し、サーバーと `bundles:` のエントリを削除する。編集した skill やサーバーは残る（自分のものになる。グローバルモードでは、git またはアーカイブの source から来た skill は、引き続きそこから更新できる）。`--force` ならそれらも削除する。`--dry-run` でプレビューできる。`--target` を付けるとネイティブ plugin の紐付けだけを削除し、同名の展開済み plugin は残します。 |
| `sync`, `sync plugins` | `sync plugins` はネイティブ plugin のみを扱う。unpack した skill とサーバーを届けるには `skillshare sync`（または `sync --all`）を実行する |

`skillshare update` と `skillshare check` は unpack した skill に触れません。そこで plugin 名を指定すると、`plugin update` または `plugin check` を使うよう促すヒントとともに失敗します。dashboard では [Plugins ページ](./ui.md)で管理できます。

## Target 対応表

| Target | フォーマット | Global | Project | Update |
|---|---|:---:|:---:|---|
| Claude Code | `.claude-plugin/plugin.json` | Yes | Yes | ネイティブ update。管理対象の内容が変わり、バージョンが同じか空の場合は `--keep-data` で再インストールします。無効なプラグインはスキップし、CLI がこのオプションに未対応なら処理を停止します。 |
| Codex | `.codex-plugin/plugin.json`、Agent Plugins ルートマニフェスト、または Claude マニフェスト | Yes | No | レビュー済みの Source を更新して再度 add。Codex で有効な場合のみ |
| Cursor | `.cursor-plugin/plugin.json` または Agent Plugins ルートマニフェスト | Yes | No | reviewed されたローカルコピーを置き換え |
| Antigravity Desktop | `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、またはルートの `plugin.json`（明示的な名前が必要） | Yes | Yes | reviewed されたローカルコピーを置き換え |
| Pi | `pi` resources を持つ `package.json`、または `pi-package` キーワードと慣例的な resource フォルダ | Yes | Yes（ネイティブな project trust が必要） | 管理下 source スナップショットを更新 |
| Oh My Pi | ネイティブ互換のメタデータを持つ、マーケットプレイス経由のローカル/Git plugin、および `npm:` パッケージ | 新しい cache へのインストール/再インストール、インポート、スコープを限定した削除 | OMP の project アンカーで | 更新は新しい cache に再インストール。削除しても共有 cache は保持。使われていないものは [`prune`](#omp-prune) で削除 |
| OpenCode | SDK 依存を持つ `package.json`、`.opencode/plugins/` エントリ、または明示的な `--entry` | Yes | Yes | 管理下 source スナップショットを更新 |
| Herdr app | plugin マニフェストのない source のルートにある `mods/<id>/main.js`、または `--entry` で指定したランチャー | Yes | No | Skillshare がインストールしたファイルを置き換え |

| Antigravity CLI | `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、ルートの `plugin.json`、または `agy` が受け付ける Claude マニフェスト | Yes | No | reviewed された source を更新（ネイティブな enabled 状態がわかっており enabled の場合のみ） |
| GitHub Copilot CLI | `.plugin/plugin.json`、`.github/plugin/plugin.json`、Claude マニフェスト、または Agent Plugins ルートマニフェスト | Yes | No | reviewed された source を更新（ネイティブな enabled 状態がわかっており enabled の場合のみ） |
| Grok Build | `.grok-plugin/plugin.json` または Claude マニフェスト | インポート/削除のみ。インストールにはネイティブな trust が必要 | No | ネイティブに update |
| Muse Code | `.muse-plugin/plugin.json`、Claude または Codex マニフェスト、または Agent Plugins ルートマニフェスト | Yes | No | 更新後のスナップショットを再インストール。Muse で無効にしたプラグインは無効のまま |
| Kimi Code | `kimi.plugin.json` または `.kimi-plugin/plugin.json` | 検出のみ | No | 自動化されていない |
| Hermes | `.hermes-plugin/plugin.yaml` | 検出のみ | No | 自動化されていない |
| Devin | `.devin-plugin/plugin.json` | 検出のみ | No | 自動化されていない |

Kimi の非インタラクティブなライフサイクル、Hermes のプロファイルインベントリ/同意、Devin のローカルインベントリ/trust/クラウド区別は、これらのアダプタではまだ検証されていません。フォーマットは discovery 中に表示されますが、インストールは理由付きで無効化されています。source が target を宣言していても、Skillshare がそれを管理できることを意味しません。
`list --json` と `discover --json` には、許可された操作を含む `targetDefinitions` が含まれます。discovery ではさらに、各フォーマットの version、コンポーネント、entry、検証上の問題を示す `targetInfo` も公開されます。壊れたマニフェストはその target に限定され、不正なカタログは有効なフォーマットを隠すことなく警告として報告されます。

Claude Code の [mod](https://code.claude.com/docs/en/plugins/mods/overview) は Claude Code の中でだけ動きます。Claude package の `hooks/hooks.json` が `modules` だけを持ち hook イベントを持たない場合、Claude マニフェストを読む他の Agent には hooks 以外の部分だけが提示され、mod だけの package は提示されません。

### Agent の別のアカウント {#accounts}

[Agent の別のアカウント](/docs/reference/targets/configuration#agent-config-dir)として宣言された Target は、`claude`、`codex`、`opencode`、`pi`、`data_dir` を持つ `muse`（後述）、および `config_dir` が名前付きプロファイルの agent ディレクトリ `~/.omp/profiles/<name>/agent` である OMP アカウント（後述）については plugin の Target でもあります。Skillshare は `CLAUDE_CONFIG_DIR`、`CODEX_HOME`、`OPENCODE_CONFIG_DIR`、`PI_CODING_AGENT_DIR`（OMP プロファイルアカウントは `OMP_PROFILE=<name>`）を通じて、そのアカウントの config ディレクトリに対して Agent 自身の CLI を実行します。

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

```bash
skillshare plugin add owner/repo --target claude-work
skillshare plugin import demo@market --from claude-work
```

[`cli`](/docs/reference/targets/configuration#agent-config-dir) を設定したアカウントは、代わりにその互換 CLI（Pi アカウントなら `omo` など）を同じ Config ディレクトリに対して実行します。Pi のアカウントでは `SENPI_CODING_AGENT_DIR` と `OMO_CODING_AGENT_DIR` も設定します。Pi の fork は `PI_CODING_AGENT_DIR` より先にこの 2 つを読むためです。CLI が見つからない場合、操作は失敗します。Skillshare が Agent 本体の CLI に切り替えることはありません。

Muse のアカウントは、[`data_dir`](/docs/reference/targets/configuration#agent-config-dir) を持つ場合に plugin の Target になります。Muse はインストール済みの plugin を `$XDG_DATA_HOME/muse` に保存しますが、`config_dir` はそこをカバーしないため、Skillshare は `config_dir` と `data_dir` の 1 つ上のフォルダを `XDG_CONFIG_HOME` と `XDG_DATA_HOME` に設定して `muse` を実行します。`data_dir` のない Muse アカウントには plugin がありません。その Muse がご自身の plugin ストアを共有してしまうためです。

```yaml
targets:
  muse-work:
    agent: muse
    config_dir: ~/.muse-work/muse
    data_dir: ~/.local/share/muse-work/muse
```

その Muse を `XDG_CONFIG_HOME=~/muse-config` と `XDG_DATA_HOME=~/muse-data` で起動している場合は、`config_dir: ~/muse-config/muse` と `data_dir: ~/muse-data/muse` を設定します。

Skillshare を実行するシェルの `XDG_DATA_HOME` がアカウントのストアを指しているときは、`muse` Target はブロックされます。アカウントの plugin をご自身のものとして管理してしまうためです。ご自身の Muse plugin を管理するには、この変数のないシェルから Skillshare を実行してください。

OMP アカウントの `config_dir` が名前付きプロファイルの agent ディレクトリ `~/.omp/profiles/<name>/agent` であるとき、そのアカウントは plugin Target にもなります。Skillshare は `OMP_PROFILE=<name>`（またはアカウントの `cli`）で `omp` を実行し、そのプロファイルの plugin ストア、marketplace レジストリ、cache だけを管理します。ほかの OMP `config_dir` は OMP の plugin ストアをリダイレクトせず、plugin Target にはなりません。シェルの `OMP_PROFILE` または `PI_PROFILE` が同じプロファイルを選択している場合、通常の `omp` Target はそのプロファイルではブロックされます。

アカウントは、所属する Agent の操作をそのまま引き継ぎ、自分の名前で独自のバインディングを保持します。そのため、一方のアカウントにだけ plugin をインストールすることもできます。アカウントは global スコープにのみ存在します。project の plugin は、1 つのアカウントではなく project に属します。`--target` と `--from` はアカウント名を受け付け、ターミナルのピッカーとダッシュボードの Plugins ページでは Agent と並んで一覧表示されます。

### Cursor と Antigravity

これらのアダプタは、plugin 全体をドキュメント化されたローカル discovery ディレクトリにコピーします。CLI 実行ファイルを必要とせず、マーケットプレイスのレジストリも変更しません。

- Cursor: `~/.cursor/plugins/local/<name>`。ローカルインポートを許可しておく必要があります。Cursor を再読み込みし、Customize を確認してください。同名のインストール済みマーケットプレイス plugin はローカルコピーより優先されます。
- Antigravity desktop: global では `~/.gemini/config/plugins/<name>`。workspace では `.agents/plugins/<name>`（または既存の `_agents/plugins/` ディレクトリ）。両方の workspace ディレクトリが存在する場合は、先に統合してください。
  ネイティブマニフェストは `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、ルートの `plugin.json` の順に検索します。複数のプラグインを含むリポジトリに `.antigravity-plugin/marketplace.json` がある場合、`antigravity` と `antigravity-cli` はこのカタログだけを使用し、`.claude-plugin/marketplace.json` にはフォールバックしません。
- スタンドアロンの **agy CLI** は独自の plugin ストアを持ちます。`antigravity` target はデスクトップ/workspace の discovery パスを管理するものであり、その CLI ストアではありません。`agy` は単なる Skillshare target のエイリアスです。スタンドアロン CLI には `--target antigravity-cli` を使ってください。`--target agy` は既存のデスクトップの意味のままです。

これらのローカル package には `plugin add` を使ってください。既存のローカルフォルダやマーケットプレイスインストールのインポートには対応していません。Skillshare は、所有していないフォルダ、symlink、またはローカルで編集された管理下コンテンツを上書きすることを拒否します。plugin の hook の実行時に残る Python の `__pycache__` フォルダーは編集として扱われません。明示的な Antigravity マニフェスト名を指定すると、Git のチェックアウトやスナップショットをまたいで identity を安定させられます。

### Herdr app {#herdr-app}

`herdr-app` target は、ファイルをコピーして Herdr の mod とランチャーアプリをインストールします。global 専用です。Skillshare はパッケージのコードを直接実行しません。Herdr のホームは `$HERDR_APP_HOME`、未設定なら `~/.config/herdr-app` です。

マニフェストや marketplace カタログがない source では、ルートの `mods/<id>/main.js` を mod として検出し、`<herdr home>/mods/<id>` にインストールします。リポジトリの途中にあるパッケージの場合は、`mods/` を含む GitHub フォルダーのリンクを貼り付けてください。特定の mod を選ぶには、その `mods/<id>/main.js` のリンクを貼り付けます。更新ではリンクの ref を使います。別の ref は `--source-ref` で指定できます。

ダッシュボードでは **リポジトリまたはフォルダー** にリンクを貼り付けて検索します。ランチャーの場合は **Herdr ランチャーの実行ファイル** にパスも入力し、mod の場合は空のままにします。ランチャーは通常の `package.json` も利用できます。

複数の Herdr mod が表示されたら、まとめて選択してから変更を確認できます。mod は個別に管理され、レイアウトやテーマは読み込みません。Herdr が `place` に従って追加したレイアウト項目は、mod をアンインストールしても残ります。

`mod.json` に `left`、`right`、`top`、`bottom` の配置を指定する mod を 1 つ追加する場合、**Herdr で mod パネルを表示** は既定でオンで、CLI ではフラグなしで配置されます。Herdr を開いたまま適用すると、再インストール時も、ファイルのインストールに加えて、使用中のレイアウトへのパネル追加がプレビューされます。ウィンドウはそのレイアウトのままです。公式 Skillshare mod も、Mod パッケージと Layout パッケージのどちらからでも、同じ方法でボタンとパネルを追加します。すでにある配置は重複しません。Herdr を閉じている場合、Dashboard と CLI はファイルのインストールだけを行い、Herdr を開いてからもう一度 mod を追加するよう案内します。`--place` を指定すると、この場合はエラーになります。Dashboard では、その mod のメニューに **Herdr にパネルを表示** が現れ、インストール済みのファイルはそのままパネルだけを追加します。ファイルのインストールだけを行うには、プレビュー前にオプションをオフにします（CLI では `--no-place` を指定）。

Herdr は自身のレイアウト（`main`、`terminals`、`win98`）を起動のたびに置き換えるため、これらのいずれかを使用中の場合、Skillshare はまず `<name>-skillshare` として一度だけコピーし、そのコピーへ切り替えます。次に配置する mod はそのコピーに入ります。ウィンドウが元のレイアウトに戻っていた場合は、再びそのコピーへ切り替えます。各 mod のノードには固有の ID（`skillshare-dock-<mod>`、公式 Skillshare mod では `skillshare-toggle` と `skillshare-panel`）が付くため、複数の mod が互いを置き換えずに 1 つのレイアウトを共有できます。

Herdr の選択を外して同期すると、mod がアンインストールされ、そのノードがレイアウトから取り除かれます。登録は残り、ウィンドウは移動しません。再び選択して同期すると、mod が再インストールされ、ノードが元に戻ります。レイアウトが変わってノードが収まらなくなった場合、mod はインストールされ、結果にその旨が表示されます。**削除**では、その mod 自身のノードだけを取り除き、あなたの編集や他の mod は残します。Skillshare が Herdr のレイアウトから作ったコピーは、他の mod が配置されておらず、レイアウト自体も、そのサイズやテーマも変更されていなければ、ウィンドウを元のレイアウトへ戻してから削除します。そうでない場合は保持します。以前のバージョンが記録したレイアウトのコピーは、未変更であればこれまでどおり切り替えを戻して削除します。編集済みのものは、削除した mod のノードを除いて保持します。必要なレイアウト切り替えのために Herdr を開いてください。

mod のフォルダ外を指すリンクはコピーされません。

```bash
skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
skillshare plugin add owner/lantern --entry bin/lantern-app --target herdr-app --no-tui -g
```

Lantern のようなランチャーアプリには `--entry`（source 内の実行ファイルへのパス）が必要です。コマンド名はエントリファイルの名前になり、`bin/lantern-app` なら `lantern-app` です。Skillshare は source を state ディレクトリにコピーし、管理対象のエントリのパスを表示します。コマンドをそのパスに向けてください。パスは更新後も変わりません。ランチャーは macOS と Linux でのみ動作します。

Skillshare はインストール先フォルダ全体を管理し、更新時に置き換えます。ローカル編集は退避するまで更新と削除をブロックします。インストール先の隠しファイル、`node_modules`、`__pycache__`は編集チェックから除外し、mod のルートの `jsconfig.json` と `.d.ts` ファイルも除外し、更新時に保持しません。source に含まれる場合はコピーします。削除は生成ファイルを含むフォルダ全体を削除します。置き換えが中断した場合は、再試行前に表示されたバックアップを確認してください。

Skillshare は自分がインストールしていない mod やランチャーを引き継がず、`import` もできません。同名の mod やランチャーが存在する場合、`add` は拒否します。先に退避してから、もう一度 add してください。

```bash
mv ~/.config/herdr-app/mods/my-mod ~/my-mod.bak
```

`update` はインストール先を表示し、mod が動いているとは断言しません。Herdr はファイルが変わると mod を再読み込みします。`herdr-app status` で確認してください。`place: none` の mod は自動で配置されないため、手動でレイアウトに追加してください。ランチャーの update の前にはアプリのチャットと readout を閉じ、update の後に開き直してください。

Herdr app のないマシン（ホームが存在しない）では、`sync`、`check`、`update` は `herdr-app` のバインディングを（ランチャーも含め）何も取得せずにスキップし、plugin の他の target は通常どおり実行されます。バインディングの宣言は残ります。そのようなマシンでの `herdr-app` への `add` は拒否されます。`remove` はホームを作らずにバインディングを削除し、その他の操作はスキップします。ホームが存在してもフォルダでない場合、この target はブロックされます。

### Oh My Pi (OMP) {#omp}

OMP は Pi の package コマンドではなく、独自のマーケットプレイスのライフサイクルを使います。Skillshare は
レビュー済みのローカル/Git の plugin source を管理し、`name@marketplace` で識別される
ネイティブのマーケットプレイスエントリをインポートします。

```bash
skillshare plugin add ./my-omp-plugin --target omp --dry-run --json -g
skillshare plugin add ./my-omp-plugin --target omp --no-tui -g
skillshare plugin import demo@my-market --from omp --dry-run --json -g
```

インストールには、OMP **18.6.1+**、レビュー済みのローカル/Git source、検証済みでまだ使われていない cache の配置先、
そしてまだ存在しないスコープ内のランタイム配置先が必要です。
ランタイムの package 名は、マーケットプレイス名だけでなく、レビュー済みの source から決まります。既存のモジュールディレクトリやリンクは
置き換えられずにインストールをブロックします。配置先はプレビューに紐付けられ、インストール前に再確認されます。
アダプタは plugin のツリーをまとめて保ち、
ネイティブのマーケットプレイスインストールを使い、結果の登録を検証します。カタログは `.omp-plugin/marketplace.json` を優先し、OMP カタログが存在しない場合に限り
`.claude-plugin/marketplace.json` にフォールバックします。OMP entry は `package.json` に
`omp.extensions` または `pi.extensions` を宣言した package を参照でき、npm 名が異なる場合や未指定でも marketplace の
plugin 名を使います。各カタログが同名 plugin を別のフォルダに置く場合、OMP は独自のパス、
バージョン、components を保持します。テキストの discovery は build ごとに行を分けます。
JSON は一つの論理 candidate を保持し、`targetInfo` に target ごとのパスと metadata を返します。
target のバージョンが異なるか不明な場合、共有 `version` は空になり、Agent を選ばずに追加しても特定 build のバージョンは記録されません。
OMP カタログが存在する限り、OMP entry が欠落または無効でも Claude build には戻りません。
プレビューでは、ファイルを書き込む可能性がある OMP ネイティブの `--dry-run` は呼び出しません。適用前に
source を確認してください。OMP は plugin の
extension とツールを、project の信頼確認なしに、次回起動時にプロセス内で実行できます。インストールは、それらのリソースが正常に読み込まれたことの証明ではありません。

**npm 依存関係:** `omp plugin install` はプラグインをコピーするだけで、プラグインが import するパッケージはインストールしません。
プラグインの `package.json` に `dependencies` または `optionalDependencies` がある場合、Skillshare は続けて
OMP がインストールした cache フォルダで `bun install --production --omit=peer --ignore-scripts` を実行します。
そのため source に `node_modules` を同梱する必要はありません。bun はプラグイン自身のフォルダにある lockfile を使います。より大きなリポジトリのルートにある lockfile はコピーされません。
プラグイン自身の `postinstall` を含め、インストールスクリプトは実行しないため、ネイティブコードを含む依存関係は prebuild を同梱している必要があります。
OMP が Pi のランタイムを自分で提供するため、peer 依存関係はスキップします。依存関係はレビュー済みのスナップショットには含まれません。
Skillshare を実行するマシンの `PATH` に bun が必要で、ない場合はインストールがブロックされます。
bun が失敗すると、Skillshare は後述のスコープ単位の adapter でプラグインをそのスコープから再び削除し、cache は保持します。
メッセージに表示された `bun install` コマンドをそのフォルダで実行して原因を確認し、もう一度同期してください。
更新は新しいバージョンをインストールする前に以前のバージョンを削除するため、更新が失敗すると、その同期までスコープにはどちらも残りません。
更新は新しい cache に再インストールするため、依存関係もあらためてインストールされます。
`package.json` にある依存関係が cache フォルダにそろっていないプラグイン（以前の Skillshare でインストールしたものや、bun のインストールが中断されたものなど）を `sync` や `update` が見つけると、プランにそう表示され、適用するとそこで同じ `bun install` を実行します。失敗してもプラグインはそのまま残ります。bun がない場合、プランは不足を伝えるだけで、残りの同期は続行されます。`doctor` もこのようなプラグインを報告します。

**OMP 18.6.1+ の共有 cache の制限:** ネイティブの uninstall と upgrade は、
別の project がまだ参照している plugin の cache ファイルを削除または置き換える可能性があります。
18.13.0 より前は、ユーザーレジストリと現在の project のレジストリしか確認しません。
18.13.0 以降は、OMP の `project_registries.json` インデックスにある project も確認しますが、
このインデックスにはそのリリース以降にインストール先となった project しか載りません。
どちらも、すべての project をまたいだそれらの操作の安全性は確認できません。
Skillshare はそれらの破壊的なコマンドを呼び出しません。**Remove** と
disable のあとの sync は、代わりにスコープを限定したアダプタを使い、そのインストールの
レジストリエントリ、ランタイムの選択、検証済みの `node_modules` リンクを削除します。plugin は
単に無効化されるのではなく、そのスコープからアンインストールされます。共有 cache、マーケットプレイス、
plugin 設定は保持されます。どこからも使われていないものは [`plugin prune`](#omp-prune) で削除できます。
古い cache がまだ存在する場合、再インストールでは新しいマーケットプレイス/cache の identity が自動的に選ばれ、
別の project が使っている可能性のあるファイルは置き換えられません。読み取れない、
リンクである、またはディレクトリでない cache の配置先は引き続きブロックされます。登録済みの所有 marketplace へのインストール前にはカタログを更新します。

削除には、検証済みの 18.6.1+ メタデータ契約、曖昧さのない JSON、そして証明されたランタイムリンクの所有権が必要です。
ネイティブ登録が存在する場合は、binding のバージョンが異なっていても、スコープが一致し、検証済みのバージョンと cache パスを持つ必要があります。実際のモジュールフォルダー、
他者のリンク、npm 依存関係の衝突、曖昧なランタイム所有者は拒否されます。
cache のマニフェストがない場合、アダプタは、スコープ内のリンクがそのインストールの cache を指す一意のランタイムロックキーを要求します。
マーケットプレイス名を推測することはなく、実際のランタイムリンクがまだインストールされたまま成功を報告することもありません。
検証できない有効なインストールはブロックされたままです。ネイティブの uninstall がすでに
cache、登録、ランタイムのリンク/選択を削除している場合、Forget は古い Skillshare の binding だけを削除します。別の plugin の `node_modules` ディレクトリはこれをブロックしません。
ネイティブファイルの変更はプレビューを無効にします。途中まで完了した削除は、
完全なネイティブ設定のバックアップを保存しなくても、保持された cache と binding の identity から再試行できます。Windows での書き込みには、さらに検証可能なプライベート ACL が必要です。
Skillshare はそれを通すために権限を変更しません。extension のコードは実行されません。

アダプタは Skillshare の削除を直列化し、ネイティブファイルのリビジョンを確認しますが、
OMP の plugin コマンドはそのロックに参加しません。ネイティブの plugin 変更を並行して実行しないでください。これは複数ファイルにまたがるアトミックなネイティブトランザクションではありません。
更新で OMP のネイティブ upgrade が実行されることはありません。同じアダプタでこのスコープの登録を削除し、
レビュー済みの commit を新しい cache identity にインストールするため、保持された cache はほかのプロジェクトのために残ります。
削除の前にその commit をダウンロードして確認します。source を読めない場合、古いインストールはそのまま残り、更新は失敗として報告されます。
削除の後にインストールが失敗した場合、バインディングは `pending: install` のまま残り、次の `update` で完了します。
削除を検証できない場合、更新はブロックされます。`update --all` は理由とともに失敗を報告し、他の対象を続行します。
インポートされたコードが、レビュー済みの source なしに upgrade されることはありません。

project の操作では、選択したルートが OMP ネイティブの project アンカーと一致する必要があります。
暗黙に global や祖先の project にインストールすることはありません。名前付きプロファイルは
`OMP_PROFILE` または `PI_PROFILE` で選択します（`OMP_PROFILE` が定義されていれば常に優先され、
`default` または空値はデフォルトプロファイルを選択します）。各名前付きプロファイルは
`~/.omp/profiles/<name>/` に独自の plugin ストア、marketplace レジストリ、cache を持ちます
（そのプロファイルディレクトリが XDG データルートに存在する場合はそちら）。Skillshare は選択した
プロファイルのみを操作します。`agent: omp` と `config_dir: ~/.omp/profiles/<name>/agent` で宣言した
OMP アカウントは、そのプロファイルに固定された plugin target として提供されます。ほかの config
ディレクトリは OMP の plugin ストアをリダイレクトせず、plugin target にはなりません。
選択したプロファイルを OMP アカウント target がすでに管理している場合、通常の `omp` target は
そのプロファイルではブロックされ、同じストアを二重に管理しません。アカウント target を使うか、
別のプロファイルを選択してください。アカウントを宣言する前に通常の target がそこへインストールした
plugin は、通常の target のものとして残ります。そのプロファイルを選択した状態で `--target omp` で
削除してから、アカウントに追加してください。アカウントは global のみなので、project モードは常に
選択したプロファイルに従います。通常の `omp` target は plugin ごとに 1 つのローカル receipt
しか持たないため、`OMP_PROFILE`/`PI_PROFILE` を別のプロファイルに切り替えると、その plugin の sync、
import、remove は `Native account or scope changed` でブロックされます。同じ plugin を複数の
プロファイルで管理するには、プロファイルごとに OMP アカウント target を宣言してください。plugin
管理は選択したプロファイルに従いますが、通常の `omp` target の Skill と MCP は
`PI_CODING_AGENT_DIR` を設定しない限り既定の `~/.omp/agent` を使います。
`PI_CONFIG_DIR` と、デフォルトプロファイルでの `PI_CODING_AGENT_DIR` は引き続き plugin 管理を
ブロックします。ネイティブ cache が移動された場合、既存のプレビューは無効になります。

ネイティブの npm/Git/link package はインベントリに表示されますが、
マーケットプレイスの plugin としてはインポートされません。それらの package は OMP で管理するか、後述のとおり Skillshare で npm package を追加してください。
plugin の extension、hooks、skills、MCP エントリを、Skillshare の他のリソースに別途コピーしないでください。

#### 古い OMP マーケットプレイスの整理 {#omp-prune}

OMP は更新のたびに新しいマーケットプレイスと cache の identity にインストールし、古いものは残します。別の project がまだ使っているかもしれないためです。`plugin prune` は、どこからも使われていないものを削除します。

```bash
skillshare plugin prune --target omp --dry-run -g   # 削除対象を一覧表示
skillshare plugin prune --target omp -g             # 削除を実行
```

1 回の実行が対象にするのは 1 つの plugin ストアです。[OMP アカウント](#accounts)の場合は、`--target omp-work` のようにその名前を指定します。

候補になるのは、この設定が作成したマーケットプレイスだけです。この設定のスナップショットフォルダから登録された `skillshare-*` マーケットプレイス、またはスナップショットがまだ残っている cache フォルダが対象です。次のいずれかに該当する場合は残されます。この設定の plugin 状態がそのマーケットプレイスをまだ指している、OMP がインストール済みとして一覧表示している、または次のいずれかがレジストリエントリまたは `node_modules` リンクでその cache を参照している場合です。

- ユーザー plugin レジストリ
- project モードでは、現在の project のレジストリ
- OMP の `project_registries.json` インデックスにある各 project
- この PC 上の Skillshare 設定のいずれかが OMP plugin をインストールした各 project

削除対象ごとに、Skillshare は `omp plugin marketplace remove` を実行します。これは登録と OMP のカタログコピーだけを削除します。そのあとで plugin cache フォルダとスナップショットを削除します。これらのレジストリ、インデックス、plugin 状態のいずれかを読み取れない場合、何も削除されません。どちらの情報源にもない project はチェックされません。たとえば、18.13.0 より前の OMP リリースで、Skillshare のマーケットプレイスの plugin を自分で `omp plugin install` した project です。project 専用など、別の設定が作成したマーケットプレイスは、その設定の `prune` に任されます。

ターミナルでは、prune は削除対象を一覧表示して先に確認します。`--no-tui` または `--json` を付けると確認なしで削除します。`--json` は、cache フォルダ、スナップショット、サイズとともに `removed` と `kept` のエントリを報告します。`update` は prune を行いません。

#### Oh My Pi の npm パッケージ

`plugin add npm:<package>` は、npm で公開されたパッケージを OMP にもインストールできます。ユーザースコープでも
プロジェクトスコープでも使えます。

```bash
skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
```

OMP 自身の `omp plugin install --scope project` は npm ソースを受け付けず、Skillshare も npm ソースを付けてそれを実行しません。
代わりに Skillshare が公開 npm registry（`registry.npmjs.org`）にパッケージを問い合わせ、tarball をダウンロードし、
registry が公開する sha512 integrity と照合してから展開します。プレビューにはそのコピーが表示され、OMP は上記の
マーケットプレイス経路でインストールし、続けて npm 依存関係のための bun の手順を実行します。install script は実行されません。
パッケージの `package.json` は `omp.extensions` または `pi.extensions` を宣言している必要があります。宣言していない場合は OMP の行がブロックされ、
同じ追加で選んだ Pi の target には引き続きインストールされます。パッケージに複数の plugin が含まれる場合は、`--plugin` で 1 つを選んでください。
tarball 内のリンクやその他の特殊なエントリはスキップされ、パスがパッケージの外に出るエントリがある場合はパッケージ全体が拒否されます。

OMP では、パッケージ名だけを指定して npm の最新バージョンを使うか、`npm:<package>@1.2.0` のように正確なバージョンを指定します。
範囲やタグは、レビュー後に変わる可能性があるため拒否されます。プレビューから適用までの間に npm が新しいバージョンを公開した場合、
適用時に再度プレビューするよう求められます。`check` はパッケージをダウンロードせずに、記録済みのバージョンを npm の最新と比較します。
`update` は他の OMP ソースと同じ更新処理で新しいバージョンをインストールします。正確なバージョンで追加したパッケージはそのバージョンに留まります。
`.npmrc` がパッケージに別の registry を指定していても、Skillshare は常に公開 registry に問い合わせます。そのため、
プライベート registry にのみ公開されたパッケージは OMP に追加できません。

Pi と OMP の両方の target を指定して追加しても、記録されるパッケージは 1 つです。Pi は自分用のコピーをダウンロードして
install script を実行します（pi.dev の npm パッケージの項を参照）。OMP は Skillshare がダウンロードしたコピーをインストールします。
`import --from omp` は、OMP が bun でインストールした npm パッケージを引き続きインポートしません。

#### スタンドアロンの OMP extension を選ぶ

OMP target の **Extensions** タブを開くと、ファイルベースの選択を確認できます。カードはファイルを
source とスコープごとにまとめ、plugin は検査した package のルートごとに、
それ以外のファイルはディレクトリごとにまとめます。ファイル一覧は表示されたままです。plugin のカードは、
extension のフォルダー名ではなくネイティブの package identity から、package アイコンと `Plugins · <name>` の見出しを使います。
既知のマニフェストのバージョンとスコープは表示されたままで、
繰り返しの由来タグの代わりに **Open Plugins** のナビゲーションアイコンが付きます。共有フォルダーは
plugin からの相対パスで表示され、完全なファイルパスはツールチップに残ります。**Details** は
Pi と同じラベル付きの 2 列レイアウトで、完全な source、ネイティブ名、選択の識別子、
注記を表示します。identity のメタデータがない場合は、検査した
フォルダーにフォールバックし、package の identity やバージョンを推測することはありません。読み取り専用の
理由と Hooks や Plugins へのリンクは、エントリとともに表示されたままです。
対応するスタンドアロンのモジュールにはスイッチがあります。**Preview** は変更を表示し、**Apply** は
選択したネイティブの YAML 設定ファイルの `disabledExtensions` だけを書き込みます。
global、project、明示的に設定したアカウントのディレクトリは別々のままです。
エディターは無関係な YAML とコメントを保持し、OMP ネイティブのロックの下でレビュー済みのリビジョンを
再確認し、古い書き込みや使用中の書き込みは拒否します。

選択の編集には、選択したランチャーの背後に検証可能な OMP **18.6.1+** の package が必要です。
識別できないバージョン、スタンドアロンのバイナリ、ラッパーのランチャーは
読み取り専用のままです。このチェックは OMP を実行せずに package のメタデータを読みます。同名の
モジュールグループ、無効化名のフィルターを回避する明示的なファイル、環境由来の
`hooks/pre|post` factory、不確かな選択、リンクされたパスは読み取り専用です。
Hooks が所有するエントリと plugin が所有するエントリは、それぞれのマネージャーで管理されます。

バックアップは、変更前後の選択と設定のハッシュを Skillshare の state ディレクトリの
`omp-extensions/backups` に記録し、無関係な YAML の値や認証情報は記録しません。これは選択を復旧するための記録であり、
設定全体を復元するものではありません。適用の成功はディスク上の設定を示すものであり、実行中の
extension を示すものではありません。再起動/再読み込みは OMP 側の操作です。

### Pi と OpenCode

Pi は同じパッケージの最初のグローバル登録と最後のプロジェクト登録を優先します。先行するグローバルソースや後続のプロジェクトソースの identity を確認できない場合、Skillshare はどの登録が優先されるかを証明できないため、上書きされる可能性のあるエントリ（継承するプロジェクト delta を含む）を Unknown／読み取り専用に保ちます。URL の query を削除して identity を推測することはありません。この不確実性の影響を受けない、確認済みのエントリは引き続き編集できます。

Pi は `pi install` / `pi remove` を使用し、インベントリは拡張機能のコードをロードせずにドキュメント化された package 設定を読み取ります。`PI_CODING_AGENT_DIR` が尊重されます。Pi の project trust は Pi 側で確立する必要があり、Skillshare はあなたの代わりに `--approve` を渡しません。

#### pi.dev の npm パッケージ

`plugin add npm:<package>` は、[pi.dev](https://pi.dev/packages) に載っているような npm で公開されたパッケージを、Pi 自身を通じてインストールします。

```bash
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target pi --no-tui -g
```

Pi がパッケージをダウンロードして install script を実行するため、Skillshare は事前に内容を確認できません。追加する前に pi.dev または npm でパッケージを確認してください。`discover` は npm ソースを受け付けず、npm ソースには `--source-ref` と `--entry` を指定できず、OMP の target を選んだ場合を除き `--plugin` も指定できません。npm ソースを受け付けるのは Pi の target（`pi` を実行する Pi アカウントを含む）と Oh My Pi だけで、Oh My Pi は後述の Oh My Pi の npm パッケージの項のとおり異なる方法でインストールします。別の実行ファイルを使う Pi アカウントでは、その実行ファイルでインストールしてからインポートしてください。`--project` を付けると、Pi はパッケージをプロジェクトの設定にインストールします。プロジェクトに `.pi` フォルダがある場合、Pi でプロジェクトを信頼するまで Pi はそのパッケージを変更しません。

Pi はパッケージ名ごとに 1 つのエントリだけを保持します。Pi に同じソースがすでにある場合、`add` はそれをインポートします。同じパッケージの別バージョンはインストールされ、Pi がそのエントリのソースを置き換えます。`update` は `pi update` を実行しますが、正確なバージョンに固定されたパッケージは Pi がそのまま維持するため、新しいバージョンで追加し直してください。バージョンを指定せずに追加したパッケージでは、`check` はインストール済みパッケージの `package.json` のバージョンを、公開 registry で npm の `latest` タグが示すバージョンと比べます。`update` はすでにそのバージョンのパッケージには何もしません。バージョン範囲やタグを付けて追加したパッケージ、環境変数や `.npmrc` で別の registry に向けられたパッケージ、バージョンが単純な `X.Y.Z` でないパッケージは、Pi で確認するものとして表示されます。dashboard は Plugins ページと Pi Target の Extensions タブで、すべての Pi パッケージのインストール済みバージョンを表示します。パッケージの一部の extension をオフにしている場合、Pi はそのルールを新しいバージョンにも引き継ぎ、Skillshare も記録し直すため、後で再インストールしても元に戻ります。別の Skillshare パッケージがすでに管理している Pi パッケージは拒否されます。そちらを更新または削除してください。

ダッシュボードの追加ダイアログには、`pi install npm:<package>` コマンドやパッケージの pi.dev のアドレスをそのまま貼り付けられます。どちらも対応する `npm:` ソースに変換されます。

#### package の拡張機能を選ぶ

ダッシュボードでは、`pi` と Pi アカウントの target ページに **Extensions** タブがあります。その target の `settings.json` にある各パッケージエントリと、そのフィルターが選択する extension を一覧表示します。Skillshare が管理する package は、OMP の plugin カードと同じく package アイコンと `Plugins · <name>` の見出しを使います。インストール済みのバージョン、スコープ、関連する project の上書きの形は保持され、ナビゲーションアイコンから Plugins を開けます。管理外の Pi package はネイティブの identity と Pi アイコンのままです。この表示は所有権や extension の選択ルールを変えません。extension の行は表示されたままで、**Details** は source とフィルタールールを別途表示します。スイッチは、そのエントリの `extensions` リストに正確な `+path` または `-path` ルールを 1 つ書き込みます。ただし、そのファイル自身の正確なルールを削除するだけでスイッチが求める状態になる場合は、そのルールを削除します。そのため、ファイルを残りのルールが選ぶ状態に戻してもルールは残りません。**Remove rule** はスイッチがルールを削除しない場合に表示され、そのファイルの正確なルール（相対パスでも絶対パスでも）を削除し、以降そのファイルは残りのルールで決まります。結果はプレビューに表示されます。適用時は必ず先にプレビューを表示し、これらのリストだけを編集します。エントリの他のキー、`skills`・`prompts`・`themes` のフィルター、glob と `!` ルール、ファイルの残りの部分はそのまま保たれます。文字列エントリはルールを保持できるよう `{"source": ...}` に変わります。文字列エントリでは、Pi はパッケージの skills・prompts・themes を `pi` manifest からのみ読み込みますが、オブジェクトエントリでは manifest に書かれていないものをパッケージの `skills`・`prompts`・`themes` フォルダーからも読み込みます。そのようなフォルダーを持つパッケージの文字列エントリは、変換後もそれらのリソースが変わらないことを Skillshare が確認できないため読み取り専用です。1 つのファイルを指すソースも、Pi がそのまま読み込んでフィルターを無視するため読み取り専用です。プレビュー後にファイルが変更された場合や、Pi が設定ロックを保持している場合は何も書き込みません。書き込み中、Skillshare は Pi と同じ方法でそのロックを保持し、失った場合は書き込みません。適用の前に、変更する extension リストと変更前後のファイルハッシュの記録を保存します。成功した適用の記録は自動削除せずに保持し、適用が失敗した場合はその試行で新しく作成した記録だけを削除します。これは `settings.json` のコピーではなく、設定ファイル全体を復元することはできません。このタブには、Pi で直接インストールしたもの（[pi.dev](https://pi.dev/packages) の `npm:` パッケージなど）を含め、設定にあるすべてのパッケージが表示されます。Skillshare がパッケージをインストール・削除するのは `plugin` 経由だけです。`plugin add` はローカルディレクトリ、Git ソース、または [npm パッケージ](#pidev-の-npm-パッケージ)を受け付け、`plugin import --from pi` は Pi でインストールしたパッケージを管理下に取り込みます。

Skillshare はパッケージを実行せずに読み取るため、このタブが示すのは設定がどのファイルを選択しているか（スイッチと選択の注記）であり、Pi が実際に読み込んだかではありません。適用後は Pi を再読み込みしてください。設定で指定されているのにパッケージにないファイルは、ないものとして示されます。Skillshare が判断できない選択は**判断できません**と表示され、理由と変更方法が添えられます。オンかオフかを推測することはありません。編集には、その target 自身の Pi が 0.99.2 以降（Pi 本体で確認した最も古いバージョン）であり、設定が厳密な JSON であることが必要です。それより古いバージョンは読み取り専用で、タブには検出したバージョンが表示されます。別の実行ファイルを使う Pi アカウントは読み取り専用で、Skillshare はそれを実行しません。リストが `[]`（何も読み込まない）のエントリは読み取り専用で、Skillshare が評価できないパターン（emoji に対する `?` など）で決まる拡張機能も読み取り専用です。ソースが空のエントリや、ソースまたはルールに対になっていない UTF-16 サロゲートのエスケープや不正な UTF-8 を含むエントリは、Skillshare が Pi と同じように正確に読み取れないため、書かれたまま読み取り専用になります。Pi はパッケージの最初のグローバルエントリだけを使うため、Skillshare がそのエントリを読み取れない場合は、同じパッケージの後のエントリも読み取り専用になります。

Pi に同期するプロジェクトにも、プロジェクトページに同じタブがあります。プロジェクトの設定をグローバルの設定に重ねた結果、各パッケージで何が選択されるかを示し、`pi (global)` から継承したものかプロジェクトの上書きかを表示します。スイッチはルールをプロジェクトの `.pi/settings.json` だけに保存し、`pi config` と同じ方法で書きます。グローバルのパッケージには、指定したファイルだけを変更するプロジェクトエントリ `{"source": ..., "autoload": false, "extensions": [...]}` が追加され、グローバルのエントリはそのままです。ローカルのソースは `.pi` からの相対パスで、npm や git のソースはグローバル設定の記述どおりに書かれます。そのようなエントリの最後のプロジェクトルールを削除した場合、以前の登録の filters が有効にならないときだけエントリを削除します。それ以外は空の winning override を保持します。明示的な JSON `false` だけが delta を意味し、`autoload: null` は `false` ではありません。対応するグローバルエントリがなく `autoload: false` のプロジェクトエントリは、`+` で指定したファイルだけを読み込みます。ファイルとその `.pi` フォルダは適用したときにだけ作成されます。グローバル設定と Pi の `trust.json` は書き込まれず、Skillshare が代わりにプロジェクトを信頼することもありません。Pi はプロジェクトを信頼している場合にだけプロジェクトの設定を使います。認証情報やクエリを含むグローバルのソースはプロジェクトにコピーされないため、そのパッケージはプロジェクトでは読み取り専用です。プロジェクトの設定に Skillshare が読み取れないエントリがある場合は、すべてのパッケージが読み取り専用になります。適用時は Pi のプロジェクトファイルのロックを保持し、書き込む直前に両方の設定ファイルとパッケージを再確認します。Pi 自身の `extensions` フォルダにある拡張機能（[extras](./extras.md) がそこにリンクしたファイルを含む）は、変更する場所とともに読み取り専用で一覧表示されます。プロジェクトは自身のフォルダ（Pi はプロジェクトを信頼している場合にだけ読み込みます）とグローバルのフォルダを表示します。

OpenCode v1 は管理下のエントリファイルを、v2 はパッケージディレクトリを `opencode.json` または既存の `opencode.jsonc` にファイル URL として登録し、コメントや無関係なエントリを保持します。version 1 は `plugin` を、version 2 は `plugins` を使用します。`XDG_CONFIG_HOME` と絶対パスの global `OPENCODE_CONFIG` は尊重されます。曖昧または非対応のオーバーライドは拒否されます。Skillshare は OpenCode CLI にバージョンを問い合わせてスキーマを選びます。対象は、[`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) で指定した CLI、なければ PATH 上の `opencode`、それもなければ OpenCode Desktop に同梱の CLI です。
v2 のディレクトリパッケージのうち、[`hooks`](./hooks.md) が同じ `plugins` 配列に登録するもの（`plugins/skillshare-NAME`）は hooks の管理下にあり、`plugin list` と `plugin import` には表示されません。

ローカルの OpenCode v1 source にはビルド済みのエントリ（`main`、文字列のルート export、または `index.js`）が必要です。v2 はディレクトリローダーを使い、`name` と文字列のルートまたは `./server` export、あるいはルートの `server`/`index` ファイル（`.ts`、`.tsx`、`.js`）を必要とします。`--entry` は v2 のディレクトリ読み込みを変更しません。条件付き・フォールバックの server export は拒否します。`@opencode-ai/plugin` と `@opencode/plugin` のどちらも OpenCode パッケージの識別に使われます。manifest と依存関係の要件は変更しません。Skillshare はビルドスクリプトを実行したり、source に依存関係をインストールしたりしません。登録はモジュールが正常にロードされたことの証明ではありません。再読み込み後に OpenCode を確認してください。

ユーザースコープの npm 登録に managed cache がない場合は Unknown／読み取り専用です。未インストールとは限りません。Pi は Skillshare が調べない legacy global npm/pnpm パスを使うことがあります。

インポートは通常の Pi source に加え、Pi 0.99.2 以降の対応する source とオプション形式を持つ filtered object を受け付けます。プレビューは保持するキー名だけを表示し、opaque 値を表示しません。ネイティブ設定とファイルは変更せず、元のエントリを Skillshare の非公開 state に保存し、ローカル receipt に digest だけを記録します。sync/update は現在のエントリを保持します。アンインストール前に最新のオプションを保存し、再インストール時はネイティブ install の前に object を復元して、他のリソースが一時的に既定で有効になるのを防ぎます。同じ Apply で複数を復元するときは、その操作自身が書いた正確な内容だけを受け入れます。他の設定変更がある場合は後続の復元を止めます。非公開 state を保持してください。記録の欠落・変更や別 target の記録は復元を拒否します。Windows の新しい登録ディレクトリは owner/SYSTEM 用の保護された ACL で作成します。既存ディレクトリと記録は、現在のユーザーと特権を持つ SYSTEM/Administrators 以外にアクセスを許可している場合、または ACL を確認できない場合、インポート・復元を拒否します。既存 ACL は変更しません。記録を保持し、所有者がアクセス保護を修復してから再試行してください。不明な source・優先順位、非対応のエンコーディング、Pi が正規化するローカル参照は読み取り専用です。通常の OpenCode エントリは取り込めますが、filtered OpenCode は引き続き拒否します。10 秒の stale 閾値を超えた空のロックディレクトリは inode と mtime が変わっていない場合だけ回収します。新しい・更新された・置換されたロック、空でないディレクトリ、ファイル、symlink は保持します。古さは所有者の終了を証明せず、最終確認と削除は atomic CAS ではありません。インポートされた Pi の package は、global モードでは `pi update SOURCE` で更新され、設定エントリは保持されます。project のものは Pi で更新してください。`pi update` は global の package にも及ぶためです。インポートされた OpenCode v1 の package は、そのネイティブツール上で更新されます。OpenCode v2 の global パッケージインポートはネイティブの update コマンドを使用できます。インポートしたローカルディレクトリは依存関係のインストーラーを実行せず、利用者が元の場所で更新します。v2 の update コマンドは global 向けであるため、project のインポートはネイティブに更新する必要があります。 OpenCode はプラグインをまだ読み込んでいないフォルダーでの update に `Plugin is not configured` と答えることがあるため（[anomalyco/opencode#54654](https://github.com/anomalyco/opencode/issues/54654)）、Skillshare はそのエラーを報告する前に 3 秒間隔で最大 3 回 update を再実行します。OpenCode の設定にもう無いパッケージはスキップします。

```bash
skillshare plugin add ./cursor-plugin --target cursor --no-tui
skillshare plugin add ./agy-plugin --target agy --no-tui -p
skillshare plugin add ./pi-package --target pi --no-tui
skillshare plugin add ./opencode-package --target opencode --no-tui
skillshare plugin import npm:my-pi-package --from pi --name my-package --no-tui
```

## Ref と明示的なエントリ

**Add plugin** では、ソースの横で任意の Git ref を、OpenCode の entry を検出できないときは OpenCode の行で entry を指定できます。通常のガイド付きフローでは空のままにしてください。ターミナルウィザードも同じフラグを受け付け、自動化には以下を使用できます。

```bash
skillshare plugin discover obra/superpowers --source-ref v6.3.0 --json
skillshare plugin add owner/repo --source-ref v1.0.0 --target copilot --no-tui
skillshare plugin add ./package --entry dist/plugin.js --target opencode --no-tui
skillshare plugin add ./lantern --entry bin/lantern-app --target herdr-app --no-tui -g
skillshare plugin update review --source-ref v1.1.0 --target claude --dry-run --json
```

共有バインディングには `source_ref` を記録し、解決済みの `commit` はローカルの記録に保存します。インストールには reviewed されたコミットが使われます。`check` と `update` は設定された ref を再度解決するため、コミットが固定されたままブランチが進むことがあります。ref を設定していない場合、`check` はまずリモートのデフォルトブランチが指す commit を問い合わせ、インストール済みの commit と異なるときだけソースをダウンロードします。`--revision` は Git ref ではなくプレビュートークンです。`--entry` は各候補の package ルートからの相対パスであり、既に存在している必要があります。ビルドや package manager のインストールをトリガーすることはありません。

Copilot と Antigravity CLI のインストールは、reviewed されたローカルスナップショットを使用します。インポートには再インストール用の reviewed source がありません。削除後は、ネイティブクライアントでインストールしてから再度 sync してください。Grok もインストール/再インストール前にネイティブな trust が必要です。Skillshare はネイティブな trust の承認フラグを提供しません。

Muse Code は、レビュー済みのスナップショットを `muse plugins install` でインストールし、`muse plugins remove` で削除します。remove ではプラグインのデータフォルダは残ります。Muse が読み込むマニフェストは 1 つで、優先順位は Agent Plugins ルートの `plugin.json`、`.muse-plugin/plugin.json`、`.claude-plugin/plugin.json`、`.codex-plugin/plugin.json` の順です。Claude または Codex のパッケージでは skills、commands、hooks、MCP サーバーを実行するため、これらのいずれも持たないパッケージは Muse の対象として提示されません。skills と commands はプラグインのインストール後すぐに動作します。hooks、MCP サーバー、agent 定義は、`muse plugins approve` を実行するまで無効のままです。Skillshare がこのコマンドを実行することはなく、パッケージに変更があると、承認済みのものもレビューに戻ります。Muse は、MCP サーバーが stdio でない、または `env` を設定しているプラグインを拒否します。エラーには、理由を確認できる `muse plugins validate` コマンドが示されます。Muse のプラグイン名は小文字のため、それ以外の名前のパッケージはブロックされます。Muse に、ご自身のフォルダからインストールした同名の plugin がすでにある場合、Skillshare はそれを上書きも削除もせず、そのまま残します。Muse で無効にした plugin は、更新後、または `manage` やソースの変更で置き換えられた後も無効のままです。Muse の plugin は global のみです。Muse の project スコープは、依然としてご自身の plugin ストアにインストールするためです。

## 互換性と制約

- Claude はネイティブな `.claude-plugin/plugin.json` package を必要とします。
- Codex は `.codex-plugin/plugin.json` と、認識可能なポータブルなルート `plugin.json` package を受け付けます。両方を含む package では Codex がポータブルなルート `plugin.json` からインストールするため、Skillshare はその manifest のバージョンを、ない場合は `1.0.0` を想定します。どちらもなく `.claude-plugin/plugin.json` を持つ package も Codex に提供されます。Codex がその manifest を自身で読み、skills や MCP サーバーなど対応する部分だけを使うため、Claude の agent は Codex に提供されません。agent だけの package など、対応する部分を持たない package は Codex に提供されません。Skillshare は package を変換も書き換えもしません。Codex と同様に、不正な JSON または無関係なルート `plugin.json` は無視されます。明示的な `.codex-plugin/plugin.json` または認識可能な Agent Plugins ルート manifest は、無効、非対応、またはリンクであっても Claude の manifest で置き換えられることはありません。
- source にはローカル plugin エントリを含むマーケットプレイスが含まれる場合があります。ネイティブカタログは plugin 名でマージされ、target ごとの package パスを保持します。外部エントリはそのリポジトリを直接追加するか、ネイティブにインストールしてインポートするよう指示とともに報告されます。コマンドベースの source は自動承認されません。
- 完全な source スナップショットは、plugin のスクリプト、アセット、および安全な相対 symlink（`AGENTS.md → CLAUDE.md` を含む）を保持します。絶対パス、脱出、dangling、循環、`.git` を参照する symlink や特殊ファイルは拒否されます。source は 20,000 ファイルおよび 100 MiB に制限されます。 これを超えるマーケットプレイスでは、カタログ、選択したプラグインのフォルダー、リンク先の必要なファイルだけをコピーします。上限は各パッケージと選択全体の両方に適用されます。
- ネイティブインストールは、ランタイムでの有効化を証明するものではありません。Agent を再起動/再読み込みし、その Agent 内で認証または hook trust を完了してください。
- Codex は `PATH` の `codex` を実行します。`PATH` にない場合、Skillshare は Homebrew の
  `/opt/homebrew/bin` と `/usr/local/bin`、次に Codex デスクトップ app に同梱の CLI
  （macOS の `ChatGPT.app` または `Codex.app`、Windows の `%LOCALAPPDATA%\OpenAI\Codex\bin`）を順に試します。Codex が別の場所にあるマシンでは
  [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) を設定してください。独自の `cli` を持つ account は検索されません。
- Codex のネイティブな project インストールは、このアダプタでは提供されません。global の Codex インストールに対する sync 選択は引き続き機能します。
- Codex には update コマンドがないため、update は更新後のスナップショットからプラグインを再度 add します。add は常にプラグインを有効にするため、Codex で無効化されたプラグインはスキップされます。Import した Codex プラグインは `codex plugin marketplace upgrade NAME` で更新されます。これは Codex がその marketplace からインストールしたすべてのプラグインを再インストールするもので、Codex も起動時に同じことを行います。
- update は失敗した Target とその理由を報告し、正常な Target の処理を続けます。意図的なスキップは後の sync まで保留されます。ドライランは全プランを表示し、失敗時は 0 以外で終了します。分離された失敗には JSON で `failed: true` が付きます。
- インポートした Claude plugin を更新するときは、先にマーケットプレイスを更新します。インストール済みのバージョンが変わらなければ、結果は `unchanged` です。
- インポートされた plugin は元のマーケットプレイス identity を保持します。`check` は、source のないインポート済み plugin についてリリースの有無を推測できません。ただし Pi の npm パッケージは npm で確認します。インポートした Claude または Codex の plugin のネイティブ marketplace がなくなった場合、sync と update はその Target をスキップして理由を示します。新しいマシンでは、同名の marketplace があっても明示的なローカル import が必要です。ただし binding が [native ID](#native-ids) を宣言している場合は不要です。Agent で marketplace を復元するか、その Target を削除して source から plugin を追加し直してください。Skillshare がインポート済み plugin を勝手に別の source へ移すことはありません。
- Skillshare は管理下の Claude/Codex plugin ごとに marketplace を 1 つ登録し、`skillshare-<plugin>-<hash>` と名付けます（以前のインストールは `skillshare-<hash>` のまま）。plugin を削除または除外すると、plugin がすでになくてもその marketplace も削除し、失敗したクリーンアップは次回の sync で再試行します。marketplace がなくなっていた場合、update で再登録します。別のパスにある同名の登録とインポート済み plugin の marketplace には触れません。スナップショットとネイティブキャッシュは保持されます。
- これらの登録は、user 設定でも project 設定でも、このマシンの Skillshare 状態ディレクトリを指します。Git や dotfile マネージャーで Agent の設定を共有すると、ほかのマシンには存在しないパスが持ち込まれます。各マシンで source から plugin を追加してください。
- Claude は、skills ディレクトリ内で plugin manifest を持つ skill フォルダも `<name>@skills-dir` という plugin として読み込み、同じ名前の plugin は 1 つしか読み込みません。同名の Claude plugin を追加するとプレビューでそのことを伝えます。名前を変えるかどちらかを削除するまで、Claude は plugin を読み込み、skill フォルダはスキップします。

ネイティブなライフサイクルは、Claude Code `2.1.276`、Codex CLI `0.154.0`、Pi `0.85.1`、Copilot CLI `1.0.86` で動作確認されています。Antigravity CLI `1.2.6` は分離されたネイティブの install/list/remove 操作で確認済みです。OpenCode `1.18.31` は version 対応登録の検証に使用され、v2 スキーマは fixture テストでカバーされています。Cursor、Antigravity、Herdr app のファイルシステム上のライフサイクルは分離されたディレクトリでテストされていますが、GUI 上でのランタイム有効化は保証しません。インストール済みコマンドの capability とインベントリスキーマは実行時に確認され、非対応の操作は理由とともにブロックされます。

## 公式フォーマットの参考資料

- [Cursor local plugins](https://prod.cursor.com/docs/plugins)
- [Antigravity desktop plugins](https://www.antigravity.google/docs/plugins)
- [Antigravity standalone CLI plugins](https://www.antigravity.google/docs/cli/plugins)
- [Pi packages](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)
- [OpenCode v1 plugins](https://opencode.ai/docs/plugins/)
- [OpenCode v2 plugins](https://opencode.ai/v2/docs/plugins)

## plugin の古いコピーの整理 {#prune-copies}

Skillshare は、インストールした各 plugin のコピーを `<StateDir>/plugins/<config-path-hash>/` に保存し、Agent はそこから plugin を読み込みます。plugin を更新または削除すると、古いコピーが残ることがあります。target を指定しない `plugin prune` は、どこからも使われていないコピーを[ゴミ箱](./trash.md)に移動します。

```bash
skillshare plugin prune --dry-run -g   # 移動対象を一覧表示
skillshare plugin prune -g             # ゴミ箱に移動
```

ダッシュボードでは、**設定 → ストレージ**を開いて**確認**を選びます。

次の場合、コピーは理由とともに残ります。

- この設定の plugin 状態がそのコピーを指している
- Claude Code、Codex、Pi、OpenCode、OMP の設定に記載されている（ホームフォルダにある各ツールの設定フォルダすべて、設定済みの[アカウント](#accounts)、project の設定を含む。project モードでは現在の project、global モードでは [`projects`](../targets/configuration.md#projects) にある project、Pi の `trust.json` にある project、dashboard で Pi 拡張を変更した project）
- Copilot、Grok、Muse、Antigravity CLI がその plugin をインストール済みとして表示している
- これらのファイルを読み取れない、またはツールが応答しない
- 更新が完了していない、またはファイルが変更されている

OMP は古いコピーを独自に記録しています。[`plugin prune --target omp`](#omp-prune) は、OMP で使われなくなったものをコピーごと削除します。`omp` CLI が必要です。

チェックするのはこの設定のコピーだけです。global モードでは、それ以外の project や、フォルダが今ない project は確認されません。その project で必要な場合はコピーを復元してください。

ターミナルでは、prune はコピーを一覧表示して先に確認します。`--no-tui` または `--json` を付けると確認なしで移動します。コピーはゴミ箱に少なくとも 7 日間残り、その後にターミナルで最初に実行した `sync` で削除されて容量が空きます。dashboard からの同期や `--json` では削除されません。すぐに容量を空けるには [`trash empty`](./trash.md) を実行します。[`trash restore`](./trash.md#restore) はコピーを元の場所に戻します。prune が自動で実行されることはありません。

## 共有宣言とマシンごとのインストール {#host-state}

`plugins.version: 2` は global/project 設定に source、ref、plugin、entry、ターゲットごとのソースと `sync` 選択、または `imported: true` を保存します。ターゲットのソースは明示的に保存されるため、パッケージの既定値を変えても別の配布物には切り替わりません。

```yaml
plugins:
  version: 2
  packages:
    router:
      source: https://github.com/acme/router.git
      plugin: router
      bindings:
        pi: {source: https://github.com/acme/router.git, plugin: router}
        omp: {imported: true}
```

ネイティブ ID、確認済みの commit/digest/version、Pi 登録参照、保留中の操作、[このマシン独自の選択](#machine-local)は `<StateDir>/plugins/<config-path-hash>/state.json`（ローカル形式 version 1）に保存します。StateDir はマシンごとに保持してください。状態は設定ファイルの**絶対パス**で識別されます。プロジェクトや設定を移動・改名すると新しい状態領域になり、以前のインストールは追跡も削除もされません。移動前に旧設定から削除するか、移動先で明示的に管理・インポートしてください。

sync、通常の update、検証、失敗、再試行は共有宣言を書き換えません。`update --source-ref` は ref が変わったときだけ宣言を更新します。読み取りはローカルの操作ロックの下で旧形式の証拠を保存し、共有 YAML は変更しません。ロック使用中は保存を次の操作または読み取りに任せます。add、import、選択、remove は必要な宣言変更を保存し、外部変更を検出します。同時の Syncthing 編集はマージできません。

ソースの確認と commit の固定は**マシンごと**です。ブランチ ref はそのマシンでのインストール・更新時に解決されるため、非対話 sync が別のマシンで確認したものより新しい commit をインストールすることがあります。ref の変更も各マシンで解決します。全マシンで同じ版を使うには `source_ref` に commit SHA を指定してください。ローカルのソースパスも各マシンに必要です。

native-only ターゲットは「このマシンでインポートが必要」と表示され、sync はスキップします。ネイティブクライアントでインストール後、`plugin import LOCAL-ID --from TARGET --name NAME` を実行するか、[native ID](#native-ids) を宣言して sync にインストールさせてください。同じインポートを繰り返しても、共有宣言が同じなら YAML は書き換えません。既存のソース宣言へのローカル import はローカル記録だけを作り、他のマシンのソースやインストールを変えません。確認済みソースの同じ ID を再 import してもソースは保持されます。Pi の明示的な `add npm:PACKAGE` はインストール手順を共有し、Pi がスクリプトを実行します。npm import は native-only 宣言を作ります。

`import` はリモートソースを取得しません。手書きのリモートソース設定に `plugin:` がない場合は、インポート前にネイティブパッケージ名を `plugin:` に指定してください。これによりオフラインで同一性を確認できます。`plugin add` で作成した設定には、この名前がすでに記録されています。ローカルディレクトリの設定はローカルで検出できます。

旧形式の読み取りと sync は YAML を変えず、次の宣言編集で version 2 にします。**最初の v2 編集前に全 writer を更新し、各マシンで共有 YAML が旧形式のうちに `skillshare plugin list` を実行してください。** ネイティブクライアントが一時的に使えなくても移行のヒントを保存できます。採用には元のネイティブ環境の inventory と、ソースの場合は所有する snapshot の証拠が必要です。他のホストの保留中操作は実行しません。未確認のヒントと削除の証拠は、所有権確認と cleanup が完了するまで保持します。旧 npm は add/import を区別できないため、共有手順が必要なら明示的に add し直してください。

アカウント変更時は以前のネイティブ環境を解決してから cleanup します。認証、ネイティブ設定、trust は各ツールに残ります。

同じインポートを繰り返しても共有の意図は書き換えません。クリーンアップが失敗すると再試行できるローカル記録が残り、次の sync で再試行します。古いバイナリはバージョン付きの宣言フィールドを認識しないため v2 を書き込めません。

共有するソース管理対象のソースが変わった場合、`plugin sync NAME`（または `plugin update NAME`）は古いインストールの cleanup と置換をまとめて確認します。OMP の runtime link を解放予定として扱うのは、同じ計画がそのリンクの所有権を検証できた場合だけです。cleanup 後に置換をインストールします。OMP では新しいソースを先にダウンロードして確認するため、ソースを読めない場合は古いインストールがそのまま残ります。共有 cache とプラグイン設定は保持します。他の所有者のリンク、実ディレクトリ、所有権の競合は引き続き置換をブロックします。cleanup やインストールが失敗した場合は、sync を再実行して残りのローカル操作を再試行してください。

### マシン間で共有するネイティブ ID {#native-ids}

Agent 自身の marketplace からインストールした Claude または Codex の plugin は、
どのマシンでも同じ ID（例: `name@claude-plugins-official`）を持ちます。binding にソースの代わりにこの ID を
宣言すると、新しいマシンはネイティブにインストールします。

```yaml
plugins:
  version: 2
  packages:
    review:
      bindings:
        claude:
          native: review@claude-plugins-official
          marketplace: anthropics/claude-plugins-official
```

`native` は Agent の plugin ID で、`NAME@MARKETPLACE` の形式です。`marketplace` は省略可能で、
GitHub の `owner/repo` または Git URL を指定します。このマシンにまだ marketplace がない場合、sync は
そこから marketplace を追加します。省略すると、marketplace がないマシンでは、その名前を示すメッセージとともに
ブロックされます。`native` binding にソース関連のフィールドはありません。Claude の binding は
global と project の両方の設定で使えます。Codex にはプロジェクト単位のインストールがないため、
Codex の binding は global 専用です。

Skillshare は、Agent の marketplace からインストールされた plugin をレビューしません。そのため sync は、
承認された場合にのみ宣言済みのネイティブ ID をインストールします。ターミナルのウィザードと
ダッシュボードの Plugins ページでは、表示されたプランを適用することで承認したことになります。
`--no-tui`、`--json`、`sync --all --plugins` ではメモを残してスキップされ、
`skillshare plugin sync --accept-native` を実行するまでインストールされません。plugin がすでに
インストールされているマシンでは、何も実行せずに記録だけを行います。

この宣言を書き込むには、Agent に plugin をインストールしてから `--share` を付けてインポートします。

```bash
skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
```

インポートは、Agent 自身の一覧から marketplace の追加元を読み取り、binding のソースを
`native` と `marketplace` に置き換えます。ローカルフォルダから追加された marketplace や ref に
固定された marketplace は、他のマシンが同じ方法で追加できないため拒否されます。以前のソースから
plugin をインストールしたマシンは、次に承認された sync でネイティブインストールに切り替わります。
ソースのインストールを削除してから、ネイティブ ID をインストールします。それまでは
ソースのインストールが維持されます。同じパッケージ名で別の ID をインポートしたマシンも同じように切り替わり、プランにはネイティブインストールの前に、そのローカルインストールの削除が表示されます。marketplace を先に追加する必要がある場合、プランには追加元のソースが表示されます。ダッシュボードのインポートダイアログにも、同じ選択肢が
チェックボックスとして用意されています。

共有ソースの設定が変わってもローカルのインポートは保持します。このマシンを共有ソースへ切り替えるには、次を実行してください。

```bash
skillshare plugin unimport NAME --target TARGET --no-tui
skillshare plugin sync NAME --no-tui
```

`unimport` には 1 つ以上の明示的な `--target` と、各ターゲットの既存のローカル import 記録および共有ソース設定が必要です。ターゲットの削除アダプターを使って、このマシンのインポート済みのインストールを解除してからローカル記録を削除します。共有宣言と他のマシンのインストールは変更しません。次の sync が共有ソースからインストールします。

アンインストールすると、そのインストールに関連するネイティブクライアントの設定やログイン情報も削除されます。

古い Skillshare の OpenCode v2 アダプターが残した単一ファイルの登録は、add/import/sync/update では拒否されます。古い管理下の binding を削除し、そのディレクトリパッケージを追加し直してください。削除は引き続き可能で、無関係なネイティブ登録には触れません。プレビュー後にランタイムのバージョンが変わった場合は、プレビューをやり直す必要があります。
