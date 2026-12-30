---
sidebar_position: 5
---

# enable / disable

Skill を削除せずに一時的に有効化・無効化します。

```bash
skillshare disable draft-*          # パターンで無効化
skillshare enable draft-*           # 再有効化
skillshare disable "frontend/**"    # フォルダ内のすべての Skill を無効化
skillshare disable my-skill -p      # Project mode
```

## 使うタイミング

- アンインストールせずに、Skill を sync から一時的に隠したい
- ドラフトや実験的な Skill をすべての Target でミュートしたい
- `list` の TUI から `t` キーで Skill の有効/無効を切り替えたい

## 仕組み

`disable` は `.skillignore` にパターンを追加し、`enable` はそれを削除します。無効化された Skill は Source ディレクトリには残りますが、`sync` と `collect` の対象からは除外されます。

Skill 名はその名前のフォルダにあるすべての Skill を指すため、`enable inner` は `group/inner` と `other/inner` の両方に作用します。`group/inner` のような正確なパスや `group__inner` のような flat name は、その Skill だけを指します。`enable` は名前が指す各 Skill について、そのパスの行（list TUI とダッシュボードが書き込む行）も削除するため、`enable inner` は `group/inner` も削除します。各 `✓` 行には、書き込み・削除した行が表示されます。`disable` は、その行が Skill に一致する場合は入力した名前をそのまま書き込みます。どの行にも一致しない flat name の場合は、代わりに Skill のパスを書き込みます。

トップレベル skill のパスと同じ名前は、その skill だけを指します。`/` を含まない行は任意の深さで名前に一致するため、同名のフォルダに別の skill がある場合（`matt-pocock/tdd` の隣に `tdd` がある場合など）、`disable tdd` はトップレベルだけに一致する `/tdd` を書き込みます。`enable tdd` はどちらの行も削除します。

glob 文字を含まない Skill や Agent の名前・パスが何にも一致しない場合、`disable` はルールを書き込まず、終了ステータス 1 で終了します。先頭に `!` がある名前やパスも同じです。`enable` も同様ですが、ignore ファイルにその名前の行があれば削除するため、削除済みの Skill が残した行も取り除けます。また `enable` は、末尾に `/` が付いた行が ignore ファイルにない限り、名前の末尾の `/` を無視します。

Skill と agent（`--kind agent`）の glob は、一致がなくても保存され、あとからインストールした項目にも適用されます。一致件数を表示するのは先頭に `!` がない glob だけで、0 件の場合は `!` の印が付きます。`disable --dry-run` はルールを書き込まず、その glob に一致するパスを一覧表示します。先頭に `!` があるルールは、一致する項目を再び対象に含めます。

```mermaid
flowchart LR
    DIS["skillshare disable my-skill"]
    IGN[".skillignore += my-skill"]
    SYNC["sync skips my-skill"]
    DIS --> IGN --> SYNC
```

```mermaid
flowchart LR
    EN["skillshare enable my-skill"]
    IGN[".skillignore -= my-skill"]
    SYNC["sync includes my-skill"]
    EN --> IGN --> SYNC
```

:::tip
有効化・無効化の後は、`skillshare sync` を実行して Target に変更を適用してください。
:::

## オプション

| フラグ | 説明 |
|------|-------------|
| `<name\|pattern>` | 1 つ以上の Skill 名または glob パターン（例: `draft-*`、`frontend/**`） |
| `--project, -p` | Project の `.skillignore`（`.skillshare/skills/.skillignore`）を使用 |
| `--global, -g` | グローバルの `.skillignore`（`~/.config/skillshare/.skillignore`）を使用 |
| `--dry-run, -n` | 書き込まずにプレビュー |
| `--json` | JSON として出力 |
| `--help, -h` | ヘルプを表示 |

`-p` も `-g` も指定しない場合、他のコマンドと同様にモードが自動検出されます。

## JSON 出力

`--json` は行、sync のヒント、dry-run のバナーを出力せず、JSON ドキュメントを 1 つだけ出力します。グローバルモードと Project モードのどちらでも同じです。

```bash
skillshare disable my-draft --json
```

```json
{
  "results": [
    {"name": "my-draft", "success": true, "disabled": true}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

| フィールド | 意味 |
|-------|---------|
| `results[].name` | 入力したままの引数 |
| `results[].success` | 引数が適用された、またはすでに要求した状態だった |
| `results[].disabled` | 引数が Skill を残す状態。`disable` の後は `true`、`enable` の後は `false`。パターンの場合は、テキスト出力と同じく、一致する各 Skill ではなく書き込んだルールを表します。たとえば `disable "!draft-*"` は再包含ルールを書き込み、`false` を返します。失敗した引数は、名前が指す一部の Skill が変更された場合でも、前の状態を返します |
| `results[].error` | 引数が失敗した理由（別のルールが前の状態を維持している場合など）。名前が複数の Skill を指し、一部だけがブロックされた場合、残りの Skill は変更され、メッセージは `applied to N of M;` で始まり、ブロックされた各パスとその理由が続きます |
| `results[].matched` | 先頭に `!` がない `disable` の glob の場合、テキスト出力の `(N skills matched)`（`--kind agent` では `(N agents matched)`）と同じ件数。一致が 0 件の glob も行を書き込み、`"matched": 0` を返す |
| `summary.updated` | 行が書き込まれ、失敗しなかった引数 |
| `summary.unchanged` | すでに要求した状態だった引数 |
| `summary.failed` | 失敗した引数（他の Skill が変更された名前を含む） |
| `ignore_file` | 書き込まれた ignore ファイル。`--kind agent` では `.agentignore` で終わる |
| `dry_run` | `--dry-run` のとき `true` |

引数ごとに 1 件の結果を、入力した順に返します。glob の場合は一致件数を返します。

```bash
skillshare disable "draft-*" --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

`--dry-run` は何も書き込まず、実行時と同じ結果と summary を返します。別のルールに阻まれる引数も失敗として報告しますが、終了ステータスは 0 です。glob の場合は、一致するパスを `matches` に一覧表示します（テキストのプレビューと同じ一覧です）。

```bash
skillshare disable "draft-*" --dry-run --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2, "matches": ["draft-one", "draft-two"]}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": true
}
```

すべての引数が成功または変更なしなら終了ステータス 0、いずれかの引数が失敗すると終了ステータス 1 で終了します。失敗した引数があってもドキュメントは出力され、その結果に `error` が入り、summary の `failed` に数えられます。

```json
{
  "results": [
    {"name": "draft-one", "success": false, "disabled": true, "error": "still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it"}
  ],
  "summary": {"updated": 0, "unchanged": 0, "failed": 1},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

何も書き込む前に発生したエラー（不明なフラグ、名前なし、何にも一致しない名前、設定の読み込みエラーなど）は、エラーオブジェクトだけを出力し、終了ステータス 1 で終了します。

```bash
$ skillshare disable missing --json
{"error": "no skill matches \"missing\""}
```

## 例

```bash
# 単一の Skill を無効化
$ skillshare disable my-draft
✓ my-draft  added to .skillignore

Next
  skillshare sync  apply the change

# glob パターンで無効化
$ skillshare disable "experimental-*"
! experimental-*  added to .skillignore (0 skills matched)

Next
  skillshare sync  apply the change

# 再有効化
$ skillshare enable my-draft
✓ my-draft  removed from .skillignore

Next
  skillshare sync  apply the change

# 書き込まずにプレビュー
$ skillshare disable my-skill --dry-run
  my-skill  would be added to ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# プレビューは実行時と同じ結果を示します。削除する各行（パスの行を含む）か、
# skill が変わらない理由が表示されます
$ skillshare enable inner --dry-run
  inner        would be removed from ~/.config/skillshare/skills/.skillignore
  group/inner  would be removed from ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# すでに無効化されている場合
$ skillshare disable my-draft
! my-draft  already disabled
```

## 別のルールが状態を決めている場合

`disable` と `enable` が書き込み・削除するのは 1 行だけですが、ほかのルールが Skill の状態を決めることがあります。`draft-*` のような glob、`frontend/` のようなフォルダルール、`.skillignore.local` の `!` ルール、tracked repo 自身の `.skillignore` などです。書き込み後、skillshare は指定した各 Skill や Agent を `skillshare list` が示す状態で確認します。元の状態のままなら、編集すべきファイルを示す `✗` 行を出力し、終了ステータス 1 で終了します。

```bash
$ skillshare enable draft-one

✗ could not enable draft-one: still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it
```

複数がブロックされた場合は、それぞれに `✗` 行が出ます。反映された変更はそのまま残って `✓` で表示され、操作ログには `partial` として記録されます。`disable` が書いた行が、指定したすべての Skill で `!` ルールに上書きされる場合、その行は取り除かれ、ignore ファイルは元のままになります。

glob は 1 行として追加または削除されます。一致件数はそのルール単体での件数です。一致した Skill が最終的に無効になるかどうかは、ほかのルールにも左右されます。

## フォルダ全体を無効化する

`disable`/`enable` は `.skillignore` と同じ glob 構文を受け付けるため、別途「グループ」フラグは存在しません。パターンをフォルダに向けるだけで、その中のすべての Skill が一括で切り替わります。

```bash
# frontend/ 配下のすべての Skill を無効化（深さを問わず）
$ skillshare disable "frontend/**"
✓ frontend/**  added to .skillignore (3 skills matched)

Next
  skillshare sync  apply the change

# フォルダ全体を再有効化
$ skillshare enable "frontend/**"
✓ frontend/**  removed from .skillignore

Next
  skillshare sync  apply the change
```

:::tip パターンをクォートする
シェルが `*` を skillshare に渡す前に展開してしまわないよう、フォルダのパターンは必ずクォート（`"frontend/**"`）で囲んでください。
:::

`frontend/**` は `.skillignore` に 1 行だけ書き込み、後でそのフォルダに追加したものもすべて引き続きカバーします。**同じ**パターンで `enable` を実行すると、その行が削除されます。個々の Skill を無効化したい場合は、名前で列挙してください（`skillshare disable a b c`）。glob の完全なリファレンス（`*`、`**`、`?`、`[abc]`、`!negation`、アンカー付き `/`、ディレクトリ限定の `pattern/`）については [.skillignore pattern syntax](/docs/reference/filtering#skillignore) を参照してください。

## TUI での切り替え

`skillshare list` の TUI でも Skill の有効/無効を切り替えられます。変更は即座に `.skillignore` に書き込まれます。別のルールで Skill が元の状態のままの場合、行は変わらず、キー行に CLI と同じ `✗` メッセージが表示されます。TUI やダッシュボードで Skill を有効にすると、`skillshare disable <name>` が書くフォルダ名の行も取り除かれます。ただし、その行が有効にしない別の Skill にも一致する場合は残ります。

## .skillignore はどこにある?

| モード | パス |
|------|------|
| グローバル | `~/.config/skillshare/skills/.skillignore` |
| Project | `.skillshare/skills/.skillignore` |

このファイルは最初の `disable` 実行時に自動的に作成されます。

## Agent 対応

`--kind agent` を使うと Agent の有効化・無効化ができます。この場合、`.skillignore` の代わりに `.agentignore` に書き込まれます。

```bash
skillshare disable --kind agent draft-reviewer     # Agent を無効化
skillshare enable --kind agent draft-reviewer      # 再有効化
skillshare disable --kind agent "experimental-*"   # パターンで無効化
```

`.agentignore` の各行は `.md` を含むファイル名にマッチします。`.md` なしの名前が同じファイル名の Agent を指す場合は `.md` を付けて書き込むため、`draft-reviewer` は `draft-reviewer.md` として書き込まれます。Agent の frontmatter `name` を指定した場合はそのパスを書き込むため、`rev.md` に対する `disable --kind agent critic` は `rev.md` を書き込みます。トップレベルに `critic.md` がある場合、`critic` はその Agent を指します。ない場合に、別の Agent も `critic` を宣言しているか、サブフォルダー内の `critic.md` であれば、`enable` と `disable` は何も変更せずにそれぞれのパスを一覧表示し、ステータス 1 で終了します。そのいずれかのパスを指定するか、そのファイル名の Agent すべてを対象にする場合は `critic.md` を指定してください。

| モード | `.agentignore` のパス |
|------|---------------------|
| グローバル | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

Agent 管理の背景については [Agents](/docs/understand/agents) を参照してください。

## 関連項目

- [list](./list.md) — 無効化された Skill の表示と `t` キーでの切り替え
- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — すべてのフィルタリング層
- [.skillignore](/docs/reference/filtering#skillignore) — パターン構文
- [sync](./sync.md) — 有効化・無効化後に変更を適用
- [Agents](/docs/understand/agents) — Agent の概念
