---
sidebar_position: 3
---

# install

GitHub リポジトリ、git URL、またはローカルパスから Skill を追加します。

Tracked repo の Agent 別コピーが少数の論理 Skill を表す場合、`Found N skills, M variants` と表示します。すべての物理バリアントを Source に保持し、merge/copy Sync は一致する Agent の指示を選択します。

### HTTPS アーカイブ {#https-zip-archives}

```bash
skillshare install https://host/pack.zip -s brief --into legal
```

URL のパスは `.zip`、`.tar`、`.tar.gz`、`.tgz` のいずれかで終わる必要があります。形式はダウンロードしたバイト列で判定するため、URL の拡張子と実際の形式が一致していなくてもかまいません。アーカイブは通常の Skill 探索・選択（`-s`、`--name`、`--into`）・セキュリティ監査を通ります。ダウンロードは 10 MiB、展開は 25 MiB と 1,000 エントリが上限で、[環境変数](../appendix/environment-variables.md#archive-limits)でこれらの上限を引き上げられます。安全でないパス、リンク、`.git` エントリを含むアーカイブは拒否します。URL またはアーカイブ内のメンバーから取った既定名は有効な Skill 名に変換します（`brief-1.0.0` は `brief-1-0-0`）。

メタデータには URL、`#skill=<path>` 形式の選択メンバー、インストールしたファイル全体のハッシュを記録します。[`check`](./check.md) と [`update`](./update.md) は新たにダウンロードしたメンバーのファイルから同じハッシュを求めて比較するため、アーカイブの再パックや他のメンバーの変更は更新とみなしません。アーカイブソースは Skill のみをインストールし、Git の追跡や参照指定には対応しません。新しいファイル名で公開されたバージョンは、その新しい URL からインストールします。

署名付きダウンロードリンクのようにクエリ（`?…`）を含む URL はトークンを含むことがあるため、メタデータにもプロジェクト設定にも書き込みません。Skill は警告付きで、管理対象外のコピーとしてインストールされます。そのパスにあった以前の記録やプロジェクト設定のエントリは削除され、`check` と `update` はスキップし、ダッシュボードもこの URL を Skill のソースとして保存しません。更新するには、その URL を `--force` と同じ `--name`・`--into` を付けて再インストールしてください。

## 概要

```mermaid
flowchart TD
    INSTALL["install"] --> SOURCE["source"]
    SOURCE --> SYNC1["sync"] --> TARGETS["targets"]
    SOURCE --> UPDATE["update"]
    SOURCE --> UNINSTALL["uninstall"] --> SYNC2["sync"] --> REMOVED["removed from targets"]
```

## こんなときに使う

- GitHub、GitLab、Bitbucket、Azure DevOps、またはローカルパスから新しい Skill を追加する
- 組織で共有している Skill リポジトリをインストールする（`--track` を使用）
- 既存の Skill を再インストールまたは更新する（`--update` または `--force` を使用）

---

## クイックサンプル

```bash
# GitHub から（省略形）
skillshare install anthropics/skills/skills/pdf

# リポジトリ内の利用可能な Skill を閲覧
skillshare install anthropics/skills

# ローカルパスから
skillshare install ~/Downloads/my-skill

# トラック対象のリポジトリとして（チーム共有用）
skillshare install github.com/team/skills --track

# サブディレクトリへインストール（カテゴリ別に整理）
skillshare install ~/my-skill --into frontend

# config に記載された全 Skill をインストール（引数なし）
skillshare install
```

## ソースの形式

### CLI に付属する Skill {#cli-skills}

CLI やアプリの中には、独自の Skill とそのインストールコマンドを備えているものがあります。そのコマンドを Skillshare に渡します。

```bash
skillshare install --from-command "yaak agent install"
```

Skillshare は一時的なホームフォルダでコマンドを実行し、書き出された Skill を監査してソースにコピーします。[`update`](./update.md#cli-skills) は同じコマンドを再実行するため、コマンドを覚えておく必要はありません。`-s`、`--name`、`--into` は他のソースと同じように使えます。`--track`、`--branch`、agent には対応していません。

- **承認はこのコンピューターでのみ有効です。** コマンドを入力すると、このコンピューターで承認したことになります。別のコンピューターでは、実行前にコマンドを表示して確認します。ターミナルがない場合や `--json` を使う場合は実行を拒否します。コマンドが変わったときは、もう一度承認が必要です。 承認は `~/.local/state/skillshare/approved-commands.json` に保存され、そのコマンドを使う Skill がなくなると削除されます（最後の Skill をアンインストールしたときや、新しいコマンドに切り替えたときなど）。先に取り消すには、一覧からその項目を削除します。ファイルを削除すると、すべての承認を取り消せます。
- **shell を使わない 1 つのコマンドだけです。** パイプ、変数、リダイレクトは使えず、制限時間は 2 分です。コマンドには `PATH` と言語設定が渡されますが、その他の環境変数は渡されません。
- **信頼できるプログラムにだけ使ってください。** 一時的なホームフォルダはサンドボックスではありません。`HOME` を無視するプログラムは、あなたのファイルに書き込めます。
- **パスワードやトークンをコマンドに含めないでください。** コマンドは `.metadata.json` に、プロジェクトでは `.skillshare/config.yaml` にも平文で保存されます。

CLI のインストールコマンドが変わったときは、`skillshare install --from-command "<新しいコマンド>"` を実行します。`--force` なしで、以前のコマンドでインストールした Skill を置き換え、元のコピーは[ゴミ箱](./trash.md)に移ります。 フォルダ内の Skill や別名の Skill では、同じ `--into`、`-s`、`--name` も付けます。`update` が失敗すると、コマンド全体が表示されます。

`install -p --frozen` ではこれらの Skill をインストールできません。コマンドには固定できる commit がないためです。

### GitHub 省略形

`owner/repo` 形式を使うと、自動的に `github.com/owner/repo` に展開されます。

```bash
skillshare install anthropics/skills                    # ブラウズモード
skillshare install anthropics/skills/skills/pdf         # 直接インストール
skillshare install ComposioHQ/awesome-claude-skills     # 別のリポジトリ
```

### GitLab / Bitbucket / その他のホスト

GitHub 以外のホストでは `domain/owner/repo` 形式を使用します。

```bash
skillshare install gitlab.com/user/repo                 # GitLab
skillshare install bitbucket.org/team/skills            # Bitbucket
skillshare install git.company.com/team/skills          # セルフホスト
```

フル URL や SSH も使用できます。

```bash
skillshare install https://gitlab.com/user/repo.git
skillshare install git@gitlab.com:user/repo.git
```

:::tip カスタムドメイン上のセルフマネージド GitLab
ホスト名に `gitlab` または `jihulab` を含む場合、ネストしたサブグループのサポートを含めて自動検出されます。その他のカスタムドメイン上のセルフマネージド GitLab インスタンス（例: `git.company.com`）の場合は、config の [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) にホスト名を追加すると、skillshare が URL パス全体をリポジトリとして扱うようになります。config を設定しない場合は、回避策として `.git` を末尾に付けることもできます: `git.company.com/team/frontend/ui.git`。
:::

### Azure DevOps

`ado:` の省略形、またはフルの Azure DevOps URL を使用します。

```bash
# 省略形（ado:org/project/repo）
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react    # サブディレクトリ付き

# フル HTTPS URL
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# レガシー形式（自動正規化）
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## ブラウズモード（Skill の閲覧）

パスを指定しない場合、skillshare はリポジトリをクローンし、Skill をスキャンして、インタラクティブなピッカーを表示します。

```bash
skillshare install anthropics/skills
```

```text
$ skillshare install anthropics/skills
✓ Source    github.com/anthropics/skills
  Found     20 skills

? Install which skills?
› ○ academy-guide        Complete terms in LICENSE.txt
  ○ algorithmic-art      Complete terms in LICENSE.txt
  ○ brand-guidelines     Complete terms in LICENSE.txt
  ○ canvas-design        Complete terms in LICENSE.txt
  ○ claude-api           Complete terms in LICENSE.txt
  ○ discernment-nudge
  ○ doc-coauthoring
  ○ docx                 Proprietary. LICENSE.txt has complete terms
  …

  ↑↓ move · space toggle · ctrl+a all · enter confirm · / filter · esc cancel
```

ディスカバリーは、`.git` と、通常リポジトリの Skill のコピーを置く `.claude/` や `.agents/` などのターゲットディレクトリを除き、すべてのディレクトリを `SKILL.md` ファイルについてスキャンします。`.curated/` や `.system/` のようなその他の隠しディレクトリはスキャンされるため、その中の Skill も自動的に検出されます。ほかに Skill がないリポジトリでは、代わりにルートの `.agents/skills/` がスキャンされます。ディスカバリーはリポジトリ内のフォルダを指すリンクもたどりますが、`.git` の中へはたどらず、Skill フォルダ内のリンクもその Skill の一部としてたどりません。直接にもリンク経由でも到達できる Skill は、直接のパスで一度だけ表示されます。`--track` インストールはこれらのリンクをたどらず、`sync` が見る内容と一致します。複数の Skill が見つかった場合、選択プロンプトは同じフォルダの Skill をまとめて並べ、各 Skill の説明とフォルダを表示します。リストが長いときは `/` で絞り込めます。

`.agents/skills/` のフォールバックでは、`.agents` と `skills` の両方が実ディレクトリである必要があります。`follow_source_links: true` でもシンボリックリンクやジャンクションは拒否されます。意図的にたどるリポジトリルートは引き続き対応します。検出した Agent のインストールと更新は保存先の途中または末尾のリンクを拒否し、公開前に監査します。監査でブロックされた場合、既存の Agent の内容は変わりません。Git ソースから入れる Skill、Agent、追跡リポジトリのシンボリックリンクがリポジトリの外や `.git` フォルダを指す場合、インストールと更新はエラーで停止し、そのリポジトリやコミットのものは何もインストールされません。そのため、リポジトリがマシン上の他の場所のファイルを Skill や copy モードの Target にコピーすることはできません。同じリポジトリ内の別のファイルやフォルダを指すリンクは、そのファイルやフォルダとしてコピーされます。リポジトリの 1 つのフォルダだけをインストールする場合も同様です。2 つ目のリンクから同じフォルダに到達する場合や、コピー中のフォルダに戻るリンクがある場合は、インストールはエラーで止まります。

リポジトリのルートに `.skillignore` ファイルがある場合、一致する Skill はディスカバリーから自動的に除外されます。詳細は下記の [.skillignore](#skillignore) を参照してください。

Skill の `SKILL.md` に `license:` フロントマターフィールドが含まれている場合、そのライセンスは選択プロンプト（例: `my-skill (MIT)`）と、単一 Skill インストール時の確認画面に表示されます。

**Tip**: インストールせずにプレビューするには `--dry-run` を使用します。
```bash
skillshare install anthropics/skills --dry-run
```

## 選択インストール（非インタラクティブ）

プロンプトなしで、複数 Skill を含むリポジトリから特定の Skill を選びます。`--skill` フラグは **fuzzy matching** と **glob パターン** をサポートしています。完全一致する名前が見つからない場合、glob マッチング（`*`、`?`、`[...]`）を試し、それでも見つからなければ最も近い部分文字列マッチにフォールバックし、最後にソースからの Skill の相対パスと照合します。

```bash
# 名前で特定の Skill をインストール（完全一致または fuzzy）
skillshare install anthropics/skills -s pdf,commit

# glob パターンに一致する Skill をインストール
skillshare install anthropics/skills -s "core-*"

# ソースからの相対パスで指定してインストール（同名の Skill が 2 つある場合など）
skillshare install anthropics/skills -s skills/pdf

# 検出されたすべての Skill をインストール
skillshare install anthropics/skills --all

# 自動承認（複数 Skill のリポジトリでは --all と同じ）
skillshare install anthropics/skills -y

# 他のフラグと組み合わせる
skillshare install anthropics/skills -s pdf --dry-run
skillshare install anthropics/skills --all -p
```

glob マッチングは大文字小文字を区別しません: `"Core-*"` は `core-auth`、`CORE-DB` などにマッチします。

ソース内の複数の Skill が同じ名前の場合、`-s` はそれぞれのパスを表示し、どれもインストールしません。必要な Skill のパスを指定してください（ソースのルートにある Skill は `.`）。その名前がいずれかのパスとも一致する場合（最上位の `pdf/` フォルダに対する `pdf` など）は、その Skill がインストールされます。Git ソースでは、`--all` と glob パターンはそのうちの 1 つをインストールし、ほかの Skill を追加するコマンドを表示します。`--update` を付けた場合や ZIP の場合は、インストールせずに停止します。

:::tip シェルの glob 展開への対策
シェルがカレントディレクトリのファイル名に `*` を展開してしまわないよう、glob パターンは常にクォート（`"core-*"`）してください。
:::

CI/CD パイプラインやスクリプト化されたワークフローに便利です。

## 直接インストール（特定のパス）

フルパスを指定して即座にインストールします。

```bash
# サブディレクトリ付き GitHub
skillshare install anthropics/skills/skills/pdf
skillshare install google-gemini/gemini-cli/packages/core/src/skills/builtin/skill-creator

# ファジーなサブディレクトリ — 完全一致するパスが存在しない場合、Skill 名でマッチ
skillshare install runkids/my-skills/vue-best-practices

# フル URL
skillshare install github.com/user/repo/path/to/skill

# SSH URL
skillshare install git@github.com:user/repo.git

# サブディレクトリ付き SSH URL（// セパレータを使用）
skillshare install git@github.com:user/repo.git//path/to/skill

# ローカルパス
skillshare install ~/Downloads/my-skill
skillshare install /absolute/path/to/skill
```

ローカルパスはソースディレクトリにコピーされます。Global mode では `./my-skill` のような相対パスは絶対パスとして記録されるため、`update` と [`check`](./check.md#local-path-installs) はどのディレクトリからでもそのパスを見つけられます。Project mode では `.skillshare/config.yaml` が複数のマシンで共有されるため、入力どおりに記録されます。Skill のないフォルダ（パスの入力ミスなど）は拒否され、何もコピーされません。`.claude` などのツール用フォルダ内の Skill は数えません。絶対パスからプロジェクトにコピーした skill は、チームメイトの手元にそのフォルダーがないため `config.yaml` に記録されません。代わりに skill のファイルをコミットしてください。`--track` を付けた場合や skills フォルダーがプロジェクトの外にある場合は記録され、チームメイトは入手できないという警告が表示されます。

:::tip ファジーなサブディレクトリ解決
`owner/repo/skill-name` のようなサブディレクトリパスを指定した際、そのパスがリポジトリ内に完全一致で存在しない場合、skillshare はすべての `SKILL.md` ファイルをスキャンし、ディレクトリのベース名でマッチさせます。同名の Skill が複数存在する場合は、フルパス付きの曖昧性エラーが表示されるので、正確なパスを指定できます。
:::

## Config からのインストール（引数なし） {#install-from-config-no-arguments}

ソースの引数を指定せずに実行すると、`skillshare install` は記録済みのリモート Skill メタデータ（グローバルモード）またはプロジェクトの `skills:` マニフェスト（プロジェクトモード）を読み込み、まだローカルに存在しないすべてのリモート Skill をインストールします。足りない agent もインストールします。global mode では[記録済みの agent](#recorded-agents)、プロジェクトでは [`agents:` リスト](/docs/understand/agents#share-project-agents)が対象です。

```bash
# グローバル — ~/.config/skillshare/skills/.metadata.json, ~/.config/skillshare/agents/.metadata.json を読む
skillshare install

# プロジェクト — .skillshare/config.yaml を読む
skillshare install -p
```

これにより、記録済みのメタデータ／マニフェストは **持ち運び可能な Skill セットアップ** になります。どのマシンでも同じ Skill 構成を再現するために共有できます。

```bash
# 新しいマシンのセットアップ
skillshare install       # メタデータからリモート Skill とトラック対象リポジトリを復元
skillshare sync          # ターゲットへ sync

# 新しいチームメンバーのオンボーディング
git clone github.com/team/project && cd project
skillshare install -p    # プロジェクト config のリモート Skill と agent をインストール
skillshare sync
```

`tracked: true` の Skill は（`--track` と同様に）完全な git 履歴付きでクローンされるため、`skillshare update` が正しく動作します。すでにディスクに存在する Skill は、プロジェクトの固定コミットが変わった場合と、トラック対象リポジトリのフォルダに [`.git` がない](/docs/understand/tracked-repositories#files-without-git)場合を除きスキップされます。その場合でも、手元で編集した Skill、独自のコミットがあるリポジトリ、インストール記録のないフォルダー（自分で書いた Skill など）は `--force` を付けたときだけ置き換えられます。[ロックファイル](/docs/understand/project-skills#lockfile)を参照してください。プロジェクトでは、チームメイトが config で移動した Skill は、再インストールされずに[手元のコピーも移動します](/docs/understand/project-skills#teammate-moves)。これは、トラック対象リポジトリのディレクトリが gitignore されていてローカルに存在しない状態で、クローン直後に実行する復旧コマンドです。 `--json` を使用すると、プロジェクトのロックファイルが別のコミットを指していても既存のコピーはスキップされます。その固定コミットに合わせるには `--force` を追加してください。移動した Skill は `moved` に表示され、`skills`、`skipped`、`failed` のいずれかにも含まれます。移動によって Skill の有効・無効が変わった場合は `warnings` に表示されます。

### 記録済みの agent {#recorded-agents}

Global mode では、インストールした agent と tracked な agent リポジトリは、agents ソース（デフォルトは `~/.config/skillshare/agents/`）の `.metadata.json` に記録されます。`skillshare install -g` は、そのうち足りないものを、記録されたソースとブランチからインストールします。既存のファイルやフォルダーを置き換えることはありません。手動で削除した agent は戻ってきます。完全に削除するには `skillshare uninstall agents <name> -g` を実行してください。ファイルがすでに無い場合でも使えます。

以前のバージョンでインストールした tracked な agent リポジトリには、まだ記録がありません。次に `skillshare update agents --all -g` または `skillshare install -g` を実行すると追加されます。ただし、サブフォルダーからインストールしたリポジトリは対象外です。もう一度インストールすると記録されます。

インストールできなかった agent は一覧に表示され、`--json` では `failed` に入ります。skill の記録が無く、記録済みの agent が 1 つも揃わなかった場合、またはすべての skill が失敗した場合、コマンドは 0 以外で終了します。

記録は、このファイルが別のマシンに届いたときに使えるようになります。`skillshare push` と `pull` がデフォルトで運ぶのは skills ソースなので、これも運ぶには [`git_root`](/docs/reference/targets/configuration#git-root) を `agents` または `root` に設定してください。プロジェクトでは、代わりに agent を `config.yaml` に一覧します。[プロジェクトの agent をチームで共有する](/docs/understand/agents#share-project-agents)を参照してください。個別の agent のソースは、Skill と同じく、更新に使うため入力したとおりに記録される。プライベートリポジトリでは、URL にトークンを含めず、SSH か[環境変数](#private-repositories)を使う。

ソースに接続できないなどの理由でインストールできなかった Skill は、project の設定または global の記録に残るため、`skillshare install` をもう一度実行すると再試行されます。その後、別の Skill をインストールまたは移動しても、そこから削除されることはありません。global mode では、監査の確認で拒否した Skill の記録は削除されます。Esc または Ctrl-C で確認を閉じた場合は残ります。ソースがなくなった Skill のインストールをやめるには、[`skillshare uninstall <name>`](./uninstall.md#skills-without-a-folder) を実行します。

:::tip push/pull と install from config の違い
`push`/`pull` は実際の Skill **ファイル** を git 経由で sync します。`install`（config から）は **ソース URL** から再ダウンロードします。両者は補完関係にあります — どちらを使うべきかは [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync#alternative-install-from-config) を参照してください。
:::

引数なしの install では、`--name`、`--into`、`--track`、`--skill`、`--exclude`、`--all`、`--yes`、`--update` はサポートされません（これらはソース引数が必要です）。`--dry-run`、`--force`、`--skip-audit`、および閾値の上書き（`--audit-threshold` / `--threshold` / `-T`）は通常どおり動作します。プロジェクトでは `--dry-run` は fetch を行いません。tracked リポジトリ、または独自の `.git` を持つ skill にローカルのコミットがある場合は、ロックされたコミットへの移動が拒否される可能性があると警告するだけです。

### CI 向け frozen インストール {#frozen-install}

`-p` と併用すると、`--frozen` は引数なしの install を `.skillshare/skills.lock.json` との照合に変えます。ロックファイルにも `config.yaml` にも書き込みません。`config.yaml` のリモート skill が次のいずれかに該当すると、終了コード 1 で失敗します。

- ロックのエントリがない、またはエントリが別のソースで作られている。
- エントリに完全なコミット SHA がなく、検証できない。
- 別のコミットでインストールされている。`--frozen` はインストール済みのコピーを動かさないため、`skillshare install -p` でロックされたコミットに合わせてください。
- インストール記録のないフォルダー（自分で書いた skill など）と同じ名前である。フォルダーの名前を変更するか、`skillshare install -p --force` で置き換えてください。 追跡対象のリポジトリに `.git` がない場合、`install -p` は `.metadata.json` がなくてもファイルを固定コミットと比較します。一致すれば `.git` だけを復元します。差異があれば `--force` を指定してもフォルダーを変更しません。
- ローカルに変更がある。ロックされた `tree_hash` やインストール時の内容と異なるファイルがある、または tracked リポジトリのチェックアウトにコミットされていない変更がある。

信頼できないロックは、何もインストールする前に失敗します。存在しない skill だけが、通常どおり audit を実行したうえで、ロックされたコミットでインストールされるため、新しい CI チェックアウトでも成功します。ローカルパスのソースを持つ skill はロックされないため、その旨が表示されます。インストールできない場合も終了コード 1 で失敗し、ロックの不一致とは別に報告されます。

`config.yaml` に `skills:` リストがなく、ローカルのインストール記録に未インストールのリモート skill がある場合、`install -p` はリストを書き戻し（コミットしてください）、`--frozen` は失敗します。

tracked な agent リポジトリも、同じように `.skillshare/agents.lock.json` と照合します。それぞれがロックされたコミットにあり、コミットされていない変更がないことが必要です。すでにある agent ファイルは確認しません。どのバージョンかは、プロジェクト自体のコミットで決まるためです。足りない agent は、ロックされたコミットでインストールされます。

```bash
skillshare install -p --frozen
skillshare check -p --exit-code
```

最初のコマンドは、ロックと config が食い違うとジョブを失敗させます。2 つ目は、ロックにまだ含まれていないコミットが upstream にある場合に失敗させます。`--frozen` はソース引数、`--dry-run`、`--force` と併用できず、プロジェクトに `.skillshare/config.yaml` がない場合は作成せずに失敗します。プロジェクトモードでのみ動作します（`-p` を付けるか、プロジェクト内で実行します。グローバルモードにはロックファイルがありません）。自動的に有効になることはありません。

`--json` を付けると、不一致またはインストールに失敗した skill は `failed` にも入り、`frozen` 配列に skill ごと、および agent ごと（`"kind": "agent"` 付き）の `{name, status, commit}` が入ります。`status` は `match`、`local`、`not_locked`、`source_differs`、`no_commit`、`commit_differs`、`tree_differs`、`install_failed` のいずれかです。

## プロジェクトモード

プロジェクトの `.skillshare/skills/` ディレクトリに Skill をインストールします。

```bash
# プロジェクトに Skill をインストール
skillshare install anthropics/skills/skills/pdf -p

# プロジェクト内のサブディレクトリへインストール
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/

# config からすべてのリモート Skill をインストール（新しいチームメンバー向け）
skillshare install -p
```

:::caution プロジェクトルートをそれ自体にインストールしない
プロジェクトモードでは、プロジェクトルートに解決されるローカルパス（例: `skillshare install ./ -p`）のインストールは拒否されます。ルートをその配下の `.skillshare/skills/` サブツリーにコピーすると、コピー先へ再帰してしまうためです。特定の Skill サブディレクトリを指定してください。

```bash
skillshare install ./my-skill -p
```

このガードは CLI と Web UI（[`skillshare ui`](./ui.md)）の両方に適用されます。
:::

### 何が違うか

| | Global | Project (`-p`) |
|---|---|---|
| 保存先 | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| `--track` | サポート | サポート |
| Config の更新 | `config.yaml` の `skills:` を自動調整 | `.skillshare/config.yaml` の `skills:` を自動調整 |
| 引数なし install | config に記載された全 Skill をインストール | config に記載された全 Skill をインストール |

別の source やブランチから同じ Skill を再インストールすると（アンインストール後、または `--force` で既存のコピーを上書き）、`.skillshare/config.yaml` のエントリと `skills.lock.json` の pin が置き換えられ、チームメンバーは新しい source からインストールします。それ以外のエントリが、このマシンのインストール記録から書き換えられることはありません。

プロジェクトにインストール済みの skill や agent を変更するコマンドは、順番に実行されます。対象は `install -p`、`update`、`uninstall`、`move`、`link`、`unlink`、`trash restore`、`search` からのインストール、plugin bundle、およびダッシュボードの同じ操作です。ただし、すべての実行が同じ状態ディレクトリ（`XDG_STATE_HOME`）を使い、macOS ではプロジェクトのパスの大文字と小文字の表記も同じ場合に限ります。いずれかの実行中、別のコマンドは完了を最大 1 分（ダッシュボードでは 10 秒）待ち、それでも終わらなければ何も変更せずに `another skillshare process is still changing this project; retry when it finishes` と表示して停止します（`plugin update --all` は先にネイティブ plugin を更新し、待つのは bundle だけです）。プロンプトで入力を待っているコマンドもプロジェクトを占有するため、もう一方を進めるにはプロンプトに回答するかキャンセルしてください。`--dry-run` が待つのは、`.skillshare/config.yaml` がなく、Git の無視対象になっている場合（`init -p --config local`）だけです。その場合は新しいファイルを書き込むためです。状態ディレクトリを使えない場合（ホームディレクトリのない CI ユーザーのように書き込めない、または絶対パスでない場合）、コマンドは待たずに進み、警告を表示します（`--json` では、`install` は `warnings` に入れ、ほかのコマンドは stderr に出力します。ダッシュボードは自身のログに書き込み、ゴミ箱画面には表示されません）。その環境ではコマンドを 1 つずつ実行してください。

**プロジェクトモードでのトラック対象リポジトリ** はグローバルと同様に動作します — リポジトリは `.git` を保持したままクローンされ、`.skillshare/.gitignore`（デフォルトで `.skillshare/logs/`、`.skillshare/trash/`、`.skillshare/backups/`、`.metadata.json` ファイルも無視）に追加されます。`tracked: true` フラグは `.skillshare/config.yaml` に自動的に記録されます。

```bash
skillshare install github.com/team/skills --track -p
skillshare sync
```

完全なガイドは [Project Setup](/docs/how-to/sharing/project-setup) を参照してください。

## オプション

| フラグ | 短縮形 | 説明 |
|------|-------|-------------|
| `--name <name>` | | インストールされる Skill がちょうど 1 つの場合、インストール名を上書き |
| `--into <dir>` | | サブディレクトリへインストール（例: `--into frontend` または `--into frontend/react`） |
| `--force` | `-f` | 既存の Skill を上書き。監査の検出結果によるブロック（スキャン失敗は除く）とクロスパス重複チェックを無視。新しいバージョンのインストールが失敗またはブロックされた場合、インストール済みの Skill はそのまま残る。別途インストールした Skill がフォルダ内にある Skill は置き換えない |
| `--update` | `-u` | 存在する場合は更新（git pull または再インストール） |
| `--branch <ref>` | `-b` | インストール元の git ブランチ、タグ、または commit SHA（デフォルト: リモートのデフォルトブランチ） |
| `--track` | `-t` | トラック対象リポジトリとして `.git` を保持。`--all`、`--yes`、`--skill`、`--agent` との併用は拒否されます。 |
| `--kind <skill\|agent>` | | インストールを 1 種類のリソースに限定 |
| `--agent <names>` | `-a` | リポジトリまたはローカルフォルダから特定の agent を選択（カンマ区切り） |
| `--skill` | `-s` | 複数 Skill リポジトリまたはローカルフォルダから特定の Skill を選択（カンマ区切り。`core-*` のような glob パターンと、`skills/pdf` のようなソースからの相対パスをサポート）。`--all`、`--yes` との併用は拒否されます。 |
| `--exclude` | | インストール時に特定の Skill をスキップ（カンマ区切り。`test-*` のような glob パターンをサポート） |
| `--all` | | 選択プロンプトなしで検出されたすべての Skill をインストール |
| `--yes` | `-y` | すべてのプロンプトを自動承認（CI/CD 向け）。audit findings の確認はターミナルでは引き続き表示されます |
| `--skip-audit` | | このインストールでセキュリティ監査をスキップ |
| `--audit-threshold <t>`, `--threshold <t>` | `-T` | このコマンドの監査ブロック閾値を上書き（`critical|high|medium|low|info`。省略形: `c|h|m|l|i`、加えて `crit`、`med`） |
| `--audit-verbose` | | Skill ごとの完全な監査結果を表示（デフォルト: コンパクトな要約） |
| `--project` | `-p` | プロジェクトの `.skillshare/skills/` へインストール |
| `--global` | `-g` | グローバルの `~/.config/skillshare/skills/` へインストール |
| `--dry-run` | `-n` | プレビューのみ |
| `--frozen` | | `-p` と併用し、ソース引数なしで実行します。リモート skill が `.skillshare/skills.lock.json` と、または tracked agent リポジトリが `.skillshare/agents.lock.json` と一致しない場合は失敗し、どちらのロックファイルも書き込みません（[CI 向け frozen インストール](#frozen-install)） |
| `--from-command <command>` | | CLI のインストールコマンドを実行して付属の Skill をインストールし、更新時に再実行します（[CLI に付属する Skill](#cli-skills)）。ソース引数の代わりに使います |
| `--json` | | 非インタラクティブな JSON 出力。`--skill`/`--agent` フィルターがなければ全選択。既存の skill や agent の上書きには `--force` が必要。監査によるブロックは引き続き適用 |

## JSON 出力

```bash
skillshare install anthropics/skills --json
```

JSON 出力だけでは既存の skill や agent を上書きしません。上書きするには `--force` を明示してください。重複チェックでスキップされた名前は `skipped` 配列に入り、その他の競合は `error` または `failed` で報告されます。`skills` 配列にはインストールされた名前だけが入ります。プロジェクトのないフォルダーでの `install -p --dry-run` のように、プロジェクトを見つけることも作ることもできない場合は、`{"error": "..."}` だけを出力します。

明示的に指定した非追跡の skill ソースでは、`--dry-run --json` を追加すると、インストールせずに `{name, path}` の `planned` 配列を取得できます。Git ソースの場合、dry-run 出力には解決された Git クローン URL の `clone_url` と、ブランチまたは ref が解決された場合の `branch` も含まれます。名前は CLI のインストール名です。Git のパスはリポジトリのルートからの相対パス（選択したサブディレクトリを含む）で、ローカル skill は `.` を使用します（`--skill` で選んだ場合はフォルダ内のパス）。インストールされる agent も `"kind": "agent"` 付きで含まれます。検出、`.skillignore`、選択のルールが適用され、JSON モードではフィルターがなければ全選択になります。`skills` は引き続きインストール済みの名前のみを報告し、dry-run では空です。検出後に選択された skill がなければ `planned: []` を返します。追跡および設定ファイルからのインストールでは、このフィールドは提供されません。 既存のインストール先や別パスの重複は、この読み取り専用プレビューを妨げません。

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "skills": ["pdf", "commit", "review"],
  "skipped": [],
  "failed": [],
  "duration": "2.345s"
}
```

`--into` を使用した場合、`into` フィールドが含まれます。

```bash
skillshare install anthropics/skills --json --into frontend
```

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "into": "frontend",
  "skills": ["pdf", "commit"],
  "skipped": [],
  "failed": [],
  "duration": "1.890s"
}
```

agent のみのインストールでも、JSON 出力はインストールされた名前の報告に `skills` 配列を使用します。

```bash
skillshare install github.com/user/agents --kind agent --json
```

```json
{
  "source": "github.com/user/agents",
  "tracked": false,
  "dry_run": false,
  "skills": ["reviewer", "tutor"],
  "skipped": [],
  "failed": [],
  "duration": "1.234s"
}
```

tracked リポジトリ、単一の skill、またはソースや config のすべての skill がセキュリティ監査にブロックされた場合など、インストール全体が失敗すると、コマンドは 0 以外で終了し、`error` フィールドに失敗した各 skill と理由が入ります。一部の skill だけが失敗した場合は `failed` に記録され、コマンドは 0 で終了します。ただし config からのインストールでは、skill の `group` にその skill を置けない場合（group が skill である、skill の内側にある、ファイルである、tracked リポジトリの内側にある）、`--dry-run` でも、ほかの skill がインストールされた場合でも、0 以外で終了します。ソースからのインストールが中断された場合や記録を保存できなかった場合は、まだ処理していない skill も `failed` に入り、コマンドは 0 以外で終了します。選択した agent が 1 つでも失敗した場合は、skill がインストールされていても、コマンドは 0 以外で終了し、`error` フィールドに失敗した各 agent が入ります。監査の検出結果があってもインストールするには `--force` を付けます。 `--frozen` では、1 つでも不一致またはインストールの失敗があると終了コード 1 になり、その skill は他が一致していても `failed` に列挙されます。

```json
{
  "source": "github.com/user/evil-skills",
  "tracked": true,
  "dry_run": false,
  "skills": [],
  "skipped": [],
  "failed": [],
  "duration": "0.412s",
  "error": "blocked by security audit (use --force to override)"
}
```

## 重複検出

skillshare は、すでに存在するものをインストールしようとしていることを自動的に検出します。

### 同一リポジトリの再インストール

Skill がすでに存在し、**同一リポジトリ** からインストールされていた場合、skillshare は失敗させる代わりに警告付きでスキップします。

```bash
skillshare install anthropics/skills/skills/pdf
# ✓ Installed pdf

skillshare install anthropics/skills/skills/pdf
# ⊘ pdf — already installed from same repo
```

更新するには `--update`、上書きするには `--force` を使用します。

ファイルのハッシュが記録された Git またはローカルパスの個別スキルでは、`install --update` は `--dry-run` 時もローカルでの変更、追加、削除を確認します。`--force` で変更を破棄する前に、別の場所に保存してください。

skill の場合、`--update` が更新するのは、その source からインストールしたものだけです。`--name` などで指定した書き込み先に、自分で作成した skill や別の source の skill がある場合、インストールは失敗します。上書きするには `--force` を付けてください。複数の skill を含むフォルダに何かを追加した場合、フォルダを置き換えられるのは `--update` なしの `--force` だけです。

スキップされるのは、同じリポジトリの同じ Skill だけです。`--name` などで同じリポジトリの別の Skill が同じフォルダを使う場合は、[下記](#conflict-with-different-repo)と同様に競合として失敗します。

`--update` を使った tracked repo が、記録されたブランチとは別のブランチをチェックアウトしている場合は、[`update`](./update.md#コンフリクトの処理) と同様に pull を拒否します。

[たどられた source リンク](../targets/configuration.md#follow_source_links)の背後にある tracked repo への `--update` は、checkout に未コミットの変更がある場合 pull を拒否します。先に commit または stash してください。

### クロスパスの重複

リポジトリがすでに 1 箇所にインストールされていて、**別の** 場所にインストールしようとすると、skillshare は操作をブロックします。

```bash
# 最初のインストール（サブディレクトリへ）
skillshare install runkids/feature-radar --into feature-radar

# 後で、最初のインストールを忘れて…
skillshare install runkids/feature-radar
# ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
#   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
```

これにより、異なるパスへの意図しない重複を防ぎます。意図的に許可する場合は `--force` を使用します。

### 別リポジトリとの競合 {#conflict-with-different-repo}

インストール先のディレクトリが存在するものの、**別の** リポジトリからインストールされていた場合、エラーメッセージには元のソースが含まれます。

```bash
skillshare install owner/repo-b --name my-skill
# ✗ my-skill already exists (installed from https://github.com/owner/repo-a.git). To overwrite, run the same install again with --force ("Force overwrite" in the dashboard). --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.
```

`--name` や `--into` などのオプションはそのままにして、同じコマンドに `--force` を付けて再実行してください。`--force` はコマンドが選択するすべてに適用され、その監査の検出結果も承認されます。一部の skill だけを置き換えるには、`--all` や `--yes` の代わりに `--skill` を使ってください。`--json` も、名前を指定しない限りすべてを選択します。`--track` では常にリポジトリ全体が置き換えられます。

その名前が他の skill をまとめるフォルダのものである場合、`--force` はフォルダを中の skill ごと削除します。別の名前（`--name`）か別のフォルダ（`--into`）にインストールしてください。

### インストール記録のないフォルダー {#folder-without-an-install-record}

記録の保存中にディスクがいっぱいになった場合など、フォルダーにインストール記録がないことがあります。同じインストールをもう一度実行してください。フォルダーの内容がインストールする skill と完全に同じなら、記録だけが追加され、フォルダーはそのまま残ります。少しでも違いがあれば（`.DS_Store` などシステムが追加するファイルを除く）、フォルダーは保持され、すでに存在すると報告されます。

## よくある使用例

**デフォルトのインストール名:** 通常は Skill のディレクトリ名を使います。ディレクトリ名が汎用的な `skill` または `skills` の場合は、`SKILL.md` frontmatter の有効な `name` を使い、小文字化して空白をハイフンに変換します（例: `MinerU Document Extractor` → `mineru-document-extractor`）。名前がない、無効、または他の Skill 名と競合する場合はディレクトリ名を使います。`--name` はこの既定値を上書きします。更新では既存のインストール名を保持し、`--track` のリポジトリ命名は変わりません。

**カスタム名でインストール:**
```bash
skillshare install google-gemini/gemini-cli/.../skill-creator --name my-creator
# Installed as: ~/.config/skillshare/skills/my-creator/
```

`--name` は、インストールが単一の Skill に解決される場合にのみ機能します。
`--track` モードでは、カスタム名はトラック対象リポジトリのディレクトリ名として保存され（自動的に `_` がプレフィックスされます）、パスセパレータや `..` を含んではいけません。
`--track` は、パスが git リポジトリのルートであればローカルパスも受け付けます（`file:///path` と同様に clone されます）。それ以外のローカルフォルダは `--track` なしでインストールしてください。`--track --force` では、新しい clone が成功した後にのみ既存のトラッキングリポジトリを置き換えるため、再インストールに失敗しても既存のリポジトリは残ります。そのトラッキングリポジトリ自体、またはその中にあるローカルソース（パスまたは `file://` URL）は拒否されます。サブディレクトリからインストールしたトラッキングリポジトリには、そのサブディレクトリだけが含まれます。同じリポジトリの別のサブディレクトリを追跡しようとすると、インストール済みとしてスキップされるのではなく拒否されます（[追跡リポジトリ](../../understand/tracked-repositories.md#installing-a-tracked-repo)を参照）。

```bash
# ✅ 単一 Skill（動作する）
skillshare install comeonzhj/Auto-Redbook-Skills --name haha

# ❌ 複数の Skill が検出される（エラーになる）
skillshare install anthropics/skills --name my-skill
```

**既存のものを強制上書き:**
```bash
skillshare install ~/my-skill --force
```

**既存 Skill の更新:**
```bash
# Skill 名で（保存済みのソースを使用）
skillshare install pdf --update

# パスで指定（フォルダー内の skill）
skillshare install tools/docx --update

# ソース URL で
skillshare install anthropics/skills/skills/pdf --update
```

プロジェクトモードの `--update` は、相対パスと絶対パスが同じローカルソースを指す場合、インストール済みの別名を保持します。`--into` は同じフォルダーを指定してください。

`--update` では、インストール済み skill のパスが、同じ形の GitHub 短縮表記 `owner/repo` より優先されます。そのリポジトリからインストールするには、完全な URL を使うか、`--skill` または `--track` を指定してください。

**サブディレクトリへインストール:**
```bash
# カテゴリ別に整理
skillshare install ~/my-skill --into frontend
# → ~/.config/skillshare/skills/frontend/my-skill/

# 複数階層のネスト
skillshare install anthropics/skills -s pdf --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/pdf/

# sync 後、ターゲットにはフラット名で表示される: frontend__my-skill, frontend__react__pdf
```

フォルダ運用の戦略については [Organizing Skills](/docs/how-to/daily-tasks/organizing-skills) を参照してください。

**特定のブランチからインストール:**
```bash
# ブランチから通常インストール
skillshare install github.com/team/skills --branch develop --all

# 特定のブランチをトラック
skillshare install github.com/team/skills --track --branch frontend

# 同一リポジトリ、異なるブランチ（衝突を避けるため --name を使用）
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

**タグまたは commit SHA に固定（再現可能なインストール）:**
```bash
# リリースタグに固定
skillshare install github.com/team/skills --branch v1.2.0 --all

# 特定のコミットに固定（完全または短縮 SHA）
skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
```

Web URL でも同じように固定できます。`skillshare install github.com/team/skills/tree/v1.2.0/skills/foo` はタグ `v1.2.0` からインストールします。GitLab（`-/tree/<ref>/`）と Bitbucket（`src/<ref>/`）の URL も使えます。`tree/feature/x/skills/foo` のように `/` を含むブランチ名は、リモートのブランチとタグに照合されます。`main` へのリネーム後の `tree/master/` のように、リモートにもう存在しない ref はデフォルトブランチにフォールバックせず、インストールが失敗します。GitHub がデフォルトブランチに使う `tree/HEAD/` リンクは、リモートのデフォルトブランチからインストールします。明示的な `--branch` は URL 内の ref より優先されます。

プロジェクトでは通常これは不要です。`.skillshare/skills.lock.json` がすでにすべてのリモート skill をインストール時のコミットに固定しており、`skillshare update` がその固定を移動させるためです。[ロックファイル](/docs/understand/project-skills#lockfile)を参照してください。

固定した ref は Skill のメタデータに保存されるため、`skillshare update` は同じリビジョンを再インストールし、`skillshare check` は SHA 固定をリモートに接続せずに最新として報告します。`--track` にはブランチが必要です。タグや commit SHA ではクローンが detached 状態になり、`skillshare update` が pull するものがないため、インストールは拒否されます。

**チームリポジトリのインストール（トラック対象）:**
```bash
skillshare install addyosmani/web-quality-skills --track --name team-skills
```

```text
$ skillshare install addyosmani/web-quality-skills --track --name team-skills
✓ Source    github.com/addyosmani/web-quality-skills
  Found     6 skills
  Skills    accessibility, best-practices, core-web-vitals, performance, seo, web-quality-audit
! Audit     63 findings: HIGH=1, MEDIUM=1, LOW=60, INFO=1 — findings detected, but none at/above block threshold (CRITICAL) · risk CRITICAL (100/100)
✓ Install   _team-skills → ~/.config/skillshare/skills/_team-skills · 1.9s

Next
  skillshare sync                 link them into your targets
  skillshare update _team-skills  update this repo later
```

## プライベートリポジトリ {#private-repositories}

### SSH（推奨）

SSH は最もシンプルな方法です — SSH キーが設定済みであれば、そのまま動作します。

```bash
skillshare install git@github.com:org/private-skills.git --track
skillshare install git@gitlab.com:org/skills.git --track
skillshare install git@bitbucket.org:team/skills.git --track
skillshare install git@ssh.dev.azure.com:v3/org/project/skills --track

# サブディレクトリ付き
skillshare install git@github.com:org/skills.git//frontend-react
```

### トークン付き HTTPS

適切な環境変数を設定し、通常の HTTPS URL を使用します。skillshare はトークンを自動検出し、クローン時に注入します。

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

| プラットフォーム | 環境変数 | トークンの種類 |
|----------|---------|------------|
| `github.com` | `GITHUB_TOKEN` | Personal access token（`repo` スコープ） |
| `gitlab.com` | `GITLAB_TOKEN` | Personal access token または CI job token |
| Bitbucket | `BITBUCKET_TOKEN` | Repository token、または app password（`BITBUCKET_USERNAME` と併用） |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` | Personal Access Token（Code: Read スコープ） |
| 任意のホスト | `SKILLSHARE_GIT_TOKEN` | 汎用フォールバック |

プロバイダーのトークンは HTTPS の既定ポート（または 443）でのみ送信されます。対象は `github.com`、`gitlab.com`、`bitbucket.org`、`dev.azure.com`、`*.visualstudio.com`、`gitea.com`、`cnb.cool` です。セルフホストの Gitea/CNB は、名前にプロバイダー名を含む場合も `gitea_hosts`/`cnb_hosts` に正確なホスト名の登録が必要です。セルフホストの GitHub/GitLab などにはホスト別の Git credential helper を使うか、対象の実行時だけ `SKILLSHARE_GIT_TOKEN` を設定してください。この汎用フォールバックは**任意の HTTPS ソース**に送信されます。名前による判定だけではプロバイダートークンの送信は許可されません。

プラットフォーム固有の環境変数は `SKILLSHARE_GIT_TOKEN` より優先されます。

token は URL のホストとポートに限定した credential helper を通じて git に渡されるため、`ps` の出力などのプロセス引数には現れません。token がホストとポートに適用されている間、git はその接続先について自分の credential helper やキーチェーンに問い合わせず、何も保存しません。

トークンを URL に含めないでください。プロジェクトの `config.yaml` と `skills.lock.json`、および [`hub index`](./hub.md) が書き出すインデックスには、ソース URL のログイン情報は書き込まれません。そのため、チームメイトは自分自身のアクセス権が必要です。ログイン情報付きでインストールしたマシンは、更新のためにそれをインストール記録（`.metadata.json`）と tracked repo のクローンに保持し、グローバルの記録は `skillshare push` で運ばれます。v0.38.10 までのバージョンは、プロジェクトのファイルとインデックスにもログイン情報を書き込んでいました。インデックスは `hub index` を再実行すればログイン情報なしで作り直されます。すでにログイン情報を含むプロジェクトの項目は、チームメイトがそれでインストールしている可能性があるため、更新や `install -p` では変更されません。該当する項目は [`skillshare doctor -p`](./doctor.md) が一覧表示します。両方のファイルの URL から取り除き、コミット済みのトークンは失効させてください。それを使ってインストールしたマシンは、ログイン情報を含まない URL で 元と同じオプション（`--track` や `--into` など）と `--force` を付けて一度インストールし直すまで、それを使い続けます。`--force` はローカルの変更を破棄します。

公式のトークンドキュメント:
- GitHub: [Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab: [Token overview](https://docs.gitlab.com/security/tokens/)
- Bitbucket: [Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)
- Azure DevOps: [Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

Bitbucket の app password を使う場合は、ユーザー名も設定してください。

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### CI/CD の例

**GitHub Actions:**

```yaml
- name: Install shared skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: skillshare install https://github.com/org/skills.git --track
```

**GitLab CI:**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines:**

```yaml
- step:
    name: Install shared skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # for app passwords
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

**Azure Pipelines:**

```yaml
- script: skillshare install https://dev.azure.com/org/project/_git/skills --track
  env:
    AZURE_DEVOPS_TOKEN: $(System.AccessToken)
```

## セキュリティスキャン

すべての Skill は、インストール時に自動的にセキュリティ脅威をスキャンされます。

- ブロックのしきい値以上の検出結果は **インストールをブロック** します。しきい値は `audit.block_threshold`、未設定なら `audit.profile` のレベル、それもなければ `CRITICAL` です。プロジェクトで設定していない項目はグローバル config の値を使います。ターミナルでは先に確認されます: [対話式の確認](#interactive-confirmation) を参照
- スキャンを実行できない場合（例えば `audit-rules.yaml` に無効な正規表現がある）、インストールはブロックされ削除されます。`--force` では上書きできません。原因を修正するか `--skip-audit` を使用してください
- それより低い検出結果は警告として表示され、リスクスコアのコンテキストも含まれます
- `audit.block_threshold` はブロックのレベルのみを制御し、スキャン自体を無効化するものでは **ありません**
- 常時 audit をスキップする config スイッチはありません。必要な場合はコマンドごとに `--skip-audit` を使用してください
- `--audit-threshold`、`--threshold`、`-T` でコマンドごとに閾値を上書きできます

閾値の config 例:

```yaml
audit:
  block_threshold: HIGH
```

```bash
# ブロックされる — 重大な脅威を検出
skillshare install evil-skill
# → Installation blocked at active threshold. Use --force to override.

# 警告を無視して強制インストール
skillshare install suspicious-skill --force

# スキャンを完全にスキップ（注意して使用）
skillshare install suspicious-skill --skip-audit

# コマンドごとの閾値上書き（同じ意味）
skillshare install suspicious-skill --audit-threshold high
skillshare install suspicious-skill --threshold high
skillshare install suspicious-skill -T h
```

検出結果によるブロック判定を上書きするには `--force`、スキャンを完全にバイパスするには `--skip-audit` を使用します。スキャンの詳細は [audit](/docs/reference/commands/audit) を参照してください。

### 対話式の確認 {#interactive-confirmation}

ターミナルでは、検出結果が閾値に達した skill や agent は、すぐにはブロックされません。`install` は検出結果を一覧表示し、確認します。デフォルトは **No** です。これは `--all` や複数 skill のインストールのすべての skill と、config からのインストールにも適用されます。

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Destructive command in a shell snippet (SKILL.md:12)
? Install anyway?   Yes   No
```

- **Yes** は skill をインストールし、`--force` と同様に、受け入れた検出結果を `.metadata.json` に記録します。そのため、以降の `skillshare update` ではそれらの検出結果で再びブロックされません
- **No** は `Cancelled. Nothing was installed.` と表示し、何も書き込みません。すでにインストール済みの skill はそのまま残ります。コマンドはセキュリティ監査によるブロックとして報告し、非ゼロのコードで終了します

ターミナルがない場合と `--json` を使う場合は、何も確認されません。インストールはブロックされ、コマンドは従来どおり非ゼロのコードで終了します。`--force` と `--skip-audit` の意味は変わりません。スキャンを実行できない場合は、確認の対象になりません。`--yes` はすべての skill を選ぶだけで、この確認には答えません。`--track` でインストールする tracked repository は確認されず、`--force` を使わない限りブロックされたままです。ロックファイルで固定されたコミットへ移動するチェックアウトは同じように確認されます。ただし `--frozen` では確認されません。

インストールの判定は **検出結果の重大度 vs 閾値** で行われます。リスクスコア／ラベルは参考情報として報告されるだけで、それ単体でインストールをブロックすることはありません。デフォルトでは、監査結果は（重大度とメッセージでグルーピングされた）コンパクトな要約として表示されます。完全なリストを見るには `--audit-verbose` を使用してください。

### トラック対象リポジトリの監査ゲート（`--track`）

トラック対象リポジトリは同じ閾値モデルを使用しますが、スキャン範囲と失敗時の処理はより厳格です。

- 新規の `--track` インストールでは、（1 つの Skill フォルダだけでなく）**クローンされたリポジトリ全体** がスキャンされます
- 閾値以上の検出結果があると、`--force` を使わない限りインストールをブロックします
- スキャンを実行できない場合も、`--force` を使ってもインストールをブロックします
- 新規インストールがブロックされた場合、skillshare はクローンしたリポジトリをソースから自動的に削除します
- 自動クリーンアップが失敗した場合、install は明示的なエラーを返し、パスを手動で削除するよう案内します

install 経由の tracked repo 更新（`skillshare install <repo> --track --update`）も、同じ隔離候補の監査フローを使用します。

- 一時 checkout で pull と監査を実行し、既存の source ディレクトリを変更しません
- 拒否またはスキャンエラーの場合、既存の checkout と metadata は変更されません
- 承認された正確な commit を公開し、上流から再度 pull しません
- `--force` は検出結果を上書きできますが、スキャンエラーは上書きできません

### `--force` と `--skip-audit` の違い

どちらもインストールのブロックを解除できますが、動作は異なります。

| フラグ | 監査の実行 | 何が起きるか |
|------|------------------|-------------|
| `--force` | 監査は実行される | 検出結果は生成／記録され続ける。閾値に達してもインストールは継続 |
| `--skip-audit` | 監査はスキップされる | このインストールではスキャンが実行されない |

推奨される使い分け:

- 検出結果を確認したい場合は `--force` を優先してください
- スキャンを意図的にバイパスしたい場合のみ `--skip-audit` を使用してください
- 両方が指定された場合、実際には `--skip-audit` が優先されます（スキャンはスキップされます）

## Skill の除外 {#excluding-skills}

### `--exclude` フラグ

複数 Skill を含むリポジトリからインストールする際、特定の Skill をスキップします。完全一致の名前と **glob パターン** の両方をサポートしています。

```bash
# 特定の Skill 以外をすべてインストール
skillshare install anthropics/skills --all --exclude cli-sentry,delayed-command

# glob パターンで除外
skillshare install anthropics/skills --all --exclude "test-*"

# -y でも動作する
skillshare install org/skills -y --exclude internal-tool

# --skill と組み合わせてきめ細かく制御
skillshare install org/skills -s pdf,commit,docs --exclude docs
```

Skill が除外されると、何がスキップされたかを示すメッセージが表示されます: `Excluded 2 skills: cli-sentry, delayed-command`。

`--exclude` は名前だけを受け付け、パスは使えません。`b[2]` と `b2` という名前の skill がある場合、`--exclude "b[2]"` は `b[2]` だけをスキップします。完全に一致する名前はパターンより優先されます。

:::note 複数 Skill のディスカバリーが必要
`--exclude` は、複数の Skill を含む **git リポジトリ**、または `--skill` を付けたローカルフォルダからインストールする場合にのみ機能します。`--all`、`--yes`、`--skill`、およびインタラクティブ選択モードで動作します。直接インストール（フォルダ全体をインストールするローカルパスや、単一 Skill の git URL）には `--exclude` は適用されません — 指定した場合は警告が表示されます。
:::

### .skillignore {#skillignore}

リポジトリの管理者は、リポジトリルートに `.skillignore` ファイルを作成することで、ディスカバリーから Skill を隠せます。リポジトリからインストールするユーザーには、これらの Skill が選択プロンプトに表示されることはありません。

```text title=".skillignore"
# Internal tooling — not for public use
validation-scripts
scaffold-template

# Exclude all test/eval skills
prompt-eval-*

# Exclude an entire group directory
internal-tools
```

**実例** — [`runkids/my-skills`](https://github.com/runkids/my-skills) は `.skillignore` を使って、Skill ではないディレクトリや内部ツールを除外しています。

```text title=".skillignore"
skillshare
feature-radar
```

`--exclude` と組み合わせることで、ユーザーはさらに選択を絞り込めます。

```bash
skillshare install runkids/my-skills --exclude seo
```

**形式** — [gitignore の構文](https://git-scm.com/docs/gitignore) を使用します。

| パターン | 例 | 動作 |
|---------|---------|----------|
| 完全一致の名前 | `validation-scripts` | そのパスの Skill にマッチ |
| グループ一致 | `feature-radar` | `feature-radar/` 配下の **すべての** Skill にマッチ |
| 正確なパス | `feature-radar/feature-radar` | その特定の Skill のみ |
| `*` ワイルドカード | `prompt-eval-*` | 1 セグメントにマッチ（`/` は越えない） |
| `**` | `**/temp` | 任意のディレクトリ深さでマッチ |
| `?` | `?.md` | 1 文字にマッチ |
| `[abc]` | `[Tt]est` | 文字クラス |
| `!pattern` | `!important` | 否定 — 一度マッチした Skill を再度含める |
| `/pattern` | `/root-only` | `.skillignore` の位置にアンカー |
| `pattern/` | `build/` | ディレクトリのみのマッチ |
| `\#`, `\!` | `\#file` | エスケープされたリテラル文字 |

`#` で始まる行はコメントです。空行は無視されます。

**推奨される使用シーン:**
- 複数 Skill を含むリポジトリを公開する際に、内部ツールや作業中の Skill を隠す
- グループ化された Skill ディレクトリを持つモノレポで、グループ全体を除外する（例: `internal-tools`）
- インストールする全員が特定の Skill を決して発見できないよう、管理者レベルの可視性ルールを強制する

**適さないケース:**
- 直接のローカルパスインストール（ディスカバリーをスキップするため）
- 単一 Skill の直接インストール（`--exclude` と同様に、直接インストールパスでは無視されます）

`.skillignore` は git リポジトリのディスカバリー時に適用されるため、ディスカバリーベースのすべてのインストールパス（`--all`、`--skill`、`--yes`、インタラクティブ選択）に影響します。直接のローカルパスインストール（ディスカバリーを完全にスキップする）には **適用されません**。

:::tip .skillignore の適用範囲
**リポジトリレベル** の `.skillignore`（リポジトリルート内）は、あなたのリポジトリからインストールするユーザーに対して、どの Skill を発見可能にするかを制御します。インストール後、トラック対象リポジトリは `.skillignore` を保持し続け、`doctor`、`status`、`list`、`sync`、`audit`、`diff`、`check` からも尊重されます。

**ソースルート** の `.skillignore`（`~/.config/skillshare/skills/.skillignore`）は、トラック対象・非トラック対象を問わず、すべての Skill にグローバルに適用されます。アンインストールせずに Skill を一時的にミュートしたり、パターン（例: `draft-*`）を除外したりする際に使用します。
:::

### `.skillignore` と `--exclude` の違い

| | `.skillignore` | `--exclude` |
|---|---|---|
| **誰が制御するか** | リポジトリの管理者 | インストールするユーザー |
| **どこに置くか** | リポジトリルートの `.skillignore` | CLI フラグ |
| **いつ適用されるか** | ディスカバリー時（選択の前） | ディスカバリー後（プロンプトの前） |
| **適用範囲** | このリポジトリからインストールするすべてのユーザー | このインストールのみ |
| **要件** | 複数 Skill を含む git リポジトリ、または `-s` を付けたローカルフォルダ | 複数 Skill を含む git リポジトリ、または `-s` を付けたローカルフォルダ |

## Agent サポート

リポジトリをインストールする際、skillshare は Skill と並んで agent（単体の `.md` ファイル）を自動検出します。

- リポジトリに `agents/` ディレクトリがある場合、その中の `.md` ファイルは agent 候補として検出されます
- リポジトリに `skills/` と `agents/` の両方がある場合、両方がインストールされます
- リポジトリにルート直下の `.md` ファイルのみがあり（`SKILL.md` はない）場合、それらは agent として扱われます

### 明示的な agent フラグ

```bash
# リポジトリから agent のみをインストール
skillshare install github.com/user/repo --kind agent

# 名前で特定の agent をインストール（-a は短縮形）
skillshare install github.com/user/repo -a tutor,reviewer

# ファイルパスで 1 つの agent をインストール
skillshare install github.com/user/repo/agents/tutor.md

# プロジェクトモードと組み合わせる
skillshare install github.com/user/repo --kind agent -p
```

`-a <name>` フラグは、Skill の `-s <name>` に相当する agent 用のフラグです。Agent は `~/.config/skillshare/agents/`（グローバル）または `.skillshare/agents/`（プロジェクト）にインストールされます。概念の全体像は [Agents](/docs/understand/agents) を参照してください。

1 つの agent ファイルを指すパスは、その agent だけをインストールし、`-a` と同じ source を記録します。そのため、以降の更新はファイルのあるディレクトリを読み取ります。`--track` とは併用できません。

ローカルフォルダも、取り出すものを指定すれば同じように検索されます。`-s <names>`、`-a <names>`、`--kind agent` のいずれかを付けると、指定したものだけがインストールされます。どれも付けない場合は、`--all` を付けてもフォルダ全体が 1 つの Skill としてインストールされます。ローカルの git リポジトリにある agent を追跡するには、agent を commit してから、リポジトリのルートフォルダを `--track --kind agent` 付きで指定してください。agent のないリポジトリは拒否されます。

### 混在リポジトリでの Skill と agent のスコープ指定

Skill と agent の両方を含むリポジトリでは、フィルタによってインストール対象が正確に制御されます。

| フラグ | インストールされるもの |
|-------|---------------------|
| _（なし）_ | すべての Skill とすべての agent |
| `--all` / `--yes` | すべての Skill とすべての agent |
| `-s <names>` | 指定した Skill のみ — **agent はインストールされない** |
| `-s <names> -a <names>` | 指定した Skill と指定した agent |
| `-a <names>` | 指定した agent のみ |
| `--kind agent` | agent のみ — **Skill はインストールされない** |

```bash
# 混在リポジトリから 1 つの Skill だけをインストール — agent は取り込まれない
skillshare install github.com/user/repo -s pdf

# Skill と agent を 1 つずつ一緒にインストール
skillshare install github.com/user/repo -s pdf -a tutor
```

未知の `-a` 名を指定すると、どの Skill もインストールされる前にコマンド全体が失敗します。そのため、自動化パイプラインが中途半端な状態のインストールを目にすることはありません。

## インストール後

必ずターゲットに配布するために sync してください。

```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync  # ← 忘れずに！
```

## 関連項目

- [list](/docs/reference/commands/list) — インストール済み Skill を表示
- [update](/docs/reference/commands/update) — Skill やトラック対象リポジトリを更新
- [upgrade](/docs/reference/commands/upgrade) — CLI と組み込み Skill をアップグレード
- [uninstall](/docs/reference/commands/uninstall) — Skill を削除
- [sync](/docs/reference/commands/sync) — Skill をターゲットへ sync
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — トラック対象リポジトリによる組織共有
