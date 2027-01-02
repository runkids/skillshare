---
sidebar_position: 2
---

# sync

Skill を source からすべての targets にプッシュします。

MCP 接続設定には `skillshare sync mcp` を、skills、agents、extras、MCP、hooks をまとめて含めるには
`skillshare sync --all` を使用してください。MCP の同期は skill のシンボリックリンクではなく、
エントリの所有権とコンフリクトチェックを使用します。[mcp](/docs/reference/commands/mcp) を参照してください。

:::info sync はなぜ独立したコマンドなのか？
`install` や `uninstall` のような操作は source のみを変更します — sync は targets に反映します。これにより、変更をバッチ処理し、`--dry-run` でプレビューし、targets が更新されるタイミングを制御できます。[Why Sync is a Separate Step](/docs/understand/source-and-targets#why-sync-is-a-separate-step) を参照してください。
:::

## エージェント別スキルバリアント

Tracked repository 内の `skills/<known-agent>/<skill-path>/SKILL.md` は、同じ `skills/` 親ディレクトリ内の二つ以上の異なる正規エージェントに同じ完全なスキルパスがある場合にのみ、エージェント別バリアントと認識されます。一つのエージェントの別名だけでは該当しません。単独の `skills/agents/planner` カテゴリは通常のスキルのままです。

Merge/copy mode では、別名やアカウント target を含め、対応するエージェントにルーティングします。同じ skills フォルダを共有する互換性のある targets は、エージェント ID の和集合を選択します。Codex と `universal` が `~/.agents/skills` を共有する場合、Codex のバリアントが保持されます。各読み取り側にはこの和集合が公開され、互換性のない設定には重複・競合の診断が引き続き表示されます。明示的なソースローカル target 上書きと frontmatter のルーティングが優先され、無視規則と include/exclude フィルタも適用されます。

Source と repository の概要は論理スキルを一度だけ数え、`2 skills, 4 variants` のように物理バリアントを別に表示します。Target ごとの同期操作は物理的な数のままです。ディレクトリ全体の symlink mode はすべてのバリアントを公開します。`status` と `doctor` はこの制限を説明し、自動ルーティングには merge または copy を推奨します。

## 使うタイミング

- Skill をインストール、uninstall、編集した後 — 変更をすべての targets に反映する
- target の sync mode を変更した後 — 新しい mode を適用する
- 定期的に、すべての targets が sync されていることを確認する

## コマンド概要

| タイプ | コマンド | 方向 |
|------|---------|-----------|
| **Local sync** | `sync` / `collect` | Source ↔ Targets |
| **Remote sync** | `push` / `pull` | Source ↔ Git Remote |

- `sync` = Source から Targets へ配布
- `collect` = Targets から Source へ収集
- `push` = git remote へプッシュ
- `pull` = git remote からプルして sync

## 概要

```mermaid
flowchart TD
    REMOTE["`Remote
(git)`"]
    SOURCE["`SOURCE
~/.config/skillshare/skills/`"]
    CLAUDE["Claude"]
    CURSOR["Cursor"]
    CODEX["Codex"]

    SOURCE -- push --> REMOTE
    REMOTE -- pull --> SOURCE
    SOURCE -- sync --> CLAUDE
    SOURCE -- sync --> CURSOR
    SOURCE -- sync --> CODEX
    CLAUDE -- collect --> SOURCE
    CURSOR -- collect --> SOURCE
    CODEX -- collect --> SOURCE
```

| コマンド | 方向 | 説明 |
|---------|-----------|-------------|
| `sync` | Source → Targets | Skill をすべての targets にプッシュ |
| `collect <target>` | Target → Source | target から source へ skill を収集 |
| `push` | Source → Remote | git にコミットしてプッシュ |
| `pull` | Remote → Source → Targets | git からプルし、その後 sync |

---

## Project Mode

カレントディレクトリに `.skillshare/config.yaml` が存在する場合、sync は project mode を自動検出します。

```bash
cd my-project/
skillshare sync          # 自動検出された project mode
skillshare sync -p       # 明示的な project mode
```

**Project sync** はデフォルトで merge mode（skill ごとのシンボリックリンク）になりますが、`skillshare target <name> --mode copy -p` によって各 target を copy または symlink mode に設定できます。project の skill target は source から再現できるため、バックアップされません。agent target は `.skillshare/backups/` にバックアップされます。

sync が手動で移動した宣言済み skill を引き継ぐときは、その skill の project 設定、ignore rule、既存の lock pin だけを更新します。古いインストール記録があるだけで移動がない場合、`config.yaml`、`.gitignore`、`skills.lock.json` は変更されません。source 内の他の remote installs も project の `skills:` リストには追加されません。

```
.skillshare/skills/                 .claude/skills/
├── my-skill/          ────────►    ├── my-skill/ → (symlink)
├── pdf/               ────────►    ├── pdf/      → (symlink)
└── ...                             └── local/    (preserved)
```

### デフォルトパスが移動した後のクリーンアップ {#project-path-cleanup}

Project の設定はパスではなく target 名を保存するため、target は組み込みのデフォルトパスに従います。ツールがそのデフォルトを変更すると — goose と openhands が `.agents/skills` を採用したときのように — skillshare が以前のディレクトリに書き込んだ Skill が残り、ツールは両方の場所を読み込んですべての Skill を二重に一覧表示してしまいます。

Project sync はそれらを削除します。明示的な `path:` を持たない各 target について、その target のランタイムがあわせてスキャンするディレクトリを調べ、そのうち設定済みのどの target も書き込まないディレクトリから、skillshare が作成したエントリを削除します。自分で作成したフォルダや、project の外を指すシンボリックリンクが変更されることはありません。別の target が読むフォルダを持つ target を `.skillshare/config.yaml` から削除したときも、同じクリーンアップが実行されます。たとえば `claude` を削除して `goose` を残すと、goose の sync が `.claude/skills` に skillshare が残したリンクを削除します。`target remove` はそれらのリンクをコピーに置き換えるため、このクリーンアップの対象にはなりません。代わりに、まだそれらを読む target を警告で示します。

```
  Cleaned 1 leftover skill from .goose/skills: 'goose' also reads that folder; its skills are in .agents/skills
```

target に明示的な `path:` を設定すると、その target はクリーンアップの対象外になります。また `--dry-run` は、何も変更せずに削除される対象をプレビューします。

---

## Sync

Skill を source からすべての targets にプッシュします。

```bash
skillshare sync              # skill をすべての targets に sync
skillshare sync agents       # agents のみを sync
skillshare sync --all        # skills + agents + extras + MCP + hooks を sync
skillshare sync --dry-run    # 変更をプレビュー
skillshare sync -n           # 短縮形
skillshare sync --force      # 管理対象のすべての skill を上書き
skillshare sync -f           # 短縮形
```

| フラグ | 短縮形 | 説明 |
|------|-------|-------------|
| `--all` | | skills の後に agents、extras、MCP + hooks も sync（plugins は `--plugins` を付けたときのみ） |
| `--dry-run` | `-n` | 書き込まずに変更をプレビュー |
| `--force` | `-f` | チェックサムに関わらず管理対象のすべてのエントリを上書き（copy mode）、または既存のディレクトリをシンボリックリンクに置き換え（merge mode）。[空の Source フォルダー](../targets/configuration.md#empty-source-folders)が Target に残したものも削除。Agent と extras には `sync agents --force`、`sync extras --force`、または `--all` が必要 |
| `--json` | | JSON として出力 |
| `--quiet` | `-q` | トークンの概要、予算の警告、未同期の agent のヒントを非表示にする |

### JSON 出力

グローバルモードでは、`config.yaml` 内の不明なキーに警告が表示されます。例えば `targets.claude.skills.excludes` は `targets.claude.skills.exclude` に修正してください。誤記したキーは無視され、除外したいスキルが同期時にコピーまたはリンクされることがあります。これらのキーは `--dry-run` でも最上位の `warnings` 配列に表示されます。

登録済みのプロジェクトフォルダーが見つからない場合、グローバルモードの `sync` と `sync --all` は `--dry-run` 時も含め、スキップした件数をトップレベルの `warnings` 配列に記録します。

```bash
skillshare sync --json
```

```json
{
  "targets": 3,
  "linked": 12,
  "local": 2,
  "updated": 0,
  "pruned": 1,
  "ignored_count": 2,
  "ignored_skills": ["_team/vendor/lib", "test-draft"],
  "dry_run": false,
  "duration": "0.234s",
  "warnings": ["source link _dev-skills not followed: target is missing; kept existing target entries, nothing pruned this run"],
  "details": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 8,
      "local": 2,
      "updated": 0,
      "pruned": 1
    },
    {
      "name": "cursor",
      "mode": "merge",
      "linked": 4,
      "local": 0,
      "updated": 0,
      "pruned": 0
    }
  ],
  "context_cost": {
    "groups": [
      {
        "targets": ["claude", "cursor"],
        "always_loaded_tokens": 12400,
        "on_demand_tokens": 58200
      }
    ]
  }
}
```

`ignored_count` と `ignored_skills` フィールドは、`.skillignore`（および存在する場合は `.skillignore.local`）によって除外された skill を示します。これらは discovery 時にフィルタリングされ、symlink mode の target にのみ到達します。その target の `context_cost` には引き続き含まれます。`.skillignore.local` が有効な場合、テキスト出力には `.local` の source ヒントが含まれます。パターンの構文については [.skillignore](/docs/reference/appendix/file-structure#skillignore-optional) を参照してください。

`warnings` は、第1階層の source リンクがたどられなかった場合（[`follow_source_links`](../targets/configuration.md#follow_source_links) を参照）と、`standard` または `prefixed` の target が sync する 2 つの skill が同じ名前の場合に表示されます。同じ名前の skill はフルパス名で sync され、警告にそれらが記載されます。リンク先が利用できなかったために target のエントリを保持した実行は、そこにその旨が記載されます。その場合、`pruned` は設計上 `0` になります。 sync の前に backup できなかった target も `backup failed for <target>` として、古い backup の整理に失敗した場合も `backup cleanup failed` としてここに記載されます。通常の sync は続行されますが、`--force` では backup できなかった target は変更されず、失敗として報告されます。`sync agents --json` も、これを最上位の `warnings` で報告します。

skills の source フォルダがないなど、どの target にも skills を sync する前に止まった実行では、最上位の `error` に理由が入ります。プロジェクトでは、そのフォルダがなくても `sync --all --json` は agents を sync し、`agents` に記載します。

各 `details` エントリには、その target 専用の `warnings` が付くことがあります。テキスト出力がその target の下に表示する行で、どの skill にも一致しない include フィルター、include フィルターが選んだ skill をすべて除外する exclude フィルター、prune できなかったエントリ、中のリンクをたどれないため copy mode が除外した skill、そのような skill が除外されたために残した古いコピー、[source フォルダーが空、または読み取れないため](../targets/configuration.md#empty-source-folders)残された skill などです。

`sync agents --json` はエージェント target ごとに 1 行を出力します。形は `details` のエントリと同じで、その target が失敗したときは `error` が入ります。agents source を読み取れないなど、どの target も sync する前に止まった実行では、最上位の `error` が入ります。`sync --all --json` は同じ行を `agents` として追加します。

```json
{
  "agents": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 0,
      "local": 0,
      "updated": 0,
      "pruned": 0,
      "warnings": ["claude: agents include filter \"tutr\" matches no agent in the source, so it adds nothing to this target"]
    }
  ],
  "duration": "1ms"
}
```

### 実行内容

```mermaid
flowchart TD
    TITLE["skillshare sync"]
    S1["1. Backup targets (in a project, agents only)"]
    S2["2. For each target"]
    MERGE["merge mode"]
    SYMLINK["symlink mode"]
    S3["3. Report results"]
    TITLE --> S1 --> S2
    COPY["copy mode"]
    S2 --> MERGE --> S3
    S2 --> COPY --> S3
    S2 --> SYMLINK --> S3
```

[project](./project.md) の [`git_exclude`](./project.md#git-exclude) がオンの場合、sync がそのフォルダーに配置したものは、その checkout の `.git/info/exclude` にも記載されます。dry run ではこのファイルに触れません。

### target が失敗した場合 {#when-a-target-fails}

sync はすべての target を実行し、1 つの target が失敗しても他の target は止まりません。target が失敗するのは、sync 中にエラーが起きたとき、またはその target 自身の設定が不正なとき（例：skills path がフォルダではなくファイル、`mode` が不明）です。設定が不正な target は、その実行では skills と agents の両方がスキップされます。失敗した target はそれぞれ報告され（テキスト出力では `✗ <target>  invalid config: …`、`--json` では該当する `details` エントリの `error`）、他の target の sync が終わった後にコマンドは非ゼロで終了します。

config 全体に関わる問題は、これまでどおりどの target も実行する前に sync を止めます：source フォルダが存在しない・不正、グローバルの `mode` や `target_naming` が不正、`git_root` が不正、extras が不正。

### 出力例

```text
$ skillshare sync
✓ Backup       claude, claude-work, cursor, gemini, opencode, universal → ~/.local/share/skillshare/backups/2026-09-28_12-52-50
✓ claude       43 linked · 1 pruned
✓ claude-work  43 linked · 1 pruned
✓ cursor       43 linked · 1 local · 1 pruned
✓ gemini       43 linked · 1 pruned
✓ opencode     43 linked · 1 pruned
✓ universal    43 linked · 1 pruned

✓ Synced 43 skills to 6 targets · 0.0s
  Context  ~1.2K tokens always loaded · ~18.5K on demand
```

自分で作成したフォルダーが skill の sync 先の名前をすでに使っている場合、sync はそのフォルダーを残し、skill はインストールしません。他のツールが置いたリンク（source の外を指し、マニフェストに記録がないもの）も同じ扱いです。該当するフォルダーがある target には、最初のいくつかの名前を示す 1 行（`kept local: a, b (sync --force replaces them)`）が出力され、`up to date` ではなく `local` として数えられます。`skillshare diff` ではこれらが `Local override` として表示されます。

---

## Collect

target から source へ skill を収集します。

```bash
skillshare collect claude           # Claude から収集
skillshare collect claude --dry-run # プレビュー
skillshare collect --all            # すべての targets から収集
```

**使うタイミング**: target（例: `~/.claude/skills/`）で直接 skill を作成/編集し、それを source に取り込みたい場合。

```mermaid
flowchart TD
    TITLE["skillshare collect claude"]
    S1["1. Find local skills in target"]
    S2["2. Copy to source"]
    S3["3. Replace with symlink"]
    TITLE --> S1 --> S2 --> S3
```

**収集後:**
```bash
skillshare collect claude
skillshare sync  # ← 他の targets に配布
```

---

## Pull

git remote からプルし、すべての targets に sync します。

```bash
skillshare pull              # git remote からプル
skillshare pull --dry-run    # プレビュー
```

**使うタイミング**: 別のマシンから変更をプッシュし、ここで sync したい場合。

```mermaid
flowchart TD
    TITLE["skillshare pull"]
    S1["1. git pull"]
    S2["2. skillshare sync"]
    TITLE --> S1 --> S2
```

---

## Push

source をコミットして git remote にプッシュします。

```bash
skillshare push                  # 自動生成されたメッセージ
skillshare push -m "Add pdf"     # カスタムメッセージ
```

```mermaid
flowchart TD
    TITLE["skillshare push -m 'Add pdf skill'"]
    S1["`cd source
git add → commit → push`"]
    TITLE --> S1
```

**コンフリクトの処理:**
- remote が進んでいる場合、`push` は失敗します → 先に `pull` を実行してください

---

## Dotfiles マネージャーとの互換性 {#dotfiles-manager-compatibility}

source または target ディレクトリをシンボリックリンクする dotfiles manager（GNU Stow、chezmoi、yadm、bare-git）を使用している場合、skillshare は透過的に処理します。

```
# Dotfiles manager creates:
~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/     # symlinked source
~/.claude/skills/            → ~/dotfiles/claude-skills/  # symlinked target
```

- **シンボリックリンクされた source** — すべてのコマンド（`sync`、`update`、`uninstall`、`list`、`diff`、`install`）は walk する前にシンボリックリンクを解決するため、skill は正しく検出されます。連鎖したシンボリックリンク（リンク → リンク → 実ディレクトリ）も動作します。
- **シンボリックリンクされた target** — `sync` は target のシンボリックリンクが skillshare によって作成された**ものではない**ことを検知し、それを保持します。Skill は解決されたディレクトリに sync されます。
- **Status/diff/collect** — `status`、`diff`、`collect` は、コンフリクトを報告する代わりに外部の target シンボリックリンクをたどります。
- **Backup/restore** — `backup` と `restore` は、外部 target シンボリックリンクのリンク先ディレクトリを使い、リンクはそのまま残します。`target remove` はリンクを残し、リンク先のディレクトリを整理します。

:::info sync の判定方法
target ディレクトリがシンボリックリンクである場合、sync はそれが skillshare の source ディレクトリを指しているかどうかを確認します。mode 変換時に削除されるのは skillshare 自身の symlink mode によって作成されたシンボリックリンクのみです — 外部のシンボリックリンク（dotfiles manager によるもの）は常に保持されます。
:::

---

## Sync モード

| Mode | 動作 | ユースケース |
|------|----------|----------|
| `merge` | 各 skill が個別にシンボリックリンクされる | **デフォルト。**ローカルの skill を保持します。 |
| `copy` | 各 skill が実体ファイルとしてコピーされる | 互換性優先のセットアップ、skill を project リポジトリに vendoring する場合、またはシンボリックリンクの挙動が信頼できない環境。 |
| `symlink` | ディレクトリ全体が 1 つのシンボリックリンクになる | どこでも完全なコピーにする場合。 |

target ごとの override が主要な調整手段であることに変わりありません。

```bash
skillshare target <name> --mode copy
skillshare sync
```

互換性のヒントは `sync` ではなく [`doctor`](./doctor.md) によって表示されます。そのサンプル target は次の優先順位で選ばれます:
`cursor` → `antigravity` → `copilot` → `opencode`。
これらの target がいずれも存在しない場合（またはすでに `copy` を実行している場合）、互換性のヒントは表示されません。

中立的な判断マトリックスについては [Sync Modes](/docs/understand/sync-modes) を参照してください。

### ターゲットごとの include/exclude フィルター {#per-target-includeexclude-filters}

merge および copy mode では、各 target は config 内で `include` / `exclude` パターンを定義できます。

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

- マッチングは flat target 名（例: `team__frontend__ui`）に対して行われます
- どの Skill にも一致しない `include` パターンは報告されます。そういう Target は何も同期せず、以前のパターンがリンクしていたものを削除してしまうためです。`target_naming: standard` や `prefixed` で Target ディレクトリが SKILL.md の名前に基づく場合でも、フィルターは flat 名を使います
- `include` が選んだすべての Skill を除外してしまう `exclude`（`include: [tdd]` と `exclude: ["t*"]` の組み合わせなど）も報告されます。その Target には Skill が一つも残らないためです。Agent のフィルターには両方の警告が適用されます
- `include` と、`*` だけでできた `exclude` パターン（`exclude: ["*"]` など）の組み合わせは、何も sync されないため無効な設定になる。`sync` はその Target をスキップしてエラーを報告し、`status` と `doctor` もそれを表示する。`target` と `project` コマンド、target list の TUI、ダッシュボードはこの設定を保存しない。`include` のない `exclude: ["*"]` は引き続き使える
- `include` が最初に適用され、その後 `exclude` が適用されます
- `diff`、`status`、`doctor`、および UI の drift 検出はすべてフィルター済みの期待セットを使用します
- symlink mode では、フィルターは無視されます
- copy mode では、フィルターは merge mode と同じように動作します
- `sync` は、除外されるようになった既存の source-linked または管理対象のエントリを削除します
- 同じフォルダを共有する target には同じフィルター、mode、target naming が必要です（両方が `symlink` モードの場合、フィルターと命名は影響しません）。そうでないと、各 sync が互いの結果を打ち消し合い、`sync` が警告を表示します（[`sync` が同じ変更を表示し続ける](/docs/troubleshooting/common-errors#sync-keeps-showing-the-same-changes) を参照）

詳細は [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters) を参照してください。

:::tip
これは 3 つあるフィルタリング層のうちの 1 つに過ぎません。`.skillignore`、SKILL.md の `targets`、target フィルターを網羅した完全なガイドは [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) を参照してください。
:::

### フィルター動作の例 {#filter-behavior-examples}

source に以下が含まれるとします。
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`
- `team__frontend__ui`

#### `include` のみ

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, core-*]
```

`sync` 後、codex は以下を受け取ります。
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`

target が厳選されたサブセットのみを受け取るべき場合に使用します。

#### `exclude` のみ

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: ["codex-*", "*-experimental"]
```

`sync` 後、claude は以下を受け取ります。
- `core-auth`
- `core-docs`
- `team__frontend__ui`

target が特定のグループを除いて「ほぼすべて」を受け取るべき場合に使用します。

#### `include` + `exclude`

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, codex-*]
    exclude: ["*-experimental"]
```

`sync` 後、cursor は以下を受け取ります。
- `core-auth`
- `core-docs`
- `codex-agent`

`codex-experimental` はまず include され、その後 exclude によって除去されます。

#### フィルター変更時に削除されるもの

フィルターが更新されて `sync` が実行されると:
- 除外されるようになった source-linked エントリ（シンボリックリンク/junction）は削除されます
- target にすでに存在するローカルの非シンボリックリンクフォルダは保持されます

### Merge Mode（デフォルト）

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Copy Mode

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

merge mode と copy mode はどちらも、管理対象の skill を追跡するために `.skillshare-manifest.json` を書き込みます。copy mode では、チェックサムによって差分 sync が可能です（変更のない skill はスキップされます）。`--force` はすべてを上書きします。

ソースからスキルが消えても、copy モードと merge モードでは、`--force` を指定しない限り、編集済みまたは検証できないスキルのコピーを保持します。

### Symlink Mode

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

### Mode の変更

```bash
skillshare target claude --mode merge
skillshare target claude --mode copy
skillshare target claude --mode symlink
skillshare sync  # 変更を適用
```

### 安全に関する警告

> **symlink mode では、target 経由で削除すると source が削除されます！**
> ```bash
> rm -rf ~/.claude/skills/my-skill  # ❌ SOURCE から削除される
> skillshare target remove claude   # ✅ 安全なリンク解除方法
> ```

---

## Backup

バックアップは `sync` と `target remove` の前に**自動的に**作成されます。

場所: `~/.local/share/skillshare/backups/<timestamp>/`

スナップショットは**ローカルの** target コンテンツのみをキャプチャします。merge mode のシンボリックリンクはスキップされます — それらは source を指しており、`sync` がそれらを再作成するためです — そのため、skill がどれだけ大きくてもスナップショットは小さいままです。保持ポリシーは、各 sync の後に自動的に適用されます。[What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up) と [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space) を参照してください。

バックアップに失敗した場合、通常の `sync` はローカルファイルを残すため、警告して続行します。`sync --force` はローカルファイルを置き換えるため、バックアップできなかった target は何も変更せずに失敗として報告し、ほかの target は同期します。

### 手動バックアップ

```bash
skillshare backup              # すべての targets をバックアップ
skillshare backup claude       # 特定の target をバックアップ
skillshare backup --list       # すべてのバックアップを一覧表示
skillshare backup --cleanup    # 古いスナップショットと放置された未完成ディレクトリを削除
skillshare backup --dry-run    # プレビュー
```

### 出力例

```
$ skillshare backup --list

Backups
─────────────────────────────────────────
  2026-01-20_15-30-00/
    claude/    5 skills, 2.1 MB
    cursor/    5 skills, 2.1 MB
  2026-01-19_10-00-00/
    claude/    4 skills, 1.8 MB
```

---

## Restore

バックアップから targets を復元します。

```bash
skillshare restore claude --force                             # 最新のバックアップ
skillshare restore claude --from 2026-01-19_10-00-00 --force  # 特定のバックアップ
skillshare restore claude --dry-run                           # プレビュー
```

`--force` はフォルダ全体を置き換えるため、バックアップ後に追加したファイルは削除されます。先に `--dry-run` を付けて実行し、確認してください。

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

---

## Agent の Sync {#agent-sync}

Agents は skills とは別に sync されます。agents のみを sync するには `sync agents` を、skills、agents、extras、MCP、hooks をまとめて含めるには `sync --all` を使用してください。

```bash
skillshare sync              # skills のみを sync（デフォルト）
skillshare sync agents       # agents のみを sync
skillshare sync --all        # skills + agents + extras + MCP + hooks を sync
```

`skillshare sync` が成功した後、追加や更新が必要な agent があれば `skillshare sync agents` の実行を案内します。複数のターゲットに同じ agent がない場合も 1 件と数えます。`--quiet`、`--json`、`--dry-run` または明示的な `sync skills` では案内を表示しません。

Agent sync は 3 つすべての mode（merge、copy、symlink）をサポートし、target に設定された mode に一致します。Developer Mode がオフの Windows では、merge mode は agent ファイルをリンクする代わりにコピーし、`! <target>: agents file links need Windows Developer Mode; copying instead` と表示します。[Windows のトラブルシューティング](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead) を参照してください。`agents` パス定義を持つ target のみが agent sync を受け取ります。全リストは [Agents — Supported Targets](/docs/understand/agents#supported-targets) を参照してください。

Orphan のクリーンアップ、`.agentignore` フィルタリング、target ごとの include/exclude フィルターはすべて skills と同じように動作します。

自分のファイル、または別の場所のファイルへの有効なリンクが agent と同じ名前ですでにある場合、sync は merge と copy の両 mode でそれを保持し、`! <target>: kept local agents: reviewer.md (sync agents --force replaces them)` と表示します。`diff agents` では `Local override` として表示されます。同じ名前のフォルダーに中身がある場合は `--force` でも残るため、先に移動してください。[extension](/docs/understand/agents#extensions) を設定した target では、出力と同じ名前のものが上書きされます。

---

## Plugin の Sync

`sync plugins [name]` は [`plugin sync`](./plugin.md) のエイリアスです。Plugins は
`sync --all` から**除外され**（`--plugins` を付けた場合を除く）、skill sync mode の代わりにネイティブなインストール操作を使用します。

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

`plugin enable` と `plugin disable` は target の選択のみを保存します。次の plugin
sync は選択されたバインディングをインストールし、選択解除されたものを定義を保持したまま
uninstall します。管理対象外の plugins は影響を受けません。Plugin sync は `--target`、
`--dry-run`、`--json`、`--no-tui`、`--revision`、mode フラグを受け付けます。`--force` と
`--quiet` は適用されず、`sync plugins` 自体は `--all` を受け付けません（`sync --all --plugins` を使ってください）。ネイティブクライアントの要件、
project スコープ、部分的な失敗からの復旧については [plugin](./plugin.md) を参照してください。

`plugin sync` は、この環境に CLI がインストールされていない Agent をスキップし、Agent ごとに `skipped: <agent> (not installed here)` を 1 行表示します。`--json` では `skippedTargets` に一覧されます。`--target` で指定した場合は引き続き失敗します。インストール済みでも失敗する CLI は、引き続き sync をブロックします。

Plugin を `--all` に含めるには `--plugins` を付けます（`skillshare sync --all --plugins`）。Skills、agents、extras、MCP、hooks はファイルを書くだけですが、plugin sync は各 Agent のネイティブインストーラーを実行するため、ネットワークを使い、source スナップショットの準備に時間がかかり、失敗の要因も増えます。そのため opt-in です。plugin sync は他のすべての後に最後のステップとして実行され、`sync plugins`（`--target` なし）と同じ動作で、plugin TUI は開きません。`--force` と `--quiet` はこのステップには適用されません。plugin が失敗するとコマンドは 0 以外で終了し、extras を含め、前のいずれかのステップが失敗した場合は plugin ステップは実行されません。`--json` では結果が `plugins` に追加されます。`--all` なしの `--plugins` はエラーです。

## Extras の Sync {#sync-extras}

非 skill リソース（rules、commands、prompts など）を任意のディレクトリに sync します。Extras は skills とは別に設定され、独自の source ディレクトリを持ちます。

```bash
skillshare sync extras            # 設定済みのすべての extras を sync
skillshare sync extras --dry-run  # 変更をプレビュー
skillshare sync extras --force    # コンフリクトするファイルを上書き
skillshare sync --all             # skills + agents + extras + MCP + hooks を sync
```

| フラグ | 短縮形 | 説明 |
|------|-------|-------------|
| `--dry-run` | `-n` | 書き込まずに変更をプレビュー |
| `--force` | `-f` | target 上のコンフリクトするファイルを上書き。置き換えたファイルは[ファイル履歴](/docs/reference/commands/backup#file-history)に残ります |

extras sync にエラーがある場合、`--json` はゼロ以外の終了コードを返します。`sync --all` も、`--json` の有無にかかわらず、extras の target が失敗するとゼロ以外の終了コードで終了します。ソースディレクトリが存在しない extra は作成されず、ヒントを表示してスキップされます。単一ファイルの Extras では、`--dry-run` が置き換え前にバックアップされる編集内容も示します。

:::info 両方の mode をサポート
`sync extras` は global mode と project mode の両方で動作します。skills、agents、extras、MCP、hooks をまとめて sync するには `sync --all` を、extras のみを sync するには `sync extras` を使用してください。project mode では、extras の source は `.skillshare/extras/<name>/` です。global mode では、[`projects:`](/docs/reference/targets/configuration#projects) エントリー内で宣言された extras も sync され、名前は `<project>@<extra>` になります。
:::

### 設定

config（global の場合は `~/.config/skillshare/config.yaml`、project の場合は `.skillshare/config.yaml`）に `extras` セクションを追加します。

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: commands
    targets:
      - path: ~/.claude/commands
```

各 extra は以下を持ちます:
- **`name`** — config ディレクトリ内の `extras/` 配下のディレクトリ名
- **`targets`** — オプションの `mode` を持つ target パスのリスト

Source ファイルは `extras/` サブディレクトリ配下に置かれます。

```
~/.config/skillshare/
├── config.yaml
├── skills/              ← skill source
└── extras/              ← extras source root
    ├── rules/           ← extras: rules
    │   ├── coding.md
    │   └── testing.md
    └── commands/        ← extras: commands
        └── deploy.md
```

### Sync モード

| Mode | 動作 |
|------|------|
| `merge` | source から target へのファイルごとのシンボリックリンク**（デフォルト）** |
| `copy` | ファイルごとのコピー |
| `symlink` | source ディレクトリ全体が target パスにシンボリックリンクされる |

merge mode では、壊れたシンボリックリンクと extra の source を指すシンボリックリンクのみが削除されます — ユーザー作成のローカルファイルと、別の場所を指す有効なリンクは保持されます。sync が削除する前に、`--dry-run` はそれらのリンクの数を、`skillshare diff` とダッシュボードの Sync ページはその名前を表示します。

フォルダーの extra では、merge mode と copy mode のとき、sync 対象と同じ名前にある自分のファイルや、別の場所を指すリンクも保持されます。sync はそれをスキップとして数え、`--force` を付けると置き換えます。壊れたリンクと extra の source を指すリンクは、`--force` なしで置き換えられます。source のファイル自体がリンクで、自分のリンクが同じファイルを指す場合、merge mode ではそのリンクを残し、copy mode ではコピーに置き換えます。同じフォルダーを使う 2 つの extras に同じ名前のファイルがある場合は、すでにあるほうが残り、もう一方はスキップされます。両方を sync するには、片方を別のフォルダーにしてください。

Developer Mode がオフの Windows では、merge mode（および symlink mode の[単一ファイルの Extras](./extras.md#single-file-extras)）は代わりにファイルをコピーし、target を `(copy)` と報告して、その下に `file links need Windows Developer Mode; copying instead` と表示します。これらのコピーはリンクと同じように更新・削除され、ファイルのリンクが使えるようになるとリンクに置き換えられます。

内容が同じローカルファイルは `local preserved` と表示され、`sync extras` はそれらに `--force` を提案しません。管理対象のリンクにはならず、ローカルファイルのままです。

### 実行内容

```mermaid
flowchart TD
    CMD["skillshare sync extras"]
    WALK["1. Discover files in source"]
    EACH["2. For each target"]
    SYNC["Sync files (symlink/copy)"]
    PRUNE["3. Prune orphans"]
    CMD --> WALK --> EACH --> SYNC --> PRUNE
```

1. source ディレクトリ（`~/.config/skillshare/extras/<name>/`）を walk する
2. 各 target について、設定された mode に従ってシンボリックリンクまたはコピーを作成する
3. source に存在しなくなった target 内の orphan ファイルを削除する（[source フォルダーが空](../targets/configuration.md#empty-source-folders)の場合を除く）

### 出力例

```
$ skillshare sync extras

Extras
✓ rules     ~/.claude/rules  2 files linked
✓ rules     ~/shared/rules  2 files copied
✓ commands  ~/.claude/commands  1 files linked

✓ Synced 2 extras to 3 folders · 0.0s
```

---

## コンテキストコスト {#context-cost}

sync 後、skillshare はトークンコストのサマリーを表示します。

```
✓ Synced 47 skills to 4 targets · 0.3s
  Context  ~12.4K tokens always loaded · ~58.2K on demand
```

- **Always-loaded**: frontmatter の name + description（すべてのリクエストで読み込まれる）
- **On-demand**: skill の本文（トリガーされたときに読み込まれる）

トークン数が同じ targets は 1 行にまとめられます。

### 予算の警告

config で警告のしきい値を設定します。

```yaml
context_budget:
  warn_always_loaded_tokens: 10000   # デフォルト; 0 = 無効
  warn_on_demand_tokens: 100000      # デフォルト; 0 = 無効
  warn_mcp_tool_tokens: 30000        # デフォルト; 0 = 無効
```

しきい値を超えると、予算ごとに警告が 1 件表示されます。超えた target を一覧にし、同じトークン数の target は 1 行にまとめ、それらの中で最も大きい skill を 3 件挙げます。

```
! Always-loaded context is over budget (10,000 tokens) on 3 targets
   claude                              ~50,123 tokens
   cursor, windsurf                    ~12,400 tokens
   Largest: my-big-skill ~8,200, another-verbose-skill ~6,400, chatgpt-system-prompt ~5,100
   Not used in 30 days: 96 skills, ~6,104 tokens
   Run `skillshare analyze` for details.
```

`Not used in 30 days` の行は、[`skillshare analyze`](/docs/reference/commands/analyze#skill-usage) が各 skill のロード回数を数えた後、Claude Code、Codex、Pi、OMP の target と、それらが読む `universal` などの target に表示されます。`sync` はその回数を再利用し、自分ではセッションログを読み取りません。そのため、この行の新しさは、最後に `analyze` を実行したとき、または Context ページを開いたときのものになります。それが 7 日より前の場合、この行は表示されません。

### Skill 一覧の上限 {#skill-listing-limits}

Claude Code、Codex、Copilot、Qwen Code、Antigravity は、skill の名前と説明を各 Agent 独自の上限までしかモデルに示さず、残りは知らせずに隠します。`sync` はこれらの target それぞれを、その Agent が適用する上限と Agent 自身の単位で比較します。単位は Claude Code、Copilot、Qwen Code では文字数、それ以外では推定トークン数です。コンテキストウィンドウに対する割合で指定された上限は、その Agent の現在のモデルが持つウィンドウで比較されます。Claude Code では 1M で、その 1% は 30,000 文字です。200K のセッション（古いモデル、または `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`）では 6,000 文字しかないため、`sync` の警告なしに Claude Code が説明を隠すことがあります。Codex の 2% は 5,440 トークンとして比較されます。これは現在のモデルで最小の 272K ウィンドウに対する割合です。Claude Code 自身の skill がその文字数のうち約 7,000 文字を使い、skillshare は自身が同期する skill だけを数えるため、上限をいくらか下回っていても Claude Code が説明を短縮することがあります。copilot target の上限は、同じフォルダーを読む VS Code が適用するものです。警告はそのことと、Copilot CLI には文書化された上限がないことを示します。universal target は Codex が自分のフォルダーとして読む `~/.agents/skills` に書き込むため、Codex の上限と比較されます。codex target が同じフォルダーに書き込む場合、比較は 1 回だけです。Antigravity は上限を MCP ツール、サブエージェント、ワークフローと共有するため、比較には最後の [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens) がその target について数えた MCP ツール定義を加え、まだライブチェックで数えられていないサーバーを示します。サブエージェントとワークフローは数えません。Claude Code と VS Code は `disable-model-invocation: true` の skill を一覧に載せないため、そうした skill は claude と copilot の target では数えません。Claude Code の skill ごとの上限 1,536 文字は `description` と `when_to_use` を合わせたもので、`skillListingMaxDescChars` で変更できます。skillshare は `description` だけをデフォルトの上限で数えます。Agent の skill ごとの上限より長い説明は、その上限までしか数えられません:

```
! Skill listing is over the Agent's limit on 1 target
   claude       40,000 characters, limit 30,000 characters (1% of a 1M window)
                lists every skill by name, but shortens or drops descriptions to fit
   Skills from other sources, such as plugins, count toward the same limit.
   Raise it with skills.listing_budget on the global target claude; a global sync writes it to the Agent.
```

この警告は `warn_always_loaded_tokens` の警告に加えて表示され、`warn_always_loaded_tokens` はどの Agent でも同じままです。上限は、target の [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) が適用される場合はその値、なければ Agent 自身の設定にすでにある値、それもなければドキュメントに記載されたデフォルトです。このうち警告に名前が示されるのは前の 2 つです。グローバル target の `listing_budget` は、`sync` が書き込めるときに適用されます。値が無効な場合、キーに skillshare の外で設定された値がある場合、または codex と universal のように 2 つの target が同じキーに異なる値を設定した場合は、Agent が自身の値を保ち、比較にはその値を使います。グローバル target の上限が Agent の設定にすでにある値の場合、`sync` はその値を変更しないため、警告は `listing_budget` ではなくその設定で上げるよう示します。グローバルな `sync` は、Agent 自身の設定がある場合、そこに `listing_budget` を書き込みます:

```
✓ Set skillListingBudgetFraction in /home/me/.claude/settings.json = 0.02 (claude)
```

`sync` は書き込んだ後に比較するため、警告には Agent がそれ以降読む値が使われます。`--dry-run` は `Would set` と表示し、何も書き込まず、書き込んだ場合に残る値と比較します。skillshare の外で設定または変更された値は決して上書きされません。`sync` は `Skill listing limit not written` と警告し、どこで変更できるかを示し、Agent が引き続き適用するその値と比較します。読み取りまたは書き込みできないキーがあると実行は失敗し、各書き込みは operations ログに `sync listing` として記録されます。各書き込みの前に、`sync` は置き換える値を state ディレクトリの `listing/backups/` に保存し、書き込みが記録されるまで `listing/pending.json` ジャーナルを残すため、中断された書き込みは次の `sync` が完了させます。これらのキーの書き込み中に別の `sync` を始めると、エラーで停止します。`sync` の実行中にキーが変更された場合、その値はそのまま残され、実行は失敗するため、もう一度 `sync` を実行できます。`--quiet` は比較を隠しますが、書き込みとその警告は隠しません。プロジェクトの sync は比較のみを行います。ダッシュボードの Sync も同じキーを書き込み、`listing_settings` として返します。書き込みが失敗した場合、500 レスポンスにも、その実行で同期された内容が `listing_error` とともに含まれます。

### MCP ツール定義

`skillshare sync mcp` と `skillshare sync --all` は、MCP のステップの後に（ファイルが変わらなかった場合も）、各 MCP Target のツール定義のコストも表示し、Target（または `mcp.projects` ルート）が `warn_mcp_tool_tokens` を超えると警告します。数は [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens) から取得するため、ライブチェックがサーバーを一度も数えていない間は何も表示されません。まだ数えていないサーバーは名前が表示され、0 として数えられることはありません:

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K
! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
```

### Quiet モード

トークンサマリーと budget 警告を抑制するには `--quiet` または `-q` を使用します。

```bash
skillshare sync --quiet
```

JSON 出力（`--json`）には、`--quiet` に関わらず常に `context_cost` が含まれます。直近の `analyze` がその target の skill 使用回数を数えている場合、always-loaded の警告には `unused`（`days`、`unused_skills`、`unused_tokens`）も含まれます。`context_cost.skill_listing` には、Agent の一覧上限を超えた target が含まれます（`target`、`agent`、`unit`、`listing`、`limit`、`limit_source`（`default`、`listing_budget` または `agent setting`）、ウィンドウに対する割合の場合は `fraction` と `window`、`shared` と `pool_tokens`（`listing` に含まれる MCP ツール定義）と `pool_uncounted`（まだ数えられていない MCP サーバー）、`reader` と `others`（その上限を適用するプログラムと、同じフォルダーを読む他のプログラムでの一覧の扱い）、`overflow`、`setting`、フォルダーを複数の Agent が共有するときに `target` が属する解析対象を示す `group`、同じ Agent の設定で同じフォルダーに書き込み、この 1 回の比較が代表する他のターゲットを示す `also`、上限を決める `skills.listing_budget` を持つグローバルターゲットを示す `budget_target`。`budget_target` は通常そのターゲット自身（独自の `config_dir` を持つアカウントターゲットを含む）で、プロジェクトのターゲットでは Agent のグローバルターゲットです。Agent に skillshare が書き込む設定がないとき、比較だけを変えるプロジェクトのターゲット自身の `skills.listing_budget` が上限を決めるとき、ターゲットの budget を `sync` が拒否するか書き込めないため適用されないとき、およびグローバルターゲットの上限が Agent の設定にすでにある値のときは含まれません）。`context_cost.listing_settings` には `sync` が Agent のネイティブキーに対して行ったこと（`changes` とその `targets`、`file`、`key`、`action`（`add`、`update`、`remove`、`unchanged` または `conflict`）、`value`、`current`、`message`）が、`context_cost.listing_settings_error` にはキーを読み取りまたは書き込みできなかった理由が含まれます。

---

## 関連項目

- [status](/docs/reference/commands/status) — sync の状態を表示
- [diff](/docs/reference/commands/diff) — 差分を表示
- [Targets](/docs/reference/targets) — targets を管理
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — コンピューター間で sync
- [install](/docs/reference/commands/install) — Skill をインストール
- [Configuration](/docs/reference/targets/configuration#extras) — Extras 設定リファレンス

`skillshare sync hooks` は hooks だけを同期します。[hooks](./hooks.md) を参照してください。
