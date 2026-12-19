---
sidebar_position: 4
---

# クロスマシン Sync

git を使って複数のコンピューター間で Skill を Sync します。

## 概要

```mermaid
flowchart LR
    subgraph A["Machine A (Work)"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source (git)"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub Remote"]

    subgraph B["Machine B (Home)"]
        B_SRC["Source (git)"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## 最初のマシンのセットアップ

### インタラクティブ（ガイド付きプロンプト）

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### 非インタラクティブ（プロンプトなし）

```bash
# remote にすでに Skill がある場合（または新規に Source を始める場合）
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# 既存の Claude の Skill がある最初のマシン: init 時にインポートする
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

これは:
1. Source ディレクトリを作成する
2. 初回コミットで git を初期化する
3. remote を追加する
4. Target を自動検出して設定する

任意（セットアップ後に追加の AI CLI をインストールした場合のみ）:

```bash
skillshare init --discover
```

その後、Skill をプッシュします。
```bash
skillshare push
```

:::tip すでに初期化済みですか？
既存のセットアップに remote を追加します。
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
これは初期セットアップ後でも動作します — remote を追加するだけです。
:::

---

## 2台目のマシンのセットアップ {#second-machine-setup}

`skillshare init` を実行し、**Connect my existing skillshare repo** を選んでリポジトリの URL を貼り付けます:

<p>
  <img src="/img/init-connect-demo.png" alt="既存のリポジトリに接続する skillshare init" width="720" />
</p>

URL を直接渡すこともできます:

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init は何も書き込まずに先にリポジトリを確認し、その後 pull します。手動での `git clone` は不要です。

:::info 裏側で何が起きているか
1. リポジトリを一時フォルダに clone して Skill 数を数え、構成を判断する: `--git-root root` で push したフォルダ全体か、`skills/` フォルダ内の Skill か
2. このマシンにあるリポジトリと同名の Skill はリポジトリ版を使う。このマシンにしかない Skill は残し、次の `skillshare push` でリポジトリに追加される
3. 確認後: source を作成し、git を初期化し、remote を追加し、remote ブランチにリセットしてトラッキングを設定する
4. 検出されたローカルの Target を設定し、初回 sync を提案する
:::

手動で制御したい場合:

```bash
# 直接 clone してから、既存の Source で init する
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

---

## 日々のワークフロー

### マシン A: 変更してプッシュする

```bash
# Skill を編集する（シンボリックリンク経由で変更はすぐに反映される）
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# 任意: プッシュせずにローカルのチェックポイントを作成する
skillshare commit -m "Update my-skill"

# 共有の準備ができたら remote にプッシュする
skillshare push -m "Update my-skill"
```

### マシン B: pull して sync する

```bash
skillshare pull
```

これだけです。`pull` は pull の後で自動的に `sync` を実行します。同期されるのは [git root scope](/docs/reference/targets/configuration#git-root) に含まれるものです。デフォルトでは skills、agents / extras スコープではそのリソース、`git_root: root` では 3 つすべてを同期します。Plugins、MCP サーバー、hooks には以下の追加手順が必要です。

### 1つのコマンドで双方向に

複数のマシンで Skill を編集する場合は、`push` と `pull` の代わりに次のコマンドを実行します:

```bash
skillshare push --pull -m "Update my-skill"
```

変更をコミットし、他のマシンがプッシュした内容をマージしてからプッシュし、target を sync します。競合が発生した場合は、何もプッシュされる前に停止します。[Push と Pull を同時に行う](/docs/reference/commands/push#push-and-pull-together) を参照してください。

---

## Extras の定義を共有する {#shared-extras}

[extra](/docs/reference/commands/extras) のファイルは `git_root: extras` または `root` で移動しますが、どの extra があり、どこへ置くかは各マシンの `config.yaml` に書かれています。すべてのマシンで一度だけ宣言するには、リポジトリ内の共有設定ファイルに置きます。最初のマシンで [`shared init`](/docs/reference/commands/shared#init) を使って作成し、push します。

```bash
skillshare shared init --move extras --dry-run   # プレビュー
skillshare shared init --move extras
skillshare push
```

`init` は Git root に `config.shared.yaml` を作成し、`config.yaml` のすべての extra をそこへ移して、`config.yaml` からそのファイルを指します。extra を 1 つずつ公開するには、`--move` なしで `skillshare shared init` を実行してから、それぞれに [`skillshare shared add extras <name>`](/docs/reference/commands/shared#add) を実行します。相対の `source` は表記がそのまま残り、そのファイルが共有ファイルの隣へコピーされます。ほかのパスは共有ファイルのフォルダーに合わせて書き換えられ、何もコピーされません。相対パスは `sync` と同じく現在のフォルダーから読まれるので、sync を実行するフォルダーで実行してください。[パスとコピー](/docs/reference/commands/shared#paths-and-copies) を参照してください。結果は次のようになります。

```yaml title="config.shared.yaml"
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/shared.schema.json
version: 1
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
```

```yaml title="config.yaml"
git_root: root
shared:
  path: ./config.shared.yaml
```

`git_root: root` ではリポジトリが `config.yaml` のあるフォルダーなので、共有ファイルはコミットされ、`config.yaml` はローカルに残ります。他のマシンでは `pull` してから `skillshare shared init` を一度実行します。`pull` が持ってきたファイルをそのまま採用し、同じ `shared.path` を書き込みます（最初のマシンで `--path` を使った場合は同じ `--path` を渡します）。以後は `skillshare pull` だけで共有 extra が配置され、ファイルの変更も同じように届きます。

**書けるもの。** `version: 1` と `extras` のみです。extra は `name`、`source`、`file`、`targets`、target は `path`、`mode`、`flatten`、`extension`、`as`、`include`、`exclude` を取り、意味は [`extras`](/docs/reference/targets/configuration#extras) と同じです。

**パス。** `shared.path` は `config.yaml` のあるフォルダーからの相対パス、`~` から始まるパス、または絶対パスです。共有ファイル内の相対 `source`、`targets[].path`、パス形式の `extension`（`/` を含むか `.` で始まるもの）は共有ファイルのフォルダーを基準に解決されます。ホームのパスは `~/...` と書いてください。ホーム外の絶対パスも適用されますが、`status` と `doctor` が `not portable` と報告します。`source` のない extra は各マシン自身の extras フォルダーを使います。

**マシンごとの違い。** どちらもそのマシンの `config.yaml` に書きます。

- `config.yaml` にある同名の extra は、そのマシンでは共有のものを丸ごと置き換えます。[`skillshare shared localize extras <name>`](/docs/reference/commands/shared#localize) がそのコピーを書き込みます。
- `shared.skip.extras` には、ここで適用しない共有 extra を glob パターン（`*`、`?`、`[...]`）で列挙します。`"*"` ですべてをスキップします。[`skillshare shared skip extras <name>`](/docs/reference/commands/shared#skip) と `unskip` でこの一覧を編集できます。

```yaml title="config.yaml"
shared:
  path: ./config.shared.yaml
  skip:
    extras: [rules]
```

[`skillshare shared status`](/docs/reference/commands/shared#status) は、すべての extra を `shared`、`local`、`overrides-shared`、`skipped` のいずれかとして一覧表示します。

**切り離し。** extras の sync は、共有 extra から配置したもの（target、mode、作成した、またはすでにあったリンク、コピーした各ファイルとそのハッシュ）をこのマシンだけに記録します。その extra をあとでスキップしたり、共有ファイルから削除したり、別の target に移したり、別の場所に配置する `config.yaml` の extra で置き換えたりすると、次の全体の extras sync が古い配置を切り離します。確認するのは記録したエントリーだけです。ソースを指したままの（または切れた）リンクと、ハッシュが一致するコピーは削除され、先頭や末尾に追加した単一ファイルやコピーした単一ファイルは元の状態に戻ります。同じ `pull` で extra のソースフォルダーが削除されていても動作します。全体の extras sync とは、`sync extras`、`sync --all`、`pull`（Git root に extras が含まれる場合。CLI でもダッシュボードでも）、ダッシュボードの **Sync** です。`sync --all` は agents を同期する前に切り離します。ダッシュボードや `extras list` の TUI から 1 つの extra を同期すると、その extra 自身の古い配置（以前の target など）だけが切り離され、ほかの extra は次の全体の sync を待ちます。ダッシュボードで 1 つのプロジェクトだけを同期すると、配置したものは記録されますが切り離しは行われません。それ以外の記録したエントリー（編集したコピー、コピーがあった場所のリンクやフォルダー、リンクがあった場所のファイル、置き換えたフォルダー内のエントリーなど）はその場に残り、`Kept` として表示されます。編集した単一ファイルは drift バックアップに保存され、`Kept` にはそのバックアップが表示されます。sync が配置していないファイル（`--force` なしでスキップした内容の異なるファイルなど）には触れません。extra を初めて同期する前からソースと同一だったファイルにも触れません。同じ target に配置し続けている extra の `include` や `exclude` を狭めても切り離しにはなりません。切り離しの対象は停止または移動した配置全体で、フィルターで外れた個々のファイルではありません。`--dry-run` ですべてをプレビューできます。[`sync extras`](/docs/reference/commands/sync#sync-extras) を参照してください。

**編集。** 共有 extra は他の extra と同じく sync、一覧表示、`status` に現れます。共有ファイルへの書き込みと、共有 extra の `config.yaml` へのコピーは [`shared`](/docs/reference/commands/shared) だけが行います。このマシンで適用中の共有 extra を変更する操作は `shared_owned` で停止し、何も変更しません。対象は `extras init`、`remove`、`add-target`、`remove-target`、`mode`、`extras list` の TUI、そしてダッシュボードでのエントリーの編集です。共有 AGENTS.md の場合は、Target の接続と復元、ほかの場所の追加と削除、モードの変更、そこへの **Convert…** がこれに当たります。共有 AGENTS.md の内容の保存と、`modified` になった Target や場所の解決（取り込みまたは上書き、ブロック版を含む）はエントリーを変更しないため、ダッシュボードで引き続き行えます。共有ファイルを編集して push するか、`shared localize` でそのマシンだけ上書きしてください。

### 共有ファイルを使えないとき {#shared-file-unusable}

ファイルが存在しないか読めない、有効な YAML でない（アンカー、エイリアス、重複キーを含む）、`version` が `1` でない、新しい skillshare だけが読むセクションがある、`config.yaml` にのみ置くキー（`targets`、`sources`、`projects`、`shared`、`git_root` など）がある、不明なキーや無効な extra がある、シークレットらしきものを含む、のいずれかの場合、ファイルはまったく適用されません。このとき:

- 共有 extra はマージされず、extra は一つも sync されません。`sync extras` は何も配置する前に原因を示して停止します（`config.yaml` の extra も含む）。`sync --all` はそれ以外を sync し、原因を報告して非ゼロで終了します。dashboard で `config.yaml` にある extra のターゲットやソースを編集した場合は、引き続き保存され、その extra は sync されます。
- `status`、`doctor`、ダッシュボードの **Git Sync** と **Config** ページは原因と場所（行、キー、extra、audit ルール）を示し、値は決して表示しません。
- `pull` が `sync extras` を実行する `git_root: root` または `extras` では、`pull` は fetch とマージを行ったうえで非ゼロで終了します。公開したマシンでファイルを直して push すれば、次の `pull` で適用されます。

**シークレット。** 共有ファイルはリポジトリと一緒に公開されます。適用前に skillshare は、コメントを含むバイト列を [`audit`](/docs/reference/commands/audit) の組み込み `hardcoded-secret` ルールで検査し（カスタム audit ルールはこの検査を変えません）、各 `key: value` を代入としてもう一度検査し、`user:password@` を含む URL を拒否します。これはパターンマッチであり、問題なしという結果はシークレットがないことを保証しません。認証情報は入れないでください。

**公開する前に。** `commit` と `push` は、CLI でもダッシュボードでも、ファイルに同じ検査を行い、使えないかシークレットを含むように見える場合は何もステージしません。`push` はさらにステージングと `--pull` の前、そしてアップロードの直前にも、ファイルと、送信しようとしているコミットに含まれるこのファイルのすべてのバージョンを検査します。後のコミットで削除したシークレットも履歴には残るからです。以前の名前のバージョンとシンボリックリンクとして保存されたバージョンにはシークレット検査だけを行います。拒否メッセージはコミットと理由（シークレットならルールと行）を示し、値は表示せず、それらを書き換える `git rebase -i` コマンドを示します。[`push`](/docs/reference/commands/push) を参照してください。この検査には限界があります。

- `config.yaml` に `shared.path` があるマシンでのみ実行されます。ないマシンは検査せずにファイルを push します。
- 履歴では `config.shared.yaml` と、このマシンで skillshare が `config.yaml` を読んだときに `shared.path` またはそのリンク先が指していた、Git ルート内のすべての名前を探します。このマシンのポインターが一度も使っていない名前でコミットされたファイルは見つかりません。
- 以前の名前は skillshare の状態ディレクトリに絶対パスで保存されるため、リポジトリを移動すると `push` はそれらを探さなくなります。名前が保存されるのは、skillshare が `config.yaml` を読んだときにその状態ディレクトリへ書き込めた場合だけです。
- Git ルートの外にある共有ファイルは skillshare が公開しないため、`push` は検査しません。何がマシンの外に出るかは、それを運ぶ手段が決めます。
- `push --dry-run` はファイルと作成済みのコミットを検査しますが、これからコミットする変更は検査しません。
- `push` 自身のコミットと `--pull` のマージはアップロードの直前にだけ検査されるため、そこで拒否されたコミットは送信されないままローカルの履歴に残ります。

**信頼。** これらの検査が探すのはシークレットだけで、共有 extra ができることは制限しません。ターゲットパスは `~/.ssh` を含む任意のフォルダーを指せ、`extension` のパスは次の `sync` で実行されるスクリプトを指します。共有ファイルは実行するコードと同じように扱い、自分が管理するリポジトリからのものだけを受け入れ、届いた変更を確認してください。

**他の転送手段。** skillshare が動かす転送は Git だけですが、`shared.path` は任意のファイルを指せるので、Syncthing、dotfiles マネージャー、共有フォルダーでも運べます。skillshare はファイルを運びません。`shared` が書き込むのは、それを実行したマシンだけです。別ツール経由で 2 台のマシンが行った編集の順序は保証できず、競合コピーの解決はそのツールの役割です。

:::caution 先にすべてのマシンをアップグレードする
共有設定に対応する前の skillshare は `shared:` を無視し、次に保存するときに `config.yaml` から削除します。ポインターを追加する前に、すべてのマシンをアップグレードしてください。
:::

---

## Plugins、MCP、Hooks {#plugins-mcp-hooks}

`push` と `pull` がバージョン管理するのは git root ディレクトリ内のファイルです。Plugins、hooks、MCP サーバーは `config.yaml` 内の設定であり、`config.yaml` がこの repository に含まれることはありません。デフォルトの `skills` scope では repo の外に置かれ、`root` scope では ignore されます。各マシンは独自の `config.yaml` を持ち、targets とパスもマシンごとに異なります。

| リソース | 保存先 | `push` / `pull` で移動するか |
|---|---|---|
| Skills | Skills source | はい |
| Agents | Agents source | `git_root: agents` または `root` の場合 |
| Extras | Extras source | `git_root: extras` または `root` の場合 |
| Extras の定義 | `config.yaml` の `extras:`、または[共有ファイル](#shared-extras) | 共有ファイルがリポジトリ内にある場合のみ |
| MCP サーバー | `config.yaml`、または `sources.mcp` で指定したファイル | そのファイルが repository 内にある場合のみ |
| Plugins | `config.yaml` の `plugins:` | いいえ |
| Hooks | `config.yaml` の `hooks:` | いいえ |

別のマシンで pull した後、残りは自分で適用します：

```bash
skillshare pull
skillshare sync --all              # agents、extras、MCP、hooks も同期
skillshare sync plugins --no-tui   # plugins は --plugins を付けた場合のみ --all に含まれる
```

### MCP サーバー {#mcp-servers}

サーバー定義は repository 内の別ファイルに置きます。`git_root: root` では、repository は `config.yaml` があるディレクトリ（`~/.config/skillshare`、Windows では `%AppData%\skillshare`）なので、相対パスの `sources.mcp` は commit され、`config.yaml` はローカルに残ります：

```yaml title="config.yaml（各マシンで設定）"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets` は `config.yaml` に残るので、受け取るクライアントはマシンごとに選べます。`sources.mcp` はすべてのマシンで設定してください。既存のサーバーを `config.yaml` から移すには [MCP を独立したファイルに分割する](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file) を、既存の環境を `root` scope に切り替えるには [`git_root`](/docs/reference/targets/configuration#git-root) を参照してください。

Skillshare は認証情報を `fromEnv` 参照として保存し、値そのものは保存しません。各マシンで、Agent が読める場所にそれらの環境変数を設定してください。

### Plugins {#plugins}

共有設定の `plugins:` セクションに version 2 のソース、ref、ターゲット選択を保存できます。StateDir は各マシンに保持してください。設定を別々に管理する場合は、**Plugins → Share** から add コマンドをコピーできます。
特定のマシンだけで plugin を外す、または 1 台だけにインストールするには、そのマシンで [`--machine-local`](/docs/reference/commands/plugin#machine-local) か plugin の **このマシンだけ設定…** メニューを使ってターゲットを選びます。共有の選択はそのまま残ります。

新しいマシンでは `skillshare plugin sync` でソースを確認し、ローカルの snapshot パスにインストールします。確認と commit 固定はマシンごとです。ブランチ ref はインストールや更新時に解決され、非対話 sync が別のマシンで確認した版より新しい commit を使う場合があります。同じ版が必要なら `source_ref` に commit SHA を指定してください。ローカルソースのパスは各マシンに存在する必要があります。

native-only 宣言は「このマシンでインポートが必要」と表示され、sync はスキップします。各マシンのネイティブクライアントでインストール後、`skillshare plugin import LOCAL-ID --from TARGET --name NAME` を実行してください。既存のソース宣言へのインポートはローカルの記録だけを作り、他のマシンのソース設定やインストールを変更しません。

Claude または Codex の plugin は、Agent 自身の marketplace にあるものであれば、ネイティブ ID で共有することもできます。`--share` を付けて一度インポートすると、他のマシンは次回の sync でその marketplace からインストールします。Skillshare はその内容をレビューしないため、ターミナルなしの sync は `skillshare plugin sync --accept-native` を待ちます。詳しくは[マシン間で共有するネイティブ ID](/docs/reference/commands/plugin#native-ids)を参照してください。

**最初の v2 編集前に全 writer を更新し、共有 YAML が旧形式のうちに各マシンで `skillshare plugin list` を実行してください。** ローカルの移行情報を保存できます。[プラグインの状態と移行](/docs/reference/commands/plugin#host-state)を参照してください。

`sync` は不足する plugin のインストール、変更された ref の反映、ローカルのクリーンアップの再試行を行います。同じ ref の新リリースには `skillshare plugin check` と `skillshare plugin update` を使ってください。

### Hooks {#hooks}

Hooks には別ファイルがありません。`config.yaml` の `hooks:` セクションを別のマシンにコピーし、`skillshare sync hooks` を実行します。

### 各マシンに残るもの {#per-machine}

- plugin をインストールする native CLI（`claude`、`codex` など）は、Skillshare を実行する環境にインストールされ、`PATH` 上にある必要があります。スケジュールされたジョブの `PATH` は、ターミナルより短いことがよくあります。Codex は Codex デスクトップ app と Homebrew のフォルダーからも探されます。別の場所にあるマシンでは [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) を設定してください。
- サインイン、OAuth トークン、native の信頼確認、有効/無効の状態は各 Agent に残ります。
- MCP サーバーが参照する環境変数の値。
- 組み込みの `skillshare` Skill（リポジトリから外した場合）。[各マシンのローカルに置く](/docs/reference/commands/upgrade#local-only)を参照してください。

---

## コマンド

### Commit

プッシュせずにローカルのチェックポイントを作成します。

```bash
skillshare commit                  # デフォルトのメッセージ
skillshare commit -m "Add pdf"     # カスタムメッセージ
skillshare commit --dry-run        # プレビュー
```

**何が起きるか:**
```
git add -A
git commit -m "Add pdf"
```

`commit` は remote を必要とせず、プッシュすることも決してありません。

### Push

ローカルの変更をコミットしてプッシュします。

```bash
skillshare push                  # 自動生成されたメッセージ
skillshare push -m "Add pdf"     # カスタムメッセージ
```

**何が起きるか:**
```
git add -A
git commit -m "Add pdf"
git push          # 初回のプッシュでは自動的に upstream を設定する
```

### Pull

remote の変更を pull して sync します。

```bash
skillshare pull
```

**何が起きるか:**
```
git pull           # 両方のマシンでコミットした場合はマージ。初回 pull では fetch + マージまたは reset
skillshare sync
```

---

## 競合の処理

### Pull が失敗する（ローカルに未コミットの変更がある）

ローカルの変更を保持したいがまだプッシュする準備ができていない場合は、先にローカルでコミットします。

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push が失敗する（remote が先に進んでいる）

```
$ skillshare push
Push failed
  Remote may have newer changes
  Run: skillshare pull
  Then: skillshare push
```

**解決策:**
```bash
skillshare pull
skillshare push
```

### ローカルに未コミットの変更があるために Pull が失敗し続ける

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**解決策:**
```bash
# オプション 1: 先にローカルでコミットする
skillshare commit -m "Local changes"
skillshare pull

# オプション 2: 先に自分の変更をプッシュする
skillshare push -m "Local changes"
skillshare pull

# オプション 3: 変更を一時的に stash する
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### マージの競合

両方のマシンでコミットした場合、`pull` はそれらをマージします。`.metadata.json` の競合は自動で解決されます。それ以外のファイルで競合が起きると、`pull` は停止してマージを取り消し、該当ファイルを表示します:

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**解決方法:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # マージをやり直し、競合を残す
# 競合したファイルを編集する
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## ステータスを確認する

```bash
skillshare status
```

表示内容:
- Git のステータス（clean、ahead、behind）
- remote の設定
- Sync のステータス

---

## プライベートリポジトリ

プライベートリポジトリには SSH URL を使います。

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

ホスト型 Git を使わない場合は、リポジトリを自分のマシンの 1 台に置き、SSH 経由で接続します。[プライベートネットワーク上のマシン](/docs/how-to/sharing/private-network) を参照してください。

---

## ヒント

### SSH キーを使う

パスワードプロンプトを避けるために SSH キーをセットアップします。
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# 公開鍵を GitHub に追加する
```

### dotfiles 用のポータブルなパス

`config.yaml` を dotfiles 経由で共有する場合、`preserve_tilde_on_save` を有効にして、パスを
`/home/alice/...` ではなく `~/...` のまま保持します。

```yaml
preserve_tilde_on_save: true
```

これにより、異なるユーザー名や OS 固有のホームプレフィックスを持つマシン間で同じ config を使ったときの
ノイズの多い diff を防げます。[Configuration — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save)
を参照してください。

### 複数の remote

バックアップ用の remote を追加します。
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### シェル起動時に Sync する

`~/.bashrc` または `~/.zshrc` に追加します。
```bash
# ターミナルを開いたときに skillshare を Sync する（remote が設定されている場合）
skillshare pull 2>/dev/null
```

---

## 代替案: Config からインストールする {#alternative-install-from-config}

git remote をセットアップしたくない場合、`config.yaml` は持ち運び可能な Skill マニフェストとしても
機能します。`install` / `uninstall` のたびに `skills:` セクションが自動更新され、
`skillshare install`（引数なし）はリストされているすべてを再インストールします。

```bash
# マシン A — config.yaml にインストールしたものが記録される
skillshare install anthropics/skills -s pdf
# config.yaml には次が含まれる: skills: [{name: pdf, source: "..."}]

# マシン B — config.yaml をコピーしてから:
skillshare install      # リストされたすべての Skill をインストールする
skillshare sync
```

### どちらを使うべきか

| | `push` / `pull` | `install`（引数なし） |
|---|---|---|
| Sync されるもの | 実際の Skill ファイル（完全な内容） | Source の URL のみ — インストール時に再ダウンロード |
| ローカル/手書きの Skill | 含まれる | 含まれない（Source URL がない） |
| 必要なセットアップ | Source ディレクトリの Git remote | `config.yaml` のみ |
| Project mode | Global のみ | `-p`（`.skillshare/config.yaml`）で動作する |
| メンテナンス | 変更後に手動で `push` | install/uninstall 時に自動調整される |

**推奨**: 個人のクロスマシン Sync には `push`/`pull` を使ってください。チームのオンボーディングや
プロジェクトセットアップには config からの `install` を使ってください。

---

## 関連項目

- [push](/docs/reference/commands/push) — remote へのプッシュ
- [pull](/docs/reference/commands/pull) — remote からの Pull
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — config からのインストール
- [組織全体の Skill](./organization-sharing.md) — チーム共有
- [プライベートネットワーク上のマシン](/docs/how-to/sharing/private-network) — ホスト型 Git なし、リモートのダッシュボード、MCP で提供する Skill
- [init](/docs/reference/commands/init) — `--remote` での Init
