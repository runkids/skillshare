---
sidebar_position: 3
---

# check

変更を適用せずに、トラッキング対象のリポジトリとインストール済み Skill の更新有無を確認します。

```bash
skillshare check                      # すべてのリポジトリと Skill を確認
skillshare check my-skill             # 単一の Skill を確認
skillshare check ./my-skill           # ソース直下のものだけを確認
skillshare check a b c                # 複数の Skill を確認
skillshare check --group frontend     # frontend/ 配下のすべての Skill を確認
skillshare check x -G backend         # 名前とグループを混在させる
skillshare check --json               # 機械可読な出力
skillshare check my-skill --diff      # インストール後に Skill へ加えた変更を表示
```

## 使うタイミング

### 更新前に

`update` を実行する前に、何が変わるかをプレビューする。

```bash
skillshare check         # 更新があるものを確認
skillshare update --all  # 更新を適用
skillshare sync          # 変更を配布
```

### CI/CD パイプライン

CI 内で古くなった Skill を確認する。

```bash
result=$(skillshare check --json)
# JSON をパースして古い Skill を検出する
```

## 終了ステータス

確認した項目のいずれかが `error` の場合（リモートに接続できない、ローカルのソースが存在しないなど）、`check` はコード `1` で終了します。更新あり、Stale、ローカルの変更だけでは失敗になりません。`--json` 使用時も stdout にすべての結果を出力します。各項目の `status` と `message` を確認してください。指定した名前やグループに確認対象がひとつもない場合、`check` はコード `1` で終了し、`--json` では結果の代わりに `{"error": "..."}` を出力します。`--json` 使用時、一部の名前だけがスキップされた場合、その名前は結果の `warnings` 配列に含まれます。`--json` 使用時のその他の失敗（無効なフラグの組み合わせや設定ファイルがない場合など）も、同じ `error` オブジェクトで報告されます。プロジェクトモードで skill を確認する場合は、`.skillshare/skills.lock.json` を読み取れない場合も、何も確認せずにコード `1` で終了します。

`--exit-code` を指定すると、すべての項目を確認できた場合でも、最新でないものがあれば終了コード `1` で終了します。対象は、利用可能な更新、stale またはローカルで変更された Skill、遅れている・未コミットの変更がある・存在しない追跡リポジトリです。除外されるのは状態が `local`（比較対象なし）の項目だけです。ローカルパスからインストールした Skill のソースが変更された場合は利用可能な更新として数えます。`check agents` と `check --all` でも同様で、インストール後にファイルが変更された agent も対象です。`--json` と併用でき、`--diff` とは併用できません。

## 実行内容

`check` は Source ディレクトリを調べ、以下について更新状況を報告します。

1. **トラッキング対象のリポジトリ** — origin から fetch し、何コミット遅れているかを表示。記録されているブランチとは別のブランチをチェックアウトしているリポジトリは、[`update`](./update.md#コンフリクトの処理) がスキップするため、`checked out feature, tracking main` のようなメッセージとともに `"status": "error"` と報告されます。[リンクしたチェックアウト](./link.md)は、記録されているブランチと別のブランチにいる場合や、未コミットの変更がなく origin に同名のブランチがない場合、代わりに `"status": "local"` と報告されます。その場合は `not checked: checked out feature, tracking main` のようなメッセージで理由が示され、失敗にはなりません
2. **メタデータ付きのインストール済み Skill** — インストール済みのバージョンをリモートの HEAD と比較。異なる場合でも、リポジトリのサブフォルダからインストールした Skill は、そのサブフォルダが変わっていなければ up to date です
3. **Stale な Skill** — アップストリームリポジトリからサブディレクトリ、またはその中の `SKILL.md` が削除された Skill を検出
4. **ローカルで変更された Skill** — リポジトリからインストールした Skill のファイルを、インストール時に記録したファイルと比較し、ファイルを編集・追加・削除していた場合は `"status": "modified"` を報告
5. **ローカルパスからのインストール** — インストール元のパスにあるファイルを、インストール時に記録したファイルと比較（[ローカルパスからのインストール](#local-path-installs)を参照）
6. **ローカルの Skill** — インストールメタデータのない Skill を「local source」としてマーク（比較対象がない）
7. **Skill レベルの `targets` 検証** — SKILL.md の `targets` フロントマターフィールドにある未知の Target 名について警告
8. **upstream で追加された skill** — 前回インストールまたは更新した後にソースリポジトリへ追加された skill を一覧表示します（[upstream で追加された Skill](#new-skills-upstream) を参照）
9. **HTTPS アーカイブの Skill** — 記録した URL ごとに一度だけダウンロードし、各 Skill のインストール時のファイルをそのメンバーの現在のファイルと比較します。アーカイブの再パックや他のメンバーの変更は報告せず、アーカイブにないメンバーはエラーになります。`check <name> --diff` は行単位の差分なしで変更ファイルを一覧表示します。クエリを含む URL からインストールした Skill には記録された URL がないため、チェックしません
10. **CLI に付属する Skill** — コマンドを実行するのは [`update`](./update.md#cli-skills) だけなので、チェックしません。行には実行するコマンドが表示されます

`update` とは異なり、`check` はファイルを一切変更しません。

## ローカルパスからのインストール {#local-path-installs}

ローカルパスから個別にインストールしたスキル（`-s` で選んだものを含む）のコピーが記録済みのハッシュと異なると、`check` は **modified** と表示します。`check <name> --diff` で変更ファイルを確認できます。コミットの記録がないため、`--merge` でも更新をスキップします。編集内容を別の場所に保存してから `update <name> --force` で置き換えてください。

ディスク上のディレクトリからインストールした Skill（`skillshare install /path/to/skill`）は、そのパスとコピーした各ファイルのハッシュを記録します。`check` はそのパスのファイルを再度ハッシュ化し、次のように報告します。

- **up to date** — ファイルがインストール時と一致している
- **update available** — インストール元のパスでファイルが変更、追加、または削除された
- **error** — インストール元のパスが存在しない（`local source not found: <path>`）

これは、App バンドル内の Skill のように、別のアプリケーションが配布・更新する Skill に便利です。

```bash
skillshare install /Applications/Surge.app/Contents/Resources/Skills/surge

# App の更新後:
skillshare check surge     # → Update available
skillshare update surge    # パスから再コピーし、セキュリティ監査を実行
skillshare sync
```

ファイルハッシュが記録される前にインストールされた Skill は、update または再インストールするまで「local source」のままです。 Project mode では、相対パス（`./vendor/my-skill` など）は project root を基準に解決されます。

ダッシュボードまたは `install -s` で、子 Skill を含むディレクトリのルートを選ぶと、そのルートの `SKILL.md` だけがコピーされます。その場合 `check` は `SKILL.md` だけを比較し、`update` も `SKILL.md` だけを再コピーします。

ローカルフォルダから選んだ Skill と agent（`skillshare install ./pack -s pdf -a tutor`、またはダッシュボードでの選択）は、そのフォルダ内の元のファイルと比較されます。選んだ Skill の内側にある別の Skill は対象外です。`check` は無視し、`update` もコピーしません。

## upstream で追加された Skill {#new-skills-upstream}

skill は、今ソースリポジトリにあり、インストールされておらず、前回そのソースからインストールまたは更新した時点ではリポジトリになかった場合に「新規」と数えられます。`check` はこれらを **New upstream** セクションに一覧表示し、最後の行にも数えます。`skillshare update --all --discover` がそれらをインストールします（[新しい Skill のインストール](/docs/reference/commands/update#discover)を参照）。

skill をインストールまたは更新するたびに、その時点でリポジトリが持っていた skill が記録されます。`check` はリポジトリの現在の一覧をこの記録と比べるため、次のようになります。

- 複数の skill があるリポジトリからインストールしたとき選ばなかった skill は新規ではありません。リポジトリには最初からあったものです。
- この記録ができる前にインストールしたソースは、次にインストールまたは更新するまで何も報告しません。
- `--discover` なしの更新は記録を進めるため、それらの skill は二度と一覧に出ません。
- トラック対象リポジトリ（`_repo`）と agent は対象外です。トラック対象リポジトリは中の skill をすべてチェックアウトします。
- シンボリックリンク経由でしか到達できない skill は、`check` も `--discover` も報告しません。

`check` は更新確認のために取得済みのリポジトリ一覧から見つけるので、追加のリクエストは発生せず、何もインストールしません。新しい skill は `--exit-code` の対象になりません。

## 出力例

```
$ skillshare check
! _shared-rules   3 commits behind
! _design-system  uncommitted changes · 2 commits behind
! commit          update available · github.com/anthropics/skills
! old-helper      stale — no longer in the upstream repository

New upstream
  pptx  anthropics/skills · skills/pptx
  xlsx  anthropics/skills · skills/xlsx

! Updates available for 1 repo, 1 skill, 2 up to date, 1 local skipped, 1 stale, 1 repo with uncommitted changes, 2 new upstream · 3.4s

Next
  skillshare update --all            pull the updates
  skillshare update --all --prune    remove stale skills
  skillshare update --all --discover also install the 2 new skills
```

## 特定の Skill を確認する

すべてをスキャンする代わりに、名前を指定して 1 つ以上の Skill を確認できます。

```bash
skillshare check my-skill                # 単一の Skill
skillshare check skill-a skill-b         # 複数の Skill
```

`follow_source_links: true` の場合、たどられた Git チェックアウトもリンク名で確認できます。例: `skillshare check _dev-skills`。

グループディレクトリ内の更新可能な Skill をすべて確認するには `--group` / `-G` を使います。

```bash
skillshare check --group frontend        # frontend/ 配下のすべての Skill
skillshare check -G frontend -G backend  # 複数のグループ
skillshare check my-skill -G frontend    # 名前とグループを混在させる
```

位置引数がリポジトリや Skill そのものではなくグループディレクトリに一致する場合、自動的に展開されます。

```bash
skillshare check frontend               # グループとして自動検出
```

メタデータのない Skill（ローカルのみ）は、グループ展開時にスキップされます。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all` | Skill に加えて Agent も確認。名前や `--group` とは併用不可 |
| `--group`, `-G` `<name>` | グループ内の更新可能な Skill をすべて確認（繰り返し指定可） |
| `--project`, `-p` | Project レベルの Skill（`.skillshare/`）を確認 |
| `--global`, `-g` | グローバルの Skill（`~/.config/skillshare`）を確認 |
| `--json` | JSON として出力（スクリプト/CI 向け） |
| `--diff` | 指定した Skill について、インストール後に変更された各ファイルを、インストール済みバージョンとの行 diff で表示します。名前または `--group` が必要で、`--json` とは併用できません |
| `--exit-code` | 最新でない項目が 1 つでもあれば終了コード `1` で終了します（CI 向け）。`--diff` とは併用できません |
| `--help`, `-h` | ヘルプを表示 |

:::tip 自動検出
`--project` も `--global` も指定しない場合、skillshare は自動検出します。カレントディレクトリに `.skillshare/config.yaml` が存在すれば Project mode、それ以外はグローバルモードになります。
:::

## JSON 出力

```bash
skillshare check --json
```

```json
{
  "tracked_repos": [
    {"name": "_team-skills", "status": "up_to_date", "behind": 0, "branch": "main"},
    {"name": "_shared-rules", "status": "behind", "behind": 3, "branch": "develop"}
  ],
  "skills": [
    {"name": "pdf", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "up_to_date", "installed_at": "2024-06-01T10:00:00Z"},
    {"name": "commit", "source": "anthropics/skills", "version": "x9y8z7w",
     "status": "update_available", "installed_at": "2024-05-15T08:30:00Z"},
    {"name": "old-helper", "source": "anthropics/skills", "version": "d4e5f6g",
     "status": "stale", "installed_at": "2024-03-10T09:00:00Z"},
    {"name": "my-review", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "modified", "installed_at": "2024-06-01T10:00:00Z",
     "message": "local changes since install"},
    {"name": "local-skill", "source": "", "version": "",
     "status": "local", "installed_at": "2024-04-20T12:00:00Z"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

`new_skills` は[upstream で追加された skill](#new-skills-upstream)の一覧で、ない場合は `[]` です。各項目は skill の `name`、リポジトリの clone URL（`source`）、リポジトリ内のフォルダ（`path`。リポジトリのルートでは `.`）を持ち、ソースがデフォルトブランチでない場合は `branch` が加わります。

`"status": "error"` の Skill には、原因がわかる場合に `message` フィールドが含まれます（例: `"message": "local source not found: /path/to/skill"`）。

## ステータス表示

| アイコン | 意味 |
|------|---------|
| `✓` | 最新 |
| `⬇` | 更新あり（トラッキング対象のリポジトリ: 遅れているコミット数、Skill: 新しいバージョン） |
| `⚠` | Stale — アップストリームでサブディレクトリまたはその `SKILL.md` が削除またはリネームされた |
| `!` | 未コミットの変更がある（tracked repo）、またはインストール後にローカルで変更がある（skill） |
| `•` | ローカルソース（比較対象のインストールメタデータがない） |

:::info Stale な Skill
Skill のサブディレクトリがアップストリームでリネームまたは削除された場合や、Skill が小さな Skill に分割されてサブディレクトリに `SKILL.md` がなくなった場合、`check` はそれを **stale** として報告します。stale な Skill を掃除するには `update --prune` を使用してください。
:::

:::info Git からインストールしてローカルで変更した Skill
インストール後に編集した Skill は、upstream に新しいバージョンがあっても **modified** と報告され、その `message` は `update available upstream` で終わり、`--json` では `"upstream_changed": true` になります。`update` は `skillshare update <name> --merge`（変更を残したまま upstream の変更をマージします）または `skillshare update <name> --force`（変更を破棄して再インストールします）を実行するまで手を付けません。OS のメタデータファイル（`.DS_Store`、`Thumbs.db`、`desktop.ini`）はローカルの変更として数えません。

先に変更内容を確認するには、`skillshare check <name> --diff` を実行します。Skill がインストールされた commit を取得するため、upstream が先に進んでいても diff にはあなたの編集だけが表示されます:

```
! my-skill  2 files changed since install
            modified SKILL.md
                # My Skill
              - Run the tests.
              + Run the tests with -race.
            added NOTES.md
              + my notes
```
:::

:::tip モノレポでの挙動
サブディレクトリからインストールされた Skill については、`check` はそのディレクトリ自体が変更された場合にのみ「update available」を報告します。リポジトリの無関係な部分に新しいコミットがあっても報告されません。`.agents/skills/<name>` のようにフォルダへのリンク経由でインストールした Skill では、リンク先のフォルダが対象です。
:::

## Project mode

```bash
skillshare check -p                    # すべての Project の Skill を確認
skillshare check -p my-skill           # 特定の Project の Skill を確認
skillshare check -p --group frontend   # Project のグループを確認
skillshare check -p --json             # Project 向けの JSON 出力
```

## Agent 対応

`skillshare check agents` は確認対象を Agent のみに絞り、Agents source ディレクトリ内の `.md` ファイルについて drift と更新状況を報告します。

```bash
skillshare check agents              # すべての Agent を確認
skillshare check agents reviewer -G team  # 1 つの Agent と team/ 内のすべての Agent を確認
skillshare check agents --json       # Agent 向けの JSON 出力
skillshare check agents -p           # Project の Agent を確認
skillshare check --all               # Skill と Agent をまとめて確認
```

名前と `--group` による Agent の選択は [`update agents`](/docs/reference/commands/update) と同じです。いずれかに一致する Agent はそれぞれ 1 回だけ確認され、どの Agent にも一致しない名前またはグループが 1 つでもあると、確認を始める前に終了コード `1` で終了します。

各 Agent はインストール元のブランチまたはローカルフォルダと比較されます。そのブランチが進んでいても Agent のファイルが変わっていなければ、up to date のままです。インストール後に編集した Agent は drifted として報告されます。upstream にも新しいバージョンがある場合、その `message` は `update available upstream` で終わり、`--json` では `"upstreamChanged": true` が設定され、`skillshare update agents <name> --merge` でマージできます。以前の `update agents` によって記録された source が失われた Agent は `error` を報告し、再インストールを求めます。[トラブルシューティング](/docs/troubleshooting/common-errors#agent-source-lost)を参照してください。

`agents` 引数も `--all` も指定しない場合、`check` は Skill のみを対象にします（デフォルトの挙動）。背景については [Agents](/docs/understand/agents) を参照してください。

`--all` を指定すると、Skill と Agent を一度に確認します。テキスト出力は Skills と Agents のセクションに分かれ、`--json` では `tracked_repos` と `skills` に加えて `agents` 配列が出力され、`--exit-code` は両方を数えます。`--all` は名前や `--group` と併用できません。

## 関連項目

- [update](/docs/reference/commands/update) — 更新を適用
- [list](/docs/reference/commands/list) — インストール済みの Skill を表示
- [status](/docs/reference/commands/status) — sync 状態を表示
- [Agents](/docs/understand/agents) — Agent の概念
