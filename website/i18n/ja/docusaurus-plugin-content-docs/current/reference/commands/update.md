---
sidebar_position: 2
---

# update

1 つ以上の skill または tracked repositories を最新バージョンに更新します。

```bash
skillshare update my-skill           # 単一の skill を更新
skillshare update ./my-skill         # ソース直下のものだけを更新
skillshare update a b c              # 複数を一度に更新
skillshare update --group frontend   # グループ内のすべての skill を更新
skillshare update team-skills        # tracked repo を更新
skillshare update --all              # すべてを更新
skillshare update my-skill --merge   # 自分の編集を残したまま upstream の変更をマージ
skillshare update agents --all       # すべての tracked/updatable agent を更新
```

`./name` では、ソース直下の `name` フォルダが tracked repo の `_name` より優先されます。

### HTTPS アーカイブの更新

`update` は記録した URL をダウンロードし、インストール時のファイルと異なる場合にのみ選択したメンバーを再インストールします。ダウンロード・展開・監査に失敗しても、インストール済みの内容は変わりません。ローカル編集は通常どおり保護されますが、アーカイブ Skill では `--merge` で編集をマージできず、`--force` は upstream の内容に戻します。クエリを含む URL からインストールした Skill には記録された URL がないため、`update` はスキップします。代わりに、その URL を `--force` と同じ `--name`・`--into` を付けて再インストールしてください。

## 使うタイミング

- tracked repository に新しいコミットがある（`check` で発見）
- インストール済みの skill に新しいバージョンが利用可能
- 元の source から skill を再ダウンロードしたい

```text
$ skillshare update pdf
✓ Update    pdf · from github.com/anthropics/skills/skills/pdf · 1.9s
✓ Audit     no findings

Next
  skillshare sync  link the changes into your targets
```

## 実行内容

### トラック対象リポジトリの場合

```mermaid
flowchart TD
    TITLE["skillshare update _team-skills"]
    S1["1. Check the branch and uncommitted changes"]
    S2["2. Pull into isolated candidate"]
    S3["3. Security audit gate"]
    S4["4. Publish audited commit"]
    TITLE --> S1 -- "clean, or already upstream files" --> S2 --> S3
    S3 -- pass --> S4
    S3 -- "At/above threshold" --> RB["Reject; checkout unchanged"]

    style RB fill:#ef4444,color:#fff
```

リポジトリの一部のフォルダーだけを追跡していて、アップストリームでそのすべてが名前変更または削除された場合、`--force` の有無にかかわらず更新は拒否され、インストール済みのバージョンが残ります。フォルダーが移動した場合は、`skillshare install <repo>//<folder> --track --force` でインストール済みのバージョンを新しいフォルダーに置き換えてください。`update --all` はそのようなリポジトリの名前を表示し、ほかを更新したうえでエラーで終了します。

### 通常の Skill の場合

リモートソースからインストールした Skill は、そのソースから再インストールされます。ローカルパスからインストールした Skill（`skillshare install /path/to/skill`）はそのパスから再コピーされるため、`update` でそこでの変更を取り込めます。パスが変更されたことは [`check`](./check.md#local-path-installs) で確認できます。`-s` または `-a` でローカルフォルダから選んだ Skill や agent も同様です。

```mermaid
flowchart TD
    TITLE["skillshare update my-skill"]
    S1["1. Read metadata"]
    S2["2. Re-install from source"]
    S3["3. Security audit gate"]
    TITLE --> S1 --> S2 --> S3
```

### CLI に付属する Skill の場合 {#cli-skills}

[`install --from-command`](./install.md#cli-skills) でインストールした Skill は、そのコマンドを再実行して更新します。CLI が見つからない、コマンドが失敗した、または結果が監査でブロックされた場合、インストール済みのコピーは変わらず、CLI のメッセージが表示されます。このコンピューターで未承認のコマンドは先に表示されます。ターミナルがない場合や `--json` を使う場合、その Skill はスキップされます。

手作業や [`collect`](./collect.md) でソースにコピーした Skill についても、Skillshare は次の CLI を認識します。

| CLI | 更新元 |
|-----|--------|
| Orca | `github.com/stablyai/orca/skills` |
| Herdr | `github.com/herdrdev/herdr/skills` |
| Herdr Core (`hc`) | `github.com/herdrdev/herdr-core/skills` |
| Rex | `rex skill setup --agent claude --autostart=false` |
| Yaak | `yaak agent install` |
| msgvault | `msgvault skills install` |
| roborev | `roborev agent skills install` |

このような Skill にインストール記録がなく、その CLI がこのコンピューターにある場合、`update <name>` と `update --all` は更新元を表示して一度だけ確認します。同意すると、手元のコピーはゴミ箱に移り、CLI の版に置き換わり、以後の更新に含まれます。`--dry-run`、`--json`、ターミナルなしの実行では Skill 名を示すだけです。GitHub から取得した Skill は、インストール済みの CLI より少し新しいことがあります。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all, -a` | すべての tracked repos/skills を更新、または `update agents --all` として使う場合はすべての agents を更新。[たどられた source リンク](../targets/configuration.md#follow_source_links)の背後にある tracked repo は、あなた自身のチェックアウトであるため警告付きでスキップされます。名前を指定して更新してください |
| `--group, -G <name>` | グループ内の更新可能なすべての skill、または agent サブディレクトリ内のすべての agent を更新 |
| `--force, -f` | 未コミットの変更と skill または agent への編集を破棄し、audit の検出結果があっても続行し、すでに upstream の commit にあるリモート skill も再インストール。記録されたブランチとは別のブランチをチェックアウトしている tracked repo は更新しません。[コンフリクトの処理](#コンフリクトの処理)を参照 |
| `--merge` | リポジトリからインストールした skill または agent のローカルの変更を残したまま、upstream の変更をそこにマージします。[upstream の変更のマージ](#merging-upstream-changes)を参照してください。`--force` とは併用できません |
| `--dry-run, -n` | 変更を加えず、上流も確認せずにプレビュー。ローカルの取得元が存在しない、または skill がなくなっている場合はエラーとして報告され、終了コードは 0 以外になります |
| `--skip-audit` | security audit gate をスキップ |
| `--audit-threshold <t>`, `--threshold <t>`, `-T <t>` | update の audit ブロックしきい値を上書き（`critical|high|medium|low|info`；省略形: `c|h|m|l|i`、加えて `crit`、`med`） |
| `--diff` | skill/repo 更新後にファイルレベルの変更サマリーを表示 |
| `--audit-verbose` | batch mode で skill ごとの詳細な audit 検出結果を表示 |
| `--prune` | 古い skill（upstream で削除済み）を警告ではなく削除 |
| `--discover` | 前回インストールまたは更新した後にソースリポジトリへ追加された skill もインストールします。[新しい Skill のインストール](#discover)を参照。`--dry-run` とは併用できません |
| `--project, -p` | カレントディレクトリの project レベルの config を使用 |
| `--global, -g` | global config を使用（`~/.config/skillshare`） |
| `--json` | JSON として出力 |
| `--help, -h` | ヘルプを表示 |

`update agents` は以下をサポートします: `--all`、`--group`、`--force`、`--merge`、`--dry-run`、`--skip-audit`、`--audit-threshold` / `--threshold` / `-T`、`--json`、加えて `--project` / `--global`。`--diff`、`--audit-verbose`、`--prune`、`--discover` は**サポートされません**。

## JSON 出力

```bash
skillshare update --all --json
```

```json
{
  "updated": 3,
  "skipped": 1,
  "security_failed": 0,
  "pruned": 0,
  "dry_run": false,
  "duration": "4.567s",
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "updated"},
    {"name": "my-skill", "type": "skill", "status": "updated"},
    {"name": "another-skill", "type": "skill", "status": "updated"},
    {"name": "local-only", "type": "skill", "status": "skipped"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

取りうる `status` の値: `updated`、`merged`、`conflict`、`skipped`、`failed`、`security_blocked`。`--discover` がインストールした新しい skill は `installed` です。項目が失敗した場合、`error` フィールドが含まれます。リモート skill がローカルの変更のためスキップされた場合は、`"error": "local changes since install"` を持つ `skipped` 項目になります。`--merge` を使うと、upstream の変更が編集内容にマージされた skill は `merged` 項目となり、更新済みとして数えられます。マージできなかった skill は `conflict` 項目となり、その `error` に競合したファイルが示され、スキップとして数えられます。自分のコミットが upstream と競合した tracked repo も、`--force` の有無にかかわらず `conflict` 項目になります。

バッチ更新でリモート skill や tracked repo がすでに upstream の commit にある場合、そのままにして `up_to_date` フィールドに数えます。件数が 0 のときはこのフィールドを省略します。

`up_to_date` と `pruned` にカウントされた skill は `items` に含まれません。

省略可能な `warnings` 配列には、指定したスキルが見つからない、ソースのリンクが切れているなど、スキルの選択時に検出した問題が入ります。`--all` がインストール済みフォルダをスキップした理由もここに入ります。そのフォルダは `skipped` に数えられ、専用の項目もあります。それ以外の警告で `skipped` の値が増えることはなく、どの警告でも正常な更新が失敗扱いになることはありません。指定した名前やグループがすべて拒否された場合、出力は理由を含む `error` だけになります。

`new_skills` には、update がインストールせずに確認済みとして記録した[upstream に追加された skills](/docs/reference/commands/check#new-skills-upstream)が `check --json` と同じ形式で入ります。`--discover` なしでは見つかった新しい skill すべて、`--discover` ありでは監査でブロックされたもの、インストールに失敗したもの、中断によりインストールされなかったものです。該当がない場合と `--dry-run` では `[]` です。以後の `update` や `check` はこれらを報告しないため、`update --json` を実行するスクリプトはこのリストで対応してください。

tracked repos が metadata に宣言されているがディスク上に存在しない場合、それぞれがスキップされた `repo` 項目として簡潔な `error`（`clone directory absent` または `files are here, Git data (.git) is missing`）と共に報告され、集計された `missing_tracked_repos` サマリーに名前と再水和（rehydration）のヒントがまとめて含まれます。

```json
{
  "updated": 0,
  "skipped": 1,
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "skipped", "error": "clone directory absent"}
  ],
  "missing_tracked_repos": {
    "names": ["_team-skills"],
    "hint": "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
  }
}
```

`missing_tracked_repos` フィールドは、欠落している tracked repos がない場合は省略されます。

update 全体が失敗した場合は 0 以外で終了し、トップレベルの `error` フィールドにメッセージが入ります。プロジェクトのないフォルダーでの `update -p --dry-run` のように開始できなかった update は、`{"error": "..."}` だけを出力します。

### Agent の JSON 出力

```bash
skillshare update agents --all --json
```

```json
{
  "agents": [
    {"name": "reviewer", "status": "updated", "source": "github.com/user/agents/reviewer.md"},
    {"name": "team/tutor", "status": "up_to_date", "source": "github.com/user/agents/team/tutor.md"}
  ],
  "dry_run": false,
  "duration": "1.234s"
}
```

取りうる agent の `status` の値には `updated`、`merged`、`conflict`、`failed`、`skipped`、`up_to_date`、`update_available`、`dirty`、`drifted`、`local`、`error` が含まれます。`error` の Agent は、リモートに到達できない、metadata を読めないなどの理由で確認できなかったものです。この場合、コマンドは Agent を最新と報告せず、0 以外の終了コードで終了します。skill と同じく、失敗した agent の update にはトップレベルの `error` フィールドにメッセージが入ります。

## Agents の更新

スタンドアロンの `.md` agents のみを更新したい場合は `agents` kind セレクターを使います。

```bash
skillshare update agents reviewer
skillshare update agents --group team
skillshare update agents reviewer -G team  # 1 つの agent と team/ 内のすべての agents を更新
skillshare update agents --all -T high
skillshare update agents --all --json
```

名前とグループは併用でき、いずれかに一致する agent がそれぞれ 1 回だけ更新されます。一致しない agent 名またはグループが 1 つでもあるとコマンド全体が失敗しますが、一致しない skill 名は、他に一致するものがあれば警告だけです。

Agent の更新は skills と同じ audit gate に従います:

- tracked agent repos は `git pull` を実行し、その後更新されたリポジトリを audit する
- metadata で紐づけられた単一ファイルの agents は source から再インストールし、staged された `.md` を audit し、成功した場合のみローカルファイルを置き換える

## 複数更新

複数の skill を一度に更新します。

```bash
skillshare update skill-a skill-b skill-c
```

更新可能な skill（tracked repos または metadata を持つ skill）のみが処理されます。見つからない skill は警告されますが失敗にはなりません。ただし、いずれかの skill が **security audit gate によってブロック**された場合、バッチコマンドは非ゼロのコードで終了します。

skill または tracked repo の更新に失敗した場合、コマンドは理由を表示し、残りの更新を続けてから終了コード 1 で終了します。`--group` と `--all` でも同じです。

### Glob パターン

skill 名は、バッチ操作のために glob パターン（`*`、`?`、`[...]`）をサポートします。

```bash
skillshare update "core-*" -p           # プロジェクト内の一致する skill を更新
skillshare update "core-*"              # core-* に一致するすべての skill を更新
skillshare update "_team-?"             # 1 文字ワイルドカード
skillshare update "core-*" "util-*"     # 複数のパターン
```

Glob パターンは、各 skill または tracked repo の**basename**（パスの最後の要素）に対してマッチします。例えば、`"react-*"` は basename が `react-hooks` であるため `frontend/react-hooks` にマッチします。

Glob マッチングは大文字・小文字を区別しません: `"Core-*"` は `core-auth`、`CORE-DB` などに一致します。

完全に一致する名前はパターンより優先されます。`b[2]` と `b2` という名前の skill がある場合、`update "b[2]"` は `b[2]` だけを更新します。

:::tip シェルの Glob 保護
シェルがカレントディレクトリのファイル名に `*` を展開してしまうのを防ぐため、glob パターンは常に引用符で囲んでください（`"core-*"`）。
:::

## グループの更新

グループディレクトリ内の更新可能なすべての skill を更新します。

```bash
skillshare update --group frontend        # frontend/ 内のすべてを更新
skillshare update -G frontend -G backend  # 複数のグループ
skillshare update x -G backend            # 名前とグループを混在
```

グループ内の（metadata や `.git` を持たない）ローカル skill は黙ってスキップされます。

グループディレクトリに一致する位置引数（repo でも skill でもない）は自動的に展開されます。

```bash
skillshare update frontend   # --group frontend と同じ
#   'frontend' is a group — expanding to 3 updatable skills
```

:::note
`--all` は skill 名や `--group` と組み合わせることはできません。
:::

## すべて更新

すべてを一度に更新します。

```bash
skillshare update --all
```

これにより以下が更新されます:
1. すべての tracked repositories（git pull）
2. source metadata を持つすべての skill（upstream が変わったときに再インストール）。複数の skill を含むフォルダは、ローカルパスからのものもリポジトリからのものも、1 つの項目として更新されます。[`--all` がスキップするフォルダ](#folders-skipped-by---all)を参照してください。

`update --all` と `update --group` はリモート skill をリポジトリごとにまとめ、各リポジトリからの取得は 1 回だけです。再インストールする skill のフォルダだけをダウンロードするため、大きなリポジトリでも更新にかかる時間はその skill の分だけです。リポジトリ全体を clone するのは、それでは足りない場合だけです。skill がリポジトリのルートにある場合、skill がリンク経由でインストールされているかフォルダ外のファイルへのリンクを含む場合、Git のバージョンやサーバーがフォルダ単位のダウンロードに対応していない場合です。フォルダが upstream で変わっていない skill には手を付けず、up to date として数えます。ただし、フォルダに symlink を含む skill は例外です。フォルダが変わらなくてもファイルが変わることがあるため、upstream の commit が進むたびに再インストールします。`.agents/skills/<name>` のようにフォルダへのリンク経由でインストールした skill は、リンク先のフォルダで比較します。1 つのコマンドで複数の skill を名前で指定した場合も同じです。すべてを再インストールするには `--force` を使います。skill が 1 つだけのときは常に再インストールします。リポジトリのサブフォルダから同じファイルを再インストールした場合は `.metadata.json` を変更しないため、Git で管理している skills source はクリーンなままです。インストール後にファイルを変更した skill は、いずれの場合も `--merge` か `--force` を付けるまでスキップされます（[コンフリクトの処理](#コンフリクトの処理)を参照）。リポジトリを取得できなかった場合、その skill は skipped として数え、リポジトリ名とエラーを示す警告を表示します。URL に含まれる認証情報は取り除かれます。

skillshare は 1 つの git checkout を同時に 1 つのプロセスだけで更新します。同じ tracked repo や git でインストールした skill を別の `update` やダッシュボードが更新中の場合、その完了を待ちます。1 分経っても終わらなければ `another skillshare process is still updating <path>` で中止します。

`pull`、`push --pull`、ダッシュボードの pull も Skill リポジトリに対して同じロックを使うため、起動時に pull する複数のターミナルは順番に実行されます。

### 出力例

```
$ skillshare update --all

✓ Audit     3 skills, no findings

✓ Updated 4, 12 up to date, 1 skipped · 6.2s

Next
  skillshare sync  link the changes into your targets
```

更新で、ソースリポジトリに追加されたもののインストールされていない skill が見つかると、サマリーの上でそれを知らせ、手を付けません。更新はそれらを確認済みとして記録するため、`check` やその後の `update --discover` には表示されなくなります。Next にはそれらを追加する `install` コマンドが表示されます。

```
  2 new skills upstream were not installed

✓ Updated 4, 12 up to date · 6.2s

Next
  skillshare sync                                          link the changes into your targets
  skillshare install github.com/acme/skills/skills/review  install review
  skillshare install github.com/acme/skills/skills/deploy  install deploy
```

### 欠落しているトラック対象リポジトリ

`.metadata.json` が tracked repo（`tracked: true`）を宣言しているが、そのクローンディレクトリがディスク上に存在しない場合 — クローンディレクトリは管理された `.gitignore` ブロック内にあるため、新しいマシンでよく発生します — `update --all` はもはや黙ってスキップしません。欠落している各リポジトリを報告し、再水和（rehydrate）の方法を案内します。

```
! 1 tracked repo with Git data missing on disk
! _team-skills  clone directory absent
  Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration
```

これは global mode と project mode（`-p`）の両方に適用されます。metadata からクローンを再作成するには、引数なしの [install](/docs/reference/commands/install) を実行してください（[Rehydrating After a Fresh Clone](/docs/understand/tracked-repositories#rehydrating-after-a-fresh-clone) を参照）。

フォルダはあるが `.git` がない tracked repo も、`files are here, Git data (.git) is missing` という理由とともに同じように報告されます。引数なしの `install` で [Git データを追加](/docs/understand/tracked-repositories#files-without-git)できます。

global mode では、checkout のない不要な宣言を `skillshare uninstall <name> -g` で削除することもできます。trash への移動はなく、trash からの復元もできません。project mode では、`skillshare uninstall <name> -p` で共有の `config.yaml` からも削除できます。

### `--all` がスキップするフォルダ {#folders-skipped-by---all}

複数の skill を含むフォルダを更新すると、ローカルパスとリポジトリのどちらから入れたものでも、フォルダ全体が置き換えられます。そのため `update --all` は、次の場合に `--force` を付けてもフォルダをそのまま残し、理由を表示します。

- インストール時になかった skill、Git リポジトリ、またはフォルダへのリンクを含む
- インストール時にあった skill がアンインストール、移動、または削除されたが、ソースにはまだある
- ディスクがマウントされていないなどの理由で、ソースに skill の一部または全部がなくなっている
- 非常に古いインストールなどで、インストール記録にファイルの一覧がない
- skill のないままインストールされている（以前のバージョンでは警告だけで可能でした）。`skillshare uninstall <name>` で削除できます

個別にインストールした別の skill を含む skill フォルダもスキップされます。先に、追加したものを別の場所に移してください。skill は `skillshare move` で移せます。フォルダ全体をソースと同じ状態にするには、名前を指定します: `skillshare update team/pack`。この場合、取り除いた skill は元に戻り、ソースからなくなった skill は削除されます。リポジトリから入れたフォルダを変更している場合は `--force` も必要です。skill を取り除くことも変更に含まれます。上の最初の項目に当たるものや、個別にインストールした skill がフォルダに含まれる場合、またはソースに skill が 1 つもない場合は、`--force` を付けても更新は拒否されます。`--group` も同じです。非常に古いインストール記録にはファイルの一覧がないため、ソースからなくなった skill も追加したものとして扱われます。これも別の場所に移してください。手動で追加した skill や Git リポジトリごとフォルダを置き換える（追加したものは削除されます）には、同じ `--into` を指定して `skillshare install <source> --force` でもう一度インストールしてください。ルートに `SKILL.md` がないローカルのコレクション全体を更新すると、編集は上書きされ、追加したファイルは削除されます。

ローカルパスから個別にインストールしたスキル（`-s` で選んだものを含む）のコピーが記録済みのハッシュと異なると、`check` は **modified** と表示します。`check <name> --diff` で変更ファイルを確認できます。コミットの記録がないため、`--merge` でも更新をスキップします。編集内容を別の場所に保存してから `update <name> --force` で置き換えてください。

ダッシュボードの **すべて更新** と **選択した項目を更新** も同じルールに従います。フォルダの行のメニューにある **更新** は、名前を指定した場合と同じくフォルダを置き換えます。

`--dry-run` は何もダウンロードしません。そのため、リポジトリから skill の 1 つがなくなっていて実際の更新ではスキップされるフォルダも、プレビューでは更新対象として表示されます。

## 展開したプラグインの Skill

展開したプラグイン（`bundles:` に記載）が追加した Skill は、プラグインと一緒に `skillshare plugin update <name>` で更新します。`skillshare update` と `skillshare check` はこれに触れません。`--all` と `--group` はスキップし、その Skill やプラグインの名前を指定すると、`plugin update`（または `plugin check`）コマンドを示すヒント付きで失敗します。プラグインと同じ名前の Skill、グループ、追跡リポジトリがあれば、そちらが優先されます。編集した Skill はプラグインと一緒に更新されなくなるため、ダッシュボードでも SKILL.md は保存できません。

## 新しい Skill のインストール（`--discover`） {#discover}

`update` は既にある skill だけを更新します。`--discover` を付けると、前回インストールまたは更新した後にソースリポジトリへ追加された skill もインストールします。

```bash
skillshare check                      # See what is new upstream
skillshare update --all --discover    # Update everything and install the new skills
skillshare update my-skill --discover # Scan only the source of my-skill
```

```text
$ skillshare update --all --discover
...

New upstream
✓ pptx  anthropics/skills · skills/pptx
✓ xlsx  anthropics/skills · skills/xlsx
! docx  anthropics/skills · skills/docx · name already in use
```

- **対象の skill。** [`check`](/docs/reference/commands/check#new-skills-upstream) が一覧表示するものと同じです。`--all` または `--group` では更新対象の skill のすべてのソースを、名前を指定した場合はその skill のソースだけをスキャンします。
- **インストール先。** 各 skill は同じソースから既にインストールされている skill の隣に入ります。それらが 1 つのフォルダを共有していればそこへ、そうでなければ skills source の最上位に入ります。
- **セキュリティ。** どの skill も `skillshare install` と同じインストールと audit を通ります。ターミナルでは、しきい値以上の検出があるとインストールを続けるか確認します。ターミナルがない場合や `--json` ではその skill をブロックし、最初の検出内容とともに `✗` と表示し（`--audit-verbose` ではすべての検出内容）、コマンドは 0 以外で終了します。しきい値未満の検出内容は、skill 名を付けて各行の下に一覧表示されます。`--skip-audit` と `-T` は更新と同じように使えます。 `--force` では、これらの skill の audit は省略されません。Next には、ブロックされた skill ごとに `skillshare install` が示されます。これは検出内容を表示し、ターミナルでは再度確認を求めます。検出内容を読んだうえで `--force` を付けてインストールすることもできます。
- **名前が使用済み。** 既にある skill と名前が同じ skill はスキップして一覧に出し、何も上書きしません。
- **一度だけ。** 更新はリポジトリの記録を進めるため、インストール済み・スキップ・ブロックされた skill は、次の `check` や `update --discover` では再び提示されません。Next には、ブロックされた skill、インストールに失敗した skill、中断によりインストールされなかった skill のインストールコマンドが示されます。スキップされたものは `skillshare install` で手動インストールできます。

`--discover` は `--dry-run` と併用できません。対象は skill で、agent とトラック対象リポジトリはスキャンされません。

## 古い Skill のクリーンアップ（`--prune`）

upstream リポジトリが skill をリネームまたは削除したり、そのフォルダーから `SKILL.md` を削除したりすると（より小さな skills に分割した場合など）、`update` はそれを**stale（古い）**として検知し、警告します。

```
Deleted upstream
! frontend/old-skill  stale — no longer in the upstream repository
  Run with --prune to remove them
```

`--prune` を追加すると、stale な skill を自動的に削除します（完全に削除されるのではなく trash に移動されます）。

```bash
skillshare update --all --prune
```

`check` も stale な skill を報告します。

```bash
skillshare check --all
# ! old-skill  stale — no longer in the upstream repository
```

複数の skill を含むフォルダが stale になるのは、フォルダ全体がリポジトリからなくなったときだけです。その場合 `--prune` はフォルダ全体をゴミ箱に移動します。変更したフォルダは `--force` を付けるまで残り、追加した skill、Git リポジトリ、フォルダへのリンクを含むフォルダは常に残ります。

:::note
tracked repositories（`_repo`）は `--prune` の影響を受けません。tracked repo が内部で skill を削除した場合、`sync` は `PruneOrphanLinks` を通じて orphan なシンボリックリンクを自動的にクリーンアップします。
:::

## セキュリティ Audit ゲート {#security-audit-gate}

Tracked 更新の公開前に、`update` は隔離された候補 checkout を監査します。承認までは既存の checkout と target リンクが旧コンテンツを提供します。

- **Tracked repos（`git pull`）** は非公開の checkout で pull と監査を実行し、有効なしきい値（`audit.block_threshold`、未設定なら `audit.profile` のレベル、デフォルトは `CRITICAL`）で承認された正確な commit を公開します。上流から再度 pull しません
- **通常の skill（再インストールパス）** は同じしきい値ポリシーを使用します
- どの更新タイプでも、確認用に risk のラベル/スコアが表示されます

```
→ risk: LOW (12/100)
```

### 対話モード（TTY） {#interactive-mode}

有効なしきい値以上の検出結果がある場合、決定を求められます。tracked repo、通常の skill、agent が対象で、`update --all` と `update --group` の各 skill も含まれます。

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Source repository link detected — may be used for supply-chain redirects (SKILL.md:5)
? Apply anyway?   Yes   No
```

- **Yes** — 検出結果があっても更新を受け入れる。検出結果は承認済みとして記録される（[承認済みの検出結果](#accepted-findings) を参照）ため、その skill の次回の更新では同じ検出結果について再度確認されない
- **No**（デフォルト） — 候補を破棄し、`Cancelled. Nothing was applied.` と表示する。インストール済みの skill または checkout は変更されない。コマンドは引き続き非ゼロのコードで終了する。`update --all` と `update --group` の最後のサマリーでは、その skill はブロックされた skill として再度表示されず、declined として数えられる

`--force` は引き続き確認なしで上書きし、`--skip-audit` は引き続きスキャンをスキップします。

### 非対話モード（CI/CD）

ターミナルがない場合や `--json` を使う場合は、何も確認されません。ブロック対象の検出結果があると候補を拒否し、非ゼロのコードで終了します。スキャンエラーでも既存の checkout と metadata は変更されず、`--force` でも上書きできません。公開は複数ファイルのアトミックな切り替えではありません。

```bash
# source を信頼している場合は audit gate をバイパスする
skillshare update --all --skip-audit
```

:::caution
`--skip-audit` は security scan を完全に無効化します。source を信頼している場合、または外部の audit プロセスがある場合にのみ使用してください。ただし、tracked repository やリポジトリ全体の Skill が、リポジトリの外や `.git` フォルダを指す symlink を含む新しい commit を取り込むことは許可しません。その update はエラーで止まり、`--force` でも上書きできません。
:::

### 承認済みの検出結果 {#accepted-findings}

`--force`（またはプロンプトで `y` と回答）で gate を上書きすると、受け入れた検出結果は `.metadata.json` の `audit_accepted` に記録されます。同じ skill の以降の更新では、それらの正確な検出結果ではブロックされなくなるため、`update --all` のたびに `--force` を繰り返す必要はありません。ダッシュボードの **Updates** タブの Force Retry も同じように記録し、どちらで受け入れた検出結果も両方で尊重されます。`skillshare audit --respect-accepted` とダッシュボードの **Audit** ページも、これらを尊重します。Audit ページでは、検出結果を 1 件ずつ承認したり、承認を取り消したりもできます。[audit — 承認済みの検出結果](/docs/reference/commands/audit#accepted-findings) を参照してください。

```
  1 previously accepted finding skipped
```

承認キーは行番号を無視し、rule、ファイル、一致したテキスト、および検出器固有の証拠を含みます。`whitespace-padding` では、パディングされた内容が変わると新しいキーになります。密度 finding の証拠には、ファイル内の対象コンテンツ全体が含まれます。新しい finding や証拠が変わった finding は再びブロックされます。これは攻撃文字列を例として正当に引用する skill（security scanner や red-team のドキュメントなど）に適し、後のバージョンの新しいペイロードも引き続き検知できます。

コマンドごとにしきい値を `--audit-threshold`、`--threshold`、または `-T` で上書きできます。

```bash
skillshare update _team-skills --threshold high
skillshare update --all -T h
```

## ファイル変更サマリー（`--diff`）

`--diff` を使うと、各更新後にファイルレベルの変更サマリーを確認できます。

```bash
skillshare update team-skills --diff
skillshare update --all --diff
```

**tracked repositories** の場合、diff は `git diff` を使用し、行レベルの統計情報を含みます。

```
Files changed
  ~ SKILL.md (+12 -3)
  + scripts/deploy.sh (+45 -0)
  - old-helper.sh (+0 -22)
  ~ utils/format.md (+5 -2)
```

**通常の skill**（リモート source からインストールされたもの）の場合、diff は再インストールの前後でファイルハッシュを比較します。

```
Files changed
  ~ SKILL.md
  + new-helper.sh
```

マーカー: `+` 追加、`-` 削除、`~` 変更。最大 20 ファイルまで表示され、それ以上は "... and N more file(s)" とまとめられます。

## コンフリクトの処理

tracked repo に未コミットの変更がある場合:

```bash
# オプション 1: まず変更をコミットする
cd ~/.config/skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update _team-skills

# オプション 2: 破棄して強制更新する
skillshare update _team-skills --force
```

`--merge` はここでは使えません。独自の変更があるリポジトリは付けてもそのまま残り、`--all` の場合も含めてその旨が表示されます。`--force` はリポジトリの未コミットの変更をすべて破棄し、監査の検出結果があっても更新を進めます。リポジトリで自分が作り、まだプッシュしていないコミットは残し、`--force` なしの `update` と同じように upstream をマージします。両方が同じ行を変更していた場合、`update` は何も変更せずにファイル名を示し、`--all` のときもエラーで終了します。checkout 内で git を使ってマージしてください。そのようなコミットがなければ、upstream が履歴を書き換えていても、`--force` はリポジトリを upstream に合わせます。

未コミットの変更がすでに upstream のファイルと同じであれば、更新は止まりません。これは、Syncthing などのファイル同期がリポジトリのファイルだけを別のマシンに運び、`.git` を運ばない場合に起こります。`update` は fetch してから checkout 全体を upstream と比較します。すべてのファイルが一致し、stage された変更がなく、checkout に独自の commit もなければ、新しい commit を監査し、ファイルを書き換えずに branch をその commit に進めて、更新済みとして報告します。それ以外の場合は更新を拒否し、自分で加えた変更を先に、残りを `(already matches upstream)` 付きで表示します。`--dry-run` は fetch しないため、このようなリポジトリも未コミットの変更ありとして報告します。監査でブロックされた場合も、ファイルは別のツールが置いたものなので checkout に残ります。

skillshare がリポジトリの git status を読み取れない場合、そのリポジトリの更新は `failed to check git status` で失敗します。`--force` を使うとこのチェックをスキップします。

tracked repo は、クローンしたブランチを記録します。`--branch` で指定したブランチ、または指定しなかった場合はリモートのデフォルトブランチです。チェックアウトが別のブランチや detached HEAD になっているとき、pull すると upstream がチェックアウト中のブランチにマージされてしまうため、`update` は pull しません。`checked out feature, tracking main` のような理由を示してそのリポジトリをスキップし、エラーで終了します。これは `--all` や `--force` を使っても同じで、`--dry-run` でも同じように報告されます。元のブランチに切り替えてから、もう一度更新してください:

```bash
cd ~/.config/skillshare/skills/_team-skills
git switch main
skillshare update _team-skills
```

`install --track --update` も同じ理由でそのリポジトリを拒否し、ダッシュボードの **Updates** タブも同じ理由を示してスキップし、[`check`](./check.md) はエラーとして報告します。ダッシュボードの追跡リポジトリ一覧には各 repo が記録しているブランチが表示され、このような repo には **別のブランチ** と表示されます。metadata にブランチが記録されていない repo は、チェックアウト中のブランチをそのまま追い続けます。

リポジトリからインストールした skill も同様に保護されます。ファイルがインストール時に記録したものと一致しなくなると、`update` はその skill をスキップして `local changes since install` と報告し、`skillshare check` は modified として一覧表示し、`skillshare check <name> --diff` は加えた変更を表示します。変更を残したい場合は別の場所にコピーしてから、破棄します。

```bash
skillshare update my-skill --force
```

`-g` または `-p` を明示すると、`update` と `check` が提案するコマンドにも引き継がれます。プロジェクト内でグローバルの変更だけを破棄するには `skillshare update my-skill --force -g` を使います。`-g` を省くとプロジェクト側の変更が破棄されます。

編集を残したまま upstream の変更も取り込みたい場合は、代わりに `--merge` を使います。[upstream の変更のマージ](#merging-upstream-changes)を参照してください。

ダッシュボードの **Updates** タブでは、その skill に **Modified locally** と、変更を表示して **Merge** または **Force overwrite local edits** を選べる **View changes** ボタンが表示されます。更新する前に **Force overwrite local edits** にチェックを入れることも、スキップされた行の **Merge** または **Force Retry** を使います。skill 自身のページから更新する場合は、変更を表示したうえで、破棄する選択肢の隣に **Merge** も表示します。`update --dry-run` は、名前を指定した場合も `--all` の場合も、その skill をスキップ対象として報告します。upstream は確認しないため、ほかの skill が upstream で変更または削除されたかどうかはプレビューではわかりません。upstream で削除された modified の skill も、`--prune` を付けても `--force` を付けるまで保持されます。

フォルダー内に別途インストールした skill がある skill は、置き換えるとその skill も削除されるため、`update` と `install --force` は置き換えを拒否します。内側の skill がプラグインの unpack によるものなら、別の `--into` を指定してプラグインをもう一度 unpack し、編集済みのコピーが残った場合は `skillshare move` で移動してください。内側のフォルダーが tracked repo なら、その変更を push またはコピーしてからアンインストールし、skill の外にもう一度インストールしてください。それ以外の場合は、内側の skill を `skillshare move` で外に移動してください。

インストール後に編集した agent も同じように保護されます。新しいバージョンが編集内容を上書きする場合、更新はスキップされます。`skillshare check agents` はその agent を `update available upstream` として報告し、`update agents` は **Modified locally** の下に一覧表示します。`skillshare update agents <name> --merge` でマージするか、ダッシュボードではスキップされた行の **Merge** または **Force Retry** を使うか、agent 自身のページから更新してください。ローカルフォルダからインストールした agent には、マージの基準になるバージョンの記録がありません。編集内容を置き換えるには `skillshare update agents <name> --force` を実行するか、ダッシュボードで **Force Retry** を使います。`update agents --force` は、upstream に変更がない場合も upstream のバージョンに戻します。

`skillshare update agents <name> --force --dry-run` で破棄される変更を確認できます。Git は追跡中のリポジトリ全体をリセットするため、選択範囲外の追跡対象ファイルに未コミットの変更があるとコマンドは停止します。先にその変更をコミットするか、stash してください。Git が無視しているファイルを含め、未追跡のファイルを上書きする場合も更新は停止します。

### upstream の変更のマージ {#merging-upstream-changes}

`--merge` は、どちらか一方を選ぶのではなく、あなたの編集と upstream の変更を組み合わせます。skill または agent のインストール時の commit を取得し、それを 3-way マージの base として、`git merge` と同様にファイル単位でマージします:

```text
$ skillshare update my-skill --merge
✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
```

- あなただけが変更したファイルはあなたの版が残り、upstream だけが変更したファイルは upstream の版になり、双方が変更したファイルは行単位でマージされます。
- 双方が同じ行を変更した場合、一方が他方の変更したファイルを削除した場合、または同じバイナリファイルを変更した場合は、何も書き込まれません。skill は元のままで、`update` は競合したファイルを一覧表示してエラーで終了します。手動で解決するか、`--force` で編集内容を破棄できます。
- クリーンにマージできた後も、その skill は upstream が公開したものとは異なるため **modified** のままです。通常の `update` は引き続きスキップし、次の `update --merge` は新しいバージョンからマージします。
- upstream がその skill に何も変更していない場合、ファイルはそのままにされ、skill は最新として報告されます。
- マージの対象はファイルだけです。skill に追加したディレクトリへの symlink や空のディレクトリは、通常の更新と同じく保持されません。
- ローカルの変更がない skill は通常どおり更新されます。`--merge` は tracked リポジトリ（`_repo`）には適用されません。そちらでは変更を commit し、`git pull` にマージさせてください。

`update --all --merge` と `update --group <name> --merge` は、modified の skill をすべてマージし、残りは通常どおり更新します。競合したものは **Not merged** の下に一覧表示されます。`--merge` は base を再構築するためにインストール時の commit を必要とします。記録されたファイルをそこから再現できない skill は `cannot rebuild the installed version to merge against` で失敗します。[たどられた source リンク](../targets/configuration.md#follow_source_links)の背後にある skill はあなた自身のチェックアウトなので、そちらでは git でマージしてください。

## 更新後

`skillshare sync` を実行して、すべての targets に変更を反映します。

```bash
skillshare update --all --diff   # ファイルレベルの変更サマリー付きで更新
skillshare sync
```

## Project Mode

project 内の skill と tracked repos を更新します。

```bash
skillshare update pdf -p              # 単一の skill を更新（再インストール）
skillshare update a b c -p            # 複数の skill を更新
skillshare update --group frontend -p # グループ内のすべてを更新
skillshare update team-skills -p      # tracked repo を更新（git pull）
skillshare update --all -p            # すべてを更新
skillshare update --all -p --dry-run  # プレビュー
skillshare update --all -p --diff     # ファイル変更サマリー付きで更新
skillshare update --all -p --skip-audit  # security audit gate をスキップ
```

### 仕組み

| タイプ | 方法 | 検出方法 |
|------|--------|-------------|
| **Tracked repo**（`_repo`） | `git pull` | `_` で始まり `.git/` ディレクトリを持つフォルダ |
| **Remote skill**（metadata 付き） | upstream が変わったときに source から再インストール | `.metadata.json` に記載されている |
| **ローカルパスからのインストール** | 記録されたパスから再コピー | `.metadata.json` に `type: local` で記載されている |
| **Local skill** | スキップ | `.metadata.json` に記載されていない |

`_` prefix は最後のパス区間でも省略可能です — `skillshare update team-skills -p` は自動的に `_team-skills` を検出し、`skillshare update devops/team-skills -p` は `--into devops` でインストールした `devops/_team-skills` を検出します。

### ロックファイル

固定されたコミットを先へ進めるのが `update -p` です。新しいコミットに移動した skill や tracked repo は、`.skillshare/skills.lock.json` 内のエントリが書き換えられます。変更のなかった skill は固定をそのまま保持します。ロックファイルをコミットしておけば、チームメンバーは次回の `skillshare install -p` で同じコミットを取得できます。[ロックファイル](/docs/understand/project-skills#lockfile)を参照してください。

`update agents --all -p` は、`.skillshare/agents.lock.json` の agent に対して同じことを行います。[プロジェクトの agent をチームで共有する](/docs/understand/agents#share-project-agents)を参照してください。

### コンフリクトの処理

未コミットの変更がある tracked repos はデフォルトでブロックされます。ただしグローバルモードと同じく、すべてのファイルがすでに upstream と一致していれば更新されます。

```bash
# オプション 1: まず変更をコミットする
cd .skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update team-skills -p

# オプション 2: 破棄して強制更新する
skillshare update team-skills -p --force
```

skillshare がリポジトリの git status を読み取れない場合、そのリポジトリの更新は `failed to check git status` で失敗します。`--force` を使うとこのチェックをスキップします。

記録されているブランチとは別のブランチをチェックアウトしている tracked repo は、[グローバルモード](#コンフリクトの処理)と同様にスキップされます。

### 典型的なワークフロー

```bash
skillshare update --all -p
skillshare sync
git add .skillshare/ && git commit -m "Update remote skills"
```

## 関連項目

- [install](/docs/reference/commands/install) — Skill をインストール
- [upgrade](/docs/reference/commands/upgrade) — CLI と built-in skill をアップグレード
- [sync](/docs/reference/commands/sync) — targets に sync
- [Project Skills](/docs/understand/project-skills) — Project mode の概念
