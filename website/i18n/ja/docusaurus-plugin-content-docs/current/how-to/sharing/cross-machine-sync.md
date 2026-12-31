---
sidebar_position: 4
---

# クロスマシン Sync

git を使って複数のコンピューター間で Skill を Sync します。

## 概要

```mermaid
flowchart LR
    subgraph A["Machine A (Work)"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source (git)"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub Remote"]

    subgraph B["Machine B (Home)"]
        B_SRC["Source (git)"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## マシン間で移動するもの {#what-moves}

`push` と `pull` がバージョン管理するのは git root ディレクトリ内のファイルです。`config.yaml` がこの repository に含まれることはありません。デフォルトの `skills` scope では repo の外に置かれ、`root` scope では ignore されます。各マシンは独自の `config.yaml` を持つため、新しいマシンは `init` がそのマシンで検出したツール、そのデフォルトのパス、Target フィルターなしの状態から始まります。

| リソース | 保存先 | `push` / `pull` で移動するか |
|---|---|---|
| Skills | Skills source | `git_root: skills`（デフォルト）または `root` の場合 |
| Agents | Agents source | `git_root: agents` または `root` の場合 |
| Extras | Extras source | `git_root: extras` または `root` の場合 |
| `.skillignore` と各 Skill の `targets` フィールド | Skills source | Skills と一緒に移動 |
| Targets、そのパス、sync mode、`include` / `exclude` フィルター、`extras:` の定義 | `config.yaml` | いいえ |
| MCP サーバー | `config.yaml`、または `sources.mcp` で指定したファイル | そのファイルが repository 内にある場合のみ |
| Plugins | `config.yaml` の `plugins:` | いいえ |
| Hooks | `config.yaml` の `hooks:` | いいえ |

### フィルター {#filters}

どの Skill がどのツールに届くかを決めるルールは 2 か所にあり、移動するのは 1 つ目だけです:

- **リポジトリ内:** `.skillignore` と、Skill の `SKILL.md` の `targets` フィールド。リポジトリを pull するすべてのマシンがこれに従います。
- **各マシン上:** `config.yaml` にある各 Target の `include` / `exclude` パターンと、`.skillignore.local`。設定したマシンにのみ適用されるため、必要なマシンごとに設定し直してください。[新しいマシンの Target とフィルター](#second-machine-filters)を参照してください。

構文とルールの適用順は[フィルタリングリファレンス](/docs/reference/filtering)にあります。

---

## 最初のマシンのセットアップ

### インタラクティブ（ガイド付きプロンプト）

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### 非インタラクティブ（プロンプトなし）

```bash
# remote にすでに Skill がある場合（または新規に Source を始める場合）
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# 既存の Claude の Skill がある最初のマシン: init 時にインポートする
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

これは:
1. Source ディレクトリを作成する
2. 初回コミットで git を初期化する
3. remote を追加する
4. Target を自動検出して設定する

任意（セットアップ後に追加の AI CLI をインストールした場合のみ）:

```bash
skillshare init --discover
```

その後、Skill をプッシュします。
```bash
skillshare push
```

:::tip すでに初期化済みですか？
既存のセットアップに remote を追加します。
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
これは初期セットアップ後でも動作します。remote を追加し、このマシンにまだ Skill がない場合はリポジトリの Skill を pull します。
:::

---

## 2台目のマシンのセットアップ {#second-machine-setup}

`skillshare init` を実行し、**Connect my existing skillshare repo** を選んでリポジトリの URL を貼り付けます:

<p>
  <img src="/img/init-connect-demo.png" alt="既存のリポジトリに接続する skillshare init" width="720" />
</p>

URL を直接渡すこともできます:

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init は何も書き込まずに先にリポジトリを確認し、その後 pull します。手動での `git clone` は不要です。

:::info 裏側で何が起きているか
1. リポジトリを一時フォルダに clone して Skill 数を数え、構成を判断する: `--git-root root` で push したフォルダ全体か、`skills/` フォルダ内の Skill か
2. このマシンにあるリポジトリと同名の Skill はリポジトリ版を使う。このマシンにしかない Skill は残し、次の `skillshare push` でリポジトリに追加される
3. 確認後: source を作成し、git を初期化し、remote を追加し、remote ブランチにリセットしてトラッキングを設定する
4. このマシンで検出されたツールを設定し、初回 sync を提案する。ターミナルがない場合は、確認せずにその sync を実行する
:::

手動で制御したい場合:

```bash
# 直接 clone してから、既存の Source で init する
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

### 新しいマシンの Target とフィルター {#second-machine-filters}

リポジトリに `config.yaml` は含まれないため、`init` はこのマシンで検出したツールを `include` / `exclude` フィルターなしでセットアップします。その場合、初回 sync はすべての Skill を各ツールに送ります。ただし `.skillignore` や Skill の `targets` フィールドで指定されている場合は除きます。まだ設定がないマシンでは、`init --remote` が pull の前にそのことを表示します:

```text
Remote   git@github.com:you/my-skills.git (12 skills → this machine)
         config.yaml is not pulled: targets, paths, include/exclude filters
```

上記の手動 `git clone` の手順でも、この行が表示されないだけで同じ状態から始まります。

別のマシンでツールが受け取る Skill を制限している場合は、ここでも同じフィルターを設定してください。いちばん簡単なのは初回 sync の後に行う方法です。フィルターを 1 つずつ追加し、`skillshare sync` をもう一度実行します。

```bash
skillshare target claude --add-exclude "work-*"
skillshare sync
```

merge モードと copy モードでは、`sync` はフィルターで除外された Skill について、そのツールに配置したものを削除します。ツール内で編集したコピーは保持され、一覧表示されます。symlink モードはフォルダ全体をリンクするため、Target フィルターは効果がありません。

それらの Skill を最初からツールに入れないようにするには、初回 sync の前にフィルターを設定します:

- **プロンプトあり:** 「Sync to N tools now?」に **No** と答え、フィルターを追加してから `skillshare sync` を実行します。
- **ターミナルなし:** 初回 sync の前に確認はありません。Target なしで始め、その後 Target とフィルターを自分で追加します:

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-targets
skillshare init --discover --select claude,cursor
skillshare target claude --add-exclude "work-*"
skillshare sync
skillshare sync agents   # リポジトリに Agent がある場合
```

自分で実行する初回 sync は、`init` が実行するものより行うことが少なくなります。Agent は `skillshare sync agents` に任せ、ツールにすでにある Skill フォルダは、リポジトリのコピーと同一でもそのまま保持します。`sync` はそれらのフォルダを一覧表示し、`skillshare sync --force` を実行すると、ツールのフォルダをバックアップしたうえでリポジトリ版に置き換えます。

---

## 日々のワークフロー

### マシン A: 変更してプッシュする

```bash
# Skill を編集する（シンボリックリンク経由で変更はすぐに反映される）
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# 任意: プッシュせずにローカルのチェックポイントを作成する
skillshare commit -m "Update my-skill"

# 共有の準備ができたら remote にプッシュする
skillshare push -m "Update my-skill"
```

### マシン B: pull して sync する

```bash
skillshare pull
```

これだけです。`pull` は pull の後で自動的に `sync` を実行します。同期されるのは [git root scope](/docs/reference/targets/configuration#git-root) に含まれるものです。デフォルトでは skills、agents / extras スコープではそのリソース、`git_root: root` では 3 つすべてを同期します。Plugins、MCP サーバー、hooks には以下の追加手順が必要です。

### 1つのコマンドで双方向に

複数のマシンで Skill を編集する場合は、`push` と `pull` の代わりに次のコマンドを実行します:

```bash
skillshare push --pull -m "Update my-skill"
```

変更をコミットし、他のマシンがプッシュした内容をマージしてからプッシュし、target を sync します。競合が発生した場合は、何もプッシュされる前に停止します。[Push と Pull を同時に行う](/docs/reference/commands/push#push-and-pull-together) を参照してください。

---

## Plugins、MCP、Hooks {#plugins-mcp-hooks}

Plugins、hooks、MCP サーバーは `config.yaml` 内の設定であり、`push` と `pull` で移動することはありません。[マシン間で移動するもの](#what-moves)を参照してください。

別のマシンで pull した後、残りは自分で適用します：

```bash
skillshare pull
skillshare sync --all              # agents、extras、MCP、hooks も同期
skillshare sync plugins --no-tui   # plugins は --plugins を付けた場合のみ --all に含まれる
```

### MCP サーバー {#mcp-servers}

サーバー定義は repository 内の別ファイルに置きます。`git_root: root` では、repository は `config.yaml` があるディレクトリ（`~/.config/skillshare`、Windows では `%AppData%\skillshare`）なので、相対パスの `sources.mcp` は commit され、`config.yaml` はローカルに残ります：

```yaml title="config.yaml（各マシンで設定）"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets` は `config.yaml` に残るので、受け取るクライアントはマシンごとに選べます。`sources.mcp` はすべてのマシンで設定してください。既存のサーバーを `config.yaml` から移すには [MCP を独立したファイルに分割する](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file) を、既存の環境を `root` scope に切り替えるには [`git_root`](/docs/reference/targets/configuration#git-root) を参照してください。

Skillshare は認証情報を `fromEnv` 参照として保存し、値そのものは保存しません。各マシンで、Agent が読める場所にそれらの環境変数を設定してください。

### Plugins {#plugins}

共有設定の `plugins:` セクションに version 2 のソース、ref、ターゲット選択を保存できます。StateDir は各マシンに保持してください。設定を別々に管理する場合は、**Plugins → Share** から add コマンドをコピーできます。
特定のマシンだけで plugin を外す、または 1 台だけにインストールするには、そのマシンで [`--machine-local`](/docs/reference/commands/plugin#machine-local) か plugin の **このマシンだけ設定…** メニューを使ってターゲットを選びます。共有の選択はそのまま残ります。

新しいマシンでは `skillshare plugin sync` でソースを確認し、ローカルの snapshot パスにインストールします。確認と commit 固定はマシンごとです。ブランチ ref はインストールや更新時に解決され、非対話 sync が別のマシンで確認した版より新しい commit を使う場合があります。同じ版が必要なら `source_ref` に commit SHA を指定してください。ローカルソースのパスは各マシンに存在する必要があります。

native-only 宣言は「このマシンでインポートが必要」と表示され、sync はスキップします。各マシンのネイティブクライアントでインストール後、`skillshare plugin import LOCAL-ID --from TARGET --name NAME` を実行してください。既存のソース宣言へのインポートはローカルの記録だけを作り、他のマシンのソース設定やインストールを変更しません。

Claude または Codex の plugin は、Agent 自身の marketplace にあるものであれば、ネイティブ ID で共有することもできます。`--share` を付けて一度インポートすると、他のマシンは次回の sync でその marketplace からインストールします。Skillshare はその内容をレビューしないため、ターミナルなしの sync は `skillshare plugin sync --accept-native` を待ちます。詳しくは[マシン間で共有するネイティブ ID](/docs/reference/commands/plugin#native-ids)を参照してください。

**最初の v2 編集前に全 writer を更新し、共有 YAML が旧形式のうちに各マシンで `skillshare plugin list` を実行してください。** ローカルの移行情報を保存できます。[プラグインの状態と移行](/docs/reference/commands/plugin#host-state)を参照してください。

`sync` は不足する plugin のインストール、変更された ref の反映、ローカルのクリーンアップの再試行を行います。同じ ref の新リリースには `skillshare plugin check` と `skillshare plugin update` を使ってください。

### Hooks {#hooks}

Hooks には別ファイルがありません。`config.yaml` の `hooks:` セクションを別のマシンにコピーし、`skillshare sync hooks` を実行します。

### 各マシンに残るもの {#per-machine}

- Targets、そのパス、sync mode、`include` / `exclude` フィルター。すべて `config.yaml` にあります。[新しいマシンの Target とフィルター](#second-machine-filters)を参照してください。
- plugin をインストールする native CLI（`claude`、`codex` など）は、Skillshare を実行する環境にインストールされ、`PATH` 上にある必要があります。スケジュールされたジョブの `PATH` は、ターミナルより短いことがよくあります。Codex は Codex デスクトップ app と Homebrew のフォルダーからも探されます。別の場所にあるマシンでは [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) を設定してください。
- サインイン、OAuth トークン、native の信頼確認、有効/無効の状態は各 Agent に残ります。
- MCP サーバーが参照する環境変数の値。
- 組み込みの `skillshare` Skill（リポジトリから外した場合）。[各マシンのローカルに置く](/docs/reference/commands/upgrade#local-only)を参照してください。

---

## コマンド

### Commit

プッシュせずにローカルのチェックポイントを作成します。

```bash
skillshare commit                  # デフォルトのメッセージ
skillshare commit -m "Add pdf"     # カスタムメッセージ
skillshare commit --dry-run        # プレビュー
```

**何が起きるか:**
```
git add -A
git commit -m "Add pdf"
```

`commit` は remote を必要とせず、プッシュすることも決してありません。

### Push

ローカルの変更をコミットしてプッシュします。

```bash
skillshare push                  # 自動生成されたメッセージ
skillshare push -m "Add pdf"     # カスタムメッセージ
```

**何が起きるか:**
```
git add -A
git commit -m "Add pdf"
git push          # 初回のプッシュでは自動的に upstream を設定する
```

### Pull

remote の変更を pull して sync します。

```bash
skillshare pull
```

**何が起きるか:**
```
git pull           # 両方のマシンでコミットした場合はマージ。初回 pull では fetch + マージまたは reset
skillshare sync
```

---

## 競合の処理

### Pull が失敗する（ローカルに未コミットの変更がある）

ローカルの変更を保持したいがまだプッシュする準備ができていない場合は、先にローカルでコミットします。

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push が失敗する（remote が先に進んでいる）

Git が `fetch first` または `non-fast-forward` を返した場合は、先にリモートの新しいコミットを取り込んでください。`[remote rejected]` の場合は、エラーの上にあるサーバーの説明を確認してください。プルしてもブランチ保護やファイルサイズの制限は解除されません。

```
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

**解決策:**
```bash
skillshare pull
skillshare push
```

### ローカルに未コミットの変更があるために Pull が失敗し続ける

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**解決策:**
```bash
# オプション 1: 先にローカルでコミットする
skillshare commit -m "Local changes"
skillshare pull

# オプション 2: 先に自分の変更をプッシュする
skillshare push -m "Local changes"
skillshare pull

# オプション 3: 変更を一時的に stash する
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### マージの競合

初回の pull でも `.metadata.json` をエントリごとにマージし、両マシンで `.gitignore` の管理ブロックに追加したルールをまとめます。どちらかで削除したルールは復活しません。ブロック外の競合は手動で解決してください。 その他の競合があると pull は停止し、マージを取り消して対象ファイルを表示します。

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**解決方法:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # マージをやり直し、競合を残す
# 競合したファイルを編集する
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## ステータスを確認する

```bash
skillshare status
```

表示内容:
- Git のステータス（clean、ahead、behind）
- remote の設定
- Sync のステータス

---

## プライベートリポジトリ

プライベートリポジトリには SSH URL を使います。

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

ホスト型 Git を使わない場合は、リポジトリを自分のマシンの 1 台に置き、SSH 経由で接続します。[プライベートネットワーク上のマシン](/docs/how-to/sharing/private-network) を参照してください。

---

## ヒント

### SSH キーを使う

パスワードプロンプトを避けるために SSH キーをセットアップします。
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# 公開鍵を GitHub に追加する
```

### dotfiles 用のポータブルなパス

`config.yaml` を dotfiles 経由で共有する場合、`preserve_tilde_on_save` を有効にして、パスを
`/home/alice/...` ではなく `~/...` のまま保持します。

```yaml
preserve_tilde_on_save: true
```

これにより、異なるユーザー名や OS 固有のホームプレフィックスを持つマシン間で同じ config を使ったときの
ノイズの多い diff を防げます。[Configuration — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save)
を参照してください。

### 複数の remote

バックアップ用の remote を追加します。
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### シェル起動時に Sync する

`~/.bashrc` または `~/.zshrc` に追加します。
```bash
# ターミナルを開いたときに skillshare を Sync する（remote が設定されている場合）
skillshare pull 2>/dev/null
```

---

## 一覧から Skill を再インストールする {#alternative-install-from-config}

グローバルインストールでは、Skill のソース内の `.metadata.json`（既定では `~/.config/skillshare/skills/.metadata.json`）を読み取ります。ターゲット、パス、フィルターは各マシンの `config.yaml` で管理します。

記録には認証情報やコマンドが含まれる場合があります。公開や既存の記録の上書きは避けてください。再インストールできるのは取得元にアクセスできる未導入の Skill だけです。ローカルファイルと変更は別途バックアップしてください。

新しいマシンでプロジェクトの外から `skillshare init` を実行し、安全な方法で記録を新しいソースに転送します。同期前にターゲットとフィルターを確認してください。

```bash
skillshare install -g
skillshare sync -g --dry-run
skillshare sync -g
```

プロジェクトでは `skillshare install -p` と `skillshare uninstall -p` が `.skillshare/config.yaml` の `skills:` 一覧を管理します。このファイルをコミットし、新しいクローンで `skillshare install -p && skillshare sync -p` を実行します。

### どちらを使うべきか

| | `push` / `pull` | `install`（引数なし） |
|---|---|---|
| Sync されるもの | 実際の Skill ファイル（完全な内容） | 記録された取得元から再インストール |
| ローカル/手書きの Skill | 含まれる | 含まれない（Source URL がない） |
| 必要なセットアップ | Source ディレクトリの Git remote | `skills/.metadata.json` (global) · `.skillshare/config.yaml` (-p) |
| Project mode | Global のみ | `-p`（`.skillshare/config.yaml`）で動作する |
| メンテナンス | 変更後に手動で `push` | install/uninstall 時に自動調整される |

**推奨**: 個人のクロスマシン Sync には `push`/`pull` を使ってください。チームのオンボーディングや
プロジェクトセットアップには config からの `install` を使ってください。

---

## 関連項目

- [push](/docs/reference/commands/push) — remote へのプッシュ
- [pull](/docs/reference/commands/pull) — remote からの Pull
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — config からのインストール
- [組織全体の Skill](./organization-sharing.md) — チーム共有
- [プライベートネットワーク上のマシン](/docs/how-to/sharing/private-network) — ホスト型 Git なし、リモートのダッシュボード、MCP で提供する Skill
- [init](/docs/reference/commands/init) — `--remote` での Init
