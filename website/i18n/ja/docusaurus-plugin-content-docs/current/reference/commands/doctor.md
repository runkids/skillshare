---
sidebar_position: 1
---

# doctor

環境をチェックし、skillshare のセットアップに関する問題を診断します。

```bash
skillshare doctor
skillshare doctor -p        # Project mode（.skillshare/config.yaml）
skillshare doctor -g        # グローバルモードを強制
skillshare doctor --json    # CI 向けの構造化された JSON 出力
```

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 43 skills
✓ Agents       ~/.config/skillshare/agents · 2 agents
  Skillignore  not configured
✓ Links        supported
! Git          not initialized (recommended for backup)
✓ Integrity    27/27 skills verified

Targets
✓ claude    skills  merged · merge · 43 shared
✓           agents  synced · merge · 2/2 linked
✓ cursor    skills  merged · merge · 43 shared, 1 local
✓           agents  synced · merge · 2/2 linked
✓ gemini    skills  merged · merge · 43 shared
…
! gemini will see content from: universal
  ~/.agents/skills ← universal
  suggestion: …
…
✗ claude: 1 broken symlink: frontend__css-review
…

Extras
✓ rules     2 files · 2/2 targets OK
✓ commands  1 file · 1/1 targets OK
✓ team      1 file · 4/4 targets OK

Storage
  Backups      last 2026-09-28_12-41-50 · 10m ago
  Trash        1 item, 247 B · oldest under a day

✗ 6 errors, 4 warnings · 1.2s

Next
  skillshare sync  bring the targets up to date
```

エージェント別バリアントを含む追跡リポジトリでは、Source 行に `N skills, M variants`（論理スキル数と物理コピー数）が表示されます。`variant_routing` チェックは、symlink モードがエージェント別に選択せず全バリアントを公開する場合に警告します。選択的なルーティングには merge または copy モードを使用してください。

バンドル参照は両モードで audit の構造チェックを使用します。不在・未完了は警告、ルート外への脱出はエラーです。グローバル／プロジェクトの `audit-rules.yaml` による無効化も適用されます。JSON の `bundled_references` にはルール ID、ファイル、行番号、スニペットを含みます。[参照チェック](../../understand/audit-engine.md)を参照してください。

## 使うタイミング

- 何かがうまく動かないが、原因がわからないとき
- skillshare や OS をアップグレードした後
- すべての Target、git、シンボリックリンクが健全かを確認したいとき
- バグ報告をする前の最初の診断ステップとして

## チェック内容

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Skillignore  2 patterns, 1 skill ignored
✓ Links        supported
✓ Git          initialized with remote
✓ Integrity    12/12 skills verified

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
✓ codex     skills  merged · merge · 8 shared
✓ cursor    skills  copied · copy · 8 managed
✓           agents  synced · merge · 8/8 linked

Extras
✓ commands  3 files · 1/1 targets OK
✓ rules     4 files · 1/1 targets OK

MCP, hooks and plugins
✓ MCP          all 2 servers OK
✓ Hooks        all 1 hook in sync
  Plugins      none configured

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        empty

Version
✓ CLI          0.23.5
✓ Skill        0.23.5

✓ All checks passed · 0.4s
```

## 実行されるチェック

### 環境

| チェック項目 | 検証内容 |
|-------|-----------------|
| Config | 設定ファイルの存在と妥当性を確認します。無効なモードやターゲットのパスの未指定など、同期を妨げる設定は JSON の `config_sync` に表示されます。グローバルターゲットがスキルのソースディレクトリ自体を指す場合は `targets` を確認してください。 |
| Source | Source ディレクトリが存在し、読み取り可能であること |
| Agents | Agents source ディレクトリが存在し（設定されている場合）、読み取り可能であること |
| Skillignore | `.skillignore`（および `.skillignore.local`）の有効なパターンと、無視されている Skill 数 |
| Source link | skills source 直下にあるシンボリックリンクまたは Windows ジャンクションごとに 1 行。[`follow_source_links`](../targets/configuration.md#follow_source_links) がオフ（デフォルト）の場合: info として `not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it`。オンの場合: info として `followed as a directory (follow_source_links)`、または警告として `not followed: <reason>`（リンク先がない、source のルートまたはその親、sync target との重なり） |
| Agents link | agents source 直下にあり、フォルダーまたは存在しない場所を指すシンボリックリンクまたは Windows ジャンクションごとに 1 行。info として `not followed by agent discovery; its contents are invisible to skillshare`。[`follow_source_links`](../targets/configuration.md#follow_source_links) は agents には適用されません。名前が `*.md` のリンクは agent として数えられ、行は表示されません。`--json` でのチェック名は `agents_source_links` |
| Leftovers | 該当するものがある場合のみ表示。install、update、`collect` が中断したときに skills source に残った、隠しフォルダー `.skillshare-*` です。skill としては一覧に出ず、`commit`、`push`、`pull` でも対象外になります。Doctor は削除せず、ゴミ箱へ移す `skillshare uninstall <folder>` を提案します。その skill の唯一のコピーである場合は、フォルダー名を元に戻すよう提案します。`--json` でのチェック名は `leftover_folders` |
| Lockfile | プロジェクトモードのみ。マージコンフリクトの後など、`.skillshare/skills.lock.json` を読み取れない場合にだけエラーとして表示します。`--json` でのチェック名は `lockfile` |
| Source logins | プロジェクトモードのみ。`config.yaml` または `.skillshare/skills.lock.json` のソース URL にログイン情報が含まれる場合にだけ表示します（v0.38.10 までのバージョンが書き込んだもの）。該当する項目を示す警告です。各ファイルの URL からログイン情報を取り除き、パスワードやトークンをコミット済みの場合は失効させてください。`--json` でのチェック名は `source_logins` |
| Agents | プロジェクトモードのみ。問題がある場合にだけ表示します。`.skillshare/agents.lock.json` を読み取れない場合はエラー、`.skillshare/agents/.gitignore` に名前があるのに `config.yaml` にはない tracked agent repo がここにインストールされていない場合は警告です。`--json` でのチェック名は `project_agents` |
| Hermes | `.hermes/skills` を使う `hermes` target がある project モードで、問題がある場合にだけ表示します。project フォルダに `.git` がない場合、Hermes の `skills.project_discovery` がオフの場合、または project が Hermes の `skills.trusted_project_dirs` に含まれていない場合は警告です。いずれの場合も、Hermes はそのフォルダから project の skills を読み込みません。`--json` でのチェック名は `hermes_project_skills` |
| Links | システムがシンボリックリンクを作成できること |
| Git | [`git_root`](./commit.md#git-root-scope) が選ぶフォルダーのリポジトリの状態と remote の設定。`commit` と `push` が拒否する状態を警告します。`git_root` の値が無効な場合、リポジトリが別のフォルダーにある場合、ignore 対象でも submodule でもないサブフォルダーが独自の `.git` を持つ場合です |

Source link の確認はグローバルモードとプロジェクトモードの両方で行われます。source のルートは discovery と同じ方法で解決され、直下のエントリだけを確認します。該当するリンクがなければ出力は追加されません。各リンクは `doctor --json` では `undeclared_source_links` チェックとしても現れ、status は `info`、ポリシーによってスキップされたリンクでは `warning` になります。

### Targets

各 Target には **skills** と **agents**（Agent が設定されている場合）のサブ項目が表示されます。
- Skills: パス、sync モード、sync 状態、共有/ローカルの件数
  - 「N skills not synced」には `sync` が配置する skill だけを数えます。`sync` が意図的にスキップするもの（`standard` / `prefixed` naming での無効な名前）は含みません
- Agents: sync モード、リンク済み件数、drift の検出。Developer Mode がオフの Windows では `merge` が `copy` と表示され、最新の管理対象コピーはリンク済みとして数えられます。skillshare が所有していない、内容が同じローカルファイルは保持されます。copy fallback では agent の件数に `local preserved` として別に表示されます（例：`0/1 linked, 1 local preserved`）。読み込めない agent 用 extension は、その target の `sync` が失敗するためエラーになります。
- 壊れたシンボリックリンクがないこと
- 壊れた Target リンク: skills、agents、extras のフォルダー自体またはその上位フォルダーが、存在しない場所を指すリンクである場合は、`sync` が使えないためエラーになり、リンクとその場所を示します。symlink モードでは、フォルダーより上位のリンクだけが対象です
- 意図しないローカルの衝突を検出する Skill 重複チェック:
  - `merge` モード: スキップ（ローカルの Skill は想定内のため）
  - `copy` モード: マニフェストで管理されているコピーは無視され、ローカルで衝突しているコピーのみ警告
- 共有されたスキル名：`standard` または `prefixed` の命名で、Target が sync する 2 つの Skill が同じ `name:` を持つ場合。sync はそれぞれをフルパス名にしますが、名前で Skill を読み込むツールは片方しか読み込まないことがあるため、doctor は警告して一覧を表示します
- Skills と Agents の include/exclude フィルター: 無効な glob パターンはエラーです。ソースのどれにも一致しない `include` パターンと、`include` が選んだものをすべて除外してしまう `exclude`（`include: [tdd]` と `exclude: ["t*"]` の組み合わせなど）は警告となり、Target には何も残らないため Target 名が示されます。`--json` ではこれらが `skills_filter_<target>` と `agents_filter_<target>` のチェックとして報告されます
- `include` と、`*` だけでできた `exclude` パターン（`exclude: ["*"]` など）の組み合わせは、sync がその Target を拒否するためエラーになります
- Naming と mode：copy 以外の mode で `prefixed` に解決される Target はエラーになります。sync がスキップするためです
- 該当する場合、Target ごとの情報レベルの互換性ヒント（Target の優先順位の例: `cursor` → `antigravity` → `copilot` → `opencode`。これらの Target が存在しない場合はヒントなし）

### パスの重複

Doctor は、ランタイムのピッカーに到達する前に、Skill 重複のリスクを 3 種類のクラスとしてフラグ付けします。

**`shared_target_paths`** — 2 つ以上の有効な Target が同じプライマリパスに解決される場合に発生します。よくある原因: `universal` と、`~/.agents/skills` に書き込むツール（例: `warp`、`witsy`）の両方を有効にしている場合。

```text
! Shared path ~/.agents/skills ← universal, warp
```

解決方法: `skillshare target <name> --skills=false` で重複している Target のいずれかの skill をオフにするか、`config.yaml` のその Target に `skills.path` を設定して専用のフォルダを使わせてください。

パスを共有する Target 同士で `include`、`exclude` のフィルター、`mode`、`target_naming` のいずれかが異なる場合（両方の Target が `symlink` モードの場合はフォルダ全体をリンクするため、フィルターと命名は影響しません）、同期のたびに一方の Target の設定どおりにフォルダが書き直され、もう一方の結果が打ち消されます。そのためフォルダが落ち着かず、`sync` には同じ保留中の変更が表示され続けます。Doctor はこのケースを示し、Target を削除する代わりに 1 つ（`universal` が含まれていればそれ）を残して残りの Skills 同期をオフにするよう提案します:

```text
! Shared path ~/.agents/skills ← codex, universal (different settings, so they undo each other on every sync)
  suggestion: Keep universal syncing skills to ~/.agents/skills and stop the rest with `skillshare target codex --skills=false`.
```

`sync` も同じ Target と実行すべきコマンドを表示し、ダッシュボードの同期ページには外す Target の Skills 同期を停止するボタン（project target の場合はその project の編集画面へのリンク）があります。設定が同一の Target がパスを共有している場合は、上記の解決方法がそのまま当てはまります。

登録済みプロジェクトの Target（`<project>@<tool>`）には個別の Skill スイッチがありません。プロジェクトの skills 設定がすべての Target に適用されるためです。その場合のコマンドは、そのツールだけをプロジェクトから外す `skillshare project edit <root> --target <残りのツール>` か、それがプロジェクト唯一の Target なら `skillshare project edit <root> --no-skills` です。

Skill を宣言していないプロジェクトにも各ツールの Target があり、sync のたびに他の Target がそのフォルダーに張ったリンクを prune します。そうした Target がフォルダーを共有すると、doctor は「different settings」の代わりにそのことを示し、プロジェクトの Target を残して他を止めるよう提案します。共有パスがこの種類だけなら、メッセージは重複 Skill を警告しません。

**`cross_target_discovery`** — ある有効な Target のランタイムが、別の有効な Target が書き込むディレクトリもスキャンすると文書化されている場合に発生します。例えば、以前のセットアップから残った設定では `codex` がレガシーな `~/.codex/skills` を指したままになっている一方、`universal` は `~/.agents/skills` に書き込みます — このディレクトリは Codex も読み込みます。両方を有効にすると、Codex は自身のコンテンツに加えて universal のコンテンツも見ることになります。

```text
! codex will see content from: universal
  ~/.agents/skills ← universal
```

解決方法: まずスキャンする側の Target（上の例では `codex`）を削除してください。そのランタイムは共有ディレクトリをすでに読み込んでおり、他のツールには影響しません。`skillshare target remove codex --dry-run` でプレビューできます。代わりに書き込み元（`universal`）を削除すると、`~/.agents/skills` を読み込む他のツールからもそれらの skill が見えなくなります。スキャンする側の Target が、書き込み元でフィルタされている skill を持つ場合に限り両方を残し、ランタイムのピッカーでの重複表示を受け入れてください。

OpenCode は `~/.claude/skills`、`~/.agents/skills`、自分のフォルダの間で同じ名前の skill を 1 つだけ残すため、source から両方に同期された skill は 1 回だけ読み込まれます。`opencode` については、OpenCode 自身のフォルダにない skill を他の target のフォルダから読み込む場合にだけ警告し、その skill を表示します。フォルダにない理由は、sync が入れなかった（`targets:`、include/exclude、または `target_naming: standard` によるスキップ）か、他のフォルダに手で置いたかのどちらかです：

```text
! opencode loads 1 skill missing from its own folder, from: claude
  ~/.claude/skills ← claude: claude-only
```

`claude` などの書き込み側が symlink mode で `opencode` がそうでない場合、そのフォルダは source そのものなので、OpenCode がそこからどの skill を読み込むかを判断できず、通常の警告を表示します。

対処：`opencode` が受け取る skill がすべて、それが読むフォルダーにも同期されている場合は、その Skills の同期をオフにします（`skillshare target opencode --skills=false`、またはダッシュボードのターゲットページの **opencode に Skills を同期** スイッチ）。するとそのフォルダーの skill を使います。suggestion もそう表示します。そうでない場合は、その skill を `opencode` にも同期します。どちらの場合も、代わりに OpenCode を実行する環境で `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1`（`.agents/skills` も読まない場合は `OPENCODE_DISABLE_EXTERNAL_SKILLS=1`）を設定します。skillshare が見えるのは自分の環境だけです。skillshare を実行する環境でもこの変数を設定すると、`doctor`、`sync`、dashboard はそのフォルダを読まれないものとして扱い、`doctor` はその旨を表示します：

```text
opencode skips ~/.claude/skills: OPENCODE_DISABLE_CLAUDE_CODE_SKILLS is set in this environment
```

OpenCode を別の環境（デスクトップのランチャーなど）から起動する場合は、そちらでも変数を設定してください。

OMP（`omp`）も `~/.agents/skills`、project の `.claude/skills`、自分のフォルダの間で同じ名前の skill を 1 つだけ残すため、同じチェックが適用されます。`universal` のフォルダ、または project では `claude` のフォルダから読み込む skill のうち、自分のフォルダにないものだけを警告します。OMP が `~/.claude/skills` を読むのは `skills.enableClaudeUser` 設定がオンのときだけで、デフォルトはオフのため、skillshare はそのフォルダを数えません。

JCode（`jcode`）も `~/.agents/skills`、project の `.agents/skills` と `.claude/skills`、自分のフォルダの間で同じ名前の skill を 1 つだけ残すため、同じチェックが適用されます。`universal` のフォルダ、または project では `claude` のフォルダから読み込む skill のうち、自分のフォルダにないものだけを警告します。

`shared_target_paths` は設定済みのパスを比較します。リンクもたどり、設定の異なる target がリンク経由で同じフォルダーを使う場合も報告します。`cross_target_discovery` は組み込みの `also_scans` テーブルも読み、`opencode`、`omp`、`claw`、`jcode` については各 target が受け取る skill も確認します。

グローバルモードでは、`cross_target_discovery` は[登録済みプロジェクト](./project.md)の各 Target も、そのツールがそのプロジェクト内で読むフォルダーと照らし合わせて確認します。たとえば `app@goose` は `app@claude` が書き込む `.claude/skills` を読みます。グローバルの `sync` とダッシュボードもこれらの重複を数えます。フォルダーを共有するツールは 1 つの Target になり、その Target はそれぞれのツールが読むものをすべて読みます。名前ごとに 1 つの Skill だけを保持するとみなされるのは、すべてのツールがそうする場合だけです。プロジェクトの Target は単独では削除できないため、提案は上で説明したとおり、そのツールをプロジェクトから外す方法を示します。

**`cross_scope_skill_names`** — プロジェクトのフォルダが、あるツールに対して、そのツールが読むグローバルフォルダ内の別の Skill と同じ名前（フォルダ名または `name:`）の Skill を提供している場合に発生します。例: `~/.claude/skills` とプロジェクトの `.claude/skills`。skillshare は両方に書き込みます。どちらを読み込むかはツール自身のルールで決まるため、片方のコピーを編集しても、実行されるのはそのコピーとは限りません。グローバルモードでは、[登録済みプロジェクト](./project.md)とグローバル target を比較します。`doctor -p` はプロジェクトをグローバル config と比較し、グローバル config がない場合はこのチェックをスキップします。両方のスコープに同期された Skill や、同一内容のコピーは報告されません。symlink モードの target はスキップされます。[別アカウントの target](../targets/configuration.md#agent-config-dir) は自身の名前でチェックされます。Agent と同じフォルダーを読みますが、既定アカウントの Skill フォルダーの代わりに自身の config ディレクトリーの Skill フォルダーを読み、プロジェクトのフォルダーは Agent と同じです。

```text
! app@claude: project skill team/review and global skill review (claude) share the name review; claude reads both folders and may load only one of them
```

解決方法: 各ペアの片方の名前（フォルダ名と SKILL.md の `name:`）を変更するか、include/exclude フィルターで片方をそのフォルダから外してください。

**`project_git_exclude`** — グローバルモードで、[登録済みプロジェクト](./project.md)の [`git_exclude`](./project.md#git-exclude) がオンのときに実行されます。Git 作業ツリーの外にある project フォルダーと、リポジトリがすでに追跡していて `info/exclude` では隠せない配置先のパスについて警告します。該当する project がなければ、このチェックは実行されません。

```text
! Git exclude: ~/work/shop-web: the repository tracks AGENTS.md, so git status still shows changes to it
```

解決方法: そのファイルをコミットしないなら追跡をやめ（`git rm --cached`）、残すなら変更が `git status` に表示されることを受け入れてください。

**`hermes_project_skills`** — project に skills が有効な `hermes` target がある場合に、project モードで実行されます。[Hermes](../targets/supported-targets.md#hermes) は `.git` があるフォルダからしか project の skills を読み込まず、そのフォルダが信頼されている必要もあるため、同期が `linked` と報告しても Hermes には何も渡らないことがあります。このチェックは Hermes のホームフォルダ（`HERMES_HOME` または `~/.hermes`）にある `config.yaml` を読み取ります。`.git` がない project フォルダには常に警告が出ます。他の 2 つの警告は、Hermes が何を読み込むかを skillshare が判断できない場合は表示されません。該当するのは、そのフォルダがないかファイルを読み取れない場合、`default` 以外の Hermes プロファイルが有効か `HERMES_DATA_DIR_SUFFIX` が設定されている場合、`HERMES_HOME` を設定していない Windows の場合、そして信頼済みリストに相対パスが含まれている場合です。target に独自の skills パスがある場合と、project がホームフォルダそのものである場合は、チェック全体がスキップされます。

```text
! hermes: this project is not in skills.trusted_project_dirs of ~/.hermes/config.yaml, so Hermes does not load its skills
  suggestion: Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).
```

### バージョン

- CLI のバージョン
- skillshare skill のバージョン（新しい skill が公開されていれば警告。`skillshare upgrade --skill`。`.skillignore` で無効になっている場合も警告。`skillshare enable skillshare`）
- 利用可能な更新のチェック

### 重複インストール {#duplicate-installs}

同じ repository とパスから（branch を問わず）同じ skill が複数回インストールされている場合に警告します。たとえば、トップレベルに一つ、グループフォルダ内に一つ、というケースです。各コピーは別々のフォルダと名前を持つため、すべてのコピーがすべての target に同期され、あるコピーの名前に対して書いた target の exclude は他のコピーには効きません。

```text
! Duplicates   3 skills are installed twice from the same repo and path
               skills/grill-me     matt-pocock/grill-me, grill-me
               skills/tdd          matt-pocock/tdd, tdd
               skills/write-a-prd  matt-pocock/write-a-prd, write-a-prd
               from github.com/mattpocock/skills; every copy syncs to every target
```

提案される `skillshare disable` は、各 skill の最初のコピーを残します。フォルダ内のコピーがある場合は、そのコピーを残します。無効化済みのコピー、tracked repository、ローカル skill は数えないため、各 skill のコピーが一つだけ有効な状態になれば警告は消えます。ダッシュボードの Skills ページでも skill ごとに同じ選択ができ、先にコピー間のファイルを比較できます。

### Skill の整合性

ファイルハッシュのメタデータを持つインストール済み Skill について、doctor はインストール以降にファイルが改ざんされていないかを検証します。

- 現在の SHA-256 ハッシュを保存されているハッシュと比較
- Skill ごとに変更・欠落・追加されたファイルを報告
- `.metadata.json` に含まれないローカルの Skill は静かにスキップされます — これは想定内の挙動です
- メタデータはあるが `file_hashes` が欠落しているインストール済み Skill は、その名前とともにフラグ付けされます

```text
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified, 1 missing
!              1 skill missing file hashes: _old-repo__legacy-skill
```

### Extras

Extras が設定されている場合、以下を検証します。
- 各 Extras の設定が有効であること（mode、`flatten`、`as`）、および複数の Extras が同じファイルを奪い合っていないこと
- 各 Extras の Source ディレクトリが存在すること
- Target ディレクトリに到達可能であること
- ディレクトリ Target 内の壊れたシンボリックリンク（error）
- Source と一致しないファイル。判定は `skillshare diff` と同じです。`flatten` または `extension` を設定した Target は、`skillshare extras list` と同じ全体の状態だけを表示します。

```text
✗ rules     → ~/.claude/rules: broken symlink gone.md
!           → ~/.claude/rules: 1 file out of sync: a.md missing in target
```

### MCP

[`mcp check`](./mcp.md) の静的チェックを実行します。参照している環境変数が設定されていること、`command` が `PATH` で見つかること、`npx`・`uvx`・`pipx run`・`docker run`・`podman run` で起動するパッケージやイメージのバージョンが固定されていること、クライアントのルールがサーバーを受け入れること、各エントリが同期済みであることを確認します。Doctor はホストを解決せず、サーバーも起動しません。必要な場合は `skillshare mcp check` または `skillshare mcp check --live` を実行してください。削除したサーバーが Agent のファイルに残っている場合は、`skillshare sync mcp` が取り除くまで警告になります。そのエントリが Agent 側で編集されていて sync が削除を拒否する場合はエラーです。サーバーが設定されておらず、取り除くものも残っていない場合は `info` を表示します。

```text
✗ MCP          docs: command no-such-mcp-binary was not found on PATH
!              docs → claude: not synced yet; run skillshare sync mcp
!              old → claude: not synced yet; the next sync removes it from this Agent
```

### Hooks

`skillshare sync hooks` を書き込みなしでプレビューします。プレビューの失敗は error です。Sync でまだ追加・更新・削除されるエントリ、ネイティブ Hooks との競合、注意喚起の警告（Agent が記載していないイベント名など）は warning です。Hook が設定されていない場合は `info` を表示します。

```text
! Hooks        bash-log → claude: not synced (add)
```

### Plugins

plugin sync をプレビューします。ローカルインストールがない場合や共有 ref が変わった場合は、ソース取得が必要になることがあります。ブロック、スキップ（ローカルでのインポートが必要な場合を含む）、未完了のインストールや削除は警告になります。旧形式の読み取りはローカルの移行証拠を保存しますが共有 YAML は変更しません。新しいリリースの確認には `skillshare plugin check` を使います。パッケージがなければ `info` です。

plugin のソースを取得できない場合、doctor はその plugin のエラーと他の確認結果を表示します。

### その他

- `SKILL.md` ファイルがない Skill
- Skill レベルの `targets:` フィールド検証（未知の Target 名について警告）
- 最後のバックアップのタイムスタンプ（グローバルモード）
- Trash の状態（アイテム数、合計サイズ、最も古いアイテムの経過日数）
- Skill 一覧の上限（グローバルモード）：state ディレクトリの `listing/pending.json` ジャーナルまたは `listing/state.json` レコードが読み取れない場合はエラーになり、修復するまで、すべてのグローバル `sync` が Agent の[一覧キー](./sync.md#skill-listing-limits)を書き込めなくなります。それ以外の場合は、skillshare がキーを書き込んだときに、その数を表示します
- Target 内の壊れたシンボリックリンク。リンク先が利用できない source リンク（マウントされていないドライブ）の背後にある Target リンクは、警告 `N links behind an unavailable source link, kept until it is back` として別に報告され、prune の提案はありません。`sync` は意図的にそれらを保持し、`doctor --json` の `broken_symlinks` チェックは `error` ではなく `warning` になります。[空の Source フォルダー](../targets/configuration.md#empty-source-folders)を指すリンクも、`sync` が保持するため警告になります。

:::note Project mode
プロジェクトに `.skillshare/config.yaml` がある場合、`skillshare doctor` は自動的に Project mode で実行されます。

Project mode では:
- Config/Source のチェックには `.skillshare/config.yaml` と `.skillshare/skills` が使用されます
- Trash の状態には `.skillshare/trash` が使用されます
- バックアップは `not used in project mode` と表示されます
:::

## よくある問題

### "Needs sync"

Target のモードは変更されたものの、まだ適用されていません。

```bash
skillshare sync
```

### "Not synced"

Target にあるべき Skill がまだ配置されていない状態です（新しい Skill をインストールした後など）。

```bash
skillshare sync
```

### "Has uncommitted changes"

トラッキング対象のリポジトリにローカルの変更があります。

```bash
cd ~/.config/skillshare/skills/_team-repo
git status
# 変更をコミットするか破棄する
```

### "Broken symlink"

Skill が Source から削除されたのに、シンボリックリンクが残っています。

```bash
skillshare sync  # 孤立したシンボリックリンクを削除します
```

代わりに行に `behind an unavailable source link, kept until it is back` と表示される場合、その Skill はリンク先が利用できない[たどられた source リンク](../targets/configuration.md#follow_source_links)の背後にあります。prune するものはありません。ドライブをマウントするかチェックアウトを復元して、`skillshare sync` を実行してください。

たどる source リンクが利用できない間、`sync` は何も prune しません。そのため、本来 prune される壊れたリンクは `broken symlink kept while a source link is unavailable` としてエラーではなく警告で報告されます。リンクが戻ると `sync` が削除します。

行に `kept N skills from <folder>, which is empty` と表示される場合は、それらの Skill の source フォルダーが空になっています。そのドライブを接続して `skillshare sync` を実行してください。意図的に Skill を削除した場合は、空のフォルダーも削除するか、`skillshare sync --force` を実行してください。Agent や extras のファイルの場合は、代わりに `skillshare sync agents --force` または `skillshare sync extras --force` を実行してください。`which cannot be read` と表示される場合は、フォルダーの権限とドライブを確認してから `skillshare sync` を実行してください。`--force` を付けてもそれらのリンクは残ります。

行に `broken link skillshare did not create, kept` と表示される場合、そのリンクは source の外を指していてマニフェストに記録がないため、他のツールかユーザー自身が作ったものです。`sync` はこれを残し、`doctor --json` の `broken_symlinks` チェックは `error` ではなく `warning` になります。不要なリンクであれば自分で削除してください。マニフェストに記録がある名前の壊れたリンクは、source のどの Skill もその名前を使わなくなると、`sync` が刈り取るため broken symlink として報告されます。

### "Skills without SKILL.md"

必須ファイルがない Skill フォルダです。

```bash
# 各 Skill に SKILL.md を追加するか、フォルダを削除する
skillshare new my-skill  # 正しい構造を作成
```

### "Link not supported"

`doctor` はシステムの一時ディレクトリ（Windows では `%TEMP%`、それ以外では `$TMPDIR` または `/tmp`）にテスト用フォルダーのリンクを作成します。Windows ではこのリンクは NTFS ジャンクションで、管理者権限も Developer Mode も不要なため、Developer Mode を有効にしてもこのエラーは解決しません。メッセージ内の `junction error:` の行に、Windows が拒否した理由が表示されます。一時ディレクトリについて次を確認してください:

1. FAT32、exFAT、ネットワーク共有ではなく、ローカルの NTFS ドライブ上にあること（ジャンクションは NTFS でのみ動作します）
2. 自分のアカウントで書き込みができ、ウイルス対策ソフトやセキュリティソフトにブロックされていないこと

このチェックはファイルのリンクをテストしません。Developer Mode がない場合、単一ファイルをリンクする agents と extras は代わりにコピーされます。詳しくは [Windows のトラブルシューティング](../../troubleshooting/windows.md#file-links-need-windows-developer-mode-copying-instead) を参照してください。

## 問題がある場合の出力例

```
Environment
✓ Config       ~/.config/skillshare/config.yaml
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Links        supported
! Git          3 uncommitted changes
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified
! Skills without SKILL.md: test-dir, temp

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
! codex     skills  linked · merge · needs sync
✓ cursor    skills  merged · merge · 6 shared
! claude    1 skill not synced · 2/3 linked
✗ cursor: 2 broken symlinks: old-skill, removed-skill

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        2 items, 45.2 KB · oldest 3 days

Version
✓ CLI          1.2.0
✓ Skill        0.16.0
  Update       v1.2.0 → v1.3.0 available

✗ 1 error, 5 warnings · 0.6s

Next
  skillshare sync          bring the targets up to date
  brew upgrade skillshare  update to v1.3.0
```

`nix profile` でインストールした場合、Next 行は `nix profile upgrade skillshare` になります。NixOS や Home Manager が skillshare を提供している場合は、Update 行に Nix の設定を更新してリビルドするよう表示され、Next 行は出ません。

uv、pipx、pip でインストールした場合、Next 行は `uv tool upgrade skillshare-cli` のようなインストーラーのコマンドになります。

## 終了コード

| 状態 | 終了コード |
|-----------|-----------|
| すべてのチェックが合格（または警告のみ） | `0` |
| いずれかのチェックが `error` ステータス | `1` |

## JSON 出力

グローバルモードでは、`config.yaml` 内の不明なキーに警告が表示されます。例えば `targets.claude.skills.excludes` は `targets.claude.skills.exclude` に修正してください。誤記したキーは無視され、除外したいスキルが同期時にコピーまたはリンクされることがあります。JSON のチェック名は `config_unknown_keys` です。

グローバルモードでは、`sources` が旧キーより優先される場合に `skillshare doctor` が警告します。`sources` の値を更新し、不要な旧キーを削除してください。 `sources.skills` → `source`, `sources.agents` → `agents_source`, `sources.extras` → `extras_source`. (`--json` → `shadowed_source_settings`)

CI パイプラインや自動化のために、機械可読な出力には `--json` を使用します。

```bash
skillshare doctor --json
```

```json
{
  "checks": [
    { "name": "source", "status": "pass", "message": "Source: ~/.config/skillshare/skills (12 skills)" },
    { "name": "skillignore", "status": "pass", "message": ".skillignore: 3 patterns, 2 skills ignored", "details": ["test-*", "vendor/", "!important", "---", "test-draft", "vendor/lib"] },
    { "name": "sync_drift", "status": "warning", "message": "claude: 1 skill(s) not synced (7/8 linked)", "details": ["new-skill"] },
    { "name": "shared_target_paths", "status": "warning", "message": "1 shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", "details": ["~/.agents/skills ← universal, warp"], "suggestions": ["Choose one authoritative target for ~/.agents/skills; preview removing duplicate targets with `skillshare target remove <name> --global --dry-run` (currently: universal, warp)."] },
    { "name": "broken_symlinks", "status": "error", "message": "cursor: 1 broken symlink(s)", "details": ["old-skill"] }
  ],
  "summary": { "total": 14, "pass": 12, "warnings": 1, "errors": 1, "info": 0 },
  "version": { "current": "0.17.4", "latest": "0.18.0", "update_available": true }
}
```

チェックのステータス: `pass`、`warning`、`error`、`info`。`info` ステータスは、合格でも失敗でもない情報提供のみのチェック（例: `.skillignore` が見つからない場合）に使われます。Info チェックは `total` にはカウントされますが、`pass`、`warnings`、`errors` にはカウントされません。

一部の warning チェック（例: `shared_target_paths`、`cross_target_discovery`）には、実行可能な改善手順を示す任意の `suggestions` 配列も含まれます。提案することがない場合、このフィールドは省略されます。

`cross_target_discovery` は、重なりを任意の `overlaps` 配列にも並べます。ターゲットが追加で読むフォルダーごとに 1 件で、`scanner`、書き込む側の `targets`、`path`、そこから読み込む `skills`、それが判別できないときの `unknown`、scanner の Skills の同期をオフにしても skill が欠けないときの `turn_off_skills`、環境変数でツールがそのフォルダーを読まなくなるときの `skip_var` を持ちます。`details` の末尾の行は、同じ重なりを 1 件ずつ説明します。

### CI での例

```bash
# doctor がエラーを検出した場合にパイプラインを失敗させる
skillshare doctor --json | jq -e '.summary.errors == 0'

# 通知用に警告を抽出する
skillshare doctor --json | jq '[.checks[] | select(.status == "warning")]'
```

:::tip Web Dashboard
Web ダッシュボード（`skillshare ui`）の **Settings** にある **Health** タブは、`doctor --json` と同じチェックを分野ごとに並べ、フィルタの切り替えを提供します。リンク切れごとに bundled reference が報告されるなど、何度も報告されるチェックは 1 項目にまとめて表示され、選択するとすべての結果をファイルごとに確認できます。このページは結果ではなくチェックの数を数えるため、合計が `doctor` の集計より少なくなることがあります。
:::

## 関連項目

- [status](/docs/reference/commands/status) — クイックステータスチェック
- [sync](/docs/reference/commands/sync) — sync の問題を修正
- [upgrade](/docs/reference/commands/upgrade) — CLI と Skill を更新
