---
sidebar_position: 1
---

# collect

ターゲットからソースへ、ローカルの Skill や agent を収集します。

```bash
skillshare collect claude           # 特定のターゲットから
skillshare collect --all            # すべてのターゲットから
skillshare collect claude --dry-run # プレビュー
skillshare collect agents claude    # Skill の代わりに agent を収集
```

## こんなときに使う

ターゲットディレクトリ内で直接リソースを作成・編集し、それをソース（信頼できる情報源）に取り込みたいときに `collect` を使います。

1. 共有のためにソースへ追加する
2. 他の AI CLI へ sync する
3. git でバックアップする

例:

- Skill: `~/.claude/skills/my-skill/`
- Agent: `~/.claude/agents/tutor.md`

スキルのフォルダには `SKILL.md` が必要です。ターゲット内のそれ以外のフォルダ（作業用ディレクトリなど）は collect されません。別のツールがインストールしたものなど、skillshare が作成していない、Source 外の Skill へのリンクはそのツールのものとして残り、同様に collect されません。`diff` とダッシュボードでは **From another tool** として表示されます。ターゲットを copy mode から merge mode に切り替えた後は、次の `sync` の前でも、元の Skill が Source に残っていなくても、skillshare が作った未編集のコピーは collect されません。`target_naming: prefixed` のために `name:` が書き換えられたコピーは編集済みとして扱われます。先に `sync` すれば編集ごと削除されますが、同名の Skill があるか Source のリンクが切れていれば残ります。フォルダ名が Source ルートの `.skillignore` または `.skillignore.local` で[無効化](/docs/reference/commands/enable)されている Skill は、`--force` を付けても collect されません。[Target の命名規則](/docs/understand/sync-modes#target-naming)が `standard` または `prefixed` の場合、`frontend/foo` のようにパスで無効化されたネストした Skill はターゲットのフォルダ名からは認識されないため、ローカルの `foo` は別の Skill として collect されます。Agent の Source の `.agentignore` または `.agentignore.local` で無効化されている agent も、同様に collect されません。

Collect はスキルが見つかるまでサブフォルダーを再帰的に検索します。`mlops/axolotl` は `mlops__axolotl` としてソースにコピーされます。同じターゲット内の 2 つのパスから同じ名前が生成されると、そのターゲットのスキャンは失敗します。片方のフォルダー名を変更して再試行してください。

## 何が起きるか

```mermaid
flowchart TD
    CMD["skillshare collect claude"]
    FIND["1. Find local items in target"]
    CONFIRM["2. Confirm collection"]
    COPY["3. Copy to source"]
    CMD --> FIND --> CONFIRM --> COPY
```

:::tip
`.git/` ディレクトリは収集時に自動的に除外されます。Skill リポジトリをターゲットディレクトリに直接 git clone していた場合、Skill のコンテンツのみがコピーされ、リポジトリのメタデータは残されません。
:::

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all, -a` | すべてのターゲットから収集 |
| `--force, -f` | ソース内の既存アイテムを上書きし、確認をスキップ |
| `--dry-run, -n` | 変更を加えずにプレビュー |
| `--json` | JSON を出力して確認をスキップ。ソース内の既存アイテムを上書きするには引き続き `--force` が必要 |

## JSON 出力

```bash
skillshare collect claude --json
```

```json
{
  "pulled": ["new-skill", "another-skill"],
  "skipped": [],
  "failed": {},
  "dry_run": false,
  "duration": "0.123s"
}
```

読み取れないターゲット（Skill フォルダの場所にファイルがある場合など）は、`scan_errors` にターゲット名ごとに記録されます。すべて読み取れた場合、このフィールドは出力されません。ほかのターゲットの収集は続行されます。

`--dry-run` と組み合わせて、変更せずにプレビューできます。

```bash
skillshare collect claude --json --dry-run
skillshare collect -p --json
skillshare collect -p agents --json
```

## 出力例

```bash
$ skillshare collect claude
Local skills in targets
  another-skill  claude · ~/.claude/skills/another-skill
  new-skill      claude · ~/.claude/skills/new-skill
? Collect these skills to source? [y/N] y

✓ another-skill  copied to source
✓ new-skill      copied to source

✓ Collected 2 skills · 0.1s

Next
  skillshare sync    link them into every target
  skillshare commit  save them in git
```

## 失敗した場合

ターゲットを読み取れなかった場合やアイテムのコピーに失敗した場合、`collect` は `--json` の有無にかかわらず終了ステータス 1 で終了します。スキップされたアイテムは失敗に含まれません。

コピーに失敗してもソースは元のままです。新しいアイテムは何も追加されず、`--force` を付けた場合も既存のアイテムが残ります。原因を直してから、もう一度 `collect` を実行してください。

## 競合の処理 {#handling-conflicts}

アイテムがすでにソースに存在する場合、収集はデフォルトでスキップされます。

```bash
$ skillshare collect claude
Local skills in targets
  my-skill  claude · ~/.claude/skills/my-skill
? Collect these skills to source? [y/N] y

! my-skill  already exists in source · use --force to overwrite

! Collected 0 skills, 1 skipped · 0.0s

# To overwrite:
$ skillshare collect claude --force

$ skillshare collect agents claude
Local agents in targets
  tutor.md  claude · ~/.claude/agents/tutor.md
? Collect these agents to source? [y/N] y

! tutor.md  already exists in source · use --force to overwrite

! Collected 0 agents, 1 skipped · 0.0s
```

ソース側のフォルダがグループ（自身の `SKILL.md` を持たず、Skill をまとめたフォルダ）の場合、またはターゲット側のコピーにはない Skill を内包する Skill の場合、置き換えると中の Skill が削除されるおそれがあるため、`collect` は `--force` を付けてもスキップします。それでも収集するには、ターゲット側のフォルダ名を変更し、`SKILL.md` の `name:` も同じ名前にしてください。

複数のターゲットに同じ名前のアイテムがある場合、`collect --all` はターゲット名の順で最初のターゲットのものを収集し、残りをスキップします。`--force` を付けても同じです。

別のターゲットのものを使うには、`skillshare collect cursor`（agent は `skillshare collect agents cursor`）のようにそのターゲットを指定して収集します。ソースに同じ名前がすでにある場合は `--force` を付けてください。

## ワークフロー

ターゲット内で Skill を作成した後の典型的なワークフロー:

```bash
# 1. Create skill in Claude
# (edit ~/.claude/skills/my-new-skill/SKILL.md)

# 2. Collect to source
skillshare collect claude

# 3. Sync to all other targets
skillshare sync

# 4. Commit to git (optional)
skillshare push -m "Add my-new-skill"
```

agent の場合は、agent 専用の collect/sync ペアを使用します。

```bash
skillshare collect agents claude
skillshare sync agents
```

## 関連項目

- [sync](/docs/reference/commands/sync) — ソースからターゲットへ sync
- [diff](/docs/reference/commands/diff) — ローカルのみの Skill を確認
- [push](/docs/reference/commands/push) — git remote へ push
