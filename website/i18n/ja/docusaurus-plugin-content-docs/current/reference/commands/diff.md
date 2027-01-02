---
sidebar_position: 2
---

# diff

Source と Target 間の差分を表示します。

```bash
skillshare diff              # すべての Target（インタラクティブ TUI）
skillshare diff claude       # 特定の Target
skillshare diff agents       # Agent Target のみ
skillshare diff --stat       # ファイル単位の変更
skillshare diff --patch      # 完全な unified diff
```

```text
skillshare diff --no-tui

claude, claude-work, gemini, opencode, universal
  New       remotion-captions

cursor
  Local only  cursor-shortcuts
  New         remotion-captions

Extras
✓ commands  ~/.claude/commands · in sync
✓ rules     ~/.claude/rules · in sync
✓ rules     ~/shared/rules · in sync
✓ team      ~/.codex · in sync
✓ team      ~/.claude · in sync
✓ team      ~/.gemini · in sync
✓ team      ~/notes · in sync

! 6 targets: 6 to sync

Next
  skillshare sync     apply the changes
  skillshare collect  copy local-only skills into source
```

エージェントのバリアントが曖昧な場合、診断付きの `(skill selection)` スキップ行が表示されます。`include`/`exclude` またはソース側のターゲット上書きで必要なバリアントを選択してください。この行は選択がスキップされた理由を示し、sync で適用できる変更ではありません。

`(empty source folder)` のスキップ行は、中身が何もない Source フォルダーと、そのフォルダーの Skill、Agent、extras のファイルのうち `sync` が Target に残す数を示します。たとえば、そのフォルダーのドライブが接続されていない場合です。[空の Source フォルダー](../targets/configuration.md#empty-source-folders)を参照してください。`(unreadable source folder)` の行は、権限などの理由で読み取れないフォルダーについて同じ内容を示します。`(missing source folder)` の行は、プロジェクトの移動などで extras のコピー元フォルダーがなくなった場合に、そのフォルダーを示します。`sync extras --force` でコピーを削除できます。

`(agent extension)` のスキップ行は、フォルダーが削除されたなどの理由で、Target の Agent 用 [extension](./extras.md#extension-transforms) を読み込めないことを示します。読み込めるようになるまで `sync` はこれらの Agent で失敗するため、変更は表示されません。extension が変換する Agent は、変換後のファイル名で表示されます。`--json` では、`source` に変換された Agent の元のファイル名、またはターゲット名と異なるネストされた Skill のソース相対パスが入ります。

## インタラクティブ TUI

TTY 上では、`diff` はインタラクティブな画面を開きます。左側にターゲット、右側に選択したターゲットの差分が表示され、ファイル単位の diff まで確認できます。キーは画面下部に表示されます。プレーンテキストにするには `--no-tui` を使うか、出力をパイプしてください。

## 使うタイミング

- sync する前に、Source と Target の間で正確に何が異なるかを確認する
- Target にのみ存在する Skill（まだ収集されていないローカル専用）を見つける
- symlink に置き換えられるローカルコピーを特定する
- `--stat` でファイル単位の変更、`--patch` で完全なテキスト diff を確認する

## 出力例

```
claude
  Local override  local-copy
  Local only      my-local-skill
  New             another-skill, missing-skill

✓ cursor    in sync

! 2 targets: 1 to sync, 1 in sync

Next
  skillshare sync          apply the changes
  skillshare sync --force  also replace local copies
  skillshare collect       copy local-only skills into source
```

提案されるコマンドには明示した `-g` または `-p` が引き継がれます。プロジェクト内で `skillshare diff -g` を実行した後は、グローバルターゲットのローカルコピーを上書きする場合に限り `skillshare sync --force -g` を実行してください。`-g` を省くとプロジェクトが同期されます。

### グループ化された複数 Target の出力

複数の Target が同一の diff 結果を持つ場合、ノイズを減らすために 1 つのブロックにまとめられます。

```
agents, claude
  New       skill-1, skill-2

cursor
  New       skill-1

✓ codex, copilot  in sync
```

（`include`/`exclude` フィルタなどの理由で）結果が異なる Target は個別に表示されます。

## ラベル

| ラベル | 意味 | 動作 |
|-------|---------|--------|
| New | Source にあり、Target にない | `sync` が追加する |
| Restore | Target にあったが削除された | `sync` が復元する |
| Modified | 内容または target naming が変更された（copy mode）、または merge sync がリンクに置き換える、編集されていない copy mode のコピー | `sync` が更新する |
| Executable bit changed | 内容は同じだが、source のファイルに実行権限が付いた、または外れた（copy mode）。symlink を含む Skill と、マニフェストが Git で追跡されている target では表示されない | `sync` が更新する |
| Renamed | 管理対象のエントリが以前の `target_naming` による名前のまま | `sync` が名前を変更する |
| Local only, skill kept under old name | 現在の `target_naming` が付ける名前をローカルフォルダーが使っているため、Skill は以前の管理対象エントリのまま（`name (stays at old-name)` と表示） | フォルダーの名前を変えるか削除してから `sync` |
| Local override | symlink ではなくローカルコピー（編集済みの copy mode コピーを含む） | `sync --force` で置き換え |
| Orphan | マニフェストにあるが Source にない。エントリを自分のリンクに置き換えたものは含まない。たどる Source リンクが利用できない間は、sync が何も刈り取らないため表示されない | `sync` が刈り取る。copy mode では、たどれないリンクのために同期されない Skill がすべて直るまで待つ |
| Local only | Target のみに存在し、Source にない Skill フォルダ（`SKILL.md` あり） | `collect` でインポート |
| From another tool | skillshare が作成していない、Source 外の Skill へのリンク（別のツールがインストールしたものなど） | なし: sync と `collect` は触れない |

copy モードでターゲットのスクリプトから実行権限を外した場合、タイムスタンプの変更やアップグレードだけでは権限は戻りません。権限の変更が競合した場合は解消してから同期してください。ソースのリンクが切れていると、該当するスキルと削除を保留したコピーはプレビューでスキップと表示されます。

## ファイル単位の詳細

### `--stat`

各 Skill 内でどのファイルが異なるかを表示します。

```bash
skillshare diff --stat
```

```
claude
  Modified  my-skill
            + new-file.md (120 bytes)
            ~ SKILL.md (840 → 912 bytes)
            - old-file.md (64 bytes)
```

### `--patch`

変更されたファイルの完全な unified テキスト diff を表示します。

```bash
skillshare diff --patch
```

```
claude
  Modified  my-skill
            ~ SKILL.md (840 → 912 bytes)
            --- SKILL.md
            - old line
            + new line
```

`--stat` と `--patch` はどちらも `--no-tui`（プレーンテキスト出力）を暗黙的に指定します。

copy モードのターゲットでは、ファイル単位の詳細に sync がコピーしないファイル（[`ignore`](/docs/reference/targets/configuration#ignore) またはそのデフォルトパターンに一致するもの）は含まれません。

## diff が示す内容

### merge mode の Target

merge mode（デフォルト）を使う Target の場合:
- まだ Target に symlink されていない、Source 内の Skill を一覧表示する
- symlink ではなくローカルコピーとして存在する Skill を表示する
- Target 内のローカル専用の Skill を特定する（Source にない — sync で保持される）
- 別のツールの Skill へのリンクを一覧表示する（sync と `collect` は触れない）
- Source にもう存在しない Skill へのリンクを表示する（sync 時に刈り取られる）

### copy mode の Target

copy mode を使う Target の場合:
- まだ管理下にない（マニフェストにない）、Source 内の Skill を一覧表示する
- チェックサム比較による内容の変更を表示する
- Source にもう存在しない、孤立した管理下のコピーを表示する（sync 時に刈り取られる）
- ローカル専用の Skill（Source になく、管理もされていない）を特定する
- 別のツールの Skill へのリンクを一覧表示する（sync と `collect` は触れない）

### symlink mode の Target

symlink mode を使う Target の場合:
- symlink が正しい Source を指しているかを単純に確認する
- 「in sync」を表示するか、誤った symlink について警告する
- Target がまだ実フォルダーの場合は、未適用の変更として報告する。次の sync は、その中の自分で作ったファイルを Source へ移動してから、フォルダーをリンクに置き換える。失われるファイルがある場合は sync が停止し、`diff` もそのことを報告する

merge mode または copy mode の Target で、フォルダーが Source へのリンクのままになっている場合は、選択されたすべての Skill が新規として列挙されます。次の sync がそのリンクを実際のフォルダーに置き換え、中身を配置するためです。フォルダーが別のツールのリンク（dotfiles manager）である場合は、リンク先のディレクトリとして比較されます。そのリンクの行き先が存在しない場合、`diff` はすべての Skill を列挙する代わりに、その状態を報告します。

## ユースケース

### sync 前

何が変更されるかを確認します。

```bash
skillshare diff
# sync が何を行うかを確認してから:
skillshare sync
```

### ローカル Skill を見つける

Target 内に直接作成した Skill を発見します。

```bash
skillshare diff claude
# 表示: Local only  my-local-skill

skillshare collect claude  # Source にインポート
```

### 変更内容の確認

sync 前に、Skill 内で何が変更されたかを正確に確認します。

```bash
skillshare diff --patch claude   # 完全なテキスト diff
skillshare diff --stat claude    # ファイル単位のサマリー
```

### トラブルシューティング

sync ステータスに問題が表示された場合:

```bash
skillshare status          # 「needs sync」を表示
skillshare diff claude     # 何が異なるかを正確に確認
skillshare sync            # 修正する
```

## Agent Diff {#agent-diff}

`agents` キーワードを使うと、Agent Target のみを diff します。

```bash
skillshare diff agents             # すべての Agent 対応 Target
skillshare diff agents claude      # 特定の Target
skillshare diff agents --json      # JSON 出力
```

Agent diff は、不足している agent（sync が必要）、sync が刈り取る孤立したリンクと agent のコピー、ローカル専用の agent ファイルを表示します。`agents` パス設定を持つ Target のみが対象です。全リストは [Agents — 対応 Target](/docs/understand/agents#supported-targets) を参照してください。

---

## オプション

| フラグ | 説明 |
|------|-------------|
| `--project, -p` | project mode を使う |
| `--global, -g` | global mode を使う |
| `--stat` | ファイル単位の変更を表示（`--no-tui` を暗黙指定） |
| `--patch` | 完全な unified diff を表示（`--no-tui` を暗黙指定） |
| `--no-tui` | プレーンテキスト出力（インタラクティブ TUI をスキップ） |
| `--json` | JSON として出力（`--no-tui` を暗黙指定） |

## JSON 出力

```bash
skillshare diff --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "mode": "merge",
      "synced": false,
      "items": [
        {"action": "add", "name": "missing-skill", "kind": "skill", "reason": "source only", "is_sync": true},
        {"action": "modify", "name": "local-copy", "kind": "skill", "reason": "local copy (sync --force to replace)", "is_sync": true},
        {"action": "remove", "name": "my-own-skill", "kind": "skill", "reason": "local only", "is_sync": false},
        {"action": "kept", "name": "prototype", "kind": "skill", "reason": "local folder; the skill stays at _emil-design__skills__prototype", "is_sync": false}
      ],
      "include": [],
      "exclude": []
    }
  ],
  "duration": "0.045s"
}
```

`sync` がその target に対して行うことがない場合、`synced` は `true` です。`"is_sync": false` の項目（target にだけ存在するフォルダーなど）は引き続き一覧に表示されますが、`false` にはしません。テキスト出力でも、local-only フォルダーだけの target は同期済みとして扱われます。

`action` は `add`、`modify`、`remove`、`kept` のいずれかです。`kept` は、現在の `target_naming` が付ける名前をローカルフォルダーが使っているため、Skill が以前の名前のまま残り、sync がそのフォルダーに触れないことを示します。

## 関連項目

- [sync](/docs/reference/commands/sync) — Target へ同期
- [collect](/docs/reference/commands/collect) — ローカル Skill をインポート
- [status](/docs/reference/commands/status) — 概要をすばやく確認
