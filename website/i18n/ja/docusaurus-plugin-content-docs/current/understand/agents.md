---
sidebar_position: 6
---

# Agents

Skill と並んで管理される単一ファイルの `.md` リソース — 同じ sync、audit、ライフサイクルを持ちますが、形は異なります。

:::tip これが重要になるのはどんなとき？
一部の AI CLI（Claude Code、Cursor、OpenCode、Augment、Copilot CLI、Droid、Junie、Muse Code、拡張機能経由の Pi）は **skills**（`SKILL.md` を含むディレクトリ）と **agents**（単一の `.md` ファイル）を区別しています。あなたの Target がこの agents をサポートしていれば、skillshare は単一の Source から両方を管理できます。
:::

## Skills と Agents

| | Skill | Agent |
|---|---|---|
| **形** | `SKILL.md` と任意のファイルを含むディレクトリ | 単一の `.md` ファイル |
| **名前解決** | `SKILL.md` frontmatter の `name` フィールド | ファイル名（例：`tutor.md` = "tutor"）、任意で frontmatter の `name` による上書き |
| **Source ディレクトリ** | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/`（`sources.agents` でカスタマイズ可能） |
| **Project の Source** | `.skillshare/skills/` | `.skillshare/agents/` |
| **無視ファイル** | `.skillignore` | `.agentignore` |
| **Sync 単位** | ディレクトリの symlink（merge）、ディレクトリ全体の symlink（symlink）、ディレクトリのコピー（copy） | ファイルの symlink（merge）、ディレクトリ全体の symlink（symlink）、ファイルのコピー（copy） |
| **ネスト対応** | `path/to/skill` は `path__to__skill` にフラット化 | `dir/file.md` は `dir__file.md` にフラット化 |
| **Tracking** | 対応 | 対応 |
| **Audit** | 対応 | 対応 |
| **Collect** | 対応 | 対応 |

---

## ディレクトリ構造

### Global

```
~/.config/skillshare/
├── skills/              # Skill source (directories)
│   ├── my-skill/
│   │   └── SKILL.md
│   └── .skillignore
├── agents/              # Agent source (files)
│   ├── tutor.md
│   ├── reviewer.md
│   └── .agentignore
└── config.yaml
```

### Project

```
.skillshare/
├── skills/
│   └── api-conventions/
│       └── SKILL.md
├── agents/
│   ├── onboarding.md
│   └── .agentignore
└── config.yaml
```

### カスタム Source ディレクトリ

Global モードでは、agent の Source はデフォルトで `~/.config/skillshare/agents/` になります。カスタムの場所を使うには、`config.yaml` に `sources.agents` を設定します。

```yaml
sources:
  agents: ~/my-agents
```

グローバルモードでは、`sources` が旧キーより優先される場合に `skillshare doctor` が警告します。`sources` の値を更新し、不要な旧キーを削除してください。 (`sources.agents` → `agents_source`)

プロジェクトの既定値は `.skillshare/agents/` です。`.skillshare/config.yaml` の `sources.agents` で変更できます。

詳細は [Configuration — sources.agents](/docs/reference/targets/configuration#agents-source) を参照してください。

---

## Agent ファイルフォーマット {#agent-file-format}

Agent は通常の `.md` ファイルです。Frontmatter は任意です。

```markdown
---
name: math-tutor
description: Helps with math problems step by step
targets: [claude, cursor]   # optional — only sync to these targets
---

# Math Tutor

You are a patient math tutor. Walk through problems step by step.
```

**Agent ごとの targets：** 任意の `targets` に名前またはリストを指定すると、その agent は列挙された Target のみに同期されます（`claude-code` のようなエイリアスも `claude` にマッチします）。ツール名は、`claude-work` のように `--agent` で追加したそのツールのアカウントにもマッチします。特定のアカウントに限定するには、そのアカウントの target 名を指定してください。それ以外の Target は、Sync するモード（project または global）で、列挙された Target とデフォルトの agents フォルダが同じ場合にのみマッチします。skills フォルダが同じだけではマッチしません。省略するとすべての場所に同期されます。それ以外の frontmatter フィールドはそのまま渡されます — Target が [extension](#extensions) を使用しない限り、skillshare はツール間で変換を行わないため、あるハーネス向けに書かれた agent が別のハーネスでは理解されないことがあります。同じ agent のハーネスごとのバリアントを並存させるには `targets` を使ってください（例：`targets: claude` を指定した `reviewer.md` と `targets: [opencode]` を指定した `reviewer-opencode.md`）。

**命名ルール：**
- ファイル名が agent 名を決定します：`tutor.md` = "tutor"
- YAML frontmatter の任意の `name` フィールドはファイル名を上書きします
- ファイル名は文字または数字で始まる必要があり、使用できる文字は `a-z`、`A-Z`、`0-9`、`_`、`-`、`.` のみです
- 名前の最大長：128 文字

**慣例的な除外対象** — 以下のファイル名は discovery 時に常にスキップされます。
`README.md`、`CHANGELOG.md`、`LICENSE.md`、`HISTORY.md`、`SECURITY.md`、`SKILL.md`

---

## サポートされる Target {#supported-targets}

`agents` パス定義を持つ Target のみが agent の同期を受け取ります。現在は以下の通りです。

| Target | Global の agents パス | Project の agents パス |
|--------|-------------------|---------------------|
| `claude` | `~/.claude/agents` | `.claude/agents` |
| `cursor` | `~/.cursor/agents` | `.cursor/agents` |
| `opencode` | `~/.config/opencode/agents` | `.opencode/agents` |
| `augment` | `~/.augment/agents` | `.augment/agents` |
| `copilot` | `~/.copilot/agents` | `.github/agents` |
| `droid` | `~/.factory/droids` | `.factory/droids` |
| `junie` | `~/.junie/agents` | `.junie/agents` |
| `muse` | `~/.config/muse/agents` | `.agents/agents` |
| `pi` | — | `.pi/agents` |

`XDG_CONFIG_HOME`、または `OPENCODE_CONFIG_DIR` などツール独自のフォルダ変数を設定すると、OpenCode など上記の一部の `~/.config` パスは移動します。[`~/.config` 配下の Target](../reference/targets/supported-targets.md#targets-under-config) を参照してください。

Pi が agent ファイルを読み込むには [pi-subagents](https://github.com/nicobailon/pi-subagents/blob/f8248a7d0851df3dec8313764bd0be89d261003d/docs/agents.md#L19-L34) などの拡張機能が必要です。Skillshare は拡張機能の有無にかかわらずファイルを同期します。この拡張機能は、信頼されていないプロジェクトの agent を読み込みません。

`agents` のエントリを持たない Target（大多数）は skill のみを受け取ります。

---

## Sync の挙動

Agent の sync は、skill と同じく 3 つのモードすべてに対応しています。

| モード | 挙動 |
|------|------|
| **merge**（デフォルト） | ファイル単位の symlink。Target 内の自分の agent ファイルと、別の場所のファイルへのリンクは保持されます。Developer Mode がオフの Windows では agents が代わりにコピーされ、リンクと同じように更新・削除されます（[詳細](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)）。 |
| **symlink** | agents ディレクトリ全体を symlink します。 |
| **copy** | Agent ファイルを実ファイルとしてコピーします。Target 内の自分の agent ファイルと、別の場所のファイルへのリンクは保持されます。 |

自分のファイル、または agents source の外を指すリンクが agent と同じ名前ですでにある場合、sync はそれを保持し、`kept local agents` として報告します。`skillshare sync agents --force` で置き換えられます。同じ名前のフォルダーに中身がある場合は `--force` でも残るため、先に移動してください。symlink mode では、別の agents フォルダーへのリンクも同じように保持され、`kept the agents folder as it is` として報告されます。リンク先のファイルがなくなったリンクは置き換えられます。`sources.agents` の変更などで agents source が新しいフォルダーに移り、古いフォルダーが残っている場合、古いフォルダーへのリンクも自分のものとして扱われるため、`sync agents --force` を一度実行してください。[Extension](/docs/understand/agents#extensions) は異なり、agent を変換すると、出力と同じ名前のものを上書きします。

```bash
# Sync skills, agents, extras, MCP, and hooks
skillshare sync --all

# Sync agents only
skillshare sync agents
```

孤立ファイルの掃除も同様に動作します — Source が存在しなくなった壊れた symlink やコピーされたファイルは自動的に削除されます（[Source フォルダーが空](/docs/reference/targets/configuration#empty-source-folders)の場合を除く）。

### extension を使った Agent の変換 {#extensions}

ツールによって agent の frontmatter の扱いは異なり、なかには Markdown をまったく読み込まないものもあります。Target の `agents` ブロックに `extension` を設定すると、sync 時に各 agent が変換スクリプトを通されます。

```yaml
targets:
  opencode:
    agents:
      extension: opencode-agents   # implies mode: copy
  codex:
    skills:
      path: ~/.codex/skills
    agents:
      path: ~/.codex/agents
      extension: codex-agents      # tutor.md → tutor.toml
```

- `extension` は `copy` モードを暗黙的に指定します。`extension` と併せて `mode: merge` または `mode: symlink` を設定するとエラーになります。
- Extension は extras で使われるものと同じです。裸の名前は `~/.config/skillshare/extensions/`（Project モードでは `.skillshare/extensions/`）配下で解決され、パスはそのまま使われます。スクリプトの契約については [Extension transforms](/docs/reference/commands/extras#extension-transforms) を参照してください。
- extension がファイル拡張子を変更する場合、孤立ファイルの掃除は新しい名前に追従します。そのため、Target が `tutor.toml` を取得すると、残っていた `tutor.md` のコピーは削除されます。
- 失敗した agent は報告され、書き込まれません。他の agent は引き続き sync されます。`.skillshare-manifest.json` に記録された以前の変換結果と、merge mode で作られた agents source へのリンクは削除されます。自分で作成または編集したファイルや、記録を残さないバージョンの変換結果など、それ以外のファイルは残ります。

Web ダッシュボードでは、Target の **Agents** タブからこれを設定します。

Agent の `tools` が文字列またはリストの場合（例: `tools: Read, Grep`）、OpenCode が起動しないことがあります。拡張機能が未設定のとき、merge と copy は警告を表示し、その Agent の OpenCode への同期をスキップします。`tools` がマッピングの場合や指定がない場合は同期されます。symlink モードはフォルダーを変更しません。既存のリンクに互換性のないファイルが含まれる場合は、merge または copy に切り替えて再同期してください。

**`opencode-agents`** は Claude 形式の Agent を [OpenCode](https://opencode.ai/docs/agents/) 向けに変換します。OpenCode のドキュメントに記載されたフィールド（`description`、`mode`、`model`、`temperature`、`top_p`、`steps`、`permission`、`hidden`、`color`、`prompt`）だけを残し、`mode` がなければ `mode: subagent` を追加します。`provider/model-id` 形式でない `model` と、Claude の `blue` のように OpenCode が受け付けない `color` は削除されます。OpenCode v2 ではテーマカラー名は無視されるため、引用符で囲んだ 6 桁の 16 進数値を使ってください。OpenCode v1 が受け付けるのは、引用符で囲んだ 6 桁の 16 進数値（`"#FF5733"`）かテーマカラー（`primary`、`secondary`、`accent`、`success`、`warning`、`error`、`info`）です。`description` がない場合は失敗します。Claude の `tools:`、`disallowedTools:`、`permissionMode:` のいずれかを設定した Agent は推測で変換せずに失敗します。`permission:` と `targets: [opencode]` を使った OpenCode 用のバリアントを別に用意してください。

---

## Collect の挙動

Agent の collect は skill の collect と同じ CLI 契約を使いますが、`.md` の agent ファイルを対象に動作します。

```bash
# Global
skillshare collect agents claude
skillshare collect agents --all
skillshare collect agents claude --dry-run
skillshare collect agents claude --json

# Project
skillshare collect -p agents claude
skillshare collect -p agents --all
skillshare collect -p agents --json
```

ルール：

- 既存の Source agent はデフォルトでスキップされます
- 既存の Source agent を上書きするには `--force` を使用します
- `--json` は確認プロンプトをスキップします。既存の Source agent を上書きするには引き続き `--force` が必要です
- `.agentignore` または `.agentignore.local` で[無効化](#agentignore)されている agent は、`--force` を付けても collect されません
- agent [extension](#extensions) を持つ Target には変換済みのファイルが格納されているため、collect の対象には決してなりません。`--all` はそれらをスキップし、個別に指定するとエラーになります

---

## `.agentignore`

`.skillignore` と全く同じように動作します — gitignore 形式のパターンで sync から agent を除外します。`list` とダッシュボードでは、無視された agent も無効として表示されます。`archive/` のような無視されたフォルダ内のすべての agent も含みます。

| スコープ | パス |
|-------|------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

例：

```gitignore
# Disable draft agents
draft-*
# Disable a specific agent
experimental-reviewer.md
```

エントリを管理するには `--kind agent` 付きで `enable`/`disable` を使用します。

```bash
skillshare disable --kind agent draft-reviewer
skillshare enable --kind agent draft-reviewer
```

---

## リポジトリからの Agent のインストール

リポジトリをインストールする際、skillshare は agent を自動検出します。

1. リポジトリ内の `agents/` という慣例ディレクトリを探します — その中の `.md` ファイル（慣例的な除外対象を除く）が agent の候補になります
2. リポジトリに `skills/` と `agents/` の両方がある場合、両方がインストールされます
3. リポジトリに `agents/` のみがある場合（`SKILL.md` のマーカーがない場合）、agent がインストールされます
4. リポジトリに `skills/` も `agents/` ディレクトリもなく、ルートに直接 `.md` ファイルがある場合 — agent として扱われます（純粋な agent リポジトリ）

### 明示的なフラグ

```bash
# Install only agents from a repo
skillshare install github.com/user/repo --kind agent

# Install specific agents by name (-a shorthand)
skillshare install github.com/user/repo -a tutor,reviewer

# 同じフラグでローカルフォルダからも選べる
skillshare install ./my-pack -a tutor

# Install specific skills by name (unchanged)
skillshare install github.com/user/repo -s my-skill
```

---

## CLI コマンド

agent に範囲を絞るには、ほとんどのコマンドで `agents` 位置引数を、`install`、`enable`、`disable` では `--kind agent` を使います。

| コマンド | 例 | 動作内容 |
|---------|---------|--------------|
| `list agents` | `skillshare list agents` | Source 内の agent を一覧表示 |
| `check agents` | `skillshare check agents` | agent の整合性と更新状態をチェック |
| `audit agents` | `skillshare audit agents` | agent のセキュリティスキャン |
| `sync agents` | `skillshare sync agents` | agent のみを Target に同期 |
| `collect agents` | `skillshare collect agents claude` | ローカルの Target agent を Source に回収 |
| `update agents` | `skillshare update agents --all` | tracked な agent リポジトリとメタデータ管理下の agent を更新 |
| `enable --kind agent` | `skillshare enable --kind agent tutor` | 無効化された agent を再度有効化 |
| `disable --kind agent` | `skillshare disable --kind agent tutor` | `.agentignore` 経由で agent を無効化 |
| `install --kind agent` | `skillshare install repo --kind agent` | リポジトリから agent のみをインストール |
| `install -a` | `skillshare install repo -a tutor` | 名前で特定の agent をインストール |

kind フィルタを指定しない場合、位置引数で種類を取るコマンド（`list`、`check`、`audit`、`sync`、`collect`、`update`）はデフォルトで **skill のみ** を対象にします — skill と agent の両方を対象にするには `list`、`check`、`trash`、`backup` に `--all` を渡し、skill、agent、extras、MCP、hooks をまとめて同期するには `sync --all` を使います（plugin を含めるには `--plugins` も必要です）。一方、`install` は skill と agent の両方を自動検出し、`enable` / `disable` は `--kind` を省略すると両方に一致します。

---

## データフロー

```mermaid
flowchart TD
    SRC["Agent Source<br/>~/.config/skillshare/agents/"]
    DISC["AgentKind.Discover()<br/>Scan .md files, apply .agentignore"]
    SYNC["SyncAgents()<br/>merge / symlink / copy"]
    TGT_CLAUDE["~/.claude/agents/"]
    TGT_CURSOR["~/.cursor/agents/"]
    TGT_OC["~/.config/opencode/agents/"]
    PRUNE["PruneOrphanAgentLinks()<br/>Remove stale symlinks"]

    SRC --> DISC
    DISC --> SYNC
    SYNC --> TGT_CLAUDE
    SYNC --> TGT_CURSOR
    SYNC --> TGT_OC
    SYNC --> PRUNE
```

---

## Project モード

Agent は skill と同じ方法で Project モードで動作します。

```bash
# Initialize project (.skillshare/agents/ is created with the first agent)
skillshare init -p

# Install agents into project
skillshare install github.com/user/repo --kind agent -p

# Update project agents in place
skillshare update agents --all -p

# Sync project agents
skillshare sync agents -p
```

Project の agent Source：`.skillshare/agents/`

### プロジェクトの agent をチームで共有する {#share-project-agents}

`.skillshare/` をコミットします。その中の 2 つのファイルがインストールした agent を表し、どちらも skillshare が書き込みます。

- `.skillshare/config.yaml` は、インストールした各 agent とそのソースを `agents:` に一覧します。
- `.skillshare/agents.lock.json` は、それぞれのバージョンを記録します。skill だけを保持する `skills.lock.json` とは別のファイルです。

```yaml
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true
```

プロジェクトを clone したチームメイトが受け取るもの:

| Agent | Git に含まれる | `skillshare install -p` |
|-------|----------------|-------------------------|
| 自分で書いた `.md` ファイル | はい | 何もしません。一覧には入りません |
| インストールした agent | はい | ファイルがない場合にだけインストールします。`check agents -p` と `update agents --all -p` が使えます |
| tracked な agent リポジトリ | いいえ。`.gitignore` に行があります | ロックされたコミットで clone するか、インストール済みの clone をそのコミットに移動します |

`update agents --all -p` はロックされたバージョンを進め、`uninstall agents -p` はエントリとバージョンを削除します。インストールした agent にチームが加えた編集は保持されます。`update` はそのファイルを変更せず、`--merge` を付けると upstream の変更をマージします。ダッシュボードの Force は編集を置き換えます。

このマシンの絶対パスからインストールした agent は、チームメイトの手元にそのフォルダーがないため、一覧に入りません。

チームメイトが agent リポジトリを削除しても、手元のコピーは uninstall するまで残ります。`install -p` はその名前を表示し、一覧に再び追加することはありません。

:::note v0.38.10 以前でも使うプロジェクト
これらのバージョンは `agents:` を認識せず、`config.yaml` を保存するたびにリストを削除します。リスト全体がなくなっている場合、`skillshare install -p` と `skillshare update agents --all -p` は `agents.lock.json`、`.skillshare/agents/.gitignore`、agent ファイルから書き直し、そのことを表示します。ソースがどこにも記録されていないリポジトリは、代わりに名前が表示されます。ソースからもう一度インストールするか、`skillshare uninstall agents <name> -p` で削除してください。
:::

Global mode では、`skillshare install -g` が記録済みの agent と tracked な agent リポジトリのうち、足りないものをインストールします。詳しくは [Install from Config](/docs/reference/commands/install#install-from-config-no-arguments) を参照してください。
