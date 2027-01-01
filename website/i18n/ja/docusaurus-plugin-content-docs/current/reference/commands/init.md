---
sidebar_position: 1
---

# init

初回セットアップ。インストール済みの AI CLI を検出し、すでにある Skill を取り込んで同期します。

```bash
skillshare init              # インタラクティブセットアップ
skillshare init --dry-run    # 変更を加えずにプレビュー
```

## 使うタイミング

- マシンで初めて skillshare をセットアップするとき
- 新しいコンピュータへの移行時（既存リポジトリに接続する `--remote` 付き）
- project に skillshare を追加するとき（`--project` 付き）
- 新しくインストールされた AI CLI を発見するとき（`--discover` 付き）

## 実行される処理

`init` は先に質問し、書き込みは最後に行います。サマリーを確認するまで何も作成されません。どの質問でも <kbd>Esc</kbd> を押すと、何も書き込まずにキャンセルします。

```mermaid
flowchart TD
    TITLE["skillshare init"]
    START{"How do you want to start?"}
    NEW["New setup: tools → import → git → remote (optional)"]
    CONNECT["Connect my existing repo: URL → keep local skills → tools"]
    SUMMARY["Summary: Yes / Change settings / Cancel"]
    APPLY["Write config, copy skills, install built-in skill, commit"]
    SYNC["Sync now?"]
    TITLE --> START
    START --> NEW --> SUMMARY
    START --> CONNECT --> SUMMARY
    SUMMARY --> APPLY --> SYNC
```

各質問にはデフォルトがあり、すべて <kbd>Enter</kbd> で進めるだけで使えるセットアップになります：

| 質問 | デフォルト |
|------|------------|
| Targets | 検出されたすべての AI CLI |
| Import | それらのツールにある既存の Skill すべて |
| Git | オン。Skill のみをバージョン管理。remote を設定した場合は skills、agents、extras。Plugins、MCP servers、hooks は各マシンの `config.yaml` に残ります |
| 組み込み Skill | インストール |
| Sync | はい |

サマリーの **Change settings** で、source パス、sync mode、git でバージョン管理する範囲を変更できます。

**Connect my existing repo** は 2 台目のマシン向けです。何も書き込まずに先にリポジトリを確認し、構成を判断します。`--git-root root` で push したリポジトリは skillshare フォルダ全体になり、Skill が `skills/` フォルダにあるリポジトリはそのフォルダを source にします。このマシンとリポジトリの両方にある同名の Skill はリポジトリ版を使います。source フォルダにすでにある Skill は、先に [trash](./trash.md) へコピーされます。このマシンにしかない Skill は残すかどうかを尋ね、次の `skillshare push` でリポジトリに追加されます。リポジトリに `config.yaml` は含まれないため、サマリーには、別のマシンの Target、パス、`include` / `exclude` フィルターは pull されないことが表示されます。[新しいマシンの Target とフィルター](/docs/how-to/sharing/cross-machine-sync#second-machine-filters)を参照してください。

初回の sync では、ツールが受け取る Skill のうち、source とバイト単位で同一のツール側フォルダはリンクに置き換えられます。フォルダは先に trash へ移され、trash のクリーンアップで削除されるまで（7 日間）`skillshare trash list` の `replaced-by-init/<tool>/` 以下に表示されます。サブフォルダーから取り込んだ Skill は、`mlops__axolotl` のようなフラット化した名前でリンクされます。`mlops/axolotl` に残った同一の元フォルダーも、同じように trash へ移されます。`trash restore` は source に復元するコマンドで、source には同じ Skill がすでにあるため、これらのエントリは復元できません。必要な場合は trash のフォルダから手動でコピーしてください。内容が異なるフォルダ、階層を問わず `.git` を含むフォルダ、他のツールが Skill と同じ名前で置いたリンクは、残して一覧表示します。`skillshare sync --force` で置き換えられます。ツール側に Agent と同じ名前のファイルがすでにある場合も、同じように残して一覧表示します。`skillshare sync agents --force` で置き換えられます。

### ターミナルがない場合

stdin または stdout がターミナルでない場合（CI、スクリプト、AI エージェント）、`init` は何も尋ねず上記のデフォルトを使います。決定ごとに 1 行ずつ、変更に使う flag と一緒に表示します：

```text
✓ Source   ~/.config/skillshare/skills (--source, --subdir)
✓ Targets  claude, cursor, universal (--targets, --no-targets)
✓ Import   all 2 (--copy-from, --no-copy)
✓ Git      skills only (--no-git, --git-root)
✓ Remote   none (--remote <url>)
✓ Skill    install skillshare (--skill, --no-skill)
✓ Sync     merge (--mode)
```

`--remote` を指定すると、Skill があるリポジトリは pull され、同名の Skill はリポジトリ版を使い、その名前を表示します。source フォルダにすでにある Skill は、リポジトリ版で置き換える前に trash へコピーされ、Agent など置き換えられるその他のファイルは[ファイル履歴](./backup.md#file-history)に保存されます。プランにも `config.yaml` は pull されないことが表示されます。ここでは初回 sync の前に何も確認されないため、先に Target とそのフィルターをセットアップするには `--no-targets` を渡してください。ターミナルがないときの出力には色やエスケープコードが含まれません。

`root` の新規設定では、デフォルトブランチに agents、extras、README しかなくても取得します。両方の `.gitignore` のルールを保持し、ローカルのルールを最後に置きます。`config.yaml` はローカル専用です。リモートで追跡している場合は、先に追跡を解除してください。既存のローカル root リポジトリの履歴は保持されます。プッシュ前に `skillshare pull` を実行してください。

`init` が作成するのは Skill の source ディレクトリのみです。その隣の `agents/` ディレクトリは、`skillshare install` など agent を追加する最初のコマンドによって作成されます。agent を手動で書く場合は、先にフォルダを作成してください。`--git-root agents` を指定した場合は、git で管理するために init が作成します。agent ファイルの形式については [Agents](/docs/understand/agents) を参照してください。

:::info universal Target
いずれかの AI CLI が検出されると、`init` は自動的に **universal** Target（`~/.agents/skills`）を推奨します。これは、互換性のあるすべての agent に一括で Skill を提供するために [vercel-labs/skills](https://github.com/vercel-labs/skills)（`npx skills list -g`）が使用する共有ディレクトリです。
:::

:::tip agents source path
グローバル設定では、`config.yaml` の `sources.agents` を変更すると、既定の `~/.config/skillshare/agents/` から場所を変更できます。`agents_source` より優先されます。 プロジェクトの既定値は `.skillshare/agents/` です。`.skillshare/config.yaml` の `sources.agents` で変更できます。 [エージェントをサポートする target](/docs/understand/agents#supported-targets)は `skillshare sync agents`（または `skillshare sync --all`）を実行すると自動的に agent を取り込みます。
:::

## Project Mode

`-p` を使って project レベルの Skill を初期化します。

```bash
skillshare init -p                              # インタラクティブ（ターミナルがない場合: 検出されたすべてのツール）
skillshare init -p --targets claude,cursor  # ツールを指定
skillshare init -p --visible                    # 可視の skillshare/ ディレクトリを使用
```

インタラクティブなリストにはすべてのツールが表示されます。最初に project 内で見つかったツール（最初からチェック済み）、次に `universal`（`.agents/skills`、多くのツールで共有）、その後に残りのツールが並びます。`/` を押すと絞り込めます。

プロジェクトに `.codex/` がある場合、Codex は `.agents/skills/` を読み込むため、`init -p` は `universal` を選択します。`.codex/skills/` または `.claude/skills/` がすでに存在していても、Xcode アシスタントは手動で選択する必要があります。

次のいずれかのパスがある場合に Copilot を検出します。`.github/skills/`、`.github/copilot-instructions.md`、`.github/instructions/`、`.github/agents/`、`.github/hooks/`、`.github/mcp.json`。`.github/workflows/` だけでは Copilot は選択されません。

### 実行される処理

```mermaid
flowchart TD
    TITLE["skillshare init -p"]
    S1["1. Create .skillshare/skills"]
    S2["2. Detect AI CLI directories"]
    S3["3. Create target skill directories"]
    S4["4. Write config.yaml"]
    TITLE --> S1 --> S2 --> S3 --> S4
```

init 後は、project ディレクトリ（`skills/`、および agent を追加した後は `agents/`）を git にコミットしてください。`--visible` を使うと `.skillshare/` の代わりに `skillshare/` を作成します。完全なガイドは [Project Setup](/docs/how-to/sharing/project-setup) を参照してください。

## Discover モード

既存のセットアップに対して init を再実行し、新しい AI CLI Target を検出して追加します。

### グローバル

```bash
skillshare init --discover              # インタラクティブ選択
skillshare init --discover --select cursor,opencode  # 非インタラクティブ
```

config にまだない新しくインストールされた AI CLI をスキャンし、追加するものを尋ねます（すべて選択済み）。ターミナルがない場合は新しいツールをすべて追加します。CLI が検出されると、`universal` Target（`~/.agents/skills`）が自動的に推奨されます。Codex はこのフォルダを読むため、このマシンで Codex が見つかった場合、`--select codex` は `universal` を追加します。

### プロジェクト

```bash
skillshare init -p --discover           # インタラクティブ選択
skillshare init -p --discover --select antigravity  # 非インタラクティブ
```

project ディレクトリをスキャンして新しい AI CLI ディレクトリ（例: `.agents/`）を検出し、Target として追加します。 ターミナルがない場合は、見つかった新しいツールをすべて追加します。

### Discover + Mode の動作

`--discover` と `--mode` を組み合わせると、mode はこの discover 実行で追加された Target にのみ適用されます。
config 内の既存 Target は変更されません。

```bash
# cursor を mode=copy で追加、既存の Target は変更しない
skillshare init --discover --select cursor --mode copy

# project mode の場合（同じルール）
skillshare init -p --discover --select cursor --mode copy
```

:::tip
すでに初期化済みのセットアップに対して `--discover` なしで `skillshare init` を実行すると、エラーメッセージがそれを使うようヒントを表示します。
:::

## オプション

| フラグ | 説明 |
|------|-------------|
| `--source, -s <path>` | カスタム source ディレクトリ（サマリーの **Change settings** でも変更可能） |
| `--remote <url>` | git remote を設定（`--git` を暗黙指定）。Skill があるリポジトリは pull し、同名の Skill はリポジトリ版を使用。`root` の新規設定では Skill がないデフォルトブランチも取得します。 |
| `--project, -p` | 現在のディレクトリに project レベルの Skill を初期化 |
| `--copy-from, -c <name\|path>` | 特定の CLI またはパスから Skill をコピー |
| `--no-copy` | ツールからのスキルのコピーをスキップします。ソース内の既存のスキルは残ります。 |
| `--targets, -t <list>` | カンマ区切りの Target 名 |
| `--all-targets` | 検出されたすべての Target を追加 |
| `--no-targets` | Target 選択をスキップ。Target がない場合、`init` は初回 sync を実行しません |
| `--mode, -m <mode>` | 新たに設定される Target のデフォルト mode を設定（`merge`、`copy`、`symlink`）。`--discover` を伴う場合、新たに追加された Target にのみ影響する。 |
| `--git` | プロンプトなしで git を初期化（デフォルト） |
| `--no-git` | git の初期化をスキップ |
| `--skill` | 組み込みの skillshare skill をインストール（デフォルト。AI CLI に `/skillshare` を追加） |
| `--no-skill` | 組み込み skill のインストールをスキップ |
| `--discover, -d` | 新しい AI CLI Target を検出して既存の config に追加 |
| `--select <list>` | 追加する Target のカンマ区切りリスト（`--discover` が必要） |
| `--config local` | 各開発者が自分の Target を管理できるよう `config.yaml` を gitignore する（project mode のみ）。[Centralized Skills Repo](/docs/how-to/recipes/centralized-skills-repo) レシピを参照。 インストールした Skill のファイルはコミットしてください。 |
| `--visible` | `.skillshare/` の代わりに可視の `skillshare/` project ディレクトリを作成（project mode のみ）。[Project Skills](/docs/understand/project-skills#visible-project-directory) を参照。 |
| `--git-root <scope>` | `commit`/`push`/`pull` 操作用のディレクトリ（デフォルト `skills`、他に `agents`、`extras`、`root`）。`root` は skills + agents + extras をまとめて 1 つのリポジトリでバージョン管理し、`config.yaml` は自動的に無視される。remote を設定した場合のデフォルトは `root`、それ以外は `skills`。サマリーの **Change settings** でも変更可能。後から `skillshare init --git-root <scope>` を再実行するとヘッドレスにスコープを切り替えられる — 設定を保持し、新しいスコープのディレクトリがすでにリポジトリの内側にある場合を除いてそこにリポジトリを作成するが、既存の履歴は移動しない。[init 後にスコープを変更する](/docs/reference/targets/configuration#git-root) を参照。 |
| `--subdir <name>` | source path としてサブディレクトリを使用（例: `skills`）。リポジトリ接続時は自動検出 |
| `--dry-run, -n` | 変更を加えずにプレビュー |

新しい `skills` と `root` のリポジトリでは `.gitattributes` に `* -text` を設定します。`core.autocrlf` が異なる環境でも Git がファイルのバイト列を保持し、インストール時と監査時のハッシュが一致します。既存のリポジトリ、リモートから取得したリポジトリ、既存の属性ファイルのルールは維持します。古いリポジトリでは元のファイルが残る端末でローカルの変更を確認し、互換性があればルールを追加して属性ファイルと元のファイルを一緒にコミットし、プッシュしてください。ルールだけでは変換済みの内容を復元できません。リモートに接続する場合は、新規セットアップでリモートに属性ファイルがなく初回のプルも不要だと確認できたときだけ、この既定のルールを追加します。

`init` は最初の mode ポリシーを設定します。後からいつでも Target ごとに細かく調整できます。

```bash
skillshare target cursor --mode copy
skillshare sync
```

## Source サブディレクトリ

デフォルトでは、`init --remote` は git リポジトリのルート全体を Skill の source として扱います。リポジトリに Skill 以外のファイル（README、CI 設定、dotfile など）も含まれる場合は、代わりに Skill をサブディレクトリに格納できます。

```
# --subdir なし: リポジトリルート = source（すべてのファイルが Skill）
~/.config/skillshare/skills/          ← git リポジトリルート = source
  ├── my-skill/
  └── another-skill/

# --subdir skills の場合: source はサブディレクトリを指す
~/.config/skillshare/skills/          ← git リポジトリルート
  ├── README.md
  ├── .github/
  └── skills/                         ← source はここを指す
      ├── my-skill/
      └── another-skill/
```

典型的なユースケース: 専用の Skill 専用リポジトリではなく、既存の dotfiles やモノレポの中に Skill を組み込む場合です。

接続したリポジトリの最上位に Skill がなく `skills/` フォルダにある場合、`init` はそのフォルダを自動的に使います。別の名前を使うには `--subdir` を指定します：

```bash
skillshare init --remote git@github.com:you/dotfiles.git --subdir skills
```

## よくあるシナリオ

### リモートセットアップ（いずれかを選択）

インタラクティブ: `skillshare init` を実行し **Connect my existing skillshare repo** を選択します。

非インタラクティブ（プロンプトなし、インストール済み Target を自動検出）:

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill
```

非インタラクティブ（プロンプトなし、かつ既存の Claude skill を今すぐインポート）:

```bash
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

### 集約された Skill リポジトリ

```bash
# 作成者: ローカル config で共有リポジトリをセットアップ
skillshare init -p --config local --targets claude

# チームメンバー: クローンして共有リポジトリを自動検出
git clone <repo> && cd <repo>
skillshare init -p
skillshare target add myproject ~/DEV/myproject/.claude/skills -p
```

### その他のシナリオ

```bash
# 標準セットアップ（すべて自動検出）
skillshare init

# 既存の Skill ディレクトリを使用
skillshare init --source ~/.config/skillshare/skills

# project レベルのセットアップ
skillshare init -p
skillshare init -p --targets claude,cursor

# プロンプトなしでデフォルトを使用（ターミナルがない場合も同じ）
skillshare init --no-copy --all-targets --git --skill

# 新たに追加される Target 向けに copy mode をデフォルトとして開始
skillshare init --mode copy

# 新しくインストールされた CLI を既存の config に追加
skillshare init --discover
skillshare init -p --discover

# 新しく発見された Target を追加し、その新しい Target のみ copy mode を強制
skillshare init --discover --select cursor --mode copy
```
