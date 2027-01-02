---
sidebar_position: 2
---

# 環境変数

skillshare の動作を変える環境変数です。skillshare が他のツールのファイルを探すために参照する、そのツール側の変数は[他のツールの変数](#other-tools)にまとめています。

## 設定

### SKILLSHARE_AUTO_UPDATE_CHECK {#skillshare_auto_update_check}

グローバル config.yaml の `updates.auto_check` より優先されます。`false` にすると CLI、Web UI、この設定に対応したデスクトップアプリの自動バージョン確認、更新通知とバージョンバッジを無効にします。手動確認とアップグレードは利用できます。設定ファイルへの書き戻しは行いません。未設定時は設定ファイルを使い、既定値は `true` です。`true/false`、`1/0`、`t/f` と Go の真偽値の大文字小文字表記を受け付け、空または無効な値は無視します。GUI アプリは起動時にこの環境変数を継承する必要があります。

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

デスクトップでの対応には [skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126) を含むアプリのリリースが必要です。CLI だけを更新しても、古いデスクトップ版の自動確認は無効になりません。

[updates](/docs/reference/commands/updates)

### SKILLSHARE_CONFIG

Config ファイルのパスを上書きします。

```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

**デフォルト:** `~/.config/skillshare/config.yaml`

---

### XDG_CONFIG_HOME

[XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/) に従い、
ベースとなる設定ディレクトリを上書きします。

```bash
export XDG_CONFIG_HOME=~/my-config
# skillshare は ~/my-config/skillshare/ を使うようになる
```

**デフォルトの挙動:**

| プラットフォーム | デフォルト |
|----------|---------|
| Linux | `~/.config/skillshare/` |
| macOS | `~/.config/skillshare/` |
| Windows | `%AppData%\skillshare\` |

**優先順位:** `SKILLSHARE_CONFIG` > `XDG_CONFIG_HOME` > プラットフォームのデフォルト。

OpenCode や Crush など一部の Target も、skills をこのディレクトリ配下に置きます。[`~/.config` 配下の Target](../targets/supported-targets.md#targets-under-config) を参照してください。

:::note
初期セットアップの後で `XDG_CONFIG_HOME` を設定した場合、既存の `~/.config/skillshare/` ディレクトリを
手動で新しい場所に移動してください。
`config.yaml` の `sources:` で旧ディレクトリを指すパスだけを変更し、`skillshare sync -g` でグローバルのリンクを更新してください。
:::

---

### XDG_DATA_HOME

データディレクトリ（バックアップ、trash）を上書きします。

```bash
export XDG_DATA_HOME=~/my-data
# skillshare は ~/my-data/skillshare/backups/ と ~/my-data/skillshare/trash/ を使うようになる
```

**デフォルト:** `~/.local/share/skillshare/`

---

### XDG_STATE_HOME

状態ディレクトリ（操作ログ、マシンローカルのプロジェクト登録と変更用ロック）を上書きします。

```bash
export XDG_STATE_HOME=~/my-state
# skillshare は ~/my-state/skillshare/logs/, ~/my-state/skillshare/projects/ を使うようになる
```

**デフォルト:** `~/.local/state/skillshare/`

未設定の場合、Windows のプロジェクト登録とロックは `%LOCALAPPDATA%\skillshare\state` に保存されます。この上書き先はマシン内に保持してください。[ローカル登録と共有定義](../commands/project.md#local-registrations)を参照してください。

---

### XDG_CACHE_HOME

キャッシュディレクトリ（バージョンチェックキャッシュ、UI dist キャッシュ）を上書きします。

```bash
export XDG_CACHE_HOME=~/my-cache
# skillshare は ~/my-cache/skillshare/ を使うようになる
```

**デフォルト:** `~/.cache/skillshare/`

:::tip 自動移行
v0.13.0 以降、skillshare はバックアップ、trash、ログについて XDG Base Directory Specification に
従います。古いバージョンからアップグレードする場合、これらのディレクトリは初回実行時に
`~/.config/skillshare/` から正しい XDG の場所へ自動的に移行されます。
:::

---

### SKILLSHARE_GITLAB_HOSTS

ネストされたサブグループに対応させるセルフマネージドの GitLab ホスト名のカンマ区切りリストです。
config ファイルがない場合がある CI/CD で便利です。

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

環境変数と config ファイルの [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) の
両方が設定されている場合、それらの値は**マージ**されます（重複排除）。無効なエントリ（scheme、パス、
ポートを含む、または空のもの）は黙ってスキップされます。

**デフォルト:** なし（config ファイルの値のみが使われる）

---

### SKILLSHARE_AZURE_HOSTS

セルフホストの Azure DevOps Server ホスト名のカンマ区切りリストです。

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com,tfs.internal.io
```

環境変数と config ファイルの [`azure_hosts`](/docs/reference/targets/configuration#azure_hosts) の
両方が設定されている場合、それらの値は**マージ**されます（重複排除）。環境変数内の無効なエントリは
黙ってスキップされます。

**デフォルト:** _(なし)_

### SKILLSHARE_GITEA_HOSTS

セルフホストの Gitea ホスト名のカンマ区切りリストです。名前に `gitea` を含むホストはこれがなくても
検出されます。

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com,code.internal.io
```

config ファイルの [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) とマージされます。

**デフォルト:** _(なし)_

### SKILLSHARE_CNB_HOSTS

セルフホストの CNB ホスト名のカンマ区切りリストです。`cnb.cool` はこれがなくても検出されます。

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com
```

config ファイルの [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts) とマージされます。

**デフォルト:** _(なし)_

---

## Web UI

### SKILLSHARE_UI_BASE_PATH

リバースプロキシの背後で Web ダッシュボードを配信するための URL サブパスを設定します。

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare skillshare ui --host 0.0.0.0 --no-open
```

`--base-path /skillshare` と同等です。両方が設定されている場合はフラグが優先されます。

**デフォルト:** なし（ダッシュボードはルート `/` で配信される）

Nginx と Caddy の例については [リバースプロキシ](/docs/reference/commands/ui#reverse-proxy) を
参照してください。

### SKILLSHARE_UI_TRUSTED_ORIGINS

`localhost` と IP アドレス以外でウェブダッシュボードが応答するアドレスを、カンマ区切りで指定します。リバースプロキシのドメインなどです。

```bash
SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

`--trusted-origin https://tools.example.com` と同等です。フラグが指定された場合、この環境変数は無視されます。

**デフォルト:** なし

[リバースプロキシ](/docs/reference/commands/ui#reverse-proxy) を参照してください。

### SKILLSHARE_UI_HOST

`skillshare ui start` がバインドするアドレスで、`skillshare ui stop` が停止する対象のアドレスです。

```bash
SKILLSHARE_UI_HOST=0.0.0.0 skillshare ui start --no-open
```

`--host` が優先されます。`skillshare ui` 単体ではこの変数を読まないため、そちらでは `--host` を指定してください。この変数、`SKILLSHARE_UI_PORT`、`SKILLSHARE_UI_BASE_PATH` のいずれかが設定されている場合、`start` と `stop` は、最後にバックグラウンドで動いたサーバーが記録したアドレスではなく、これらの変数を使います。

**デフォルト:** `127.0.0.1`

### SKILLSHARE_UI_PORT

`skillshare ui start` が待ち受けるポートで、`skillshare ui stop` が停止する対象のポートです。

```bash
SKILLSHARE_UI_PORT=8080 skillshare ui start
```

`--port` が優先されます。`skillshare ui` 単体ではこの変数を読まないため、そちらでは `--port` を指定してください。

**デフォルト:** `19420`

### SKILLSHARE_HEADLESS

リモートホストやコンテナなど、サーバーの画面の前に誰もいない環境では `1` に設定します。ダッシュボードのボタンのうち、サーバーのマシン上でファイルマネージャーやエディタを開くものは、そこにウィンドウを開く代わりにエラーを返すようになります。`1` 以外の値は効果がありません。

```bash
SKILLSHARE_HEADLESS=1 skillshare ui --host 0.0.0.0 --no-open
```

**デフォルト:** なし

### VISUAL / EDITOR

ダッシュボードがファイルをエディタで開くとき、エディタが選ばれていなければ `$VISUAL`、次に `$EDITOR` を試します。値には `code --wait` のように引数を含められます。ダッシュボードにはターミナルがなく実行できないため、ターミナルエディタ（`vi`、`vim`、`nvim`、`nano`、`pico`、`micro`、`hx`、`helix`）はスキップされます。

```bash
export VISUAL="code --wait"
```

**デフォルト:** 使える値がない場合は、`PATH` 上で最初に見つかった `code`、`cursor`、`zed`、`subl`、`windsurf`、`idea` のいずれか。それもなければ、そのファイルに対するオペレーティングシステムの既定アプリ

---

## MCP サーバー {#mcp-server}

### SKILLSHARE_MCP_TOKEN

HTTP クライアントが [`skillshare mcp serve --http`](/docs/reference/commands/mcp#serve-skills-over-mcp) に送る必要がある Bearer トークンです。アドレスがループバックアドレスでない場合は必須です。設定した場合、すべてのリクエストにこのトークンが必要です。

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem
```

**デフォルト:** なし

---

## ターミナルの色 {#terminal-colors}

### SKILLSHARE_THEME

CLI と TUI 出力のパレットで、`light`、`dark`、`auto` のいずれかです。`auto`、不明な値、または未設定の場合、skillshare はターミナルに背景色を問い合わせ、応答を最大 300 ミリ秒待ちます。応答がない場合は、`COLORFGBG` が設定されていればそこから背景色を読み取り、なければ `dark` を使います。`light` または `dark` を設定した場合は問い合わせません。使用中のテーマは [`doctor`](/docs/reference/commands/doctor) が表示します。

```bash
export SKILLSHARE_THEME=light
```

**デフォルト:** `auto`

### NO_COLOR

空でない値を設定すると、[no-color.org](https://no-color.org/) の定義に従って色が無効になります。`SKILLSHARE_THEME` より優先されます。

```bash
NO_COLOR=1 skillshare status
```

### CI / TERM

Windows 以外では、stdin と stdout がどちらもターミナルで、`CI` が設定されておらず、`TERM` が空でも `dumb` でもない場合にだけ、skillshare はターミナルに背景色を問い合わせます。それ以外で `SKILLSHARE_THEME` がなければ `dark` パレットを使います。screen や tmux の中（`TERM` が `screen` または `tmux` で始まる場合）では問い合わせず、`COLORFGBG` だけを読みます。

---

## GitHub API

### GITHUB_TOKEN

プロバイダーのトークンは HTTPS の既定ポート（または 443）でのみ送信されます。対象は `github.com`、`gitlab.com`、`bitbucket.org`、`dev.azure.com`、`*.visualstudio.com`、`gitea.com`、`cnb.cool` です。セルフホストの Gitea/CNB は、名前にプロバイダー名を含む場合も `gitea_hosts`/`cnb_hosts` に正確なホスト名の登録が必要です。セルフホストの GitHub/GitLab などにはホスト別の Git credential helper を使うか、対象の実行時だけ `SKILLSHARE_GIT_TOKEN` を設定してください。この汎用フォールバックは**任意の HTTPS ソース**に送信されます。名前による判定だけではプロバイダートークンの送信は許可されません。

GitHub の personal access token です。

**用途:**
- GitHub API リクエスト（`skillshare search`、`skillshare install`）
- **Git clone 認証** — HTTPS 経由でプライベートリポジトリをインストールする際に自動的に注入される

**トークンの作成方法:**
1. https://github.com/settings/tokens にアクセスする
2. 新しいトークン（classic）を生成する
3. スコープ: プライベートリポジトリには `repo`、公開リポジトリにはなし
4. トークンをコピーする

公式ドキュメント: [Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

**使い方:**
```bash
export GITHUB_TOKEN=ghp_your_token_here
skillshare install https://github.com/org/private-skills.git --track
```

**Windows:**
```powershell
# 現在のセッション
$env:GITHUB_TOKEN = "ghp_your_token"

# 永続化
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

### GH_TOKEN

代替の GitHub トークン変数です。[GitHub CLI (`gh`)](https://cli.github.com/) が使用し、skillshare は
フォールバックとして認識します。

**トークン解決の順序:** `GITHUB_TOKEN` → `GH_TOKEN` → `gh auth token`

すでに `gh` を使っていて `gh auth login` で認証済みなら、skillshare は自動的にトークンを取得します —
追加の環境変数は不要です。

```bash
export GH_TOKEN=ghp_your_token_here
skillshare search "react patterns"
```

---

## Git 認証 {#git-authentication}

これらの変数は、プライベートリポジトリの HTTPS 認証を有効にします。設定されている場合、skillshare は
`install` と `update` の際にトークンを自動的に注入します — URL の変更は不要です。

詳細と CI/CD の例については [プライベートリポジトリ](/docs/reference/commands/install#private-repositories)
を参照してください。


### GITLAB_TOKEN

GitLab の personal access token または CI job token です。GitLab がホストするプライベートリポジトリの
HTTPS clone に使われます。

**トークンの作成方法:**
1. https://gitlab.com/-/user_settings/personal_access_tokens にアクセスする
2. 新しいトークンを追加する
3. スコープ: `read_repository`（pull のみ）または `read_repository` + `write_repository`（push と pull）
4. トークン（`glpat-` プレフィックス）をコピーする

公式ドキュメント: [Token overview](https://docs.gitlab.com/security/tokens/)

:::warning トークンの種類
git 操作に使えるのは **Personal Access Token**（`glpat-`）と **Project/Group Access Token** のみです。
Feed Token（`glft-`）は git アクセスを**持ちません**。
:::

```bash
export GITLAB_TOKEN=glpat-xxxxxxxxxxxxxxxxxxxx
skillshare install https://gitlab.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxxxxxxxxxxxxxxxxxx"
```

### BITBUCKET_TOKEN

Bitbucket のリポジトリアクセストークン、または app password です。Bitbucket がホストするプライベート
リポジトリの HTTPS clone に使われます。

**トークンの作成方法（リポジトリアクセストークン）:**
1. Repository → Settings → Access tokens に移動する
2. **Read** 権限（pull のみ）または **Read + Write**（push と pull）でトークンを作成する
3. トークンをコピーする — `x-token-auth` を自動的に使用（ユーザー名は不要）

**トークンの作成方法（app password）:**
1. https://bitbucket.org/account/settings/app-passwords/ にアクセスする
2. **Repositories: Read**（pull のみ）または **Repositories: Read + Write**（push と pull）で
   app password を作成する
3. `BITBUCKET_USERNAME` も設定する（または URL に `https://<username>@bitbucket.org/...` として含める）

公式ドキュメント: [Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

**Windows:**
```powershell
$env:BITBUCKET_USERNAME = "your_bitbucket_username"
$env:BITBUCKET_TOKEN = "your_app_password"
```

### BITBUCKET_USERNAME

`BITBUCKET_TOKEN` が app password の場合に、それと一緒に使われる Bitbucket のユーザー名です。

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### AZURE_DEVOPS_TOKEN

Azure DevOps の Personal Access Token（PAT）です。Azure DevOps がホストするプライベートリポジトリの
HTTPS clone に使われます。

**トークンの作成方法:**
1. `https://dev.azure.com/{org}/_usersSettings/tokens` に移動する
2. **+ New Token** を選択する
3. スコープ: **Code → Read**（pull のみ）または **Code → Read & Write**（push と pull）
4. トークン（`AZDO` シグネチャ付きの84文字の文字列）をコピーする

公式ドキュメント: [Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo --track
```

**Windows:**
```powershell
$env:AZURE_DEVOPS_TOKEN = "your_pat_here"
```

### GITEA_TOKEN

Gitea のアクセストークンです。`gitea.com` とセルフホストの Gitea 上のプライベートリポジトリの
HTTPS clone、およびフルクローンなしでサブディレクトリをインストールする際の Gitea Contents API に
使われます。

**トークンの作成方法:**
1. Gitea で **Settings → Applications** に移動する
2. 新しいトークンを生成する
3. 権限: `repository: Read`（pull のみ）または `repository: Read and Write`（push と pull）

```bash
export GITEA_TOKEN=your_token
skillshare install https://gitea.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITEA_TOKEN = "your_token"
```

セルフホストの Gitea は、名前に `gitea` を含む場合も `GITEA_TOKEN` の送信に [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) への正確なホスト名の登録が必要です。プロバイダー認証は HTTPS の既定ポートまたは 443 に限定されます。
それがなければ代わりに `SKILLSHARE_GIT_TOKEN` が使われます。

### CNB_TOKEN

リポジトリへの読み取り権限を持つ [CNB](https://cnb.cool) のアクセストークンです。`cnb.cool` と
セルフホストの CNB 上のプライベートリポジトリの HTTPS clone に使われます。

```bash
export CNB_TOKEN=your_token
skillshare install https://cnb.cool/org/skills --track
```

**Windows:**
```powershell
$env:CNB_TOKEN = "your_token"
```

別のドメイン上のプライベートデプロイには [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts)
が必要です。

### SKILLSHARE_GIT_TOKEN

任意の HTTPS git ホスト用の汎用フォールバックトークンです。プラットフォーム固有のトークンが
設定されていない場合に使われます。

```bash
export SKILLSHARE_GIT_TOKEN=your_token
skillshare install https://git.example.com/org/skills.git --track
```

**Windows:**
```powershell
$env:SKILLSHARE_GIT_TOKEN = "your_token"
```

**トークンの優先順位:** プラットフォーム固有（`GITHUB_TOKEN`、`GITLAB_TOKEN`、`BITBUCKET_TOKEN`、
`AZURE_DEVOPS_TOKEN`、`GITEA_TOKEN`、`CNB_TOKEN`） > `SKILLSHARE_GIT_TOKEN`。

---

## Plugin と hook {#plugins}

### SKILLSHARE_CODEX_CLI

[plugin コマンド](/docs/reference/commands/plugin)と [`skillshare run`](/docs/reference/commands/run) が使う Codex CLI を、このマシンだけで指定します。Skillshare が Codex を自分で見つけられないときに設定します。環境変数から読むため、macOS と Windows で同じ `config.yaml` を共有しても、もう一方で誤りになるパスを書く必要はありません。

設定しない場合、Skillshare はまず `PATH` の `codex` を実行し、次の場所を順に試します。

| OS | 場所 |
|---|---|
| macOS | `/opt/homebrew/bin/codex`、`/usr/local/bin/codex`、および Codex app に同梱の CLI（`/Applications` または `~/Applications` の `ChatGPT.app` または `Codex.app`） |
| Windows | 公式 PowerShell インストーラーの `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`、次に Codex app がインストールする CLI：`%LOCALAPPDATA%\OpenAI\Codex\bin\<version>\codex.exe`（最新のもの） |

```bash
export SKILLSHARE_CODEX_CLI=/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex
```

**Windows:**
```powershell
$env:SKILLSHARE_CODEX_CLI = "C:\Tools\codex.exe"
```

独自の `cli` を設定した [account target](/docs/reference/commands/plugin#accounts) は、その `cli` を使い続けます。

### SKILLSHARE_OPENCODE_CLI

[plugin コマンド](/docs/reference/commands/plugin)、[hooks](/docs/reference/commands/hooks)、[`skillshare run`](/docs/reference/commands/run) が使う OpenCode CLI を、このマシンだけで指定します。いずれも CLI にバージョンを問い合わせ、OpenCode v1 と v2 のどちらかを選びます。AppImage など、Skillshare が OpenCode を自分で見つけられないときに設定します。環境変数から読むため、複数のマシンで共有する `config.yaml` にマシン固有のパスを書く必要はありません。

設定しない場合、Skillshare はまず `PATH` の `opencode` を実行し、次に OpenCode Desktop に同梱の CLI を次の順に試します。安定版アプリが先、次に Beta と Dev、最後に以前のリリースがインストールしていたフォルダーです。

| OS | 場所 |
|---|---|
| macOS | `/Applications` または `~/Applications` の `OpenCode.app`、`OpenCode Beta.app`、`OpenCode Dev.app` にある `Contents/Resources/opencode-cli`（以前のリリース：`Contents/MacOS/opencode-cli`） |
| Windows | `%LOCALAPPDATA%\Programs\ai.opencode.desktop\resources\opencode-cli.exe`。他のチャンネルはアプリ ID の後ろに `.beta` または `.dev` が付きます（以前のリリース：`%LOCALAPPDATA%\Programs\@opencodedesktop\resources\opencode-cli.exe`、または `%LOCALAPPDATA%\OpenCode`、`OpenCode Beta`、`OpenCode Dev` の `opencode-cli.exe`） |
| Linux | deb または rpm パッケージの `/opt/OpenCode/resources/opencode-cli`。他のチャンネルは `/opt/OpenCode Beta/…` または `/opt/OpenCode Dev/…`（以前のリリース：`/usr/bin/opencode-cli`） |

```bash
export SKILLSHARE_OPENCODE_CLI=/path/to/opencode-cli
```

**Windows:**
```powershell
$env:SKILLSHARE_OPENCODE_CLI = "C:\Tools\opencode.exe"
```

独自の `cli` を設定した account target は、[plugins](/docs/reference/commands/plugin#accounts) でも [hooks](/docs/reference/commands/hooks#accounts) でも、その `cli` を使い続けます。

---

## HTTPS アーカイブ {#archive-limits}

[HTTPS アーカイブ URL からインストールした Skill](/docs/reference/commands/install#https-zip-archives) の上限です。それぞれ正の整数を指定します。それ以外の値ではデフォルトのままになり、`1099511627776`（1 TiB）を超える値はその値として扱います。デフォルトは Vercel の `skills` CLI と同じです。

### SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES

ダウンロードするアーカイブの最大サイズ（バイト）です。デフォルトは `10485760`（10 MiB）です。

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES

展開したファイルの合計サイズの上限（バイト）です。デフォルトは `26214400`（25 MiB）です。

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES

アーカイブに含められるエントリ数の上限です。デフォルトは `1000` です。

```bash
SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES=52428800 skillshare install https://host/large-pack.zip
```

---

## Git SSL / TLS {#git-ssl--tls}

これらの標準的な Git 環境変数は、すべての git 操作にそのまま渡されます。自己署名証明書や内部 CA を
使うセルフホストの Git サーバー（GitLab、Gitea など）に便利です。

### GIT_SSL_CAINFO

カスタム CA 証明書バンドルへのパスです。セルフホストの Git サーバーが内部 CA によって署名された
証明書を使っている場合に使用します。

```bash
export GIT_SSL_CAINFO=/path/to/ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

### GIT_SSL_NO_VERIFY

SSL 証明書の検証を完全に無効化します。CA 証明書のセットアップが現実的でない場合の最終手段として
使用してください。

:::warning セキュリティリスク
SSL 検証を無効化すると、中間者攻撃に対して脆弱になります。適切な CA バンドルを使った
`GIT_SSL_CAINFO` を優先するか、代わりに SSH を使ってください。
:::

```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**代替案: SSL を完全に回避するために SSH を使う:**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

### GIT_SSH_COMMAND

git に渡される SSH コマンドです。上の変数と同様にそのまま git へ渡され、独自のキーやプロキシを使うときに指定します。

```bash
GIT_SSH_COMMAND="ssh -i ~/.ssh/skills_key" skillshare install git@github.com:org/skills.git --track
```

未設定の場合、[`init --remote`](/docs/reference/commands/init) のリモート確認は `ssh -o BatchMode=yes -o ConnectTimeout=8` を実行するため、キーがなくてもパスフレーズを待たずに数秒で失敗します。

---

## テスト

### SKILLSHARE_TEST_BINARY

統合テスト用の CLI バイナリパスを上書きします。

```bash
SKILLSHARE_TEST_BINARY=/path/to/skillshare go test ./tests/integration
```

**デフォルト:** プロジェクトルートの `bin/skillshare`

---

## 他のツールの変数 {#other-tools}

skillshare が同期先とするツール側の変数です。各ツールのドキュメントどおりに設定してください。skillshare はそのツールが使うファイルを探すためにこれらを読みます。

| 変数 | ツール | skillshare の動作 |
|----------|------|----------------------|
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`, `GROK_HOME`, `COPILOT_HOME` などの Agent ホーム | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Grok, Copilot など | 変数が指すホームに、その Agent のグローバルな MCP ファイルと hook ファイルを書き込みます。一覧は[ネイティブの書き込み先](/docs/reference/commands/mcp#native-destinations)を参照。Claude Code、Codex、OpenCode、Pi、Oh My Pi では、変数の値が宣言済みの [account の `config_dir`](/docs/reference/targets/configuration#agent-config-dir) と一致する場合、通常の target は既定のホームのままになります。[この表](/docs/reference/targets/supported-targets#tool-folder-variables)のツールでは、skills、agents、指示ファイルも変数に従います |
| `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT` | OpenCode | グローバルな [plugin](/docs/reference/commands/plugin) 同期は絶対パスの `OPENCODE_CONFIG` を尊重します。プロジェクトの plugin 同期は `OPENCODE_CONFIG` または `OPENCODE_CONFIG_DIR` が設定されていると拒否し、`OPENCODE_CONFIG_CONTENT` が設定されていると、どの plugin 同期も拒否します。[Hooks](/docs/reference/commands/hooks) は、`OPENCODE_CONFIG` または `OPENCODE_CONFIG_CONTENT` が設定されている間、OpenCode の登録管理を拒否します |
| `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE`, `OPENCODE_DISABLE_EXTERNAL_SKILLS` | OpenCode | skillshare は、OpenCode がスキップするフォルダ（`~/.claude/skills` や `.claude/skills` など）を、OpenCode が読み込むフォルダとして数えなくなります。[`doctor`](/docs/reference/commands/doctor) がこれらを報告します |
| `PI_CODING_AGENT_SESSION_DIR` | Pi | [`analyze`](/docs/reference/commands/analyze#skill-usage) は、この絶対パスのフォルダにある Pi のセッションログからも Skill のロードを数えます |
| `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR` | Oh My Pi | OMP の [plugin 管理](/docs/reference/commands/plugin)をブロックします。名前付きプロファイルは `PI_CODING_AGENT_DIR` を無視します |
| `OMP_PROFILE`, `PI_PROFILE` | Oh My Pi | OMP [plugin 管理](/docs/reference/commands/plugin)が使う名前付きプロファイルと plugin ストアを選択します（定義されていれば `OMP_PROFILE` が優先） |
| `PI_CONFIG_FILES` | Oh My Pi | 設定のオーバーレイで変わりうるため、有効な OMP 拡張機能を不明として報告します |
| `XDG_DATA_HOME` | Muse Code | Muse はインストールした plugin を `$XDG_DATA_HOME/muse` の下に保存します。Skillshare は、そこにインストールした [plugin](/docs/reference/commands/plugin) をそのフォルダに紐付けるため、この変数が変わると、元に戻すまでそれらをブロックします。Muse アカウントの [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) は、そのアカウントに対してのみ `XDG_DATA_HOME` として設定されます。この変数がアカウントのストアを指している間は、通常の `muse` Target がブロックされます |
| アカウントを選ぶ変数 | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Muse Code | [`skillshare run`](/docs/reference/commands/run#accounts) が、起動する Agent に対して設定します |
| `HERDR_APP_HOME` | Herdr | [`herdr-app`](/docs/reference/commands/plugin) target のホームで、`~/.config/herdr-app` の代わりに使われます |
| `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT`, `CRUSH_SKILLS_DIR` | OpenCode, Kilo Code, Goose, Crush | グローバルな skills、agents、指示ファイル、および Goose の MCP `config.yaml` は、ツールが読み込む場所に置かれます。[各ツール独自のフォルダ変数](/docs/reference/targets/supported-targets#tool-folder-variables)を参照 |
| `CLAW_CONFIG_HOME` | Claw Code | グローバルな skills は `<CLAW_CONFIG_HOME>/skills` に置かれます。[対応 target](/docs/reference/targets/supported-targets)を参照 |
| `DSH_HOME` | DeepSeek Harness | グローバルな skills は `<DSH_HOME>/skills` に置かれ、ダッシュボードは[その MCP サーバー](/docs/reference/commands/mcp#deepseek-harness)もここから読み取ります。[対応 target](/docs/reference/targets/supported-targets)を参照 |
| `GLAB_CONFIG_DIR` | GitLab Duo | グローバルな skills は `<GLAB_CONFIG_DIR>/skills` に置かれます。[対応 target](/docs/reference/targets/supported-targets)を参照 |
| `GIT_CONFIG_GLOBAL` | Git | [Git hooks](/docs/reference/commands/hooks#git-hooks) は通常のグローバル Git 設定の代わりにこのファイルに include を追加します |

---

## 使用例

### 一時的な上書き

```bash
# 単一のコマンド
SKILLSHARE_CONFIG=/tmp/test-config.yaml skillshare status

# 複数のコマンド
export SKILLSHARE_CONFIG=/tmp/test-config.yaml
skillshare status
skillshare list
unset SKILLSHARE_CONFIG
```

### 永続的な設定（macOS/Linux）

`~/.bashrc` または `~/.zshrc` に追加します。
```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

### 永続的な設定（Windows）

```powershell
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

## まとめ

| 変数 | 用途 | デフォルト |
|----------|---------|---------|
| `SKILLSHARE_AUTO_UPDATE_CHECK` | リリースバージョンの自動確認 | `updates.auto_check`、なければ `true` |
| `SKILLSHARE_CONFIG` | Config ファイルのパス | `~/.config/skillshare/config.yaml` |
| `SKILLSHARE_UI_BASE_PATH` | リバースプロキシ用の Web UI サブパス | なし |
| `SKILLSHARE_UI_TRUSTED_ORIGINS` | localhost と IP 以外で Web UI が応答するアドレス（カンマ区切り） | なし |
| `SKILLSHARE_UI_HOST` | `ui start` と `ui stop` のアドレス | `127.0.0.1` |
| `SKILLSHARE_UI_PORT` | `ui start` と `ui stop` のポート | `19420` |
| `SKILLSHARE_HEADLESS` | `1` でダッシュボードがファイルマネージャーやエディタを開かなくなる | なし |
| `VISUAL`, `EDITOR` | ダッシュボードがファイルを開くエディタ | `PATH` 上の既知のエディタ、次にシステムの既定 |
| `SKILLSHARE_MCP_TOKEN` | `mcp serve --http` の Bearer トークン | なし |
| `SKILLSHARE_THEME` | CLI と TUI のパレット（`light`、`dark`、`auto`） | `auto` |
| `NO_COLOR` | 色を無効にする | なし |
| `SKILLSHARE_GITLAB_HOSTS` | カスタム GitLab ホスト名（カンマ区切り） | なし |
| `SKILLSHARE_AZURE_HOSTS` | カスタム Azure DevOps Server ホスト名（カンマ区切り） | なし |
| `SKILLSHARE_GITEA_HOSTS` | カスタム Gitea ホスト名（カンマ区切り） | なし |
| `SKILLSHARE_CNB_HOSTS` | カスタム CNB ホスト名（カンマ区切り） | なし |
| `XDG_CONFIG_HOME` | ベースとなる config ディレクトリ | `~/.config`（Linux/macOS）、`%AppData%`（Windows） |
| `XDG_DATA_HOME` | データディレクトリ（バックアップ、trash） | `~/.local/share` |
| `XDG_STATE_HOME` | 状態ディレクトリ（ログ、ローカルのプロジェクト登録とロック） | `~/.local/state` |
| `XDG_CACHE_HOME` | キャッシュディレクトリ（バージョンチェック、UI） | `~/.cache` |
| `GITHUB_TOKEN` | GitHub API + git clone 認証 | なし |
| `GH_TOKEN` | GitHub API（`GITHUB_TOKEN` のフォールバック） | なし |
| `GITLAB_TOKEN` | GitLab git clone 認証 | なし |
| `BITBUCKET_TOKEN` | Bitbucket git clone 認証 | なし |
| `BITBUCKET_USERNAME` | app password 認証用の Bitbucket ユーザー名 | なし |
| `AZURE_DEVOPS_TOKEN` | Azure DevOps git clone 認証 | なし |
| `GITEA_TOKEN` | Gitea git clone + Contents API 認証 | なし |
| `CNB_TOKEN` | CNB git clone + contents API 認証 | なし |
| `SKILLSHARE_GIT_TOKEN` | 汎用 git clone 認証（フォールバック） | なし |
| `SKILLSHARE_CODEX_CLI` | このマシンで plugin コマンドと `skillshare run` が使う Codex CLI | `PATH` 上の `codex`、次に既知のインストール場所 |
| `SKILLSHARE_OPENCODE_CLI` | このマシンで plugin コマンド、hooks、`skillshare run` が使う OpenCode CLI | `PATH` 上の `opencode`、次に OpenCode Desktop |
| `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES` | ダウンロードする HTTPS アーカイブの最大サイズ（バイト） | `10485760`（10 MiB） |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` | HTTPS アーカイブの展開後の最大サイズ（バイト） | `26214400`（25 MiB） |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` | HTTPS アーカイブのエントリ数の上限 | `1000` |
| `GIT_SSL_CAINFO` | カスタム CA 証明書バンドルのパス | システムデフォルト |
| `GIT_SSL_NO_VERIFY` | SSL 証明書の検証を無効化する | `false` |
| `GIT_SSH_COMMAND` | git が使う SSH コマンド | git のデフォルト。`init --remote` の確認ではバッチモード |
| `SKILLSHARE_TEST_BINARY` | テストバイナリのパス | `bin/skillshare` |

---

## 関連項目

- [Configuration](/docs/reference/targets/configuration) — Config ファイルリファレンス
- [Windows の問題](/docs/troubleshooting/windows) — Windows 環境のセットアップ
