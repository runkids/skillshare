---
sidebar_position: 3
---

# uninstall

source ディレクトリから 1 つ以上の skill または tracked repository を削除します。Skill は trash に移動され、自動クリーンアップまで 7 日間保持されます。

このマシンにフォルダーのない Skill や tracked repo は、メタデータだけが削除されます。[フォルダーのない Skill](#skills-without-a-folder)と、下の「トラック対象リポジトリ」を参照してください。

```bash
skillshare uninstall my-skill              # 単一の skill を削除
skillshare uninstall ./my-skill            # ソース直下のものだけを削除
skillshare uninstall a b c --force         # 複数の skill を一度に削除
skillshare uninstall --all                 # すべての有効な skill を削除
skillshare uninstall --group frontend      # グループ内のすべての skill を削除
skillshare uninstall team-repo             # tracked repository を削除（_ prefix は省略可能）
```

`./name` では、ソース直下の `name` フォルダが tracked repo の `_name` より優先されます。

## 使うタイミング

- 不要になった skill を削除する（7 日間 trash に移動される）
- 使わなくなった tracked repository を整理する
- skill のグループ全体を一度にバッチ削除する
- `--all` で**すべて**の有効な skill を一度に削除する

```text
$ skillshare uninstall css-review
  frontend/css-review  ~/.config/skillshare/skills/frontend/css-review · 1 file
✓ Uninstall frontend/css-review → trash, kept 7 days

Next
  skillshare sync --global                      remove it from claude, cursor
  skillshare trash restore frontend/css-review  undo
```

## 実行内容

```mermaid
flowchart TD
    TITLE["skillshare uninstall"]
    S1["1. Resolve targets"]
    S2["2. Pre-flight checks"]
    S3["3. Confirm and move to trash"]
    TITLE --> S1 --> S2 --> S3
```

この結果 source 内で空になったフォルダーも削除されます。source フォルダー自体は常に残ります。

[CLI のインストールコマンド](./install.md#cli-skills)を使う最後の skill を削除すると、このコンピューターでのそのコマンドの承認も取り消されます。skill を復元した場合、`update` はコマンドを再び実行する前に確認します。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all` | source から**すべての**有効な skill を削除（確認が必要） |
| `--group, -G <name>` | グループ内のすべての skill を削除（前方一致、繰り返し指定可） |
| `--force, -f` | 確認をスキップし、未コミットの変更を無視 |
| `--dry-run, -n` | 変更を加えずにプレビュー |
| `--project, -p` | カレントディレクトリの project レベルの config を使用 |
| `--global, -g` | global config を使用（`~/.config/skillshare`） |
| `--json` | JSON を出力し確認をスキップ；未コミットの変更がある tracked repositories には引き続き `--force` が必要 |
| `--help, -h` | ヘルプを表示 |

## JSON 出力

```bash
skillshare uninstall my-skill another-skill --json
```

```json
{
  "removed": ["my-skill", "another-skill"],
  "failed": [],
  "skipped": 0,
  "dry_run": false,
  "duration": "0.089s"
}
```

省略可能な `record_only` 配列は、checkout または Skill のフォルダー、agent ファイルがなく、記録だけを削除した名前を `removed` から抜き出したものです。これらには trash エントリがなく、trash から復元できません。その他の正常に削除された項目は trash に移動します。`dry_run: true` では両配列は予定を表し、まだ何も削除していません。該当項目がない場合は `record_only` を省略します。 CLI の uninstall ログにも省略可能な `record_only` 部分集合が記録され、JSON プレビューではログに `dry_run: true` が付きます。

`--dry-run` と組み合わせてプレビューできます。

```bash
skillshare uninstall --all --json --dry-run
```

解決できない入力とその理由も `failed` に含まれます。dry run や、どの入力も解決できない場合も同じです。

すべての skill のアンインストールに失敗すると、コマンドは 0 以外で終了し、`error` フィールドに各 skill 名と理由が入ります。一部だけ失敗した場合は、`failed` に名前と理由が記録され、コマンドは 0 で終了します。`uninstall agents --json` は agent が 1 つでも失敗すると 0 以外で終了し、失敗した名前を `failed` に、それぞれの理由を `error` に入れます。JSON 出力は project mode（`-p`）でも使えます。

## 複数の Skill

複数の skill を 1 コマンドで削除します。

```bash
skillshare uninstall alpha beta gamma --force
```

一部の skill が見つからない場合、コマンドは**警告を出してそれらをスキップ**し、残りの削除を続行します。失敗するのは、指定したすべての skill が無効な場合のみです。

### Glob パターン

skill 名は、バッチ削除のために glob パターン（`*`、`?`、`[...]`）をサポートします。

```bash
skillshare uninstall "core-*"              # core-* に一致するすべての skill を削除
skillshare uninstall "test-?" --force      # 1 文字ワイルドカード
skillshare uninstall "core-*" "util-*"     # 複数のパターン
```

Glob マッチングは大文字・小文字を区別しません: `"Core-*"` は `core-auth`、`CORE-DB` などに一致します。

完全に一致する名前はパターンより優先されます。`b[2]` と `b2` という名前の skill がある場合、`uninstall "b[2]"` は `b[2]` だけを削除します。

:::note トップレベルのマッチングのみ
Glob パターンは source フォルダ内の**トップレベルのディレクトリ名**に対してマッチします。ネストされた skill（例: `frontend/react-hooks`）は `"react-*"` にマッチしません — サブディレクトリ内の skill を対象にするには `--group frontend` を使ってください。
:::

`--group` は `_dev-skills` のような[たどられた source リンク](../targets/configuration.md#follow_source_links)を拒否します。実際のチェックアウトからすべての skill を移動してしまうためです。リンクのエントリを削除するには `skillshare unlink _dev-skills` を使い、チェックアウトから skill を trash に移動するには skill を名前で指定してください（`skillshare uninstall _dev-skills/foo`）。

リンク先フォルダーの直下に `SKILL.md` がある場合、そのルート skill の uninstall は拒否されます。移動するとリンクが削除され、入れ子の skill もすべて見えなくなるためです。[`unlink`](./unlink.md) でリンクだけを削除してください。チェックアウトは変更されません。複数の名前、glob、`--group`、`--all` でほかの skill も選択された場合、このルート skill は警告を出してスキップされ（`--json` では `failed` に入ります）、残りは uninstall されます。

## すべて削除

`--all` を使うと、source ディレクトリからすべての有効な skill を一度に削除できます。

```bash
skillshare uninstall --all                 # 対話式の確認
skillshare uninstall --all --force         # 確認をスキップ
skillshare uninstall --all -n              # 削除対象をプレビュー
```

`--all` は、source 自身の `.skillignore` または `.skillignore.local` で無効化された skill と、それが内側にネストされている skill を残し、そのような skill を含む tracked repository やたどられた source リンクは丸ごと残します。tracked repository 自身の `.skillignore` だけで隠されている skill は、その repository に有効な skill がほかにあれば repository ごと削除されます。残った tracked repository を削除するには、内側の skill ではなく repository の名前を指定してください。

`--all` は skill 名や `--group` と組み合わせることはできません。

:::tip シェルの Glob 保護
`skillshare uninstall *` を引用符なしで実行すると、シェルがカレントディレクトリのファイル名に `*` を展開してしまいます。skillshare はこれを検知し、代わりに `--all` を使うことを提案します。ワイルドカードは常に引用符で囲む（`"*"`）か、`--all` を使ってください。
:::

## グループ削除

サブ skill を含むディレクトリを uninstall すると、skillshare はそれを自動的に**グループ**として検知し、確認を求める前にパスと含まれる skill の数を表示します。

```
  feature-radar  ~/.config/skillshare/skills/feature-radar · group, 5 skills
? Uninstall group feature-radar? moved to trash for 7 days   Yes   No
```

`--group` フラグは、**前方一致**を使ってディレクトリ配下のすべての skill を削除します。

```bash
# frontend/ 配下のすべての skill を削除
skillshare uninstall --group frontend

# ネストされた skill も削除: frontend/react/hooks, frontend/vue/composables
skillshare uninstall --group frontend --force

# 削除対象をプレビュー
skillshare uninstall --group frontend --dry-run
```

複数の skill を含むローカルフォルダ（`skillshare install ./pack --into team`）のように、1 つの単位としてインストールしたフォルダは、追跡リポジトリを含む場合を除き 1 項目として扱われます。`--group team` は `team/pack` を 1 項目として表示し、中身ごと削除します。`skillshare trash restore team/pack` ですべて復元できます。

グループ削除が適用される場合（自動検出されたディレクトリグループを含む）、削除された各メンバーのインストール記録も `.metadata.json` から削除され、project mode では `.skillshare/config.yaml` の `skills:` リストからも削除されます。

位置引数の名前と `--group` を組み合わせることができ、`-G` を複数回使うこともできます。

```bash
# 名前とグループを混在させる
skillshare uninstall standalone-skill -G frontend -G backend --force

# 重複は自動的に排除される
skillshare uninstall frontend/hooks -G frontend --force  # hooks は 1 回だけ削除される
skillshare uninstall frontend frontend/hooks --force  # hooks を含む frontend を 1 回だけ削除
```

## プラグインバンドルの Skill

展開済みプラグインバンドルが所有する Skill は、そのバンドルが `bundles:` に残っている間は uninstall できません。次の `skillshare plugin update` で再びインストールされてしまうためです。`--force` でも回避できません。コマンドは次のように失敗します。

```text
skill "alpha" comes from unpacked plugin bundle "own-probe" and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name own-probe --skills <the skills to keep>
```

ダッシュボードでは、これらの Skill の Uninstall は表示されません。代わりに Plugins ページのプラグインメニューから「Choose skills and MCP servers…」を選びます。API は `bundle_skill` コードで拒否します。

複数の名前、glob、`--group`、`--all` を指定した場合、バンドルの Skill は警告を出してスキップされ（`--json` では `failed` に入ります）、残りは uninstall されます。`plugin remove` でバンドルを削除した Skill は通常の Skill として uninstall できます。

## フォルダーのない Skill {#skills-without-a-folder}

`skillshare install` がソースに接続できなかった場合などに、記録はあるがフォルダーのない Skill が残ることがあります。`frontend/hooks` のように記録されたフルパスを指定して `skillshare uninstall <name>` を実行すると、記録と監査の承認だけが削除されます。Skill のファイルは削除されず、trash にも移動しないため、`trash restore` では元に戻せません。`frontend/hooks/extra` のように、そのパスの下に記録された Skill は残ります。Glob、`--all`、`--group` はこれらの記録を選択しません。

project mode では、同じコマンドが `.skillshare/config.yaml` のエントリと `.skillshare/skills.lock.json` の固定を削除します。その Skill や tracked repo をこのマシンに一度もインストールしていない場合も同様です。どちらのファイルも共有されるため、チームメイトの環境にもインストールされなくなります。

Skill を手動で別のフォルダーに移動し、内容を編集していない場合、`uninstall` は古い名前から移動先のフォルダーを見つけ、記録とともに trash に移動します。編集していた場合は記録だけが削除され、フォルダーは残ります。

## トラック対象リポジトリ

既存の checkout（Git checkout へのリンクを含む）の場合:

- 未コミットの変更を確認します（上書きするには `--force` を使用）。リポジトリを含むフォルダを選んだ場合や `--all` の場合も確認し、変更があればそのフォルダ全体を残します
- skillshare がリポジトリの git status を読み取れない場合は `failed to check git status` で失敗します。バッチ内の他の項目は引き続き削除され、`--force` を使うとこのチェックをスキップします
- `.gitignore` からエントリを自動的に削除します
- uninstall 時に `_` prefix は省略可能です
- `--into` でインストールしたリポジトリは `devops/_team-skills` のようにパスで指定します
- `--into` のリポジトリも末尾の `_` を省略できます。`devops/team-skills` は `devops/_team-skills` を指定します。入力したパスに既存の Skill やフォルダがある場合はそちらを優先するため、リポジトリを削除するには `_` を含むパスを指定してください。短い名前が複数に一致する場合は失敗し、完全なパスが必要です。
- 追跡リポジトリ内の Skill やフォルダは、`--force` を付けても単独では削除できず、`inside a tracked repo; uninstall the repo instead` で失敗します。followed source link 配下の Skill は 1 つずつ削除できます

```bash
skillshare uninstall _team-skills        # prefix 付き
skillshare uninstall team-skills         # prefix なし（自動検出）
skillshare uninstall _team-skills --force # 未コミットの変更があっても強制削除
skillshare uninstall devops/_team-skills # --into devops でインストールしたリポジトリ
skillshare uninstall devops/team-skills  # 同じリポジトリ（このパスが既に存在する場合を除く）
```

- Global mode では、checkout のない tracked 宣言（パスが存在しない、通常フォルダ、Git checkout ではないリンク）を名前で明示して削除できます。ソースへの接続は不要で、アクセスできない場合も使えます。記録と監査の承認記録だけを削除し、その場所の内容と `.gitignore` は変更しません。Git の確認も trash への移動もなく、`trash restore` では元に戻せません。`skillshare uninstall devops/_team-skills -g` のように `_` を含む正式名または記録された完全なパスを指定してください。省略名は既存の Skill やフォルダを選択することがあります。glob、`--all`、`--group` は checkout のない宣言を選択しません。 project mode については[フォルダーのない Skill](#skills-without-a-folder)を参照してください。

checkout を手動で削除しても global の宣言は残ります。宣言の削除ではなく復元を望む場合は、ソースにアクセスでき、復元先が空いているか、[`.git` のないリポジトリのファイル](/docs/understand/tracked-repositories#files-without-git)がある状態で `skillshare install -g` を実行してください。その後の `install` や reconcile が宣言のパスにある追跡対象の非 checkout リンクを走査すると、通常の記録（`Tracked=false`）に正規化されます。その後の通常の uninstall はその場所の内容を trash に移動します。通常フォルダ、存在しないパス、追跡しないリンク、利用できないリンクはこの正規化の対象外です。

ファイルを手動で削除した agent や tracked agent repo の記録も残り、`install -g` で元に戻ります。`skillshare uninstall agents <name>`、`--group`、`--all` はこの記録も削除し、trash には何も移動しません。名前が同じだけの別の agent はそのまま残ります。`--all` は `.agentignore` で無効化された agent の記録を残します。

## 例

```bash
# 単一の skill を削除
skillshare uninstall my-skill

# 複数の skill を削除
skillshare uninstall skill-a skill-b skill-c --force

# すべての有効な skill を削除
skillshare uninstall --all
skillshare uninstall --all --force
skillshare uninstall --all -n              # プレビュー

# グループで削除
skillshare uninstall --group frontend --force

# 削除をプレビュー
skillshare uninstall my-skill --dry-run
skillshare uninstall --group frontend -n

# tracked repository を削除
skillshare uninstall team-repo

# 名前とグループを混在させる
skillshare uninstall my-skill -G frontend --force
```

## 安全性

uninstall された skill は完全に削除されるのではなく、**trash に移動**されます。

- **場所:** `~/.local/share/skillshare/trash/`（global）または `.skillshare/trash/`（project）
- **保持期間:** 7 日間、その後自動的にクリーンアップされる
- **再インストールのヒント:** skill がリモート source からインストールされたものである場合、再インストールコマンドが表示される
- **復元:** trash から復元するには `skillshare trash restore <name>` を使用

単一 skill（詳細表示）:

```
  my-skill  ~/.config/skillshare/skills/my-skill · 2 files
✓ Uninstall my-skill → trash, kept 7 days

Next
  skillshare sync --global                          remove it from claude, cursor
  skillshare trash restore my-skill                 undo
  skillshare install github.com/user/repo/my-skill  reinstall it later
```

複数 skill（バッチ）:

```
Failed
✗ bad-skill  failed to move to trash: ...

Removed
✓ pdf       skill
✓ tdd       skill
✓ security  group, 2 skills

! Uninstalled 3, 1 failed · 0.1s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

大規模なバッチでは、簡略化されたフォーマットが使われます。

```
Failed
✗ bad-a     failed to move to trash: permission denied
✗ bad-b     failed to move to trash: permission denied

Removed
✓ 920 uninstalled

! Uninstalled 920, 2 failed · 1.2s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

誤って uninstall した skill を復元するには:

```bash
skillshare trash list                  # trash の内容を確認
skillshare trash restore my-skill      # source に復元
skillshare sync                        # targets に sync し直す
```

## Uninstall 後

`skillshare sync` を実行して、すべての targets から skill を削除します。

```bash
skillshare uninstall old-skill
skillshare sync  # Claude、Pi などから削除
```

## Project Mode

project の `.skillshare/skills/` から skill または tracked repos を uninstall します。

```bash
skillshare uninstall my-skill -p                  # skill を削除
skillshare uninstall a b c -p -f                  # 複数の skill を削除
skillshare uninstall --all -p -f                   # すべての有効な project skill を削除
skillshare uninstall --group frontend -p -f        # グループを削除
skillshare uninstall team-skills -p                # tracked repo（_ prefix は省略可能）
```

project mode では、uninstall は以下を行います:
- skill ディレクトリを `.skillshare/trash/` に移動（7 日間保持）
- `.skillshare/config.yaml` の `skills:` リストから skill のエントリを削除（remote skill の場合）
- `.skillshare/.gitignore` からエントリを削除（remote/tracked skill の場合）
- `.skillshare/skills.lock.json` から skill の固定を削除（グループの場合は、その配下のすべての固定）
- tracked repos の場合: 未コミットの変更を確認し、git status を読み取れない場合は失敗（どちらも `--force` で上書き可能）
- `_` prefix は省略可能 — 自動検出される
- `--into` でインストールしたリポジトリも global mode と同じです。`devops/team-skills -p` は `devops/_team-skills` を指定し、追跡リポジトリ内の Skill やフォルダは単独では削除できません

```bash
skillshare uninstall pdf -p
skillshare sync
git add .skillshare/ && git commit -m "Remove pdf skill"
```

## Agent サポート

skill の代わりに agents を uninstall するには `uninstall agents` を使用します。

```bash
skillshare uninstall agents tutor              # agent を削除
skillshare uninstall agents tutor reviewer -f  # 複数の agent を削除
skillshare uninstall agents _team-agents       # Remove a tracked agent repo
skillshare uninstall agents --all              # すべての agent を削除
```

Agent の uninstall は skill と同じ trash-and-retain の挙動に従います（trash に移動され、7 日間保持）。`--all` は `.agentignore` で無効化された agent をそのまま残します。削除するには名前を指定するか `--group` を使います。agent のパス（`archive/reviewer`）または flat name を指定すると、無効化されていてもその agent が選ばれ、両方が一致する場合はパスが優先されます。複数の agent が共有する agent 名だけを指定した場合は、有効な agent が優先されます。背景情報は [Agents](/docs/understand/agents) を参照してください。

プロジェクトでは、agent のファイルがこのマシンにない場合でも、`config.yaml` の `agents:` と `agents.lock.json` からもその agent を削除します。両方をコミットすると、チームメイトに届かなくなります。

tracked agent repo は repo 単位で削除されるため、repo 名を指定します（`_team-agents`。`_` は省略可能）。repo 内の agent を 1 つだけ削除することはできず、`--group` で repo 内のサブフォルダーを指定することもできません。skill と同様に、コミットされていない変更がある repo には `--force` が必要です。`--json` だけではこの確認は省略されません。`--all` は、有効な agent が 1 つでもある tracked repo を、その中の無効化された agent も含めて削除します。有効な agent がない repo は残ります。

## 関連項目

- [install](/docs/reference/commands/install) — Skill をインストール
- [list](/docs/reference/commands/list) — インストール済みの skill を一覧表示
- [trash](/docs/reference/commands/trash) — trash に入った skill を管理
- [Project Skills](/docs/understand/project-skills) — Project mode の概念
- [Agents](/docs/understand/agents) — Agent の概念
