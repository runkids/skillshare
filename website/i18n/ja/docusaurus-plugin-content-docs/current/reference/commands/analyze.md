---
sidebar_position: 4
---

# analyze

各 Target の Skill について、コンテキストウィンドウの使用量と Skill の品質を分析します。

```bash
skillshare analyze                    # インタラクティブ TUI（デフォルト）
skillshare analyze claude             # 単一 Target の詳細
skillshare analyze --verbose          # 説明文が最も長い上位 10 件
skillshare analyze --json             # 機械可読な出力
skillshare analyze -p                 # Project mode
```

## 使うタイミング

### コンテキスト予算を最適化する

どの Skill がコンテキストウィンドウのトークンを最も消費しているかを特定する。

```bash
skillshare analyze           # すべての Target をインタラクティブに閲覧
```

### Target 間で比較する

Target 間（例: Claude と Cursor）でコンテキスト使用量がどう違うかを確認する。

```bash
skillshare analyze           # TUI 内で Tab キーを押して Target を切り替え
```

### Skill の品質を確認する

フィールドの欠落、説明文の短さ、トリガーフレーズの欠如がある Skill を見つける。

```bash
skillshare analyze           # TUI 内に Lint アイコン（✗/⚠）が表示される
```

### 使っていない Skill を見つける

直近 30 日間にロードされた Skill と、コンテキストを占有しているだけの Skill を確認する。

```bash
skillshare analyze claude --no-tui    # 誰もロードしていない Skill の数
```

### CI/スクリプト

機械可読なコンテキストメトリクスと Lint 結果を取得する。

```bash
skillshare analyze --json | jq '.targets[].always_loaded.estimated_tokens'
skillshare analyze --json | jq '.targets[].skills[] | select(.lint_issues | length > 0)'
skillshare analyze --fail-on error      # exit 1 when a skill has a lint error
```

## 実行内容

`analyze` は各 Skill について、2 層のコンテキストコストを計算します。

1. **常時ロード** — SKILL.md のフロントマターにある `name + description`（Skill マッチングのため、すべてのリクエストでコンテキストにロードされる）
2. **オンデマンド** — フロントマター以降の Skill 本文（Skill がトリガーされたときのみロードされる）

トークン数の見積もりには近似値として `chars / 4` を使用します。

各 target は、ツールが実際に見る内容で計測します。

- **merge / copy モード** — target の include/exclude と `targets:` の絞り込みを通る source の skills から `.skillignore` で無効にしたものを除き、source から来たものではなく最初から target フォルダにある skills を加えたもの（JSON では `local` が付きます）。target 内の隠しフォルダは数えません。agent も skills を読み込むときに飛ばすためで、たとえば Claude Code が `.trash` に置く古いコピーがこれに当たります。skillshare が管理するコピーと、Codex が `~/.codex/skills` に組み込み skills を入れる `.system` フォルダは数えます。Claude の target では、Claude Code が claude.ai から `synced/<id>/skill-creator` に同期した skill は、テキスト出力と dashboard で `skill-creator (claude.ai)` と表示されます。JSON は完全な `name` を保持します。
- **symlink モード** — `.skillignore` で除外した skills を含む source フォルダ全体（JSON では `disabled` が付きます）。symlink によってツールからはそれらも見えるためです。

### Skill 品質 Lint

トークン分析に加えて、`analyze` はすべての Skill に対して組み込みの Lint エンジンを実行します。Lint ルールは SKILL.md の構造と説明文の品質をチェックし、問題を TUI と JSON 出力に直接表示します。

| ルール | 重大度 | チェック内容 |
|------|----------|----------------|
| `missing-name` | error | `name` フィールドが空または欠落している |
| `missing-description` | error | `description` フィールドが空または欠落している |
| `empty-body` | error | Skill 本文（フロントマター以降）が空である |
| `description-too-short` | warning | 説明文が 50 文字未満 |
| `description-too-long` | warning | 説明文が目標上限の 1024 文字を超えている |
| `description-near-limit` | warning | 説明文が 900〜1024 文字の範囲にある |
| `body-too-long` | warning | Skill 本文（front matter の後）が 500 行を超えている。詳細は参照ファイルへ移す |
| `no-trigger-phrase` | warning | 説明文にトリガーフレーズ（例: "Use when…"）がない |
| `unreadable-skill-file` | error | SKILL.md を読み込めない（リンク切れなど） |
| `description-over-token-budget` | warning | name と説明文が推定約 300 トークンを超えている |
| `body-over-token-budget` | warning | Skill 本文が推定約 5000 トークンを超えている（Agent Skills 仕様の推奨上限） |
| `hidden-files` | warning | Skill フォルダ直下にドットで始まるファイルやフォルダがある（git のもの、`.skillignore`、`.DS_Store` などの OS メタデータ、設定の `ignore:` パターンで同期から外したファイルを除く） |
| `symlinks` | warning | Skill フォルダ直下にリンクがある。コピー先やインストール先で解決できない場合がある |

TUI では、Lint 上の問題がある Skill は名前の横に ✗（error）または ⚠（warning）アイコンが表示されます。詳細パネルには、すべての検出結果を一覧する **Quality** セクションが含まれます。

### Skill の使用状況 {#skill-usage}

Claude Code、Codex、Pi、Oh My Pi（OMP）の Target では、`analyze` は各 Skill が直近 30 日間に何回ロードされたかも表示します。説明文がすべての会話にロードされるのに一度も使われていない Skill は、Target がコンテキスト予算を超えているときに最初に無効化を検討する候補です。

回数は、これらのツールがこのコンピューター上にすでに保存しているセッションログから取得します。

| ツール | 読み取るログ | 使用として数えるもの |
|------|-----------|----------------------|
| Claude Code | `~/.claude/projects/` | Claude が Skill をロードしたとき、またはユーザーが `/skill-name` と入力したとき。この 2 つは別々に数えられる |
| Codex | `~/.codex/sessions/` | Codex が Skill の `SKILL.md` を読んだとき |
| Pi | `~/.pi/agent/sessions/` と、`PI_CODING_AGENT_SESSION_DIR` が指すフォルダ（未設定なら Pi のグローバル `settings.json` にある絶対パスまたは `~` 始まりの `sessionDir`） | Pi が Skill の `SKILL.md` を読んだとき |
| Oh My Pi | `~/.omp/agent/sessions/`、または `PI_CODING_AGENT_DIR` が指すフォルダ | OMP が `skill://<name>` または Skill の `SKILL.md` を読んだとき。サブエージェントのセッションも数えられる |

`analyze` はこれらのログを読み取るだけです。hook をインストールせず、ツールのファイルを変更せず、どこにも何も送信しません。ログファイル名と、その中で見つけた Skill フォルダと時刻を skillshare のキャッシュフォルダ（`usage/`）に保持するため、次回の実行では変更のあったログだけを読み取ります。このフォルダは削除しても問題ありません。2 つ目のアカウント用の Target は、それ自身の config ディレクトリにあるログを読み取ります。

数値を読むときに知っておくべきこと:

- 使用は、その Skill がロードされたフォルダを持つ Target の分として数えられます。そのため、project の Target はその project の Skill フォルダからのロードを数え、global の Target は残りを数えます。1 回のロードが複数の Target に数えられることがあります。Codex は Target のフォルダではなく Skill の実際のフォルダを記録するため、同じ source にリンクしている 2 つの Codex Target はどちらもそのロードを数えます。`codex` と `universal`（どちらも `~/.agents/skills`）のようにフォルダを共有する Target も、そのフォルダからのロードをどちらも数えます。こうした Target はそれぞれ、ほかの Target を **Also counted for** に表示し、ターミナル UI の Skill の詳細とダッシュボードの表の下の注記にも表示されます。それらの数を足し合わせると、これらのロードを二重に数えることになります。
- `universal`（`~/.agents/skills`）のように、ツール自身が読み取れるログを保持しない Target には、そのフォルダを読む上記のツールのロードが表示されます。`~/.agents/skills` を読むのは Codex、Pi、OMP で、Claude Code は読みません。それらのツールの 2 つ目のアカウントを独自の Target として設定している場合、そのログも数えられます。同じフォルダを読む Cursor などのツールは `analyze` が読み取れるログを保持しないため、そのロードは数えられず、そのツールだけが使う Skill は未使用と表示されます。このような Target では `by_user` と `by_agent` は区別されず、未使用の行には読み取ったログのツールが表示されます（`from omp, pi logs`）。ダッシュボードの **Context** ページでは、表の下の注記にそれらのロゴが表示されます。
- ログは、ツールが保持している期間までしか遡れません。Claude Code はデフォルトで 30 日後にトランスクリプトを削除します。
- `--session-dir`、または相対パスやプロジェクト側の `sessionDir` で保存された Pi のセッションは、Skillshare がそのフォルダを知る方法がないため読み取られません。
- 直近 30 日間にセッションがない Target には、使用状況がまったく表示されません。「データなし」は「未使用」ではないためです。これらのツールのどれも読まない Target（Cursor の `~/.cursor/skills` など）は、表示がこれまでと変わりません。
- `analyze` が読み取れないログは、データなしとして扱われます。そのためにコマンドが失敗することはありません。

テキスト出力では、未使用の Skill がある Target に 1 行追加され、`--verbose` では一覧に出る各 Skill に回数が付きます。

```
claude · 16 skills
  Always loaded        ~1,132 tokens
  On-demand max        ~163,826 tokens
  Not used in 30 days  9 skills, ~669 tokens

  Largest descriptions
    browser-agent  ~243 tokens · not used
    code-review    ~37 tokens · 14 uses
```

TUI では、選択した Skill の詳細に **Used** 行が追加されます。dashboard では、Context ページに「直近 30 日」列、未使用の Skill の数、「未使用」フィルタが追加されます。**直近 30 日**を選ぶと使用回数順、**オンデマンド**を選ぶと本文のトークン数順に並べ替えられます。同じ列見出しをもう一度選ぶと昇順と降順が切り替わります。使用回数で並べ替えると、使用データのない Skill は常に末尾に並びます。

## インタラクティブ TUI

TTY 上では、`analyze` はターゲットごとにインタラクティブな画面を開きます。左側にトークン量順の Skill、右側に選択した Skill のトークン内訳、lint の問題、説明が表示されます。Skill を開くと、front matter を含むファイルの原文が表示され、lint の問題と照らし合わせられます。キーは画面下部に表示されます。プレーンテキストにするには `--no-tui` を使用します。[共有の指示ファイル](#shared-instruction-files)は TUI を閉じた後に出力されます。TUI には MCP のツール定義は表示されません。表示するには `--no-tui` または `--json` を使用します。

### 色分け

トークン消費量のレベルは、Target ごとに動的なパーセンタイル閾値を使用します。

| 色 | 意味 |
|-------|-------|
| 🔴 赤 | P75 以上（消費量上位 25%） |
| 🟡 黄 | P25〜P75（中間 50%） |
| 🟢 緑 | P25 未満（下位 25%） |

## 出力例

### デフォルト（--no-tui）

```
claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Add -v for the 10 largest descriptions
```

### 詳細

```
skillshare analyze --verbose

claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Largest descriptions
    my-big-skill   ~180 tokens
    another-skill  ~120 tokens
    …
```

### 共有の指示ファイル {#shared-instruction-files}

`--filter` を付けずに実行すると、[共有 `AGENTS.md`](/docs/how-to/daily-tasks/sharing-instructions) ファイルの推定トークン数も表示されます。最初に Target への接続の有無にかかわらずすべての共有ファイル、続いて各 Target に接続されたファイルです:

```
All shared instruction files
  house     ~412 tokens
  go        ~380 tokens
  notes     ~95 tokens

Shared instruction files
  claude    ~412 tokens
    house   ~412 tokens
    go      ~380 tokens (drift, not in total)
```

Target の合計に数えるのは同期済みのファイルだけで、それ以外にはステータスが付きます。プロジェクトでは、import 行、リンク、フォールバックを通じて `./AGENTS.md` を読む Target には、そこに置いたファイルも含まれ、両方に置いたファイルは 1 回だけ数えます。ソースを読み取れないファイルは、数値なしでステータスだけが表示されます。Target 自身の指示の内容、共有ファイルが import するファイル、rules フォルダーは数えません。Target 引数を付けると、Skill がない Target でも、その Target のファイルだけが表示されます。global モードでは、自身の Target がなく `universal` 経由で Skill を読むツール（Codex など）も、共有ファイルが接続されていれば表示されますが、Target 引数には指定できません。

### MCP ツール定義 {#mcp-tool-definitions}

source 全体を対象にした実行（Target 引数も `--filter` もなし）では、MCP サーバーのツール定義も追加され、MCP Target ごとに数えられます（`claude`、`codex`、`cursor` などの `mcp.targets` の Agent で、Skill の Target とは別のリストです）:

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  1 MCP server not counted yet; run skillshare mcp check --live
```

数は [`mcp check --live`](/docs/reference/commands/mcp#probe-servers-live) から取得され、各サーバーのツール名、説明、入力スキーマを見積もったものです。`analyze` はサーバーを起動しません。ライブチェックがまだ数えていないサーバーは、0 ではなく「未カウント」として表示されます。どのサーバーも数えていない場合、`analyze` は `MCP tool definitions have not been counted yet; run skillshare mcp check --live` と表示します。場所ごとに別のグループになります: global の一覧と、各 `mcp.projects` ルートです。ルートのグループには、そのプロジェクトが無効にしていない global のサーバーも含まれます。Agent はそこでそれらも読み込むためです。ツールポリシーは適用されないため、合計は上限値です。警告には [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget) を使います。

### 単一 Target

Target 名を渡すと、自動的に verbose 出力が有効になります。

```bash
skillshare analyze claude
```

### グループでフィルタする

```bash
# frontend 系のすべての Skill の合計トークンコストを見る
skillshare analyze claude --json --filter frontend

# TUI の検索ボックスを事前入力する
skillshare analyze --filter marketing
```

## オプション

| フラグ | 説明 |
|------|-------------|
| `[target]` | 単一 Target の詳細を表示（自動的に verbose を有効化） |
| `--verbose`, `-v` | Target ごとに説明文が最も長い上位 10 件を表示 |
| `--no-tui` | インタラクティブ TUI を無効化し、プレーンテキストで出力 |
| `--project`, `-p` | Project レベルの Skill（`.skillshare/`）を分析 |
| `--global`, `-g` | グローバルの Skill（`~/.config/skillshare`）を分析 |
| `--filter <text>` | 名前/パスの部分文字列で Skill をフィルタ |
| `--fail-on <severity>` | `error` または `warning` 以上の lint 問題を持つ Skill があれば終了コード 1 で終了。TUI は起動しない |
| `--json` | JSON として出力（スクリプト/CI 向け） |
| `--help`, `-h` | ヘルプを表示 |

`--fail-on` は、`.skillignore` で無効化されていないソース内のすべての Skill を検査します。どのターゲットにも届かない Skill も対象です。ターゲットを指定した場合はそのターゲットの Skill を検査し、`--filter` はどちらの対象も絞り込みます。プレーンテキスト出力には失敗の原因となった問題が表示されます。`--json` では出力は変わらず、終了コードだけが変わります。

:::tip 自動検出
`--project` も `--global` も指定しない場合、skillshare は自動検出します。カレントディレクトリに `.skillshare/config.yaml` が存在すれば Project mode、それ以外はグローバルモードになります。
:::

## JSON 出力

```bash
skillshare analyze --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "skill_count": 7,
      "always_loaded": {
        "chars": 1448,
        "estimated_tokens": 362
      },
      "on_demand_max": {
        "chars": 88,
        "estimated_tokens": 22
      },
      "skills": [
        {
          "name": "my-skill",
          "description_chars": 180,
          "description_tokens": 45,
          "body_chars": 400,
          "body_tokens": 100,
          "usage": {
            "count": 14,
            "by_user": 2,
            "by_agent": 12,
            "last_used": "2026-11-27T08:13:20Z"
          },
          "lint_issues": [
            {
              "rule": "no-trigger-phrase",
              "severity": "warning",
              "category": "format",
              "message": "Description lacks trigger phrases (e.g. 'Use when...'); agents may not know when to invoke this skill"
            }
          ]
        }
      ],
      "usage": {
        "days": 30,
        "who": true,
        "unused_skills": 3,
        "unused_tokens": 410
      }
    }
  ]
}
```

Lint の問題がない Skill では `lint_issues` フィールドは省略されます。

`usage` は、Target に[使用状況のデータ](#skill-usage)がある場合にのみ含まれます。Target では、直近 `days` 日間に使われていない Skill の数と、それらが常時ロードするトークン数を集計します。各 Skill では、ロードされた回数を示し、未使用の Skill は `count: 0` になります。`who` は、回数が `by_user`（ユーザーが Skill 名を入力した）と `by_agent`（ツールがロードした）を区別しているかどうかを示します。区別できるのは Claude Code のログだけです。`from` は、`universal` のようにツール自身がログを保持しない Target について、読み取ったログのツールを列挙します。Target と各 Skill の `shared` は、同じロードの一部を数えた他の Target を示します。`usage` のない Target や Skill はデータがないことを意味し、未使用とは異なります。

`--filter` を付けずに実行すると、各 Target に接続された[共有の指示ファイル](#shared-instruction-files)とその `status` を示す `instructions` も追加されます。Target 引数も付けない場合は、すべての共有ファイルを示す `instruction_files` も追加されます。どちらも空の場合は省略され、ソースを読み取れないファイルには `estimated_tokens` がありません:

```json
"instructions": [
  {
    "name": "claude",
    "estimated_tokens": 412,
    "files": [
      { "name": "house", "estimated_tokens": 412, "status": "synced" },
      { "name": "go", "estimated_tokens": 380, "status": "drift" }
    ]
  }
],
"instruction_files": [
  { "name": "house", "estimated_tokens": 412 },
  { "name": "go", "estimated_tokens": 380 },
  { "name": "notes", "estimated_tokens": 95 }
]
```

source 全体を対象にした実行では `mcp` オブジェクトも追加されます。どの MCP Target にもサーバーが渡されない場合は省略されます:

```json
"mcp": {
  "budget": 30000,
  "groups": [
    {
      "target": "claude", "agent": "claude", "tokens": 6750, "measured": 4,
      "servers": [
        { "name": "github", "tools": 26, "tokens": 3276, "checked": "2026-11-25T08:30:00Z" }
      ]
    }
  ]
}
```

`root`（`mcp.projects` のフォルダ）は project のグループに設定されます。サーバーに `project` があるのは project 由来の場合で、`checked` があるのはライブチェックが数えた場合だけです。`checked` がなければ `tokens` は実際の数ではありません。グループの `tokens` は数えたサーバーの合計で、`measured` はその数です。

## Project mode

```bash
skillshare analyze -p                  # Project の Skill のインタラクティブ TUI
skillshare analyze -p --verbose        # Verbose テキスト出力
skillshare analyze -p claude           # 単一 Target の詳細
skillshare analyze -p --json           # JSON 出力
```

## フィルタリング

`--filter` を使うと、結果を Skill のサブセットに絞り込めます。フィルタは Skill の相対パス（グループディレクトリを含む）に対して大文字小文字を区別しない部分一致で行われます。

例えば、`--into frontend` で Skill をインストールした場合:
- `--filter frontend` は `frontend/` グループ内のすべての Skill にマッチ
- `--filter react` はパスに "react" を含む任意の Skill にマッチ

TUI モードでは、`--filter` はフィルタ入力欄を事前入力します。インタラクティブにフィルタするには `/` キーも使用できます。

JSON モードでは、出力に集計済みのトークン数を含む `filtered_summary` が含まれます。

```json
{
  "filter": "frontend",
  "matched_count": 5,
  "total_count": 50,
  "filtered_summary": {
    "always_loaded": { "chars": 2400, "tokens": 600 },
    "on_demand": { "chars": 8000, "tokens": 2000 },
    "total": { "chars": 10400, "tokens": 2600 }
  },
  "skills": [...]
}
```

[使用状況データ](#skill-usage)のある Target では、出力に `usage` も含まれ、一致した Skill だけを集計します。

Web UI でも、検索やフィルタが有効なときは動的なトークンサマリーバーが表示されます。

## 予算の警告

`context_budget` の閾値が設定されている場合、`analyze` はいずれかの Target が予算を超えていると警告を表示します（MCP ツール定義には `warn_mcp_tool_tokens`）。設定の詳細については [sync — Context Cost](/docs/reference/commands/sync#context-cost) を参照してください。

`--filter` を指定しない場合、テキスト出力（`--no-tui`、またはターミナルがない場合）でも、[`sync` と同様に](/docs/reference/commands/sync#skill-listing-limits)、Target の Skill 一覧がその Agent 自身の上限を超えていると警告し、`--json` ではそれらの Target を `skill_listing` に一覧します。`analyze` は比較するだけで、Agent の設定を書き込むことはありません。TUI では開いている Target について、キー一覧の上の注記行にこの警告が表示され、ダッシュボードの **Context** ページではその Target の合計の上に表示されます。

## 関連項目

- [list](/docs/reference/commands/list) — インストール済みの Skill を表示
- [audit](/docs/reference/commands/audit) — Skill のセキュリティ脅威をスキャン
- [tui](/docs/reference/commands/tui) — インタラクティブ TUI の有効/無効を切り替え
