---
sidebar_position: 3
---

# mcp

ポータブルな MCP 接続定義を管理し、ネイティブな Agent 設定を同期します。
まずは [Set up MCP once](/docs/how-to/daily-tasks/sharing-mcp) から始めてください。

## Pi Roam {#pi-roam}

`~/.config/pi/mcp.json` · `.pi/mcp.json`

Pi CLI と共有するプロジェクトファイルの書き込み先は一つだけ選択します。stdio と HTTP に対応します。プロジェクトでグローバルサーバーを無効にできますが、接続の再定義はできません。認証情報は Roam で管理します。ヘッダー、埋め込み認証、ネイティブオプション、変数展開は非対応です。同名の環境変数を継承できます。

```bash
skillshare mcp add docs --target pi-roam --url https://example.org/mcp -g
skillshare sync mcp -g --dry-run
```

## コマンド

```bash
skillshare mcp
skillshare mcp add
skillshare mcp edit
skillshare mcp edit docs --url https://updated.example/mcp --no-tui
skillshare mcp add docs --url https://example.com/mcp --target claude --sync
skillshare mcp add local --target codex -- company-mcp --workspace /path/to/workspace
skillshare mcp import docs --from claude --target claude --target cursor --sync
skillshare mcp import docs --file ./provider.json --target claude
skillshare mcp list --json
skillshare mcp check
skillshare mcp check docs --json --no-dns
skillshare mcp check --live --timeout 30s
skillshare mcp check docs --live --accept-tools
skillshare mcp remove docs --sync
skillshare mcp remove docs --keep-files
skillshare mcp restore BACKUP_ID --dry-run
skillshare mcp serve
skillshare mcp serve --target claude --http 127.0.0.1:8765
skillshare mcp serve --check
skillshare sync mcp --dry-run --json
skillshare sync mcp
skillshare sync --all
```

| オプション | 意味 |
|---|---|
| `--target CLIENT` | 受け取り側クライアント。複数のクライアントを選択するには繰り返し指定。`--target none` はサーバーをどのクライアントにも書き込まずに Skillshare 内に保持する。[下記](#keep-a-server-without-syncing-it)を参照。`serve` では、`--target NAME` は代わりに Skill の target を指定する。[下記](#serve-skills-over-mcp)を参照 |
| `--url URL` | `add` 用の Streamable HTTP エンドポイント |
| `-- command args...` | `add` 用のローカル実行ファイルとリテラルな引数 |
| `--disabled` | project mode で `add` と併用: Agent の global config が定義するサーバーをオフにする。[下記](#turn-off-a-global-server-in-one-project)を参照 |
| `--tools-allow TOOLS` | これらのツールだけを残す。カンマ区切り。`*` は任意の文字に一致。`""` でクリア。[ツールポリシー](#tool-policy)を参照 |
| `--tools-deny TOOLS` | これらのツールを常に除外する。カンマ区切り。allow より優先。`""` でクリア。[ツールポリシー](#tool-policy)を参照 |
| `--pi-options JSON` | Pi の内蔵 MCP のその他のサーバー別フィールドを JSON オブジェクトで指定する。[Pi](#pi-options)を参照 |
| `--from CLIENT` | インポート元の既存クライアント、または `--file` のフォーマット |
| `--file PATH` | ネイティブの JSON/JSONC、TOML、または Goose/Hermes の YAML。`.toml` はデフォルトで Codex とみなされ、他のフォーマットはその MCP セクションから検出される。明示的な方言を指定するには `--from` を使う |
| `--sync` | 保存して同期する。非インタラクティブな add/import/remove ではそうしない限り保存のみ |
| `--keep-files` | `remove` と併用: サーバーの管理をやめ、Agent のエントリはそのまま残す。`--sync` とは併用できない。[下記](#stop-managing-a-server)を参照 |
| `--replace` | add/import 時に既存の定義を置換します。インポート元のクライアントは対象に含まれる場合のみ書き換えます。 |
| `--dry-run`, `-n` | 保存もネイティブ設定への書き込みも行わずにプレビュー |
| `--json` | 構造化出力。sync/preview のレポートには name、path、action が含まれ、サーバーの値は含まれない |
| `--no-dns` | `check` で使用。リモートサーバーのホスト名の名前解決をスキップする。[下記](#check-servers-before-an-agent-starts-them)を参照 |
| `--live` | `check` で使用。各ローカルサーバーの起動と各リモートサーバーの呼び出しも行う。[下記](#probe-servers-live)を参照 |
| `--timeout DURATION` | `check --live` で使用。各サーバーのプローブの制限時間(`30s` など)。デフォルトは `10s` |
| `--accept-tools` | `check --live` で使用。プローブした各サーバーが一覧にしたツール定義を新しいベースラインとして記録する。[下記](#pin-tool-definitions)を参照 |
| `--http ADDR` | `serve` で使用。stdio の代わりに `ADDR` で Streamable HTTP を待ち受け、[Executor の Skill インデックス](#executor)も提供する。[下記](#serve-skills-over-mcp)を参照 |
| `--http-allow-insecure` | `serve --http` 使用時: 信頼できるプライベートネットワークで平文 HTTP を明示的に許可し、起動時に警告。デフォルトは無効 |
| `--tls-cert FILE`, `--tls-key FILE` | `serve --http` で使用。この PEM 証明書と鍵で HTTPS を提供する。ループバック以外では明示的なオプトインがない限り必須 |
| `--check` | `serve` で使用。スキップされる Skill とその理由、編集可能な数と Executor インデックスが提供する内容を一覧表示し、提供せずに終了する |
| `--no-tui` | インタラクティブメニューを無効化。`tui: false`、`--json`、または非ターミナルの入出力でも無効になる |
| `--revision ID` | add/import/remove または `sync mcp` に一致するプレビューを要求する |
| `--replace-entry TARGET:SERVER` | `sync mcp` で使用。その Agent の、そのサーバーで競合しているエントリを、バックアップ後に source の定義で置き換える。競合している `mcp.projects` のすべての root が対象。繰り返し指定可。[下記](#take-over-an-entry-an-agent-already-has)を参照 |
| `--global`, `-g` | global の Skillshare 設定を使う |
| `--project`, `-p` | project の Skillshare 設定を使う |

名前を指定した `mcp import --replace` では `--target` が優先されます。指定しなければ `[]` を含む既存の対象を保持します。未設定なら既定値または共有先のプロジェクトに従い、どちらもない場合のみ `--from` を使います。

サブコマンドを指定しない場合、`mcp` はインタラクティブなターミナルで検索可能なマネージャーを開くか、非インタラクティブモードではステータスを表示します。名前を指定しない非インタラクティブなインポートは、解析済みの候補を選択のために一覧表示し、保存は行いません。候補にはポータブルな定義が含まれ、認識可能な secret は参照に変換されます。Agent 固有のフィールドはその Agent の [`options`](#agent-options) に入ります。`options` に保持できないフィールドは警告として一覧表示され除外されます。無効化されたサーバーと非対応のトランスポートは候補をブロックします。`restore` は適用前に必ず再度プレビューします。適用せずに確認するには `--dry-run` を使ってください。

`--pi-extension`、`--pi-options-prune`、`--direct-tools` は 0.23.0 で削除され、現在は代わりに何を使うべきかを示すメッセージとともに失敗します。[0.22 からの Pi のアップグレード](#pi-migration)を参照してください。

`sync mcp` は scope フラグ、`--dry-run`、`--json`、`--no-tui`、`--revision`、`--replace-entry` を受け付けます。
`sync --all` には skills、agents、extras、MCP、hooks が含まれます。単なる `sync` は既存のリソースの動作を維持します。MCP の競合は、`--all` が他のリソースを変更する前にチェックされます。リソース種別とネイティブファイルは、単一のトランザクションではなく別々の操作です。

## インタラクティブ管理

`skillshare mcp` または `skillshare mcp list` を実行すると、接続の追加・インポート・編集・削除・同期・復元ができます。選択した接続の詳細は一覧の横に表示されます。接続一覧では、引数・ヘッダー・環境変数の値は非表示になり、URL のクエリも省略されます。キーは画面下部に表示されます。

`mcp edit`、`mcp remove`、`mcp restore` は、name またはバックアップ ID が省略された場合に選択メニューを提供します。エディタは command/URL、引数、環境変数、HTTP ヘッダー、bearer-token の環境変数参照、受け取り側の target、[ツールポリシー](#tool-policy)（**ツール**）をカバーします。引数は 1 行につき 1 つのリテラル引数、または JSON 配列で受け付けます。トランスポートを切り替えると、新しい接続タイプに適用されないフィールドはクリアされます。

Add、edit、remove、import では、**Save and sync** または **Save only** の前にプレビューが表示されます。Remove には **Stop managing** もあり、`--keep-files` と同じ動作です。Escape で保留中のドラフトをキャンセルできます。Restore は Agent のエントリへの変更をプレビューし確認しますが、source 定義自体は書き換えません。

複数のサーバーが削除済みのアカウントを参照している場合は、`mcp edit` または `mcp remove` で一つずつ修正します。最後の参照を修正すると **Save and sync** を選択できます。

サーバー名を指定しないインポートは複数選択に対応しています。無効な候補はスキップされます。既存の source 名は `--replace` を指定しない限りスキップされます。バッチに対しては、互換性のある受け取り側クライアントを 1 セット選択してください。バッチ全体が検証された後、source は一度だけ保存されます。その後のネイティブファイル I/O 失敗については、既存の復旧動作が維持されます。

スクリプトからは、name とフラグを指定します。`mcp edit NAME --url URL`、`mcp edit NAME --target CLIENT`、`mcp edit NAME -- command args...` は、他の該当する設定を保持したまま指定されたフィールドを更新します。`--sync` を追加しない限り保存のみを行います。`--no-tui` の場合、remove には name が、restore にはバックアップ ID が必要です。`--dry-run` は変更を保存も同期も行いません。

## Source フィールド

インラインの `mcp.servers`、または `sources.mcp` で指定した外部ファイルのいずれかを選べます。外部ファイルにはトップレベルの `servers` マッピングが必要です。`mcp.targets` と [`mcp.projects`](#manage-several-projects-from-the-global-config) は Skillshare の config に残ります。スキーマはリポジトリ内の `schemas/mcp.schema.json` です。

| サーバーフィールド | 意味 |
|---|---|
| `command` | ローカル実行ファイル。`url` とは併用不可 |
| `args` | ローカル実行ファイルのリテラルな引数のリスト |
| `env` | ローカルの環境変数値: 文字列または `{fromEnv: VARIABLE}` |
| `url` | HTTP(S) の MCP エンドポイント。埋め込みの認証情報やフラグメントは不可 |
| `headers` | HTTP ヘッダー: 文字列または `{fromEnv: VARIABLE}` |
| `bearerToken` | `{fromEnv: VARIABLE}`。Authorization ヘッダーと共存不可 |
| `transport` | 任意の `stdio` または `streamable-http`。省略時は推測される |
| `targets` | 任意の受け取り側クライアント。`mcp.targets` を上書きする。空のリストにすると、サーバーは Skillshare 内にのみ保持される。[下記](#keep-a-server-without-syncing-it)を参照 |
| `tools` | どのツールをモデルに渡すか: `allow`、`deny`。一度書けば Agent ごとに変換される。[ツールポリシー](#tool-policy)を参照 |
| `options` | 他の Agent のネイティブなサーバー別フィールド。クライアント ID をキーにする。Codex の承認モードや Claude Code のタイムアウトなど。[下記](#agent-options)を参照 |
| `piOptions` | Pi の内蔵 MCP のその他のサーバー別フィールド。[Pi](#pi-options)を参照 |
| `disabled` | `true` のみ、他の接続フィールドを伴わない、かつ project がスコープ内にあること: project mode、または `mcp.projects` 配下の root。[下記](#turn-off-a-global-server-in-one-project)を参照 |
| `global` | global config の `mcp.servers` のみ。`false` にすると、サーバーはデフォルトではどの project にも読み込まれず、`use` に列挙した root だけが受け取る。デフォルトは `true`。[選んだ project とサーバーを共有する](#share-a-server-with-chosen-projects)を参照 |

クライアント ID は `claude`、`codex`、`cursor`、`vscode`、`opencode`、`kilocode`、
`grok`、`antigravity`、`amp`、`claude-desktop`、`cline`、`copilot`、`factory`、`gemini`、
`goose`、`hermes`、`junie`、`kiro`、`lmstudio`、`muse`、`openclaw`、`warp`、`windsurf`、`pi`、`omp` です。
`--target` と `--from` は、他のコマンドが Antigravity CLI に使う名前 `agy` と `antigravity-cli` も
`antigravity` として受け付けます。source には `antigravity` が保存されます。
`grok` は公式の xAI Grok CLI を意味します。サーバー名には文字、
数字、ドット、アンダースコア、ハイフンを使用します。サーバーは同期前に、直接または
`mcp.targets` 経由で少なくとも 1 つのクライアントを選択する必要があります。ただし、サーバー自身の
`targets` が空のリストである場合は除きます。

### その他の Agent 設定 {#agent-options}

`options` は、ポータブルな形式がないネイティブフィールドを、1 つの Agent のエントリにそのまま書き込みます。
キーはクライアント ID で、アカウント target はその Agent の options を受け取ります。

```yaml
servers:
  docs:
    url: https://example.com/mcp
    targets: [codex, claude]
    options:
      codex:
        default_tools_approval_mode: prompt
      claude:
        timeout: 600000
```

`prompt` を指定すると、Codex はこのサーバーのツールを実行する前に確認します。このページの以前の例は `approve` で、確認なしで実行されます。Skillshare は保存された値をそのまま書き込み、自動では変更しません。以前の例をコピーしていて Codex に確認させたい場合は、`prompt` に変えて `skillshare sync mcp` を実行してください。

- 値は文字列、数値、真偽値、それらのリスト、またはそれらのマッピングです。`null` とマッピングのリストは拒否されます。すべてのネイティブ形式が書き戻せるとは限らないためです。
- `url`、`command`、`env`、`headers`、`type`、`enabled`、Codex の `enabled_tools` のように、Skillshare がサーバー自身の設定から書き込むフィールドは拒否されます。
- Pi のフィールドは [`piOptions`](#pi-options) に置きます。`options.pi` は拒否されます。
- 認証情報（フィールド名が token、secret、password、API key、authorization、credential を含むもの、
  または URL 内のパスワード）は、その Agent 自身の書式による環境変数参照にする必要があります。
  値全体が参照である必要があります。例: Claude Code なら `${VAR}`、OpenCode なら `{env:VAR}`。
  Agent のファイルはコミットされることがあるため、平文や参照の前後に文字がある値は拒否されます。
  Codex、Antigravity、Claude Desktop、Goose、Junie、LM Studio、Warp はそこで参照を読まないため、その options に認証情報は置けません。
- サーバーが届かないクライアントの options は保持され、書き込まれません。
- Import は、ここにポータブルな形式がない Agent のネイティブフィールドを、その Agent の ID の下に置きます。たとえば Claude Code の `alwaysLoad` は `options.claude` の下に入ります。名前（または内部の名前）が認証情報を示すフィールド（`auth`、`key`、`token`、`secret`、`bearer`、`cookie` など）と、上記のルールで拒否されるフィールドは、警告付きで除外されます。`--from` を指定せずにインポートしたファイルや貼り付けたテキスト、またはダッシュボードで **From** を **Any Agent** のまま貼り付けた JSON は形式を推測するため、そのネイティブフィールドは警告として一覧表示され、除外されます。
- sync は、リネームの後などにエントリを作り直すとき、そのフィールドを再び書き込みます。
  source から option を外すと、次の sync は書き込んだフィールドを削除します。ただし、その後に Agent が変更していた場合は除きます。それは import または replace で解決する競合です。
- ダッシュボードでは、サーバーダイアログにチェックを入れた Agent ごとのセクションが並びます。Agent を選び、
  フィールドを JSON オブジェクトで入力します。Codex と Claude Code では、**例を挿入** で空の欄に編集用の
  フィールド例を入力できます。テキストを空にすると、その Agent の `options` は削除されます。

### 同期せずにサーバーを保持する {#keep-a-server-without-syncing-it}

`targets: []` を持つサーバーは Skillshare の source に残り、どのクライアントにも書き込まれません。
定義を後のために残したまま、サーバーをすべてのクライアントから外したいときに使います。
以前に同期されていた場合、次の sync でそれらのクライアントからエントリが削除されます。

```yaml
mcp:
  targets: [claude, codex]
  servers:
    docs:
      url: https://example.com/mcp
      targets: []
```

```bash
skillshare mcp add docs --url https://example.com/mcp --target none
skillshare mcp edit docs --target none
skillshare mcp edit docs --target claude   # 元に戻す
```

- **`targets` を省略するのとは異なります。** その場合、サーバーは `mcp.targets` を継承し、
  そのリストも空であれば拒否されます。ダッシュボードでは、
  サーバーの行を展開して **デフォルトのターゲットに戻す** を押すと、独自のリスト（空でも）が削除されます。従うデフォルトがある場合にのみ表示され、
  選んだプロジェクトだけで読み込むサーバーは各プロジェクトのターゲットに従うため表示されません。編集ダイアログでは **Target** の横に
  **デフォルトのターゲットを使用** または **カスタム** と表示され、同じリンクがあります。行、ダイアログ、または Agent の **MCP** タブを開いている間は、
  デフォルトに従うサーバーの Agent のチェックを外して付け直しても、デフォルトに従い続けます。
- `none` はクライアントと組み合わせられません。
- ターミナルの選択メニューでは、クライアントを何も選択せずに確定します。ダッシュボードでは、
  すべてのクライアントのチェックを外します。サーバーの名前の下に **どの Agent にも同期していません** と表示されます。
- project のサーバーでも、`mcp.projects` 配下のサーバーでも同じように動作します。
- `disabled` エントリには引き続き少なくとも 1 つのクライアントが必要です。どこかでサーバーを
  オフにする必要があるためです。
- `mcp list` では、このようなサーバーは `kept no targets` と表示されます。

Grok の場合、名前は文字またはアンダースコアで始まり、文字、数字、ハイフン、単一のアンダースコアのみを含み、アンダースコアで終わってはいけません。
`company-docs` のような名前は、すべての対応クライアントで動作します。

## ネイティブな送信先 {#native-destinations}

| クライアント | Global | Project | セクション |
|---|---|---|---|
| Claude Code | `~/.claude.json` | `.mcp.json` | `mcpServers` |
| Codex | `~/.codex/config.toml` | `.codex/config.toml` | `mcp_servers` |
| Cursor | `~/.cursor/mcp.json` | `.cursor/mcp.json` | `mcpServers` |
| VS Code | User `mcp.json`（下記） | `.vscode/mcp.json` | `servers` |
| OpenCode | `~/.config/opencode/opencode.json` | `opencode.json` | `mcp`。インポートは OpenCode 2 の `mcp.servers` も読み込みます |
| Kilo Code | `~/.config/kilo/kilo.jsonc` | `kilo.jsonc` | `mcp` |
| Grok CLI | `~/.grok/config.toml` | `.grok/config.toml` | `mcp_servers` |
| Antigravity (AGY) | `~/.gemini/config/mcp_config.json` | `.agents/mcp_config.json` | `mcpServers` |
| [Amp](https://ampcode.com/docs/customize/mcp) | `~/.config/amp/settings.json` | `.amp/settings.json` | `amp.mcpServers`（リテラルキー） |
| [Claude Desktop](https://modelcontextprotocol.io/docs/develop/connect-local-servers) | Claude のアプリケーションデータディレクトリ、`claude_desktop_config.json` | Global のみ | `mcpServers` |
| [Cline](https://github.com/cline/cline/tree/main/apps/vscode/src/services/mcp) | `~/.cline/data/settings/cline_mcp_settings.json` | Global のみ | `mcpServers` |
| [Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-mcp-servers) | `~/.copilot/mcp-config.json` | `.github/mcp.json` | `mcpServers` |
| [Factory Droid](https://docs.factory.ai/harness/mcp) | `~/.factory/mcp.json` | `.factory/mcp.json` | `mcpServers` |
| [Gemini CLI](https://geminicli.com/docs/tools/mcp-server/) | `~/.gemini/settings.json` | `.gemini/settings.json` | `mcpServers` |
| [Goose](https://block.github.io/goose/docs/guides/config-files/) | `~/.config/goose/config.yaml` | Global のみ | `extensions`（YAML） |
| [Hermes Agent](https://hermes-agent.nousresearch.com/docs/reference/mcp-config-reference) | `~/.hermes/config.yaml` | Global のみ | `mcp_servers` (YAML) |
| [Junie](https://junie.jetbrains.com/docs/junie-cli-mcp-configuration.html) | `~/.junie/mcp/mcp.json` | `.junie/mcp/mcp.json` | `mcpServers` |
| [Kiro](https://kiro.dev/docs/mcp/configuration/) | `~/.kiro/settings/mcp.json` | `.kiro/settings/mcp.json` | `mcpServers` |
| [LM Studio](https://lmstudio.ai/docs/app/mcp) | `~/.lmstudio/mcp.json` | Global のみ | `mcpServers` |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/mcp-servers/) | `~/.config/muse/settings.json` | Global のみ | `mcpServers` |
| [OpenClaw](https://docs.openclaw.ai/tools/mcp) | `~/.openclaw/openclaw.json` | Global のみ | `mcp.servers` |
| [Warp](https://docs.warp.dev/agents/capabilities/mcp/) | `~/.warp/.mcp.json` | `.warp/.mcp.json` | `mcpServers` |
| [Windsurf (Cascade)](https://docs.devin.ai/desktop/cascade/mcp) | `~/.codeium/windsurf/mcp_config.json` | Global のみ | `mcpServers` |
| [Oh My Pi (OMP)](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/mcp-config.md) | `~/.omp/agent/mcp.json` | `.omp/mcp.json` | `mcpServers` |

Hermes は Global MCP のみ対応し、`mcp_servers`（YAML）を使用します。stdio と Streamable HTTP に対応し、SSE のインポートは拒否します。絶対パスの `HERMES_HOME` で別の home/profile を選択できます。未指定時は default profile（Windows は `%LOCALAPPDATA%/hermes`）を使い、active profile、`--profile`、`HERMES_DATA_DIR_SUFFIX` は追跡しません。`fromEnv` は `${VAR}` を出力し、env/header のインポートは `${env:VAR}` も受け付けます。OAuth は `options.hermes: {auth: oauth}` で指定します。インポートでは `auth`／`oauth` を保持しますが、平文の認証情報は拒否するため、値全体を `${VAR}` 参照に置き換えてください。その他のネイティブフィールドは、他の Agent と同様に `options.hermes` の下に入ります。ログイン、`.env`、token、refresh state は Hermes が管理します。同じ profile で `hermes mcp login NAME` を実行してください。YAML の保持と制限は Goose と同じです。

OpenClaw は `openclaw.json` の `mcp.servers` にサーバーを保持します。同期は OpenClaw と同じ環境変数を同じ順序で参照します: `OPENCLAW_CONFIG_PATH`（ファイル）、`OPENCLAW_STATE_DIR`（そのフォルダ）、`OPENCLAW_PROFILE`（`~/.openclaw-<profile>`）、`OPENCLAW_HOME`（home フォルダ）。各パスは絶対パスである必要があります。Skillshare には OpenClaw の project 用 MCP の書き込み先がありません。編集してもコメント、他の設定、管理対象外のサーバーは保持されます。OpenClaw 自身が書き込むとファイルは通常の JSON になります。引用符なしのキーやシングルクォートなど JSON5 構文で手書きされたファイルは編集できず、設定、`mcp`、`mcp.servers` に `$include` を使っているファイルも編集できません。リモートサーバーには `transport: streamable-http` を書き込みます。指定がないと OpenClaw は SSE で接続するためです。SSE サーバー、または `transport` のない `url` のインポートはブロックされます。`fromEnv` は `${VAR}` を書き込み、OpenClaw は大文字の名前しか読まないため、小文字の `fromEnv` は拒否されます。ツールポリシーは `toolFilter` になります: `allow` は `include`、`deny` は `exclude` で、`*` パターンは同じです。`requestTimeoutMs` などその他のフィールドは `options.openclaw` の下に入り、`timeout` や `workingDirectory` など OpenClaw が拒否する名前もそこでは拒否されます。インポートは `auth` と `oauth` を `options.openclaw` に保持します。サインイン自体は OpenClaw が管理します。

ダッシュボードのサーバーフォームは、HTTP ヘッダーを環境変数と同じ方法で編集し、`fromEnv` 参照にも対応します。サーバーのメニューとフォーム内のファイル数の横にある **View what each Agent gets** は、選択したクライアントに対して Sync が書き込む予定のネイティブテキストを読み取り専用で表示します。フォーム内では、まだ保存されていない編集内容が反映されます。secret は参照のままです。

JSON エントリは、そのファイル自体のインデントに合わせて 1 行に 1 フィールドで書き込まれます。Skillshare が所有しているにもかかわらず 1 行にまとまっているエントリは `update` として報告され、改めてレイアウトされて書き込まれます。Skillshare が所有していないエントリや、手動でフォーマットされたエントリは、そのレイアウトを保持します。

ダッシュボードは、現在の scope とホストのプラットフォームで利用可能な送信先のみを提供します。各サーバーは 1 行として表示され、右側のカウントボタンに送信先のクライアントのロゴが並びます。このボタンからそのサーバーの全クライアント一覧を開けます。**デフォルトのターゲット** に従うサーバーでは、名前の下にそう表示されます。Global 専用のクライアントは project mode では選択できません。
右側の **Sync** ボックスには、まだ書き込まれていない変更が一覧表示されます。クライアントにチェックを入れるだけでは source のみが編集されます。**Sync MCP** はそれらの変更を一覧表示し、確認後に MCP の設定ファイルだけを書き込み、それぞれのバックアップを保存します。同じボックスの区切り線の下では、サーバーがあれば **チェック** で[サーバーをチェック](#check-servers-before-an-agent-starts-them)でき、**バックアップと復元** でそれらのバックアップを参照できます。その下の **Agents** には、このマシン上で検出されたクライアントが一覧表示されます。クライアントの MCP ファイルが存在するか、そのクライアントが設定を保存するフォルダが存在すれば「検出済み」と見なされるため、MCP ファイルがまだない新規インストールでも表示されます。project mode では、project が MCP ファイルを持っているか、そのクライアントが global で検出されている場合に一覧表示されます。検出された各クライアントには MCP ファイル名が表示され、**Copy path** でフルパスをコピーできます。ファイルが存在すると、**View file** でページ内に読み取り専用で表示できます。WSL が Windows から切り離されているなど、ダッシュボードを実行しているマシンで何も開けない場合でも使えます。1 MB を超えるファイルは表示されません。**Open in editor** で skill の **Open in editor** と同じエディターで開けます。ダッシュボードには表示先のターミナルがないため、`$VISUAL` や `$EDITOR` に nano や vim などの一般的なターミナルエディターが設定されていても使われません。WSL では、GUI エディターが見つからない場合、Windows がそのファイルに関連付けられたプログラムで開きます。**Open folder** はファイルを含むフォルダを、クライアントがまだファイルを書いていなければ存在する最も近いフォルダを、ファイルマネージャー（Finder、Windows と WSL ではエクスプローラー、Linux では既定のハンドラー）で開くので、`$EDITOR` を設定しなくても好きなプログラムでファイルを開けます。どちらもダッシュボードを実行しているマシン上で起動し、ファイルにはトークンが含まれていることがあるため、これらのボタンと **View file** はブラウザも同じマシン上（`localhost` または SSH ポートフォワーディング経由）で開いているときだけ表示され、LAN アドレスやリバースプロキシ経由では表示されません。

追加のクライアント詳細:

- `codex` の送信先は、Codex CLI、Codex IDE 拡張機能、ChatGPT デスクトップアプリが共有する 1 つの `config.toml` です。そのため、`codex` に同期したサーバーはこの 3 つすべてに表示されます。ChatGPT デスクトップアプリでは **Settings → MCP servers** の下に表示されます。
  Codex は、trust している project でのみ `.codex/config.toml` を読み込みます。trust していない project では、同期されたサーバーはエラーなく読み込まれません。`cwd`、
  `http_headers_helper`、承認モード、タイムアウト、`oauth` テーブルにはポータブルな形式がありません。インポートではこれらを [`options.codex`](#agent-options) の下に置き、sync がそれを書き戻します。ただし、`oauth` テーブルのように認証情報を含みうるフィールドは警告付きで除外されます。`enabled_tools` と `disabled_tools` は[ツールポリシー](#tool-policy)から書き込まれ、インポート時もそこに取り込まれます。Codex の plugin が同梱する MCP サーバーは `plugins.<plugin>.mcp_servers` の下に設定され、ここでは管理されません。
- Claude Desktop のファイル sync は macOS と Windows で **stdio のみ**に対応します。
  ディレクトリは macOS では `~/Library/Application Support/Claude`、
  Windows では `%APPDATA%/Claude` です。リモートコネクタはアプリケーション内で設定してください。
- Skillshare が Cline の共有設定ファイルに書き込む場合、`cline` に同期したサーバーは Cline CLI でも利用できます。旧 VS Code 設定ファイルについては、下の Cline の注記を参照してください。他の IDE の個別の Cline プロファイルは対象外です。
- Copilot CLI のエントリには `tools` が書き込まれます。[ツールポリシー](#tool-policy)が許可する完全一致のツール名で、それがなければ `["*"]` です。インポートでは `tools` をポリシーに読み戻します。project の `.mcp.json` が存在する場合、Copilot はその ファイルを `.github/mcp.json` より先に読み込むため sync は停止します。先にファイルを統合してください。
  project mode で Claude Code と Copilot CLI を同時に選択することも、いずれかのファイルを書き込む前にブロックされます。これらのクライアントの一方には global mode を使ってください。
- Gemini は Streamable HTTP に `httpUrl` を使用します。インポート時は `type: http` が明示された `url` も受け付けます。従来の SSE を取り込まないよう、それ以外の `url` は拒否します。
  Cline は `type: streamableHttp` を、Goose は
  `type: streamable_http` と `uri` を使用します。Skillshare はこれらを自動的に変換します。
- Goose は Windows で `%APPDATA%/Block/goose/config/config.yaml` を使用します。YAML の編集は
  関連のない設定、コメント、組み込みの extension を保持しますが、フォーマットが変わる場合があります。Alias、merge、重複キー、複数ドキュメントは編集をブロックします。
  組み込みの extension とキーチェーンの `env_keys` は、ポータブルな MCP 接続としてインポートできません。
- Claude Code は、組み込みサーバー用に予約されている `workspace`、`claude-in-chrome`、`computer-use` という名前のサーバーをスキップします。また、リモートサーバーに自身の認証情報を送ることは決してありません。`ANTHROPIC_API_KEY`、`ANTHROPIC_AUTH_TOKEN`、`AWS_BEARER_TOKEN_BEDROCK`、
  `HTTPS_PROXY`、`NPM_TOKEN` は `url` と `headers` では空として読み込まれます。Skillshare は Claude に対してその両方を拒否します。認証情報は自分で名前を付けた変数にコピーしてください。
- Claude Code にはローカルスコープもあります。`--scope` を指定せずに `claude mcp add` で追加したサーバーは、project ごとに `~/.claude.json` に保存されます。ローカルサーバーは、
  `.mcp.json` や user scope にある同名のものより丸ごと優先されます。project mode では、Skillshare はそのようなサーバーを、隠しているエントリの隣に、sync をブロックすることなく報告します。project フォルダから `claude mcp remove NAME -s local` で削除してください。
- Cline の VS Code 拡張機能、CLI、SDK は `~/.cline/data/settings/` を共有します。拡張機能は
  古い VS Code の `globalStorage` ファイルを一度だけそこに移行し、以降はそれを読まなくなります。そのため Skillshare は `~/.cline/data` がまだ存在しない場合のみ古いファイルに書き込みます。`CLINE_MCP_SETTINGS_PATH`、`CLINE_DATA_DIR`、`CLINE_DIR` はこの順序で尊重されます。
- Windsurf のサポートは、ドキュメント化された Cascade 設定を対象としています。Windsurf の新しい
  Devin Local agent は独自の `~/.config/devin/mcp_config.json` を読み込みますが、Skillshare はこれを管理しません。Warp の project 接続は、セッションごとに Warp 内での承認が引き続き必要です。
- Amp は、`amp mcp approve <name>` を実行した後にのみ、project の `.amp/settings.json` からサーバーを実行します。Global のサーバーには承認は不要です。
- Kiro は、その「Mcp Approved Env Vars」設定に一覧されている名前についてのみ `${VARIABLE}` を展開し、localhost に限り `http://` URL を受け付けます。
- VS Code は、デフォルト以外の各プロファイルについて `User/profiles/` 以下に別々の `mcp.json` を保持します。Skillshare はデフォルトプロファイルのファイルを管理します。

環境変数参照は、Amp、Copilot CLI、Factory、Gemini CLI、Hermes Agent、Kiro、Muse Code（`env` のみ）、OpenClaw（大文字の名前のみ）については `${VARIABLE}` として、Cline と Windsurf については `${env:VARIABLE}` としてエクスポートされます。
Claude Desktop、Goose、Junie、LM Studio、Warp は、そのネイティブな変数展開が検証されていないため、現時点では `fromEnv` と
`bearerToken` のエクスポートを拒否します。カスタム認証情報を使わない接続を利用するか、対応している受け取り側クライアントで認証してください。Skillshare は参照を平文に解決することは決してありません。

Muse Code は、サーバーを他の設定と同じ `settings.json` に保持し、`$XDG_CONFIG_HOME` が設定されている場合は
`$XDG_CONFIG_HOME/muse` の下に置きます。Skillshare はサーバーを `mcpServers` の下に `type: stdio` または `streamable-http` で書き込み、
ファイルに `schema_version: 1` がなければ追加し、その他の設定には手を加えません。`mcpServers` と古い `mcp_servers` の両方を持つ
ファイルでは Muse が MCP を無効にするため、サーバーを `mcp_servers` に置いているファイルはそのまま `transport: stdio` または
`streamable_http` で書き込みます。すでに両方を持つファイルでは、sync が Skillshare の書き込んだサーバーを `mcpServers` に移し、
ファイルに書き込むときに空になった `mcp_servers` を削除します。そこに残るものは名前を示し、移動または削除を促します。Muse は `${VARIABLE}` を `env` でのみ展開し、ヘッダーでは文字列のまま送信するため、
Muse では `fromEnv` のヘッダーと `bearerToken` を拒否します。サーバーはデフォルトで任意です。Muse がそのサーバーなしで
動作してはならない場合は `options: {muse: {required: true}}` を設定してください。両方を持つエントリーでは Muse が MCP を無効にするため、Skillshare は `mode` と `required` を同じエントリーに書き込みません。

Antigravity は現在の[公式 MCP 設定](https://antigravity.google/docs/mcp)を使用し、
リモート接続には `serverUrl` を含みます。Skillshare はポータブルな `url` を自動的に
変換します。古い `.gemini/antigravity/` と `.gemini/antigravity-cli/` の設定
場所は管理対象外です。Antigravity の `fromEnv` と `bearerToken` のエクスポートは、そのドキュメント化された設定が環境変数の展開を規定していないためブロックされます。カスタムの secret ヘッダーを必要としない接続を使用し、
Antigravity 内で対応している OAuth ログインを完了してください。Skillshare は参照を平文の認証情報に展開することは決してありません。

OpenCode は、global ディレクトリについて `XDG_CONFIG_HOME` を尊重します。既存の
`opencode.jsonc` は `opencode.json` を作成する代わりに使用されます。project では、OpenCode は `.opencode/` からも両方の名前を読み込みます。そのため、そこに置かれたファイルがあれば Skillshare はそのファイルに書き込み、新しいファイルは project ルートに作成されます。複数存在する場合は、sync する前に統合してください。カスタムの OpenCode config パス、ディレクトリオーバーライド、インラインの config、継承された祖先ファイルは管理対象外です。これらは OpenCode 内で選択した送信先を上書きすることがあります。

Kilo Code は OpenCode と同じフォーマットを使用します。project ルートと `.kilo/` から `kilo.jsonc` と `kilo.json` を読み込み、
それらをマージします。そのため Skillshare は既に存在する方に書き込み、どちらも存在しない場合にのみ `kilo.jsonc` を作成します。
両方が存在する場合は、sync する前に統合してください。`KILO_CONFIG`、
`KILO_CONFIG_DIR`、および古い VS Code 拡張機能の `mcp_settings.json` は管理対象外です。

Kilo Code は project の config を信頼されていないものとして扱います。そこでの `{env:VARIABLE}`
参照は許可されず、project ファイルが見つかった場合はそのファイル全体を無視します。そのため project
mode では、Skillshare は `fromEnv` または `bearerToken` を使う Kilo Code サーバーを拒否します。そのようなサーバーは、参照が許可される global mode で定義してください。

OpenCode と Kilo Code は `local`/`remote` タイプと `{env:VARIABLE}` 参照を使用し、Grok は
`${VARIABLE}` 参照を使用します。Skillshare はこれらを自動的に変換します。Claude の
`"type": "streamable-http"` は HTTP としてインポートされます。無効化された接続はインポートをブロックします。
`npx -y foo` のように引数を含む `command` は、警告付きで `npx` としてインポートされ、残りは `args` に入ります。Agent は `command` を 1 つの実行ファイルとして起動するためです（Windows の Pi も 1.8.0 から同様）。最初の語がパスのコマンドや、引用符を含むコマンドはそのまま保持されます。
Codex の `startup_timeout_sec` や Claude Code の `alwaysLoad` のような、ポータブルな対応形式がないその他のネイティブオプションは、
その Agent の [`options`](#agent-options) の下にインポートされるため、sync はそれを書き戻しますが、他の Agent には書き込みません。平文の認証情報や `null` のように `options` に保持できないフィールドは、警告付きでインポートから除外され、sync は Agent の既存エントリ内にそれを維持します。Pi は内蔵 MCP を使います。
[下記](#pi)を参照してください。

VS Code Stable のデフォルトのユーザーファイルは以下のとおりです。

- macOS: `~/Library/Application Support/Code/User/mcp.json`
- Linux: `${XDG_CONFIG_HOME:-~/.config}/Code/User/mcp.json`
- Windows: `%APPDATA%/Code/User/mcp.json`

Global の Claude、Codex、Grok、Copilot、OpenCode のパスは、`CLAUDE_CONFIG_DIR`、`CODEX_HOME`、
`GROK_HOME`、`COPILOT_HOME`、`OPENCODE_CONFIG_DIR` を尊重します。`OPENCODE_CONFIG` は管理対象外です。Amp と Goose は、`.config` パスを使うプラットフォームでは `XDG_CONFIG_HOME` を尊重します。絶対パスの `GOOSE_PATH_ROOT` を設定すると、Goose のファイルはすべてのプラットフォームで `<GOOSE_PATH_ROOT>/config/config.yaml` に移動します。
project の送信先は、選択された project ルートからの相対パスです。project の trust、
サーバーの承認、認証は引き続き受け取り側 Agent の責任です。

### Agent の別のアカウント {#accounts}

[Agent の別のアカウント](/docs/reference/targets/configuration#agent-config-dir)として宣言された Target は、`claude`（`CLAUDE_CONFIG_DIR`）、`codex`（`CODEX_HOME`）、`opencode`（`OPENCODE_CONFIG_DIR`）、`pi` と `omp`（どちらも `PI_CODING_AGENT_DIR`）、`muse`（Muse が `$XDG_CONFIG_HOME/muse` として読むディレクトリ）については MCP の Target でもあります。そのサーバーは、その Agent のフォーマットで、アカウント自身のファイル（Claude は `<config_dir>/.claude.json`、Codex は `<config_dir>/config.toml`、OpenCode は `<config_dir>/opencode.json`、Pi と OMP は `<config_dir>/mcp.json`、Muse は `<config_dir>/settings.json`）に書き込まれます。

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work

mcp:
  targets: [claude, claude-work]      # 両方のアカウントがすべてのサーバーを受け取る
  servers:
    docs:
      url: https://example.com/mcp
    jira:
      command: jira-mcp
      targets: [claude-work]          # 仕事用アカウントのみ
```

この例では、`docs` は `~/.claude.json` と `~/.claude-work/.claude.json` に、`jira` は 2 つ目のファイルにのみ書き込まれます。`--target claude-work` は `mcp add` と `mcp edit` で使え、ダッシュボードではそのアカウントが Agent と並んで一覧表示されます。

どのアカウントも同じ project ファイルを読み込むため、`mcp.projects` 内と project mode では Agent 自身の名前を使ってください。Claude Code は project のオフリストを各アカウントのファイルに保持します。[project でサーバーをオフにする](#turn-off-a-global-server-in-one-project)と、そのサーバーを持つすべてのアカウントにスイッチが書き込まれます。`mcp import --from claude-work` とダッシュボードの Import from target は、そのアカウント自身のファイルを読み込みます。`mcp import --file <path> --from claude-work` は、自分でエクスポートしたファイルを、そのアカウントの Agent のフォーマットとして読み込みます。

## 1 つの project だけで global サーバーをオフにする {#turn-off-a-global-server-in-one-project}

Agent は自身の global MCP ファイルと project のファイルを合わせて読み込みます。そのため、global
ファイルで定義されたサーバーはすべての project で読み込まれます。1 つの project だけでそれを読み込まれないようにするには、**Agent の global ファイルが使っているのと同じ名前**のエントリを追加し、
`disabled` を指定します。

これは以下の 5 つのクライアントでのみ機能します。

| クライアント | 対応 | Skillshare が書き込む内容 |
|---|---|---|
| Claude Code | Yes | `~/.claude.json`: この project の `disabledMcpServers` リストにその名前を追加 |
| OpenCode | Yes | `opencode.json`: `"NAME": {"type": "local", "command": ["EXECUTABLE"], "enabled": false}`。リモートサーバーの場合は URL。下記参照 |
| Kilo Code | Yes | `kilo.jsonc`: `"NAME": {"enabled": false}` |
| Pi | Yes（Pi 1.0.1 以降） | `.pi/mcp.json`: `"NAME": {"enabled": false}`、下記参照 |
| Oh My Pi | Yes | `.omp/mcp.json`: `"NAME": {"enabled": false}` が同名のユーザーエントリを隠す |
| Codex | No | 下記参照 |
| その他すべてのクライアント | No | 選択するとエラー。何も書き込まれない |

書き込まれるのはスイッチのみです（OpenCode を除く）。Kilo Code、Pi は global エントリのコマンドまたは URL をそのまま保持します。OMP は名前の重複排除の前に無効化された project エントリを除外するため、同名のユーザーエントリは接続できません。他のクライアントが拒否されるのは、global エントリ全体を project 側のものに置き換えてしまうか、project ファイルを持たないため、スイッチだけを書き込むとオフにするどころかサーバーを壊してしまうからです。

Codex が拒否されるのは別の理由によります。Codex は `.codex/config.toml` を global ファイルの上にフィールド単位でマージするため、
global config がそのサーバーを定義しているマシンでは `enabled = false` 単体でも機能します。しかしそれを定義していないマシンでは、マージされたエントリに
`command` も `url` もなくなり、Codex は `invalid transport` で設定全体の読み込みに失敗します。`.codex/config.toml` は通常コミットされるため、あるチームメンバーのスイッチが
別のメンバーの Codex の起動を止めてしまう可能性があります。代わりに、マシンごとに `~/.codex/config.toml` で
`enabled = false` を指定してサーバーをオフにしてください。

Pi は project の同名エントリで global エントリを丸ごと置き換えますが、Pi 1.0.1 以降、`command`、`url`、`type` のないエントリは上書きになります。global サーバーの `enabled`、`exposure`、`toolExposure` だけを変え、args、env、認証情報は global サーバーのものが使われます。Pi の `/mcp` が書き込むのも同じエントリです。Pi 1.0.1 より前ではこのエントリは無効として報告されます。
global の Pi config にそのサーバーがないマシンでは、Pi は起動時に上書き対象のサーバーがないと報告し、残りの設定は読み込みます。
このスイッチは global サーバーの内容を必要としないため、project モードでも使えます。以前のリリースが global サーバーの `command` または `url` を含めて書き込んだエントリは、次の sync で上書きエントリに書き直されます。`mcp.projects` では、root が同じ種類のエントリで global サーバーの Pi の `exposure` を変えることもできます。[1 つの project だけで global サーバーの Pi の exposure を変える](#override-a-global-server)を参照してください。

### OpenCode と Kilo Code

```bash
cd my-project
skillshare mcp add company-docs --disabled --target opencode --target kilocode
skillshare sync mcp
```

```yaml
# .skillshare/config.yaml
mcp:
  servers:
    company-docs:
      disabled: true
      targets: [opencode, kilocode]
```

OpenCode 2 は global サーバーを同名の project エントリで置き換え、`type` と `command` または `url` を持たないエントリを破棄します。そのためスイッチだけではサーバーはオンのままです。`mcp.projects` の global config がそのサーバーを定義している場合、Skillshare はその type と実行ファイル名、または URL のスキームとホストだけを `"enabled": false` と並べて書き込みます。OpenCode 1 も同じエントリを読み込みます。args、env、headers、実行ファイルのディレクトリ、URL のパスとクエリはコミットされる可能性のある project ファイルに書き込まれません。すでにこれらを持つスイッチは、後でサーバーが global config から外れてもそのまま保持されます。

- OpenCode でサーバーを再びオンにすると、project ファイルのエントリが global のものを置き換えるため、実行ファイル名または URL のオリジンだけで起動します。代わりに `mcp.projects` のプロジェクトから `disabled` エントリを削除して sync してください。
- project モードの場合、または global config がサーバーを定義していない場合、Skillshare が書き込めるのは `{"enabled": false}` だけです。OpenCode 1 はこれをマージしますが、OpenCode 2 は無視し、sync がその旨を表示します。その場合は OpenCode の global config でサーバーをオフにしてください。

### Claude Code

Claude Code は 1 つのスコープからサーバーエントリ全体を取得し、フィールドをマージすることは決してないため、`.mcp.json` 内のスイッチはサーバーをオフにするのではなく置き換えてしまいます。Claude Code は
`/mcp` パネルが編集するのと同じ、project ごとの独自のオフリストを `~/.claude.json` に保持しています。
Skillshare はシンボリックリンクを解決したメインリポジトリのルートに名前を追加し、`.mcp.json` には書き込みません。サブフォルダやリンクされた worktree で実行しても、リポジトリ全体とすべての worktree でサーバーが無効になります。

```bash
skillshare mcp add company-docs --disabled --target claude
skillshare sync mcp
```

- このリストはリポジトリではなく自分のマシン上に存在します。各チームメンバーは自分のチェックアウトで一度
  `skillshare sync mcp` を実行してください。
- `/mcp` 内で自分でオフにした名前は、決して奪われたり削除されたりしません。
- `/mcp` でサーバーを再度オンにすると、次の sync は競合を報告します。
  `.skillshare/config.yaml` からそのエントリを削除するか、再度オフにするために replace してください。
- このリストは project のパスをキーにしているため、project を移動すると新しい sync が必要になります。

### ルール

- **project がスコープ内にある必要があります。** `.skillshare/config.yaml` を持つ project 内で実行するか
  （`skillshare init -p` で作成）、`-p` を渡すか、
  [`mcp.projects`](#manage-several-projects-from-the-global-config) 内の project root の下にエントリを
  置いてください。project がスコープ内にない global の `mcp.servers` では拒否されます。
- **`disabled` は単独で指定します。** このエントリが取れるのは `targets` のみです。`command`、`url`、
  `env`、`headers`、`options`、`piOptions`、`tools` を追加するとエラーになります。
- **`targets` は省略できます。** その場合、エントリは project の target に従います。sync のたびに、
  project が使うクライアントのうち、project ごとのスイッチを持つものに書き込まれます。Skillshare が同名の
  global サーバーも把握している `mcp.projects` 配下では、そのサーバーの書き込み先クライアントにさらに
  絞り込まれます。後から project の target を変更しても、
  エントリの編集は不要です。自分で決めたい場合は `targets` を列挙してください。そのリスト内の
  非対応クライアントはエラーになります。
- **名前は一致している必要があります。** Skillshare は Agent の global ファイルを読み込まないため、
  この名前のサーバーがそこに存在するかを確認できません。何にも一致しない名前は無害です。Agent はそれを無視します。
- **再びオンにするには**、エントリを削除し（`skillshare mcp remove company-docs`）
  sync してください。スイッチは、それが書き込まれたファイル（project 自身のファイル、または
  Claude Code の場合は `~/.claude.json`）から削除されます。
- **Skillshare 自身が定義したサーバーにはこれは不要です。** 代わりにそのサーバーで Agent の選択を外せば、
  次の sync でそのエントリが削除されます。

ダッシュボードでは、**名前でオフにする** ボタンがこれに当たります。project mode では **サーバー** 見出しの横に、project の MCP タブでは **MCP を追加** の横にあります。

## global config から複数の project を管理する {#manage-several-projects-from-the-global-config}

`mcp.projects` にあるフォルダーが存在しない場合、同期時にパスを含む警告を表示し、フォルダーを作成せずにスキップします。他のプロジェクトとグローバル項目は引き続き同期します。フォルダーが元の場所に戻ると、その項目の管理を再開します。

project mode では、各 project の MCP 設定をその project の `.skillshare/config.yaml` に保持し、
そのフォルダー内から sync します。すべての project を 1 か所で管理したい場合は、**global** config の
`mcp.projects` の下に project フォルダーを列挙してください。そうすれば、どこからでも `skillshare sync mcp` を
1 回実行するだけで、global のファイルとすべての project のファイルが 1 つのプランでまとめて書き込まれます。

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [claude, opencode]
  projects:
    ~/work/project01:
      targets: [claude, opencode]
      servers:
        context7:                  # この project だけでオフ
          disabled: true
    ~/work/project02:
      servers:
        internal-docs:             # この project にだけ存在する
          url: https://example.com/mcp
          targets: [opencode]
```

project には、global config と異なる部分だけを書きます。`context7` のような global サーバーは、ここに
エントリを書く必要がありません。Agent は自身の global ファイルと project のファイルを合わせて読み込むため、
すでにすべての project で読み込まれます。`disabled` エントリは、そこに列挙したすべての
クライアントについて、[そのフォルダーでそのサーバーをオフにします](#turn-off-a-global-server-in-one-project)。

各キーは project フォルダーで、絶対パスか `~` で始まるパスを指定します。その下には、その project 自身の
`config.yaml` が `mcp` の下に持つのと同じ `targets` と `servers` を書き、それらは同じ
[project ファイル](#native-destinations)に書き込まれます。`targets` を持たない project は、global の
`mcp.targets` を継承します。

1 つのサーバーが複数の場所に現れる場合、プレビューにはファイル名が表示されます。

```text
context7     add          opencode (~/.config/opencode/opencode.json)
context7     add          opencode (~/work/project01/opencode.json)
```

リストから project を削除すると、サーバーを削除した場合と同様に、Skillshare がそこに書き込んだエントリが
次の sync で削除されます。

### 選んだ project とサーバーを共有する {#share-a-server-with-chosen-projects}

各 project にコピーを置かずに複数の project に同じサーバーを持たせるには、`mcp.servers` で
`global: false` を指定して一度だけ定義し、読み込ませたい project ごとに `use` に列挙します。

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  targets: [claude]
  servers:
    context7:                    # global: loads in every folder
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
    internal-docs:
      global: false              # loads in no project unless a root uses it
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
      servers:
        local-db:                # this project only
          command: ./scripts/db-mcp
    ~/work/project02:
      use: [internal-docs]
```

`global: false` のサーバーは Agent の global ファイルには書き込まれません。sync は、それを使う各 root に、
サーバー自身が `targets` を指定していなければその root の `targets` へ書き込みます。一度編集すれば、
次の sync でそれを使うすべての root が更新されます。どの root も使っていない共有サーバーはどこにも書き込まれません。
global だったサーバーの `global` をオフにすると、次の sync で global ファイルから Skillshare のエントリが削除されます。

ルール:

- 各 `use` の名前は `mcp.servers` 内の `global: false` サーバーでなければならず、1 回だけ指定できます。
- ある名前を、root の `use` とその root 自身の `servers`（サーバーとしても `disabled` エントリとしても）の両方に
  置くことはできません。
- `global` は `mcp.projects.<root>.servers` の下、project 自身の config（`-p`）、および `disabled` との併用では
  拒否されます。省略するか `global: true` にするのがデフォルトで、config を保存するときに削除されます。
- 共有サーバーの `targets` に `claude-work` のような[アカウント](#accounts)は指定できません。すべてのアカウントが
  同じ project ファイルを読むためです。`claude` のように Agent を指定してください。
- 共有サーバーを削除する、または global に戻すと、同じ保存で、すべての `use` リストからその名前も削除されます。
- 共有サーバーを編集しても、編集で `global` を設定しない限り `global: false` は維持されます。

#### 1 つの project だけで共有サーバーを変える {#override-a-shared-server}

root は、使っている共有サーバーの一部の設定を、`overrides` の下でサーバー名を key にして
変更できます。接続設定（`command`、`args`、`url`、`headers`、`env`）は共有サーバーのものを
そのまま使うため、定義は 1 か所だけです。

```yaml
mcp:
  targets: [pi]
  servers:
    internal-docs:
      global: false
      url: https://docs.example.com/mcp
      piOptions:
        exposure: codemode
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
      overrides:
        internal-docs:
          piOptions:
            exposure: direct     # project02 のみ。project01 は codemode のまま
```

| フィールド | その root での扱い |
|---|---|
| `targets` | サーバーの targets を置き換えます。空のリストにすると、その root にはサーバーを書き込みません |
| `tools` | サーバーのツールポリシーを置き換えます |
| `piOptions` | サーバーの値に key ごとにマージされます |
| `options` | サーバーの値に Agent と key ごとにマージされます |

root が実際に読み込むサーバーも上のすべてのルールを満たす必要があるため、override の
`targets` にアカウントを指定したり、Pi にない exposure を設定したりはできません。override に
指定できるのは、その root の `use` にあるサーバーか、Pi の exposure だけを変える global サーバー（[下記](#override-a-global-server)）です。その root でサーバーをオフにする、
サーバーを削除する、または global に戻すと、同じ保存で override も削除されます。

#### 1 つの project だけで global サーバーの Pi の exposure を変える {#override-a-global-server}

すべての project で読み込まれるサーバーにも override を指定できますが、対象は Pi の
`exposure` と `toolExposure` だけです。

```yaml
mcp:
  targets: [pi, claude]
  servers:
    internal-docs:
      url: https://docs.example.com/mcp
      piOptions:
        exposure: codemode       # すべての project
  projects:
    ~/work/project02:
      overrides:
        internal-docs:
          piOptions:
            exposure: direct     # project02 のみ
```

sync は `~/work/project02/.pi/mcp.json` に `"internal-docs": {"exposure": "direct"}` を書き込みます。
Pi 1.0.1 以降、`command`、`url`、`type` のないエントリは global サーバーのこれらのフィールドだけを変え、
接続と認証情報は global サーバーのものがそのまま使われます。サーバーに[ツールポリシー](#tool-policy)が
ある場合、エントリには `toolExposure` も含まれるため、許可されたツールは project の exposure に従います。
ほかの Agent は global エントリを project のエントリで置き換えるため何も書き込まれず、`targets`、`tools`、
`options`、ほかの `piOptions` は拒否されます。

Pi がサーバーを読み込まない場合や、root の targets に Pi が含まれない場合は何も書き込まれず、
sync のプランにその旨が表示されます。1 つの root で global サーバーを override しつつ、それをオフにしたり
同じ名前の独自サーバーを定義したりすることはできません。その root でサーバーをオフにする、サーバーを
削除する、または共有サーバーにすると、同じ保存で override も削除されます。Pi の `/mcp` でその project の
サーバーをオフにすると、エントリを置き換えるまで sync は競合を報告し、そこで変えた exposure は次の sync で元に戻ります。
そこでサーバーをオフにするには Skillshare でオフにしてください。override は削除されます。

`skillshare mcp list` は共有サーバーごとに `shared` 行を追加し、それを使う project、または
`not used by any project` を表示します。`mcp list --json` にはトップレベルの `shared` 配列があります。

```json
{"shared": [{"name": "internal-docs", "projects": ["~/work/project01", "~/work/project02"]}]}
```

インタラクティブな一覧には、共有サーバーを使う project の target が表示され、詳細にはそれらの project が表示されます。`mcp check` は、どの project も共有サーバーを使っていなければそう表示します。

このバージョンでは、既存の project ごとのコピーを共有サーバーに変換することはなく、`use` や `overrides` を編集するコマンドも
ありません。`config.yaml` を編集するか、[ダッシュボード](#projects-in-the-dashboard)のスイッチと **Override** ダイアログを使ってください。
`mcp.projects` の中に置いた YAML アンカーで共有するサーバーも引き続き機能しますが、ダッシュボードと
`skillshare mcp add` はそれらのコピーをリンクされたものとして扱いません。

### ダッシュボードでの project {#projects-in-the-dashboard}

global mode では、ダッシュボードに **プロジェクト** ページがあります。[`projects`](/docs/reference/targets/configuration#projects) と
`mcp.projects` の下にあるすべてのフォルダーが一覧され、各 project には **MCP** タブがあります。

![プロジェクトの MCP タブ: プロジェクトごとに切り替えるグローバル server と、プロジェクト専用の server](/img/projects-mcp-tab.png)

- **プロジェクトを追加** では、フォルダーとその target を指定します。**MCP** にチェックを入れると、そのフォルダーは
  `mcp.projects` にも一覧されます。
- **MCP** タブには 3 つのセクションがあります。**On in every project** には global サーバーがスイッチ付きで
  一覧表示されます。オフにすると、`targets` を持たない `disabled` エントリが保存されるため、
  [上記](#turn-off-a-global-server-in-one-project)のとおり project の target に従います。オンに戻すとそのエントリは
  削除されます。**Opt-in MCPs** には[共有サーバー](#share-a-server-with-chosen-projects)が一覧表示され、
  デフォルトではオフです。そのスイッチは project の `use` に名前を追加または削除します。
  **Only in this project** には、その project にのみ存在するサーバーが並びます。
- MCP ページでは、サーバーのダイアログに **Loads in** があり、**Every project** または
  **Chosen projects** を選べます。共有サーバーがあると一覧は **Global** と **Only in chosen projects** に分かれ、共有サーバーの行には **N projects** と表示されます。その行を展開するか、ダイアログで **Chosen projects** を選ぶと、`mcp.projects` のルートごとにチェックボックスが並びます。**Save** はチェックを入れた、または外したすべてのルートの `use` に名前を一度に追加・削除します。**Add folder…** はまだ一覧にないルートを追加します。そのルートには独自の `targets` がないため、`mcp.targets` が使われます。同じ名前のサーバーを独自に定義しているルートには、**Has its own** とその名前が表示されます。各ルートの矢印はその project の **MCP** タブを開きます。ただし、チェックが保存または破棄されるまで（ダイアログではほかの項目も含めて）待機します。
- 共有サーバーを使う project は、その設定の一部を [override](#override-a-shared-server) できます。MCP ページで行を展開すると、そのサーバーを使う各 project の override が表示されます。override がなく Pi がツールを使う方法を継承している場合は、それが表示されます。各行には **Override** または **Edit override** があり、行のヘッダーには override の数が表示されます。サーバーのダイアログの project 一覧にも同じ内容が表示されますが、ボタンはありません。project の **MCP** タブでは、override したサーバーに **Overridden** タグが付き、その下の 1 行に project が変更する内容が表示され、鉛筆ボタンで同じダイアログが開きます。ダイアログでは接続を読み取り専用で表示し、Agents、**Pi がこの MCP のツールを使う方法**（Pi だけが読みます。情報アイコンにもそう書かれています）、tool policy を設定できます。どれも値を選ぶまでは MCP ページに従い、**Reset to default** で 1 つずつ元に戻せます。保存すると root の override が置き換えられますが、ダイアログに表示されない設定（ほかの `piOptions` や `options` など）は保持されます。共有サーバーが Pi の `toolExposure` を設定している場合、Pi は tool policy を併用できないため、ツールは固定されます。
- Pi がその project で読み込む global サーバーにも、project の **MCP** タブに同じ鉛筆ボタンが表示され、
  [Pi の exposure の override](#override-a-global-server) を設定できます。そのダイアログには **Pi がこの MCP のツールを使う方法** だけが表示されます。
  MCP ページでは、そのサーバーの行にこうした override の数と、各 project とその変更内容が表示され、project のリンクからその **MCP** タブを開けます。
- オフになっているサーバーには、オフになっている Agent のロゴが表示されます。オンのサーバーには読み込まれる Agent が表示され、
  同じ名前の project サーバーに置き換えられている場合は何も表示されません。project の Agent の中に
  project ごとのスイッチを持たないものがある場合、その行にはサーバーがそこでは引き続き読み込まれることが
  表示されます。project のものとは異なる独自の `targets` を持つエントリには **プロジェクトに合わせる** が
  表示され、`targets` なしでそのエントリを保存し直します。
- タブ右側の **Agents** には、この project の Agent、project 専用サーバーの送信先 Agent、ファイルがすでに project にあるその他の Agent が、ファイル名と **Copy path** 付きで表示されます。**View file**、**Open folder**、**Open in editor** は MCP ページと同じように動作します。
- タブの Sync ボックスにある **Sync MCP** は MCP の計画全体を書き込み、そのうち何件の変更がこの project の外に
  あるかを表示します。project ページの上部にある **Sync project** は、この project の skills、agents、extras、MCP だけを
  書き込みます。
- MCP ページの一番下にある **デフォルトのターゲット** では、`mcp.targets` を編集します。
- project 自身の Agent ファイルに Skillshare が管理していないサーバーがある場合、タブの一覧の上にそのことが
  **Import** 付きで表示されます。[下記](#unmanaged-servers)を参照してください。

保存時に書き換えられるのは、変更した project だけです。他の project は、アンカーやエイリアスも含めて
YAML が書かれたまま保持され、`~/work/app` と書かれたフォルダーは `~` のまま残ります。このページの他の箇所と同様に、
保存で変更されるのは `config.yaml` だけで、ファイルを書き込むのは Sync です。

制限事項:

- `mcp.projects` は global config からのみ読み込まれます。これを含む project config は拒否されます。
- これを編集するコマンドはありません。`skillshare mcp add` は `mcp.servers` を管理し、
  `mcp.projects`（`use` を含む）は書かれたままにします。編集は `config.yaml`、または
  [ダッシュボード](#projects-in-the-dashboard)で行ってください。
- Claude Code 向けの `disabled` エントリは、global サーバーが書き込まれるのと同じファイルである
  `~/.claude.json` に書き込まれます。Claude Code は project ごとのオフリストをそこに保持しているためです。
  サーバー自体はそのままにされます。
- フォルダーが同じエントリを管理する独自の `.skillshare/config.yaml` も持っている場合、プランは上書きせずに
  競合を報告します。

## Agent が起動する前にサーバーをチェックする {#check-servers-before-an-agent-starts-them}

```bash
skillshare mcp check
skillshare mcp check docs github --json
skillshare mcp check --no-dns
```

`mcp check` は、source 内のすべてのサーバー、または指定したサーバーについて「sync したとおりに
動作するか」を確認します。global config では、
[`mcp.projects`](#manage-several-projects-from-the-global-config) の下にある各ルートのサーバーもチェックし、
各 Agent のルールと sync 状態はそのルートについて読み込みます。読み取り専用で、サーバーの起動、
HTTP リクエストの送信、コマンドの実行、ファイルの書き込みは一切行いません。ただし
[`--live`](#probe-servers-live) を付けた場合は除きます。

| チェック内容 | レベル |
|---|---|
| `env`、`headers`、`bearerToken` 内の `fromEnv` 変数が未設定または空 | error |
| ローカルサーバーの `command` が `PATH` 上に見つからない(先頭の `~/` は展開される)。project のサーバーの `./scripts/db-mcp` のような相対パスはその project フォルダーで、共有サーバーの場合は書き込み先の各 project で探す。存在しない project フォルダーはスキップする | error |
| 同期では `~/` で始まる `command` がそのまま書き込まれるため、Claude Code は起動できません。絶対パスか `PATH` 上のコマンド名を使ってください | Claude Code は error、他の Agent は warning |
| ローカルサーバーが `npx`、`uvx`、`pipx run`、`docker run`、`podman run` で実行するパッケージに正確なバージョンがない（未指定、`latest`、`next` などの dist-tag、`^1.2` などの範囲、`==1.*` のワイルドカード。npx の各 `--package` と uvx の `--with` も含む）、またはイメージにタグがない、または `latest` | warning |
| ローカルサーバーのイメージにタグはあるが `@sha256:` ダイジェストがなく、タグが移動しうる | info |
| リモートサーバーのホストが DNS で解決できない(制限は 3 秒。`--no-dns` でスキップ) | warning |
| Agent のルールがサーバーを拒否する(Claude Code が予約している名前など) | error |
| Agent のエントリが source と競合する(`sync mcp --dry-run` と同様) | error |
| Agent のエントリがまだ書き込まれていない、または更新されていない | warning |
| サーバーが `targets: []` を持ち、Skillshare 内にのみ保持されている | info |
| サーバーが共有（`global: false`）で、どの project も `use` に挙げていない | info |
| 選択された Agent がサーバーの[ツールポリシー](#tool-policy)の一部を保持できない | warning |

変数の値は表示されません。error が 1 件でもあれば終了コードは 1、それ以外は 0 です。warning で
失敗することはありません。不明なサーバー名は error となり、既知の名前が一覧表示されます。
名前を指定すると、global と各 project の両方で、その名前を持つすべてのサーバーが選択されます。
既知の名前には project のサーバーも含まれます。

ターミナルでは、project のサーバーの見出しにその project が表示されます:

```text
✓ docs
  · claude: in sync
✗ docs  (project ~/work/app)
  ✗ command no-such-mcp-binary was not found on PATH
  ! claude: not synced yet; run skillshare sync mcp
```

`--json` を指定すると、レポートは次の形式になります:

```json
{
  "servers": [
    {
      "name": "docs",
      "ok": false,
      "findings": [
        { "level": "error", "check": "env", "target": "", "message": "bearerToken reads DOCS_TOKEN, which is not set", "subject": "DOCS_TOKEN" },
        { "level": "warning", "check": "sync", "target": "claude", "message": "not synced yet; run skillshare sync mcp" }
      ]
    },
    {
      "name": "docs",
      "project": "/home/me/work/app",
      "ok": true,
      "findings": [
        { "level": "info", "check": "sync", "target": "claude", "message": "in sync" }
      ]
    }
  ],
  "summary": { "errors": 1, "warnings": 1 }
}
```

`check` は `env`、`command`、`pin`、`url`、`dns`、`client-rule`、`sync`、`targets`、`tools`、`tool-change`、`live` のいずれかです。
`target` は Agent またはアカウントを示し、指摘がサーバー自体に関するものである場合は空になります。
`~/` で始まるコマンドに関する指摘には `subject` は含まれません。
`subject` は `env`、`command`、`pin`、`dns` の指摘では変数、コマンド、パッケージ、イメージ、ホストを、成功した `live` プローブでは
サーバーが報告した名前を、`live` のサインイン warning ではリソースメタデータ URL を示し、それ以外では省略されます。
`project` はサーバーの `mcp.projects` ルートを絶対パスで示し(先頭の `~` は展開される)、global サーバーでは
省略されます。`summary` は、project のサーバーも含め、レポート内のすべてのサーバーを集計します。

ダッシュボードでは、MCP ページの Sync ボックスにある **チェック** ボタンで同じチェックを実行します。チェックする
サーバーがあるときに表示され、クリックしたときにだけ実行され、サーバー一覧の上に概要を、各サーバーの下にそれぞれの
error や warning を表示し、ページを再読み込みすると何も残りません。MCP ページには global サーバーと共有サーバーが一覧表示
されるため、その概要と各行には project 専用のサーバーは含まれません。global サーバーと同じ名前のものも同様です。
project の MCP タブには Sync ボックスに専用の **チェック** があり、その project 自身のサーバーを報告します。
変数は `skillshare ui` を起動したターミナルから読み込まれます。

### サーバーをライブでプローブする {#probe-servers-live}

```bash
skillshare mcp check --live
skillshare mcp check docs --live --timeout 30s --json
```

`--live` はまず静的チェックを実行し、その後 error のない選択された各サーバーに接続します。error のある
サーバーや無効化されたエントリには接続せず、その理由を `info` の指摘で示します。

- **ローカル (stdio) サーバー。** Skillshare は現在の環境で `command` を `args` 付きで起動し、サーバーの
  `env` を加えます。各 `fromEnv` の値はシェルから読み込まれます。project のサーバーはその project フォルダーで、
  global サーバーはカレントディレクトリで起動します。これは Agent と同じようにサーバーのコードをあなたの
  マシン上で実行するため、`--live` は信頼できるサーバーにだけ使ってください。Skillshare は `server/discover` を
  送信します。MCP プロトコルエラーではない error を返すサーバーや、タイムアウトの 3 分の 1 以内に応答しない
  サーバーは MCP 2026-07-28 より古いものとみなされ、代わりに `initialize` ハンドシェイクが使われます。
  何も応答せずに終了したサーバーは、もう一度だけ起動され、今度は最初のリクエストとして `initialize` を
  受け取ります。古いサーバーの中には、別のリクエストが先に届くと停止するものがあるためです。
  2 回目の起動が時間内に応答しない場合や `initialize` に対応していない場合は、最初の終了を報告します。
  その後 Skillshare は `tools/list` を呼び出してツール数を数え、サーバーを停止します。stdin を閉じ、次に
  サーバーのプロセスグループへ SIGTERM、さらに SIGKILL を送ります。Windows ではプロセスを終了させます。
- **リモート (Streamable HTTP) サーバー。** Skillshare はサーバーの `headers` と `bearerToken` を付けて
  `server/discover` を POST し、JSON または SSE のレスポンスを読みます。MCP エラーを伴わない `400`、`404`、
  `405` の場合は `initialize` にフォールバックします。`401` は warning「sign-in required」となり、
  `WWW-Authenticate` ヘッダーから得たリソースメタデータ URL が示されます。Skillshare がサインインしたり
  OAuth を開始したりすることはありません。

各サーバーには、プローブ全体に対して 1 つの制限時間があります。10 秒、または `--timeout` で指定した値
(`30s` や `1m` など) です。同時にプローブするサーバーは最大 4 つです。`--live` なしの `--timeout` は
error になります。

| 結果 | レベル |
|---|---|
| サーバーが応答した: その名前とバージョン、プロトコルバージョン、ツール数、その推定トークン数 | info |
| リモートサーバーがサインインを必要とする (HTTP 401) | warning |
| コマンドを起動できなかった、早期に終了した、または時間内に応答しなかった | error |
| プロトコルエラー、未対応のプロトコルバージョン、同じページカーソルを繰り返す、または制限時間までページが続くツール一覧、またはその他の HTTP ステータス | error |
| サーバーに対する最初の成功したプローブ: ツール定義が 固定される | info |
| ツールの description または入力スキーマが 固定内容と異なる、または 固定されていないツールをサーバーが一覧にした | warning |
| 固定されたツールが一覧に含まれなくなった | info |

ローカルサーバーが失敗した場合、メッセージの末尾にその stderr が最大 5 行付きます。`env`、`headers`、
`bearerToken` の値はすべてのメッセージから取り除かれます。4 文字未満の値はそのまま残ります。値は書かれた
とおりに渡されます。Skillshare は Pi の `!command` の値を実行せず、`piOptions` も読みません。終了コードは
同じ規則に従い、error が 1 件でもあれば 1 です。`--live` は設定ファイルも操作ログのエントリも書き込みません。
書き込むのは state ディレクトリの[ツール定義の固定](#pin-tool-definitions)と[ツールのトークン数](#count-tool-tokens)だけです。

`--json` を指定すると、応答したサーバーには `live` オブジェクトも付きます:

```json
{
  "name": "docs",
  "ok": true,
  "findings": [
    { "level": "info", "check": "live", "target": "", "message": "responds: docs-server 1.4.0, protocol 2026-07-28, 12 tool(s), ~4810 tokens", "subject": "docs-server" }
  ],
  "live": { "protocolVersion": "2026-07-28", "serverInfo": { "name": "docs-server", "version": "1.4.0" }, "tools": 12, "toolTokens": 4810 }
}
```

`serverInfo` はサーバーが自己申告した内容で、何も検証されていません。サーバーをプローブしなかった場合や
プローブが失敗した場合、`live` は省略されます。

ダッシュボードの **チェック** ボタンは静的チェックだけを実行します。ダッシュボードがサーバーをプローブするのは
1 か所だけで、サーバーダイアログの[ツールセクション](#tool-policy-dashboard)にある **ツールを読み込む** です。
これはダイアログの現在の入力内容でサーバーを一度起動してツールを一覧にします。`--json` では、`live` に `toolNames`
（`tools/list` が返した名前）と、`toolTokens`（すべてのツールの名前、説明、入力スキーマの推定トークン数。[ツールのトークンを数える](#count-tool-tokens)を参照）も含まれます。

### ツールのトークンを数える {#count-tool-tokens}

Agent は、ツールを呼び出す前にすべてのツールの名前、説明、入力スキーマをモデルのコンテキストに読み込みます。`--live` はそのコストをサーバーごとに、[`analyze`](/docs/reference/commands/analyze) と同じ見積もり方式（ASCII 約 4 文字、または全角文字 1 文字で 1 トークン）で推定します。info 行にそれが表示され（`~4810 tokens`）、`--json` では `live.toolTokens` に入ります。レポートの後、テキスト出力では各 MCP Target が読み込む合計も表示され、要約と予算の警告は [`analyze`](/docs/reference/commands/analyze#mcp-tool-definitions) と同じです。

プローブが成功するたびに、ツール数、トークン数、チェック時刻が、スコープとサーバー名ごとに state ディレクトリの `mcp/tool-costs.json` に保存されます。`tool-pins.json` の隣のファイルです。これはキャッシュで、次のライブチェックが書き直し、読めないファイルは空として扱われます。[`analyze`](/docs/reference/commands/analyze#mcp-tool-definitions)、`sync`、ダッシュボードの **Context** ページはこの数を MCP Target ごとに合計し、[`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget) を超えると警告します。これらはサーバーを起動しません。ライブチェックがまだ数えていないサーバーは「未カウント」と表示されます。`--live` なしでは、`mcp check` はこの数を読むことも書くこともありません。編集したサーバーは、次のライブチェックまで同じ名前の数を使い続けます。

### ツール定義を固定する {#pin-tool-definitions}

サーバーは、あなたが確認した後でツールの説明や受け付ける入力を変更できます。Agent はそれを確認なしに
そのまま利用します。そこで `--live` は、サーバーが初めて応答したときに各ツールを固定し、以降のプローブを
その固定内容と比較します。

- **固定されるもの。** ツールごとに、`name`、`description`、`inputSchema` に対する SHA-256 ハッシュを 1 つ
  保存します。ハッシュは正規化した JSON から計算するため、キーの順序や空白は影響しません。ハッシュは
  スコープ（global、`mcp.projects` の root、または `-p` が選ぶプロジェクト）とサーバー名ごとに、Skillshare の
  state ディレクトリの `mcp/tool-pins.json`（`state.json` の隣）に保存されます。description やスキーマの
  テキストは保存されません。
- **最初のプローブ。** ベースラインを記録し、check `tool-change` の `info` の指摘を 1 件出します。warning は
  ありません。
- **以降のプローブ。** description や入力スキーマが変わったツール、固定以降に追加されたツールには、それぞれ
  ツール名を列挙した `tool-change` の `warning` が付きます。一覧に含まれなくなったツールは `info` です。
  ベースラインはそのまま残るため、受け入れるまで同じ warning が出続けます。warning で終了コードが 1 に
  なることはありません。
- **受け入れ。** ツールを確認してから `skillshare mcp check docs --live --accept-tools` を実行します。
  プローブした選択済みのサーバーはそれぞれ、今回一覧にした内容を新しいベースラインとして記録し、変更・
  追加・削除されたツールを `info` の指摘が列挙します。`--live` なしの `--accept-tools` は error です。
  受け入れるたびに、受け入れたサーバーとともに操作ログ（`skillshare log`）に記録されます。
  名前はグローバルと各 `mcp.projects` root にある同名のサーバーをすべて選び、そのすべてが受け入れられる
  ため、レポートに並ぶものをそれぞれ確認してください。読み取れない `tool-pins.json`（新しいバージョンが
  書いたものを含む）は、プローブした各サーバーの warning になり、他のサーバーの固定を含む可能性があるため
  `--accept-tools` でも書き換えません。固定し直すにはファイルを移動してください。

`--live` なしでは 固定内容の読み取りも書き込みも行いません。編集したサーバー（別のコマンドや別の URL）や、
削除してから追加し直したサーバーは、同じ名前のまま 固定内容を引き継ぎます。ツールが正当に変わった場合は、
新しい定義を一度受け入れてください。
`GET /api/mcp/check?live=1`（ダッシュボードの **チェック** ボタンが呼ぶエンドポイントで、
ボタンは `live` を付けません）も固定内容の保存と比較に加えてツールのトークン数も保存しますが、受け入れはできません。ダッシュボードの **Context** ページの **Check live** ボタンがこれを呼びます。

## サーバーの管理をやめる {#stop-managing-a-server}

```bash
skillshare mcp remove docs --keep-files
```

これは source から `docs` を削除し、Skillshare がそのために書き込んだ Agent のエントリの記録を消去します。
Agent ファイルは変更されません。以降、それらのエントリはあなたのものになり、sync は削除も更新もしません。
`--keep-files` は `--sync` と併用できません。ターミナルの削除ウィザードでは **Stop managing** として表示され、
ダッシュボードの削除ダイアログでも、MCP ページと project の **MCP** タブの両方で同じ選択肢が表示されます。

変更されるのは削除したスコープだけです。global サーバーの管理をやめても、同じ名前の project のサーバーは
管理されたままで、その逆も同様です。エントリを再び管理するには、それをインポートしてください。

## 展開済みプラグインのサーバー {#unpacked-plugin-servers}

[展開済みプラグイン](../commands/plugin.md#unpack-ownership)が所有するサーバーは、そのバンドルが `bundles:` に残っている間は `mcp remove` で削除できません。次の `skillshare plugin update` が書き戻してしまうためです。`--force` でも回避できず、dashboard の削除ダイアログも同じように拒否します。コマンドは次のように失敗します。

```text
MCP server "docs" comes from unpacked plugin bundle "demo" and cannot be removed; deselect it from the bundle with: skillshare plugin unpack <source> --name demo --skills <the skills to keep> --mcp <the servers to keep>
```

サーバーを外すには `plugin unpack` でバンドルの選択を変更します（バンドルごと削除するなら `plugin remove`）。どのバンドルも所有しないサーバーはこれまでどおり削除できます。

## Skillshare が管理していないサーバー {#unmanaged-servers}

ダッシュボードは、現在のスコープと `mcp.projects` の下にあるすべてのフォルダーの Agent 設定ファイルを読み、
この source が定義しておらず、どの Skillshare 設定も管理していないサーバーを探します。見つかった場合は、
サーバー一覧の上に、その件数とどの Agent にあるかが表示されます。**Import** は、それらの Agent のうち
最初のものを選択した状態でインポートを開きます。project の **MCP** タブでは、その project 自身のファイルに
ついて同じ表示が出ます。そのインポートは project のファイルを読み、サーバーをその project に保存します。
Goose の組み込み拡張機能のように接続先を持たないエントリは数に含まれません。

### Agent がすでに持っているエントリを引き継ぐ {#take-over-an-entry-an-agent-already-has}

Agent ファイルがすでに使っている名前でサーバーを追加しても、sync はそのエントリを上書きしません。
プランは競合 `existing entry is not managed` を報告し、そのエントリについて次のどちらかを選ぶまで
ファイルを書き込みません。

- その Agent からインポートする: `skillshare mcp import NAME --from CLIENT`、またはダッシュボードの
  競合にある **Import from** ボタン（**Import from Cursor** など）。source と一致するエントリはそのまま
  採用されます。`mcp.projects` 配下のフォルダーでの競合では、ボタンはそのフォルダーのファイルを読み込み、
  その project にインポートします。
- source の定義で置き換える: ダッシュボードの **Replace with source**、またはインポート時の `--replace`。
  ダッシュボードのボタンは、そのサーバーで競合しているすべての Agent のエントリをまとめて置き換えます。
  ターミナルからは、置き換える Agent とサーバーを指定します:
  `skillshare sync mcp --replace-entry cursor:docs`。1 つのフラグで、そのサーバーの Agent の global ファイルと、
  競合しているすべての `mcp.projects` フォルダーのエントリが対象になります。さらに置き換えるにはフラグを繰り返します。
  それ以外の競合は引き続き sync をブロックし、`--dry-run` で結果をプレビューできます。

Agent ごとにサーバーのバージョンが異なる場合は、まず使いたいものをインポートします。インポートは他の
Agent がまだ競合していてもその Agent のエントリを採用します。残りはその後で置き換えます。

## DeepSeek Harness にあるサーバーを確認する {#deepseek-harness}

Skillshare は DeepSeek Harness に MCP サーバーを書き込みませんが、ダッシュボードでは
DeepSeek Harness 自身のファイルが定義しているサーバーを表示できます。同じ名前をもう一度
追加する前に確認できます。グローバルモードの MCP ページで、**エージェント** の一覧から
**DeepSeek Harness** を選びます。この行は、表示する内容があるときだけ現れます。

ダイアログには、各サーバーの名前とトランスポートが profile ごとに表示されます。読み取るのは、
各 profile の `~/.dsh/profiles/<name>/cordis.patch.yml` と、すべての profile で共有され、
それらより優先される `~/.dsh/cordis.patch.yml` です。`DSH_HOME` を設定すると `~/.dsh` の
代わりに使われます。

- **オフ** は、自身のファイルでオフになっているサーバーです。**共有設定でオフ** は、profile の
  サーバーのうち、共有ファイルがオフにしたか、取り除いたものです。
- **有効かどうか不明** は、スイッチが DeepSeek Harness だけが評価できる式であることを示します。
- 形式に誤りがあるファイルや読み取り権限がないファイルは、サーバーの代わりにファイル名が表示されます。

この一覧は完全ではありません。バンドルやプラグインが追加したサーバーは、これらのファイルに
含まれません。名前が見つからなくても、DeepSeek Harness にそのサーバーがないとは限りません。
Skillshare はファイルを読むだけです。DeepSeek Harness を実行せず、コマンド、URL、ヘッダー、
認証情報も表示しません。

## MCP で Skill を提供する {#serve-skills-over-mcp}

```bash
skillshare mcp serve                                  # stdio, every enabled skill
skillshare mcp serve --target claude                  # only the skills the claude target selects
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem               # HTTPS for other machines
```

`mcp serve` は、Skill の同期先フォルダーにアクセスできない Agent（使い捨ての VM 上の Agent や MCP gateway の背後にある Agent など）向けの MCP サーバーで、[編集をオンにしない限り](#edit-skills-over-mcp)読み取り専用です。[Skills extension](https://modelcontextprotocol.io/seps/2640-skills-extension)
（`io.modelcontextprotocol/skills`、SEP-2640）の `skills/list`、`skills/get`、`resources/list`、`resources/read`、`resources/directory/read` を実装しています。各 Skill は 1 つのエントリで、その URI は `skill://_team/tools/pdf/SKILL.md` のように source 内のパスに従います。エントリには frontmatter 全体と、`sha256` ダイジェストとサイズ付きのすべてのファイルが含まれます。自分のマシン上の Agent はすでに `sync` で Skill を受け取っているため、それらを `mcp serve` にも接続すると各 Skill が二重に表示されます。

追跡対象リポジトリのルートにある Skill は例外です。フォルダー名の先頭の `_` は Skill 名に使えないため、`skill://_rodboev-pr/pr/SKILL.md` のように名前を追加します。入れ子の Skill は元のパスを使います。`pr/` にも Skill がある場合はそちらを優先し、ルートの Skill をスキップします。

`resources/list` は、提供する `SKILL.md` の frontmatter の名前と説明を一覧表示します。
`directoryRead: true` により、client は `resources/directory/read`（`uri`、任意の `cursor`）で
`skill://_team/tools/pdf` のような Skill のルートとそのサブディレクトリを参照できます。応答の `resources` は直下の項目のみで、
MIME タイプが `inode/directory` の空ディレクトリも含みます。ディレクトリ URI に末尾の
スラッシュは付けません。ファイルや不明なディレクトリは `-32602` を返します。
両方の一覧は URI 順で、1 ページ最大 100 件です。`nextCursor` を `cursor` として渡すと
続きが取得でき、Skill と同じ選択・更新ルールが適用されます。

ほとんどの Agent はまだ Skills extension に対応していないため（下記参照）、サーバーは 2 つのツールも提供します。`list_skills` は名前、説明、URI を一覧表示し（`query` で絞り込み、`group` でグループまたは `skill://` URI の接頭辞を指定できます。`limit` と `offset` でページを指定でき、該当する総件数も表示されます。既定では 1 ページ最大 200 件です）、`read_skill` は Skill の `SKILL.md` または他のファイルを読み、`SKILL.md` の場合はその Skill の他のファイルも一覧表示します。MCP ツールを使える Agent なら、ツールを中継する gateway 経由でも、この方法で Skill を読めます。Skills extension を宣言したクライアントは Skill をネイティブに読み込み、この 2 つのツールは提供されないため、各 Skill が二重に表示されることはありません。Claude Code（v2.1.332）は Skill 一覧を要求するときにだけ extension を宣言するため、Skill はネイティブに読み込まれますが、2 つのツールも提供されます。両方のツールには `readOnlyHint` が付いているため、データを変更するツールの前に確認するクライアントや gateway も、確認なしで呼び出します。ツール経由で読んだ内容は Agent にとって通常のテキストであり、Agent 自身の Skill 承認は適用されません。

- **選択。** `--target` を指定しない場合、有効なすべての Skill が提供されます。`--target NAME`
  は、sync mode にかかわらず、その target の `include`/`exclude` フィルターと frontmatter の `targets` を適用します。Skill は常に source から取得されます。Skill がオフになっている target を指定するとエラーになります。
- **スキップされる Skill。** 次の場合、Skill は stderr に警告を出してスキップされます。`SKILL.md`
  がリンクである、または frontmatter で始まっていない場合。`name` が Agent Skills の命名規則に違反している、
  またはディレクトリ名と異なる場合（`install --name` の後など。上記の追跡対象リポジトリのルートは例外です）。説明がない、または 1,024 文字を超える場合、
  あるいは `compatibility` が空または 500 文字を超える場合。ファイルが 512 個を超える、または 16 MiB を超える場合。
  提供されないネストした Skill を含む場合。
  `skillshare mcp serve --check` は、同じ選択フラグでそれらの Skill と理由を一覧表示し、提供せずに終了します。
- **変更。** source は最大 5 秒ごとに読み直されるため、`install`、
  `update`、`enable`、`disable` は再起動なしで反映されます。結果には
  `ttlMs: 5000` が付きます。
- **スコープ。** サーバーをどこで起動しても、デフォルトは global です。`-p` は現在のディレクトリの project を提供します。
- **トランスポート。** デフォルトは stdio で、コマンドを起動する gateway または Agent 向けです。
  `--http ADDR` は Streamable HTTP で提供します。ループバック以外のアドレスでは
  `SKILLSHARE_MCP_TOKEN` と、`--tls-cert` および `--tls-key` による HTTPS が必要です。デフォルトではトークンが平文でネットワークを流れることはありません。トークンが設定されている場合、すべてのリクエストは
  `Authorization: Bearer <token>` を送る必要があります。代わりに TLS プロキシを使う場合は、`127.0.0.1:8765` のようなループバックアドレスにバインドし、プロキシで TLS を終端してください。トークンがない場合、そのサーバーは `Host` がループバックアドレスのリクエストにしか応答しないため、トークンを設定するか、プロキシにそのような `Host` を送らせてください。
  信頼できるプライベートネットワークでのみ `--http-allow-insecure` を指定すると、平文 HTTP を明示的に許可できます。起動時に警告が表示され、ループバック以外ではトークンが引き続き必須です。デフォルトでは拒否され、ループバックと HTTPS の動作は変わりません。
- **安全性。** 読み取れるのは Skill のマニフェストにあるファイルだけで、読み取りは Skill ディレクトリ内に限られます。リンクと `.git` は一覧にも表示されず、提供もされません。何も実行されず、編集をオンにしない限り何も書き込まれません。`--http` では、MCP エンドポイントへのクロスオリジンのブラウザーリクエストは拒否されます。Executor インデックスは読み取りにのみ応答し、別オリジンのページはその応答を見られません。

信頼できるプライベート Docker ネットワーク上の別々のコンテナでサーバーと MCP ゲートウェイを実行し、その間に TLS 終端がない場合:

```bash
# サーバーの環境変数とゲートウェイの Bearer 設定に SKILLSHARE_MCP_TOKEN を設定します。
skillshare mcp serve --http 0.0.0.0:8765 --http-allow-insecure
```

トークンは平文で送信されます。信頼できるネットワークでのみ使用してください。公開ネットワークや信頼できないネットワークでは TLS を使用してください。デフォルトではループバック以外の平文 HTTP は引き続き拒否されます。このオプトインはループバックと HTTPS の動作を変更しません。

Agent を接続するには、他のサーバーと同様にサーバーを追加して同期します。Agent を実行するマシンで:

```bash
skillshare mcp add skillshare --target codex --sync -- skillshare mcp serve --target codex
```

ダッシュボードでは、**Add MCP** → **Skillshare** が、選択した Skill から同じコマンド（project mode では `-p` 付き）を組み立てます。Agent にチェックを入れ、保存して同期してください。そのサーバーを編集すると同じタブが開きます。

別のマシン上の Agent には、Skill があるマシンで証明書付きの `mcp serve --http` を実行し、リモートサーバーでそれを指定します。トークンは環境変数に保持してください。

```yaml
mcp:
  servers:
    skillshare:
      url: https://skills-host:8765/
      bearerToken: { fromEnv: SKILLSHARE_MCP_TOKEN }
      targets: [codex]
```

Skill をネイティブに読み込むには Skills extension が必要です。Claude Code は v2.1.331 からパブリックベータで対応しており、対話セッションが対象で `claude -p` は対象外です。`/login` でサインインした Pro、Max、Ultra プランでは有効、Team と Enterprise では組織が有効にするまで無効で、API キーと Console ログインには順次展開中です。Claude Code の[要件](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers)を参照してください。2026 年 11 月に Claude Code v2.1.332 で確認したところ、stdio の `mcp serve` の Skill は `/skills` に `<server>:<skill>`（例: `skillshare:pdf`）として表示され、そのコマンドから実行でき、他のファイルは `resources/read` で読み取られます。

2026 年 10 月時点で、その他の一般的なコーディング Agent はまだ対応していないため、ツールを使います。Codex、Cursor、VS Code、Goose、Pi は未対応です。Claude Code 以外で対応しているのは mcpc、fast-agent、MCP Inspector など一部のクライアントだけで、その一部は部分的な対応です。SEP のプロトタイプホスト一覧（Codex のフォークなど）は、リリース済みの Agent が対応していることを意味しません。
[extension support matrix](https://modelcontextprotocol.io/extensions/client-matrix) に現在のクライアントが一覧されています。

サーバー自体を確認するには、MCP Inspector 2.6.0 以降ですべての Skill を読み、frontmatter を比較し、各ファイルのダイジェストを検証できます。

```bash
npx @modelcontextprotocol/inspector --cli skillshare mcp serve --method skills/list --verify
```

### MCP で Skill を編集する {#edit-skills-over-mcp}

`mcp serve` 経由で Skill を読む Agent は、config に列挙した Skill の既存ファイルを変更することもできます。

```yaml
mcp:
  serve:
    edit:
      skills: [pdf, frontend__*]   # flat names, matched like a target's include
      preview_ttl: 30m          # how long a preview can be applied; default 30m
```

サーバーは、Skill をネイティブに読み込むクライアントにも、さらに 2 つのツールを提供します。

1. `preview_skill_edit` は、ファイルの URI、そのリビジョン、新しい内容の全体を受け取ります。編集をオンにすると、`read_skill` はファイルの末尾に `Revision: sha256:...` を付けます。これは `skills/list` のそのファイルの `digest` と同じ値で、この行は内容には含まれません。プレビューは何も書き込まず、完全な diff、audit の検出結果、プレビュー ID を返します。
2. `apply_skill_edit` はそのプレビュー ID だけを受け取り、プレビューしたとおりの内容を、保存される状態で Skill をもう一度検証・audit したうえで保存します。`destructiveHint` が付いているため、そのようなツールの前に確認するクライアントはユーザーに確認します。

次の場合、編集は拒否され、何も書き込まれません。

- **`not_writable`**: Skill が一覧にない、追跡対象のリポジトリ内にある、または upstream からインストールされた場合。`update` がそれらの変更を上書きしてしまうためです。
- **`conflict`**: 読み取りまたはプレビューの後にファイルが変更された場合。もう一度読み取ってください。
- **`invalid`**: 新しい内容では Skill が検証に失敗する、またはファイルが UTF-8 テキストではない場合。
- **`audit_blocked`**: 新しい内容では Skill に `install` と同じブロックしきい値以上の検出結果がある、または audit を実行できなかった場合。`install` と同様に、`install --force` で受け入れた検出結果はブロックしません。各検出結果は新規か既存かが示され、行番号ではなくルールと一致した行で照合されるため、編集で何が増えるかが分かります。
- **`expired`**: プレビューが `preview_ttl` より古い、すでに適用済み、またはサーバーが再起動した場合。

変更できるのは既存のファイルだけです。編集でファイルを作成、削除、名前変更することはできません。書き込みはアトミックで、ファイルのモードを保持し、source への他の書き込みと同じリンクチェックを通ります。保存のたびに、ファイルとその古いリビジョン・新しいリビジョンが、操作ログに `mcp serve` として記録され、各 audit は audit ログ（`skillshare log --audit`）に記録されます。古い内容は[ファイル履歴](/docs/reference/commands/backup#file-history)に残り、`skillshare backup files restore` で戻せます。ソースにレガシーの `registry.yaml` が残っている間は、どの Skill も編集できません。他のコマンドを実行すると移行されます。ターゲットは次の `sync` で変更を受け取ります。`skillshare mcp serve --check` は、提供している Skill のうち編集可能な数を報告します。

### Skill を Executor に読み込む {#executor}

`--http` を付けると、サーバーは [Executor](https://github.com/UsefulSoftwareCo/executor) のアプリが
`wellKnownSkills` で読み込むインデックスでも Skill を公開します。インデックスは
`/.well-known/agent-skills/index.json`、各ファイルは `/.well-known/agent-skills/<name>/<path>` にあります。
`apply_skill_edit` で保存した編集は、commit も push も不要で、Executor の次回チェック時に反映されます。
形式は Executor のローダーが読むもの（`{skills: [{name, version, files}]}`）で、agent-skills discovery
ドラフトのバージョン 0.2 ではありません。

```ts
const skillshare = defineProvider({
  name: "Skillshare",
  hosts: ["skills-host:8765"],
  auth: { token: secrets({ label: "Token", fields: object({ token: string() }) }) },
});

export default defineApp({ app: { accounts: { skillshare } } }, async (ctx) => ({
  dynamicSkills: dynamicSkills({
    list: () =>
      wellKnownSkills({
        url: "https://skills-host:8765/",
        cache: ctx.cache.forAccount(ctx.app.accounts.skillshare),
        signal: ctx.signal,
        fetch: (input, init) => {
          const headers = new Headers(init?.headers);
          headers.set("Authorization", `Bearer ${ctx.app.accounts.skillshare.fields.token}`);
          return ctx.fetch(input, { ...init, headers });
        },
      }),
  }),
}));
```

- **除外される Skill。** Executor が 1 つでも拒否する Skill があると、読み込み全体が失敗します。そのため、
  `metadata` の値、`license`、`allowed-tools` がテキストでない Skill、2 MB を超えるファイル、UTF-8 テキストでないファイル（画像など）、Executor がデコードできないファイル名（`%` や `\` を含むものなど）を持つ Skill、
  提供中の他の Skill と名前が重複する Skill（該当するものはすべて）は、インデックスから除外されます。
- **上限。** Executor が 1 つのインデックスから読み込めるのは、最大 1,000 ファイル、20 MB までで、読み取る `index.json` は最大 2 MB です。超えると、インデックスはエラーを返します。
  `--target` で提供する Skill を減らし、インデックスごとに 1 つのサーバーを使ってください。
- **バージョン。** 各エントリの `version` はファイルのパスとダイジェストのダイジェストなので、Executor は変更があった後にだけ再読み込みします。
  変更がない間、インデックスはバイト単位で同一です。
- **Token。** 同じ bearer token がインデックスと MCP ツールの両方を保護します。編集がオンのときは編集ツールも含まれます。
  Executor に読み取り専用のアクセスを与えるには、`mcp.serve.edit` を設定しない別の `mcp serve` を実行してください。
  `cache: ctx.cache.forAccount(...)` は、あるアカウントの Skill が別のアカウントのキャッシュに入らないようにします。
- **サーバーへの到達。** デフォルトでは、Executor Cloud とセルフホストの Executor はプライベートアドレスとループバックアドレスを拒否するため、
  Cloud にはパブリックアドレスが必要です。セルフホストの運用者は `EXECUTOR_APPS_ALLOW_PRIVATE_FETCH=true` で許可できますが、
  Executor のホストからサーバーへの経路と、その証明書への信頼も必要です。Executor はリダイレクトを拒否するため、
  手前のプロキシは末尾スラッシュを付けるなどのリダイレクトをしてはいけません。

`skillshare mcp serve --check` は、インデックスから除外される Skill と、提供する Skill・ファイル・バイトの数を一覧表示します。`--http` は、起動時にインデックスの URL を表示し、同じ Skill についての警告を stderr に出力します。


## 安全性と制限事項

- JSONC のコメントと無関係な設定は保持されます。変更された所有エントリは
  ひとまとまりとして置き換えられるため、それらのエントリ内のコメントは変わる可能性があります。比較・置換の対象となるのは
  Skillshare が書き込むフィールドのみで、タイムアウトなどの Agent 固有のフィールドは保持されます。[`options`](#agent-options) で設定したフィールドは、sync が書き込み、削除します。
  `"type": "stdio"`、空の `env`、ヘッダー名の大文字小文字などの Agent が補完するデフォルト値は
  変更とはみなされません。管理下のサーバーを `enabled: false` や `disabled: true` でオフにすることは
  競合として報告されます。
  Pi と OMP は例外です。接続エントリの `enabled` だけの変更は所有権の競合になりません。同期時には source の `piOptions.enabled` が優先されます。
- Claude Code が `~/.claude.json` で行うように、Agent が同じファイル内の無関係な設定を書き換えている間も、プレビューは有効なままです。その
  ファイルの MCP エントリへの変更のみが新しいプレビューを必要とします。
- Codex と Grok の編集は、通常の `[mcp_servers.NAME]` テーブルとそのサブテーブルに対応しています。
  更新されたエントリはその場に留まり、CRLF の改行も保持されます。
  インライン/ドット記法の MCP 定義はテーブルに変換してから書き込む必要があり、
  変換されていない場合はファイルを変更せずに拒否されます。
- ネイティブファイルの symlink、不正な形式のファイル、重複した JSON プロパティは
  書き込みをブロックします。Symlink された Skillshare の `config.yaml` は、そのターゲットへ書き込まれます。ただし、プロジェクトでは、実際の場所がプロジェクト外になるプロジェクト設定や `sources.mcp` ファイルへの書き込みを拒否します。ファイルパーミッションは保持されます。新規のネイティブ
  ファイル、所有権の記録、バックアップにはプライベートなパーミッションが使われます。
- すでに source と一致しているエントリは、例えばチームメンバーの変更を pull した後などに、
  書き込みなしで unchanged として報告されます。この config がそれ以前にそのエントリを管理していなかった場合、
  例えばある Agent からインポートした後でその Agent にチェックを入れた場合などでは、プランに `adopt` が表示されます。
  sync はファイルを変更せずにそのエントリを管理対象として記録し、以後サーバーを削除するか
  その Agent のチェックを外すとエントリも削除されます。Agent 自身でオフにしたサーバーは
  引き続きユーザーのものです。別の
  管理外エントリには、インポートまたは明示的なエントリ単位の replace が必要です。別の
  Skillshare config の所有権は、その config ファイルがまだ存在する限り上書きできません。そのファイルがなくなっている場合、それは決して
  そのエントリを解放しないため、競合はそのエントリが取り残されていることを伝え、該当するファイルの名前を示します。そして
  ターミナルでも、ダッシュボードのその競合からでも、明示的なインポートまたは replace によってそれを引き継げます。
  マウントされていないドライブ上のファイルなど、読み取れないだけのファイルは、所有者がまだ存在しているものとみなされます。
- ダッシュボードの MCP 設定は、ブラウザがダッシュボードを `localhost`、IP アドレス、または trusted origin で開いている場合にのみ機能します。それ以外のドメイン名は 403 になります。
  なぜなら DNS rebinding 攻撃は常にドメイン名を使うからです。[リバースプロキシ](/docs/reference/commands/ui#reverse-proxy) を参照してください。
- 認証情報は環境変数参照を使用します。secret ストア、OAuth セッション同期、
  継続的なヘルスモニタリング、package のインストール、gateway、レジストリ、plugin の同期はありません。
  設定済みのサーバーを起動したり呼び出したりするコマンドは `mcp check --live` だけです。
  `mcp serve` は Skillshare 自身の Skill サーバーを実行します。`mcp.serve.edit` を設定しない限り読み取り専用です。
- VS Code Insiders、カスタムプロファイル、リモート workspace、レガシー SSE は、このバージョンでは
  対応していません。
- VS Code は現在、`headers` 内で `${env:VARIABLE}` を置換しません
  （[microsoft/vscode#336232](https://github.com/microsoft/vscode/issues/336232)）。
  そのため、VS Code に同期されたヘッダーと `bearerToken` の参照は、それが修正されるまで解決されないままサーバーに届きます。
- ローカルの操作記録は Skillshare の state ディレクトリの `mcp/` 配下にあります。
  `state.json`、書き込み中の `pending.json`、`tool-pins.json`（`mcp check --live` の
  [ツール定義の固定](#pin-tool-definitions)）、`tool-costs.json`（その
  [ツールのトークン数](#count-tool-tokens)）、そして `backups/`（Agent ファイルごとに最新 20 件）です。この
  ディレクトリをポータブルなマニフェストとして共有しないでください。


## ツールポリシー {#tool-policy}

`tools` は、サーバーのどのツールをモデルに渡すかを指定します。サーバーに一度書くだけで、
Skillshare が sync 時に各 Agent 独自のフィールドへ変換します。

```yaml
mcp:
  servers:
    github:
      command: github-mcp
      targets: [pi, codex, copilot, opencode]
      tools:
        allow: [get_*, search_code, list_issues]
        deny: [get_secret]
```

```bash
skillshare mcp add github --target pi --target codex --tools-allow 'get_*,search_code' --tools-deny get_secret -- github-mcp
skillshare mcp edit github --tools-allow ''          # clear the allow list
skillshare mcp import github --from claude --target pi --tools-deny get_secret
```

| フィールド | 意味 |
|---|---|
| `allow` | 設定すると、一致するツールだけが残る |
| `deny` | 一致するツールを除外する。`allow` に一致していても除外される |

`allow` と `deny` のエントリはツール名で、`*` は任意の文字に一致します。その他のワイルドカード
（`? [ ] { }`）、スペース、カンマは拒否され、同じ名前を 2 回書いた場合も拒否されます。
`allow` で残したツールを `deny` がすべて除外する場合はエラーです。`disabled` エントリには `tools` を
設定できません。2 つのフラグは `mcp add`、`mcp edit`、`mcp import` で使えます。リストはカンマ区切りで、
空の値を渡すとその部分がクリアされます。Pi がツールをどう提供するかはポリシーに含まれません。それは
Pi の `exposure` で、[`piOptions`](#pi-options) で設定します。exposure が既定値と異なる場合は、
ダッシュボードの MCP 一覧で名前の下に表示されます。たとえば `direct` は **Pi は最初からツールを読み込みます** と表示されます。サーバーが Pi で無効な場合や、`hidden` でも許可されたツールが残る場合、この行は表示されません。

### 各 Agent が受け取る内容 {#tool-policy-agents}

すべての Agent がポリシーのすべての部分を保持できるわけではありません。Skillshare は Agent の
ドキュメント化された形式が対応する部分だけを書き込み、残りを明示します。黙って部分を落とすことはありません。

| Agent | 書き込まれる内容 | 適用されない部分 |
|---|---|---|
| [Pi](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) | `toolExposure` には拒否したツールを `hidden` で、続いて許可したツールを、`allow` が設定されていれば最後に `"*": "hidden"` を書く | なし |
| [Codex](https://developers.openai.com/codex/config-reference) | `enabled_tools` と `disabled_tools`（完全一致の名前のみ）。Codex は `enabled_tools` の後に `disabled_tools` を適用する | `allow` 内の `*` パターン、完全一致の `allow` リストに畳み込めない `deny` 内の `*` パターン |
| [Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-mcp-servers) | `tools`: 許可した完全一致の名前から拒否した名前を除いたもの。それがなければ `["*"]` | `allow` 内の `*` パターン、`allow` が完全一致の名前を列挙していない場合の `deny`（Copilot には拒否リストがないため） |
| [OpenCode](https://opencode.ai/docs/permissions/)、[Kilo Code](https://kilo.ai/docs/code-with-ai/platforms/cli#permissions) | なし | すべて。どちらもツールを絞り込めるのは `<server>_<tool>` をキーとするトップレベルの `permission` マップだけで、これはサーバーのエントリの外にある |
| [OpenClaw](https://docs.openclaw.ai/tools/mcp) | `toolFilter`: `allow` から `include`（`*` の場合を除く）、`deny` から `exclude`。`*` パターンは同じ | なし |
| その他すべての Agent | なし | すべて |

Pi では完全一致のツール名がどのパターンよりも優先されるため、拒否したパターンに一致する許可済みの
完全一致名は `toolExposure` から除外されます。許可したツールにはサーバーの `piOptions.exposure` が、それが
未設定または `hidden` の場合は Pi の既定の `codemode` が設定されます。そのため `allow` と併せた
`hidden` は、許可したツールだけが見えることを意味します。

適用されない部分は 3 か所に表示されます。

- sync のプランに、Agent ごとに該当サーバーを列挙した warning 行として:

  ```text
  ! tool policy not applied for opencode: allow, deny (github)
  ```

  `--json` では、同じテキストがプランの `notices` に入ります。
- [`mcp check`](#check-servers-before-an-agent-starts-them) で、Agent ごとの `tools` warning として。
- ダッシュボードで、サーバーダイアログのツールセクションと **各 Agent に書き込まれる設定を表示** に。
  ダッシュボードは、これらについても下記の廃止された Pi 設定についても、ページ全体の通知は表示しません。

Codex の `enabled_tools` と `disabled_tools` は管理対象のフィールドです。ポリシーをクリアすると削除され、
Skillshare が所有するエントリでこれらを手で編集すると競合として表示されます。インポートでは Codex の
`enabled_tools`/`disabled_tools` と Copilot の `tools` を `tools` に読み戻します。Pi の
`toolExposure` が `tools` になるのは、サーバーの `exposure` と併せてそのポリシーを書き込んだときにまったく同じ
`toolExposure` になる場合だけです。そうでなければ warning 付きで `piOptions` に残ります。`exposure` は常に
`piOptions` に残ります。

### ダッシュボードのツール {#tool-policy-dashboard}

サーバーダイアログには **ツール** セクションがあります（`disabled` エントリを除くすべての
サーバー）。このセクションは常に表示されます。見出しの横の情報アイコンがセクションを説明し、
概要には `すべてのツール`、ポリシーの内容（`1 個のみ許可、2 個を除外` など）、またはツールを読み込んだ後の
`9 / 14 選択` が表示されます。

- 見出しの下の枠にツール一覧が入ります。読み込む前は **ツールを読み込む** があり、保存済みかどうかに
  関係なくダイアログの現在の設定でサーバーを一度起動します（[`mcp check --live`](#probe-servers-live) と
  同じプローブ）。クリックしたときだけ実行され、何も保存しないので、新しいサーバーでも使えます。失敗したときは
  理由をわかりやすく表示し、元のエラーは横の情報アイコンのツールチップにあり、ボタンは **再試行** に変わります。
  その後コマンド、URL、関連する設定を変えると、読み込んだ一覧は消えます。
- 読み込むと各ツールにチェックボックスが付き、チェックしたツールだけがモデルに渡ります。チェックを外すと
  そのツールの完全な名前が `deny` に追加されます。チェックし直すとその名前が `deny` から外れ、空でない
  `allow` がまだ除外している場合は `allow` に名前が追加されます。`deny` のパターンで除外されたツールは
  チェックできず、ツールチップがそのルールを示します。検索ボックスで一覧を絞り込め、**すべて選択** と
  **すべて解除** は表示中の行だけに作用し、更新ボタンで一覧を読み込み直します。
- 枠の下部にある **除外ルール** の行には、`*` パターンやサーバーが一覧に出さない名前を入力します。入力して
  Enter を押します。`allow` に項目があるときは、その上に同じ使い方の **許可のみ** の行があります。ツールを
  読み込む前は、保存済みの項目がすべてここに表示されます。不正な名前や、許可したツールをすべて除外する
  拒否リストはダイアログに表示され、**保存** をブロックします。
- その下には、選択中の各 Agent が実際に何を受け取るかが表示されます。この一覧どおりに提供する Agent、
  一部だけ適用する Agent の動作（たとえば Copilot CLI は拒否リストがないため、チェックを外したツールも提供します）、
  そして絞り込みに対応していない Agent です。

サーバーの行にはポリシーを言葉で示すタグ（`ツール: 2 個のツールを除外` など）が表示され、**各 Agent に書き込まれる設定を表示** は、適用されない部分に
ついて Agent ごとに警告します。

## Oh My Pi (OMP) {#omp}

`omp` は Pi とは別のクライアントです。Skillshare は OMP ネイティブの `mcpServers`
マップを、明示的な `type: stdio` または `type: http` と `${VARIABLE}` の環境変数参照で書き込みます。
OMP の代わりに `.pi/`、Claude、Codex の設定に書き込むことはありません。
サーバー名は 100 文字以内でなければなりません。

```bash
skillshare mcp add docs --url https://example.com/mcp --target omp -g --sync --no-tui
skillshare mcp import docs --from omp --target omp -g --replace --dry-run --json
```

sync は `$schema`、`disabledServers`、`enabledServers`、無関係なサーバーを保持します。
既存の接続を更新する際は、`enabled`、`timeout`、`instructions`、
`requestIdFormat`、`cwd`、`auth`、`oauth` などのネイティブなサーバー別フィールドも保持します。
これらのフィールドは `piOptions` ではなく、Pi 専用の設定が OMP に送られることはありません。インポートは
ポータブルなモデルで表現できないネイティブフィールドを `options.omp` に入れ、`options` に保持できないフィールドについては警告します。ポータブルなモデルは stdio と Streamable HTTP に対応し、
OMP のレガシー SSE トランスポートには対応しません。非対応のインポートは変換されずに拒否されます。

`disabledServers` は `enabledServers` やエントリの `enabled` の値より優先されます。
sync はサーバーを有効にするためにユーザーの拒否リストのエントリを削除しません。インポートは
`disabledServers` または `enabled: false` で隠されたサーバーを拒否します。ただし後者が
`enabledServers` で強制的に有効化されている場合は除きます。OMP のスキーマまたは有効化/無効化リストを持つ JSON は、
インポーターに貼り付けると OMP として認識されます。

OMP は `!` で始まる env/header の値をシェルコマンドとして実行できます。Skillshare は
そのようなリテラルのエクスポートや、そうした認証情報のインポートを拒否し、それらを実行することはありません。
source では `{fromEnv: VARIABLE}`、ネイティブ JSON では `${VARIABLE}` を使ってください。
`"TOKEN": "TOKEN"` のような同名の素の env 参照は `fromEnv` としてインポートされます。
ポータブルな参照にはリテラルのフォールバックがないため、接続前に変数を設定してください。その他のクライアント固有の補間は、インポート前に変換が必要です。

global MCP は `PI_CODING_AGENT_DIR` に従い、project MCP は `.omp/mcp.json` のままです。
Pi も同じ環境変数を使うため、両方を同じファイルに同期することは拒否されます。別々のディレクトリか明示的なアカウント target を使ってください。名前付きプロファイル
と `PI_CONFIG_DIR` による自動パス選択は管理されません。そのプロファイルには `agent: omp` と `config_dir: ~/.omp/profiles/work/agent` を持つ target を宣言してください。
アカウント target は global のみで、project の定義では `omp` を使います。

編集または同期の後、OMP で `/mcp reload` を実行し、続いて `/mcp list` でソースと接続状態を確認してください。承認と OAuth ログインは引き続き OMP の責任です。

## Pi {#pi}

Pi ≥ 0.99.0 は [MCP を内蔵](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md)しており、
Skillshare が Pi に MCP サーバーを書き込む方法はこれだけです。サードパーティの `pi-mcp-adapter` と
`pi-mcp-extension` は、sync の送信先としてはサポートされなくなりました。

| スコープ | ファイル |
|---|---|
| Global | `~/.pi/agent/mcp.json`（`PI_CODING_AGENT_DIR` に従う） |
| Project | `.pi/mcp.json` |

個人用や認証情報を持つサーバーは `~/.pi/agent/mcp.json` に配置してください。`.pi/mcp.json` は信頼済みプロジェクトが必要とするサーバーだけに使用します。同名の project entry は global entry 全体を置き換えます。Skillshare はプレビューとバックアップ付きでファイルを編集します。信頼の承認、サーバー起動、拡張のインストール、OAuth 認可は行いません。

```bash
skillshare mcp add docs --url https://example.com/mcp --target pi --tools-deny 'delete_*' --pi-options '{"exposure":"deferred","timeout":120}' --no-tui
skillshare sync mcp --dry-run
skillshare sync mcp
```

```yaml
mcp:
  servers:
    docs:
      url: https://example.com/mcp
      targets: [pi]
      tools:
        deny: [delete_*]
      piOptions:
        exposure: deferred
        timeout: 120
```

ネイティブ出力は `command`/`args` または `url` を使い、環境変数は `${NAME}` 参照になります。
sync 後は `/reload` を実行するか新しい Pi セッションを開始し、`/mcp` で接続を確認して OAuth を認可します。
Pi だけの簡単な設定なら、`pi mcp add` でグローバルファイルを編集できます。`-l` を付けると project ファイルに
書き込みます。`pi mcp list` はすべての有効なサーバーを起動して接続を確認し、`pi mcp login NAME` は
ユーザーの承認が必要です。

Pi のサーバー名には英数字、`_`、`-` のみを使えます。`-` と `_` だけが異なる名前は Pi では同じサーバーとして扱われるため、sync は 2 つ目を拒否します。Pi では project のエントリが同名の global
エントリを丸ごと置き換えます。1 つの project で global サーバーをオフにするには、
[1 つの project だけで global サーバーをオフにする](#turn-off-a-global-server-in-one-project)を参照してください。

Pi 1.0.1 以降、Pi の `/mcp` は `enabled`、`exposure`、`toolExposure` だけを持つ project エントリを追加でき、同名の global サーバーを上書きします。これはサーバーではないため、インポートでは読み飛ばされます。`disabled` エントリも同じ上書きを書き込むため、ちょうど `{"enabled": false}` である上書きは競合になりません。sync がスイッチを書き込んだ後に Pi で追加した `exposure` などの Pi 設定は、sync が管理する他の Pi エントリと同様に保持されます。Pi でサーバーを再びオンにすると競合になります。project が同名のサーバーを定義している場合、または sync が書き込んでいない上書きが `disabled` エントリや [exposure の override](#override-a-global-server) と異なる場合、そのエントリを置き換えるか Pi で上書きを削除するまで、sync は競合を報告します。

Pi 1.0.4 の `--no-mcp` はその実行中の MCP を無効にします。`--tools` は項目が `mcp__` で始まる場合のみ MCP ツールを絞り込みます。同期後にサーバーが使えない場合は、これらの起動引数を確認してください。

### その他の Pi 設定 {#pi-options}

`piOptions` は、Pi の内蔵 MCP のその他のサーバー別フィールドを保持します。受け取るのは Pi だけです。

- `oauth.clientRegistration` は `auto`（Pi 1.5.0 以降の既定値）、`dcr`（1.5.0 より前の既定値）、または `cimd`（Pi 1.0.1 以降）を受け付けます。`cimd` では `clientId` と `clientName` を指定できません。`callbackUrl` は HTTP、ホストは `localhost` または `127.0.0.1`、パスは `/callback` が必要です。認可サーバーは公開クライアントの CIMD に対応している必要があります。
- `exposure` は `codemode`（Pi の既定）、`codemode-deferred`（`codemode` の旧名）、`deferred`、`direct`、`hidden` を
  受け付けます。`toolExposure` はツール名またはワイルドカードパターンをこれらの値のいずれかに対応付けます。
  完全一致の名前が優先され、次に最初に一致したパターンが採用されます。Skillshare はインポートと
  JSON／YAML 変換を通じてパターンの順序を保持します。`exposure` は、[`tools`](#tool-policy) の許可リストが
  残したツールの提供方法も決めます。`toolExposure` より `tools` を使うほうがよいでしょう。他の Agent にも
  届くためです。1 つのサーバーで `tools` と `toolExposure` を両方設定することはできません。
- `description`（Pi 0.99.2 以降）は、サーバーが何を提供するかを 1 文で表します。Pi はこれを付けてシステム
  プロンプトにサーバーを載せ、ツール検索ではこれでサーバーのツールを順位付けします。
- `timeout`（正の秒数）、`cwd`、`description`、`enabled`、`oauth`、`auth` は検証されます。未知の
  フィールドはそのまま渡されます。
- `auth: {provider: NAME}` は、そのプロバイダーの `/login` トークンを bearer トークンとして送ります。https の
  `url`（localhost なら http も可）が必要で、Pi は global ファイルからしか読まないため global モードでのみ使えます。
- `oauth.authServerMetadataUrl`（Pi 1.0 以降）は https（localhost なら http も可）が必要です。Pi は検出の代わりに
  このドキュメントを信頼するためです。Pi 1.0 は OAuth のサインインを server 名と URL ごとに保存するので、
  server の名前や `url` を変えた後は Pi で再度サインインしてください。
- 接続フィールドはメインフォームに入力します。`directTools`、`includeTools`、`excludeTools` など
  `pi-mcp-adapter` の設定は、Pi の内蔵 MCP が読まないため拒否されます。代わりに `tools` を使ってください。
- トップレベルの `settings` と `autoEnableCodemode` はサーバーのオプションではありません。Pi で直接
  編集してください。sync はそれらを保持します。
- 認証情報は環境変数参照に置いてください。ポータブルな env/headers 内の `!command` リテラルは拒否され、
  `piOptions` 内のコマンド値も、`oauth.clientId` のような秘密でないフィールドを含めてすべて拒否されます。`description` は例外です。Pi はこれをプレーンテキストとして読むため、`!` で始めてもかまいません。

JSON をクリアしたりフィールドを削除したりすると、Skillshare が書き込み、その後変更されていないフィールドは
次の sync で Pi のファイルから削除されます。Pi で自分で追加したフィールドは残ります。Skillshare が
書き込んだ後に Pi で変更されたフィールドは、インポートするまで sync をブロックします。

```bash
skillshare mcp edit docs --pi-options '{"timeout":60}' --no-tui
skillshare mcp edit docs --pi-options '{}' --no-tui
```

ダッシュボードでは、サーバーダイアログの Pi セクションに **説明**、**Pi がこの MCP のツールを使う方法**、**その他の Pi 設定** があります。
**その他の Pi 設定** が上のフィールドの設定だけを含む間は、**例を挿入** で編集用の例のフィールドを追加できます。**Pi の設定** と **Pi がこの MCP のツールを使う方法** の横にある情報アイコンがそれぞれを説明し、**Pi の設定** の横の
リンクから Pi の MCP ドキュメントを開けます。ダイアログは保存前に **その他の Pi 設定** 内の
`pi-mcp-adapter` のフィールドを指摘します。ツールセクションに設定がある間も **Pi がこの MCP のツールを使う方法** は
編集できます。そのとき拒否されるのは **その他の Pi 設定** 内の `toolExposure` だけで、`tools` が書き込むため
です。このフィールドの各選択肢には動作の説明があり、行末に対応する `exposure` の値が表示されます。

### 0.22 からの Pi のアップグレード {#pi-migration}

アップグレード後の最初の sync の前に、Pi で次の 2 点を確認してください。

- **Pi 0.99.0 以降であること。** Skillshare は Pi のサーバーを `mcp.json` にだけ書き込み、
  Pi は 0.99.0 で追加された内蔵 MCP でこれを読みます。古い Pi はこのファイルを読まないため、
  Pi を更新するまでこれらのサーバーは読み込まれません。Skillshare は Pi のバージョンを確認しません。
- **`pi-mcp-adapter` または `pi-mcp-extension` がまだ入っていれば Pi から削除すること。** Pi の
  [MCP ドキュメント](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md)
  によると、`/mcp` を登録する extension がインストールされていると内蔵 MCP が置き換えられます。
  `pi-mcp-extension` は自身でも `mcp.json` を読みます。`pi-mcp-adapter` は 3.0.0 以降これを読まない
  ため、Skillshare が移したサーバーは adapter 経由では読み込まれません。

sync がサーバーをこれらの extension から移すとき、`sync mcp --dry-run`、`sync mcp`、`--json` は
一度だけ次のように表示します。

```text
! Pi's built-in MCP needs Pi 0.99.0 or later; on older Pi these servers stop loading until Pi is updated. If pi-mcp-adapter or pi-mcp-extension is still installed in Pi, remove it, because it can take the place of Pi's built-in MCP
```

この表示が出るのは、sync が Skillshare の書いた `mcp-adapter.json` のエントリを削除するとき、
`pi-mcp-extension` 向けに書いたエントリを書き換えるとき、またはこれらの extension だけが読む設定
（`piExtension: pi-mcp-adapter` または `pi-mcp-extension`、`directTools`、下記の `piOptions`
フィールド）が見つかったときです。その sync の後は表示されません。

0.23.0 では、Pi のモード選択（`piExtension`: `builtin`、`pi-mcp-adapter`、`pi-mcp-extension`）、
`piOptionsPrune` スイッチ、`directTools` が削除されました。古い config も引き続き読み込めます。
`sync mcp --dry-run` と `sync mcp` は、見つかった廃止設定の種類ごとに、該当サーバーを列挙した warning を
表示します。例:

```text
! Pi now uses its built-in MCP; the next sync updates the config: context7, local (shop)
```

`mcp.projects` 配下の project にだけあるサーバーは、括弧内に project フォルダーが表示されます。

次の sync で行われること:

| 0.23.0 より前 | sync 後 |
|---|---|
| `piExtension: builtin` | キーが削除される。それ以外は変わらない |
| `piExtension: pi-mcp-extension` | キーが削除される。エントリはもともと `mcp.json` にあったため、そこで内蔵形式に書き直される |
| `piExtension: pi-mcp-adapter` | キーが削除される。サーバーは `mcp.json` に書き込まれ、Skillshare が `mcp-adapter.json` に書き込んだエントリは削除される。自分で `mcp-adapter.json` に追加したエントリはそのまま残る |
| `piOptionsPrune` | キーが削除される。sync は常に、Skillshare が書き込み、変更されていないクリア済みフィールドを削除する（[上記](#pi-options)） |
| サーバーの `directTools` | `true` → `piOptions.exposure: direct`、`"search"` → `deferred`、名前のリスト → それらのツールを `direct` にした `piOptions.toolExposure` |
| `mcp.directTools`、または `mcp.projects` 配下の project の `directTools` | 既定値が、Pi に届き自身の値を持たない各サーバーに上記のとおり書き込まれる。project の `false` はグローバルの値より優先される |
| `piOptions.includeTools` / `excludeTools` | `tools.allow` / `tools.deny`。一緒に設定した `directTools` は引き続き `piOptions.exposure` になる |
| `piOptions` 内のその他の `pi-mcp-adapter` フィールド: `approveTools`、文字列の `auth`（Pi 自身の `auth` オブジェクトは保持）、`bearerToken`、`bearerTokenEnv`、`bearerTokenStore`、`caFile`、`debug`、`exposeResources`、`idleTimeout`、`inheritEnv`、`lifecycle`、`protocolVersion`、`requestHeadersCommand`、`requestTimeoutMs`、`searchKeywords`、`socket`、`tasks`、`toolPrefix`、`trace` | Pi の内蔵 MCP が読まないため削除される |

サーバーがすでに設定している exposure を上書きしてしまう `directTools`、`includeTools`、`excludeTools`、
またはツール名のリストではないものは、それぞれ独自の warning とともに破棄されます。

これらの変更を適用する最初の sync は、廃止された設定を除いて Skillshare の config（`config.yaml`、
または `sources.mcp` が指すファイル）も保存します。書き込む前に、古いファイルを理由 `migrate` で
[ファイル履歴](/docs/reference/commands/backup#file-history)に保存し、ファイルごとに 1 行を表示します。

```text
→ Updated config.yaml for 0.23.0 (backup: <path of the saved version>)
```

これは `skillshare sync mcp`、`skillshare sync --all`（Agent のファイルが変わらない場合も）、ダッシュボードの
sync で行われます。`--dry-run` とプレビューは何も書き込みません。config の保存に失敗した場合、Agent の
ファイルはすでに書き込まれており、config は元のままです。エラーがそのことを伝え、次の sync で再試行されます。
保存に成功すると warning は表示されなくなります。

削除されたフラグは、現在はメッセージとともに失敗します。

| フラグ | 代わりに使うもの |
|---|---|
| `--pi-extension` | 削除してください。Pi は常に内蔵 MCP を使います |
| `--pi-options-prune` | 削除してください。sync は、Skillshare が以前に書き込んで変更されていないフィールドを常に削除します |
| `--direct-tools` | すべてのツールには `--pi-options '{"exposure":"direct"}'`、Pi で個別のツールには `--pi-options '{"toolExposure":{"TOOL":"direct"}}'` |

`skillshare mcp import --from pi` は、Pi の `mcp.json` の隣にある `pi-mcp-adapter` の `mcp-adapter.json` も
引き続き読み込むため、サーバーを移行できます。両方のファイルが同じサーバーを定義している場合は `mcp.json` が
優先されます。sync はサーバーを Pi の `mcp.json` に書き込みます。`mcp-adapter.json` では、
0.23.0 より前に自分が書き込んだエントリを削除するだけです。その `directTools`、`includeTools`、`excludeTools` は上記の
とおり変換され、その他の adapter 専用フィールドは warning 付きで除外されます。ダッシュボードでは、
**target からインポート** が 2 つの Pi ファイルを別々のインポート元として一覧表示します。
