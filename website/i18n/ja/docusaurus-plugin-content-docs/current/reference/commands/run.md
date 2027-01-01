---
sidebar_position: 3
description: skillshare run のリファレンスです。Target の Agent をその Target のアカウントで起動し、引数をそのまま渡します。起動できる Target の一覧も表示します。
---

# run

現在のフォルダで、Target の Agent をその Target のアカウントで起動します。

```bash
skillshare run claude-work            # claude-work アカウントで Claude Code を起動
skillshare run claude-work -p "hi"    # Target より後ろはすべて Claude Code に渡される
skillshare run codex                  # デフォルトのフォルダで Codex を起動
skillshare run                        # ここで起動できる Target を一覧表示
```

`run` は、ある Agent のアカウントを 2 つ以上使う人のためのコマンドです。すでに sync している[アカウントの Target](/docs/reference/targets/configuration#agent-config-dir) からフォルダを読み取るため、Agent ごとにどの変数が必要かを覚えたり、アカウントごとにシェルの alias を書いたりする必要はありません。Agent は `skillshare` プロセスと置き換わるので、ターミナル、Ctrl+C、終了コードは Agent 自身のものになります。

:::note Windows
Windows では、skillshare は Agent が終わるまで動き続け、Agent の終了コードで終了します。pnpm など npm 以外がバッチファイルとしてインストールした Agent には、引数が `cmd.exe` を通して渡されます。`%` を含むなど、`cmd.exe` が引数を変えてしまう場合、`run` は理由を表示して停止します。OpenCode のアカウントには、npm でインストールした OpenCode を使うか、`cli` に `opencode.exe` のパスを指定してください。
:::

## オプション {#options}

`run` のオプションは Target の**前**に指定します。Target より後ろはすべて Agent に渡されます。`--dry-run`、`-p`、`--` も同じです。

| オプション | 説明 |
|--------|-------------|
| `--dry-run`, `-n` | プログラム、その引数、設定または削除する変数の名前を表示します。値が表示されることはありません |
| `--json` | Target を指定しない場合: 起動できる Target を JSON で一覧表示します |
| `--help`, `-h` | ヘルプを表示します |

`run` は常に global config を使います。引数にはプロンプトが含まれることがあるため、config を変更せず、[操作ログ](/docs/reference/commands/log)にも書き込みません。

## 起動できるもの {#targets}

`skillshare run` は、Agent にターミナルコマンドがあり、このコンピュータにインストールされている Target を一覧表示します。`--json` を付けると次のようになります。

```json
{
  "targets": [
    { "name": "claude", "agent": "claude" },
    { "name": "claude-work", "agent": "claude" }
  ]
}
```

- [`cli`](/docs/reference/targets/configuration#agent-config-dir) を持つアカウントは、Agent 本体ではなくそのプログラムを起動します。
- ツールによっては、セッションを開くためにサブコマンドが必要です。Skillshare はそれを引数の前に追加します。`skillshare run goose -r` は `goose session -r` を実行します。
- エディタの Windsurf のように、Skillshare がターミナルコマンドを知らないツールは起動できません。`app@claude` のような[管理対象の project](/docs/reference/commands/project) の Target も起動できません。project のフォルダに移動して、`skillshare run claude` を使ってください。

## アカウントの選び方 {#accounts}

| Agent | アカウントに設定する変数 | 削除する変数 |
|-------|--------------------|---------|
| Claude Code | `CLAUDE_CONFIG_DIR` | |
| Codex | `CODEX_HOME` | |
| OpenCode | `OPENCODE_CONFIG_DIR`。OpenCode 2 では `--standalone` も追加 | |
| Pi | `PI_CODING_AGENT_DIR` と、Pi のフォークである senpi と omo 用の `SENPI_CODING_AGENT_DIR`、`OMO_CODING_AGENT_DIR` | |
| Oh My Pi、名前付きプロファイル | `OMP_PROFILE` | `PI_CONFIG_DIR` |
| Oh My Pi、その他のフォルダ | `PI_CODING_AGENT_DIR` | `OMP_PROFILE`, `PI_PROFILE` |
| Muse Code | `XDG_CONFIG_HOME`、`data_dir` がある場合は `XDG_DATA_HOME` も | `SKILLSHARE_CONFIG` |

`claude` のような通常の Target には、これらはどれも設定されません。また、どの Target でも、別のアカウントを指したままの変数があれば `run` が削除します（例: `claude-work` のセッション内で実行した場合）。それ以外のフォルダを指す変数はそのまま残ります。

- **OpenCode** のアカウントは設定はそれぞれ別ですが、ログインは 1 つを共有します。OpenCode はログインを config フォルダの外に保存するためです。OpenCode 2 は通常、複数のターミナルで 1 つのバックグラウンドサーバーを共有し、そのサーバーは起動時のフォルダを使い続けます。`--standalone` を付けると、アカウント専用のサーバーになります。`--server` を渡した場合と、`serve`、`mcp add`、`plugin add` などこのオプションを受け付けないサブコマンドでは、`run` はこれを付けません。`service`、`pair`、`machine`、`debug heap-dump` は共有サーバーを操作するため、アカウントでは実行できません。`opencode` を直接使ってください。`acp --login` も共有サーバーを使うため、代わりに `auth login` でログインしてください。
- **Muse Code** は `XDG_CONFIG_HOME` を使ってフォルダを見つけます。この変数は、`git`、`gh`、`skillshare` など Muse が実行する他のツールも読み取ります。そのため、Muse アカウントのセッション内では、`skillshare`（`skillshare run` を含む）は「config not found」で停止します。そこで `skillshare init` を実行せず、別のターミナルを使ってください。

## API キーなどのログイン情報 {#unset-env}

シェルで export したキーは、アカウント自身のログインより優先されることがあります。たとえば Claude Code は、アカウントのフォルダにあるログインではなく `ANTHROPIC_API_KEY` を使うことがあります。Skillshare は、`unset_env` に名前を指定しない限り、こうした変数には手を加えません。

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
```

`unset_env` に指定するのは変数名だけです。通常の Target でも使えます。適用されるのは `skillshare run` だけで、自分で起動した Agent には適用されません。結果は `--dry-run` で確認してください。

```console
$ skillshare run --dry-run claude-work -p "hi there"
  Program    /usr/local/bin/claude
  Arguments  -p 'hi there'
  Sets       CLAUDE_CONFIG_DIR
  Removes    ANTHROPIC_API_KEY
```

## 関連項目

- [Agent の別のアカウント](/docs/reference/targets/configuration#agent-config-dir)
- [target](/docs/reference/commands/target)
