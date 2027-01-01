---
sidebar_position: 4
---

# hooks

名前付き hooks を管理し、各 Agent のネイティブ設定に同期します。Dashboard の **Hooks** で追加、編集、インポート、有効／無効、プレビュー、同期を行えます。このページは管理しているかどうかにかかわらず、見つけたすべての hook を線で描きます。線は hook を起動する時点から、プログラムまたは Skillshare の hook を経て、それを実行する Agent へ伸びます。

- 実線は現在実行されるもの、破線は同期を待っているもの、末尾が×印の線はこのコンピューターにないスクリプトファイルを実行するものです。
- プログラムまたは hook を選ぶと、実行される場所の確認、コマンドとスクリプトの閲覧、編集や削除ができます。時点または Agent を選ぶと、その hook だけを表示します。
- **会話を再生** は時点を順にたどり、それぞれでどの hooks が実行されるかを表示します。
- **hook を書き込むプログラム** には、独自の hook を書き込むプログラムと、Skillshare がそれぞれを最初に検出した時点が並びます。ここかプログラムのパネルで、ページから非表示にするか、[ブロック](#blocked)できます。

実行回数は直近 7 日間の値で、Claude 自身のセッション記録から取得します。hook の実行が残るのはこの記録だけで、対象も一部の時点に限られます。幅の狭いウィンドウでは、代わりに hooks を時点ごとのリストで表示します。hooks は **Targets**、**Projects**、**Sync**、**Settings → Backups** にも表示されます。**Hooks** ページは、ブラウザが `localhost`、IP アドレス、または trusted origin でダッシュボードを開いている場合にのみ動作します。[リバースプロキシ](/docs/reference/commands/ui#reverse-proxy) を参照してください。

**hook を追加** は例か空のフォームから始め、いつ実行するか、何を実行するか、どの Agent で使うかを指定します。会話のプレビューと、同期で書き込まれるテキストのプレビューも表示します。**AI に書いてもらう** では、任意の AI に貼り付けるプロンプトが示され、その回答をフォームに読み込みます。保存して同期するまで何も実行されません。**既存の設定を貼り付け** は、ほかの場所からコピーした hook を、設定でもコードでも読み込みます。

**詳細エディター** にはすべての項目があります。右側でターゲットにチェックを入れると、左側にそのターゲットが実行する内容が表示されます。複数にチェックを入れると、ターゲットごとにタブが並びます。コマンド型のターゲットが空で、チェックを入れた別のターゲットにコマンドがあるときは、それをコピーできます。`matcher` の絞り込み条件をコピー先に引き継げない場合は、対象のイベントが表示され、その条件を除いてコピーできます。Claude Code の `Interrupt` はツール名ではなく中断の発生元（`user`、`session`、`system`）で絞り込みます。Codex の `Interrupt` では絞り込み条件は使われません。

hook の行メニューから、各ターゲットのネイティブ設定やコード、スクリプトファイルと出力先を確認できます。この読み取り専用プレビューには、その hook の内容だけを表示します。共有ファイルの他の設定は保持されます。無効な hook も確認できますが、公開されません。

## コマンド

```bash
skillshare hooks
skillshare hooks list --json
skillshare hooks add check --file ./check.yaml
skillshare hooks edit check --file ./updated-check.yaml --sync
skillshare hooks import --from claude --json
skillshare hooks import imported --from claude --file ./settings.json --dry-run
skillshare hooks disable check --sync
skillshare hooks enable check --sync
skillshare hooks sync --dry-run --json
skillshare hooks sync
skillshare hooks sync check --replace --dry-run
skillshare hooks sync check lint --replace --dry-run
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
skillshare sync hooks --dry-run --json
skillshare sync hooks
skillshare hooks remove check --sync
skillshare hooks remove check --keep-files
skillshare hooks restore BACKUP_ID --dry-run
skillshare hooks restore BACKUP_ID
skillshare hooks external
skillshare hooks external add --command '*/moshi-hook *' --dry-run
skillshare hooks external remove --file 'moshi-hooks*'
skillshare hooks blocked
skillshare hooks blocked add --command '*/pane-status.sh *' --dry-run
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

サブコマンドなしでは entries を一覧表示します。`add`／`edit` は `--file` の Entry JSON/YAML を読み込みます。インポートで名前を省略すると候補（Agent の event またはファイルごとに 1 件）を表示し、名前を指定すると保存します。インポートを保存すると、読み取った登録をその場で引き継ぎます。次回の同期は `--replace` なしで adopt し、インポートしなかった event は管理外のままです。ターゲットのネイティブフォルダから直接（`--file` なしで）インポートした場合、フラットなコードファイル（Pi、Oh My Pi、Amp、OpenCode）と Copilot の hook ファイルは、同期時に `skillshare-NAME` を書き出し、バックアップ後にインポート元のファイルを退避します（同名の既存 `skillshare-NAME` はその場で引き継ぎます。ただし出力がディレクトリパッケージになる OpenCode v2 は除きます）。退避した元のファイルは `hooks restore` で戻せます。`--file` によるインポートは指定ファイルを読むだけで退避しません。設定とコードを読むだけで実行しません。`hooks list` は、Agent が読み込むもののインポートでは読まないソースも表示します：Codex の `config.toml` 内の inline `[hooks]`、OMP の `hooks/pre` と `hooks/post`、Droid の旧 `hooks/hooks.json`、プロジェクト内の Claude の `settings.local.json`、Muse の `managed_hooks_path` が指す managed ファイル、`worker.ts` または `src/worker.ts`（`.tsx` も）に hook がある Pi Roam のプラグインフォルダ、Git config の hook。これらは `not managed` ではなく `left as is` と表示され、`--json` では `"importable": false` を持ち、Dashboard では「確認」ボタンなしで表示されます。追加、編集、インポート、有効化、無効化、削除はソースのみを保存し、`--sync` で同期します。同期と復元は適用前に再プレビューします。Dashboard の「hook を書き込むプログラム」にある「ターゲット内の hook」ダイアログ（一覧できる hook か無視ルールがあるときに表示）は何も選択していない状態で開き、インポートする hook にチェックを入れます。インポートしていない hook を Agent の設定ファイル内で直接編集・削除することもできます（hook が設定である Agent すべて：1 つの設定ファイルの event（Claude、Codex、Gemini、Cursor、Qwen、Muse、および Droid の `hooks.json`）、Antigravity の名前付きブロック、Copilot の hook ファイル。Copilot の hook を削除するとそのファイルを削除します。コードの hook（Pi、Oh My Pi、Amp、OpenCode）は先にインポートが必要です。Pi Roam のプラグインフォルダは表示のみです）。書き込み前にファイルの差分を表示してバックアップを取り、hook は管理外のままです。

| Option | Meaning |
|---|---|
| `--file PATH` | 追加／編集の Entry JSON/YAML、またはインポートのネイティブ設定／コード。`external` または `blocked` と併用: パスではなく hook のファイルまたはフォルダの名前 |
| `--command PATTERN` | `external` または `blocked` と併用: hook の command。[下記](#external)を参照 |
| `--from AGENT` | `codex-2` などのアカウント target も可。  インポート元 Agent またはネイティブ形式 |
| `--sync` | 保存して同期 |
| `--keep-files` | `remove` と併用: hook の管理をやめ、ネイティブのエントリはそのまま残す。`--sync` とは併用できない。[下記](#stop-managing-a-hook)を参照 |
| `--replace` | 既存ソース entry またはその entry の競合出力を明示的に置換。`hooks sync` では複数の名前を指定してまとめて引き継げます |
| `--trust` | `hooks sync` のみ：Skillshare が管理する hooks の Codex 信頼も記録。[Codex の信頼](#codex-trust)を参照 |
| `--yes`, `-y` | `--trust` と併用：確認を省略し、一覧の hooks を信頼。[Codex の信頼](#codex-trust)を参照 |
| `--dry-run, -n` | 書き込まずプレビュー |
| `--json` | 構造化出力 |
| `--revision ID` | 指定プレビュー revision との一致を要求 |
| `--global, -g` | global 設定 |
| `--project, -p` | project 設定 |

`hooks list --json` でバックアップ ID と完全な保存先を確認します。共有の settings／hooks ファイルに対する `plan.changes` の各行は、その変更が書き込むコマンド（ファイルから外れる entry では取り除くコマンド）をイベントごとに `commands` に持つため、そのファイルで見つけたコマンドから entry をたどれます。設定が変わると古いプレビューは無効になるため、保存／同期前に更新してください。無効な entry があってもリストは失敗しません。`source.problems` にその entry とエラー（Antigravity の hooks group では書き換えたイベントを含む `fix`）が入り、すべての問題を修正または削除するまで `plan` は含まれません。

## hook の管理をやめる {#stop-managing-a-hook}

```bash
skillshare hooks remove check --keep-files
```

ソースから `check` を削除し、Skillshare がそのために書き込んだネイティブの登録とファイルの記録を忘れます。Agent のファイルは変わりません。以後それらのエントリはあなたのものです。同期は削除も更新もせず、`hooks import` で再び候補に表示されます（Pi Roam のプラグインフォルダは除きます）。`--keep-files` は `--sync` と併用できません。ダッシュボードの削除ダイアログでは、Hooks ページとプロジェクトの **Hooks** タブで **管理を停止** として選べます。**ソースからのみ削除** は異なり、次回の同期で Agent のファイルからその hook のエントリを削除します。

変わるのは削除したスコープだけです。global の hook の管理をやめても、同じ名前のプロジェクトの hook は管理されたままで、その逆も同様です。再び管理するには、インポートしてください。

## 他のツールがインストールする hook {#external}

一部のツールは、独自の hook を Agent のファイルに書き込み、アップグレードのたびに書き換えます。それらを `hooks.external` に指定すると、Skillshare は管理を提案しなくなります。

```yaml
hooks:
  external:
    - command: '*/moshi-hook *'   # hooks in a settings file, matched by command
    - file: moshi-hooks*          # hook files or folders, matched by name
```

あるいは、コマンドラインからルールを追加・削除します。シェルが `*` をそのまま渡すように、パターンを引用符で囲みます：

```bash
skillshare hooks external add --command '*/moshi-hook *'   # 無視する hook を一覧表示してから追加
skillshare hooks external                                  # 各ルールと、それが無視する hook を表示
skillshare hooks external remove --command '*/moshi-hook *'
```

`add` と `remove` は、プレビュー用の `--dry-run` と `--json` を受け付けます。`add` は、このマシンのどの hook にも一致しないルールでも書き込みます。ツールが別のマシンにインストールされている場合があるためです。リストにあるルールは重複して追加されません。`remove` は、リストにないルールを拒否します。`-p` は project の設定に書き込みます。

`*` は `/` や空白を含む任意の文字列に一致します。`command` ルールは、設定ファイル内の hook のすべてのハンドラーが、ルールに一致する command を実行するときに、その hook に一致します。prompt や HTTP のハンドラーも持つ hook は管理外のままです。Copilot では `bash` と `powershell` の両方が一致する必要があり、hook ファイルはまとめて取り込まれるため、その中のすべての hook が一致したときだけ対象になります。`file` ルールは、パスではなく、コードファイル（Pi、Oh My Pi、Amp、OpenCode）、OpenCode v2 のパッケージフォルダ、Pi Roam のプラグインフォルダ、または Copilot の hook ファイルの名前に一致します。`moshi-hooks*.ts` は `.ts` ファイルにのみ一致しますが、`moshi-hooks*` は `moshi-hooks-tui` のようなフォルダにも一致します。

一致した hook は `hooks list` で `!` なしの `external` と表示されます。`--json` では `unmanaged` ではなく `external` に入り、設定ファイルの項目には event ごとにルールが一致したコマンドが `commands` として入ります。Dashboard の Hooks ページには描かれません。`hooks import` も候補に出しません。そのようなファイルをそれでもインポートするには、名前を指定します：`hooks import moshi-hooks --from omp`。設定ファイルの場合は、`claude-stop` のように event の候補を指定します。その event の管理外 hook がすべてルールに一致する場合に限ります。そうでなければ、その名前は自分の hook の候補を指し、ツールの hook は含まれません。ルールが分類するのは Skillshare が管理していない hook だけで、管理中の hook は管理されたままです。

リストは設定に保存されるため、その設定を使うすべてのマシンに適用されます。project 設定には独自のリストを持てます。global のリストは `hooks.projects` のルートにも適用されます。

Dashboard の **ターゲット内の hook** ダイアログでは、hook の **この hook を無視**（非表示アイコンのボタン）からダイアログが開き、その hook の Agent、ファイル、コマンドと、提案されたルールが表示されます。ルールはツールのファイル名、またはどのフォルダにあっても任意の引数で一致するプログラム名です。1 つの event に複数のコマンドがあるときは、無視するコマンドを選べます。追加する前にルールが無視する hook がすべて表示され、追加するとすぐ設定に保存されます。Hooks ページの **非表示にする** は、プログラム全体に対する同じ種類のルールを追加します。**無視する hook** にはルールとそれぞれが無視する hook が並び、ルールを削除するときは確認があります。

## ツールの hook を締め出す {#blocked}

一部のツールは、起動や更新のたびに自分の hook を追加し直します。`hooks.blocked` にルールを指定すると、同期のたびに取り除きます。

```yaml
hooks:
  blocked:
    - command: '*/pane-status.sh *'   # hooks in a settings file, matched by command
    - file: pane-status*              # hook files or folders, matched by name
```

```bash
skillshare hooks blocked add --command '*/pane-status.sh *'   # 削除対象を一覧表示してからルールを追加
skillshare hooks sync --dry-run                               # すべての内容をプレビュー
skillshare hooks sync                                         # 各ファイルをバックアップして削除
skillshare hooks blocked                                      # 各ルールと、現在一致する hook を表示
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

ルールの一致方法は [`hooks.external`](#external) と同じで、`add` と `remove` は同じく `--dry-run`、`--json`、`-g`、`-p` を受け付けます。ルールを追加しても変わるのは設定だけで、hook は次の同期で削除されます。いずれかの Skillshare 設定が管理している hook は、ルールで削除されることはありません。両方のリストに一致する hook は削除されます。

複数のコマンドを実行するグループでは、一致するコマンドだけが削除されます。同期は、リンクを辿って書き込むことも、フォルダを削除することも、読み取るだけのファイル（Codex の `config.toml` に書かれた hook など）を編集することもありません。そこにある一致する hook は残ります。`hooks blocked` は理由とともに一覧表示し、同期のプレビューには `inactive` と表示されます。

ルールを削除しても hook は戻りません。`hooks restore` でバックアップからファイルを復元するか、ツールに書き込み直させてください。

v0.38.10 以前は `hooks.blocked` を認識せず、hooks の設定を無効と報告するため、ルールを追加する前に、この設定を共有するすべてのマシンで Skillshare を更新してください。

ダッシュボードでは、プログラムのパネルの **ブロック**、または **hook を書き込むプログラム** でそのプログラムの横にある **ブロック中** で、変更されるファイルを確認してから、ルールを保存して hook を削除します。**ブロック解除**、またはそこの **許可** はルールを削除します。ルールを作らずに hook を削除するには **削除** を使います。各ファイルがバックアップされ、**元に戻す** でそのバックアップを開きます。

## ソースのフィールド

選択した Skillshare 設定の `hooks.entries` に宣言します。名前で entry を識別し、`bindings` で受信 Agent とネイティブ定義を選びます。空の bindings はソースを保持し、公開しません。

```yaml
hooks:
  entries:
    check:
      description: Run the project's check after Claude finishes
      enabled: true
      bindings:
        claude:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "make check"
                    timeout: 120
```

`hooks add check --file check.yaml` のファイルは Entry の `description`、`enabled`、`bindings` のみを含み、外側の `hooks.entries` は不要です。

Skillshare は `hooks` セクションをインデントした block 形式で書き込み、保存のたびに以前 1 行に詰め込まれた entry も展開します。Hooks ページの **config.yaml を編集** ボタンは **Settings → Files** を `hooks:` セクションの位置で開きます。`hooks` のキーをクリックすると右側のパネルに説明が表示され、**整形** はネストした 1 行のセクションを展開します。`targets: [claude, codex]` のような短いリストは 1 行のままです。

| Option | Meaning |
|---|---|
| `description` | 任意の説明 |
| `enabled` | 既定 true。false はソースを保持し、次の同期で未変更の所有出力を削除 |
| `bindings` | Agent ID ごとのネイティブ binding |
| `bindings.AGENT.events` | 設定型 Agent のネイティブ event map |
| `bindings.AGENT.code` | Pi、Pi Roam、OMP、Amp、OpenCode のネイティブ extension/plugin ソース |
| `bindings.AGENT.codeFile` | `code` の代わりに、config のフォルダからの相対パス。ファイルの内容を `code` として使い、config を読むたびに読み込みます。パスはそのフォルダ内に限られます |
| `bindings.AGENT.files` | 相対ファイル名を key とした任意の UTF-8 スクリプト。値は内容、または `codeFile` と同じ規則で読み込む `{from: path}` |

Agent ID は `claude`、`codex`、`gemini`、`copilot`、`cursor`、`droid`、`qwen`、`antigravity`、`muse`、`pi`、`pi-roam`、`omp`、`amp`、`opencode`、`git`。`factory` は `droid` の、`antigravity-cli` と `agy` は `antigravity` の別名です。event、matcher、handler type、command、timeout 単位、payload はネイティブ形式のまま保持し、自動変換しません。event 名は各 command Agent のドキュメントにある event と照合します。未知の名前（例：綴り違いの `Stopp`）はプレビューと plan の `warnings` に警告として表示されますが、Agent は event を追加していくため同期は止めません。Pi、Pi Roam、OMP、Amp、OpenCode のコードは確認しません。Pi、Pi Roam、OMP、Amp、OpenCode のコードと imports はインストール済みバージョンに合わせ、専用の `skillshare-NAME.ts` ファイル（OpenCode v1）、OpenCode v2 のディレクトリパッケージ、または [Pi Roam のプラグインフォルダ](#pi-roam)に出力します。共通実行エンジンは生成しません。

長いコードやスクリプトは、`codeFile` または `files` の `{from: path}` で別ファイルから読み込めます。パスの基準は entry を持つ config のフォルダです（project では `.skillshare/`、global の `hooks.projects` では global config のフォルダ）。`hooks add|edit --file` でも entry ファイルの場所ではなく、選択した config が基準です。パスはそのフォルダ内に限られ、symlink を通過できません。ファイルがなければその entry は無効になります。`hooks list` と dashboard には表示されますが、修正または削除するまで hooks の書き込みと `sync --all` は停止します（他の無効な entry と同じです）。config を読むたびに再読み込みし、プレビュー後に変更された場合は適用を拒否します。

保存時は参照を保持しますが、dashboard でコードやスクリプトを編集すると inline で保存します。JSON（`hooks list --json`、Web API）には `code`／`files` の内容と `codeFile`／`filesFrom` の参照が含まれます。両方を送り返す場合、内容は現在のファイルと一致する必要があります。Entry JSON の `files` 値にも `{"from": path}` を使えます。

```yaml
hooks:
  entries:
    lint:
      bindings:
        pi:
          codeFile: hooks/lint.pi.ts
        cursor:
          events:
            afterFileEdit:
              - command: .cursor/hooks/skillshare/lint/lint.sh
          files:
            lint.sh: { from: hooks/lint.sh }
```

### hook と一緒に保存するスクリプト {#files}

コマンド型 Agent の `files` は、その Agent の `hooks/skillshare/<entry>/` フォルダに書き出されます。コマンド内でそのフォルダが入る位置に `{files}` と書くと、同期が Agent とマシンごとに置き換えます。

```yaml
hooks:
  entries:
    lint:
      bindings:
        claude:
          events:
            PostToolUse:
              - matcher: Edit|Write
                hooks:
                  - type: command
                    command: sh {files}/lint.sh
          files:
            lint.sh: |
              #!/bin/sh
              npm run lint >&2 || exit 2
```

project では、パスにマシン固有の名前が入ることはありません。`$CLAUDE_PROJECT_DIR` のような Agent 自身の project 変数、Codex の場合は repository のルート、またはプロジェクトフォルダが起点になります。コミットしたファイルはどのマシンでも動作します。`{files}` は `files` を持つ binding でのみ置き換えられ、フォルダを自分で指定したコマンドは引き続き動作します。Git については [Git hooks](#git-hooks) を参照してください。

v0.38.10 以前は、`{files}` を Git でのみ置き換えます。設定を共有しながら異なるバージョンを実行しているマシンは、このようなコマンドを互いに書き換え合うため、先にすべて更新してください。

### Pi Roam のコード binding {#pi-roam}

Pi Roam（1.12 以降）は、プラグインから hook を実行します。プラグインは `plugin.json` と、harness extension を追加する `worker.ts` を持つフォルダです。`worker.ts` を `bindings.pi-roam.code` として指定すると、Skillshare はフォルダ全体 `~/.config/pi/plugins/skillshare-NAME/`（Linux で `$XDG_CONFIG_HOME` が設定されている場合は `$XDG_CONFIG_HOME/pi/plugins/`）を書き出します：

| ファイル | 内容 |
|---|---|
| `worker.ts` | 指定したコード（そのまま） |
| `plugin.json` | プラグインの name、title、description |
| `plugin.ts` | プラグイン自身の名前 `hookPlugin` を export し、`worker.ts` が import します |

```yaml
hooks:
  entries:
    no-rm-rf:
      bindings:
        pi-roam:
          code: |
            import { contribute, defineFacet } from "@earendil-works/pi-roam/v1";
            import { defineExtension, hook, ToolTask } from "@earendil-works/pi-roam/v1/worker";
            import { HarnessPlugins } from "@earendil-works/pi-roam/v1/worker/harness";
            import { hookPlugin } from "./plugin.ts";

            const id = hookPlugin.id("hooks");

            export default defineFacet((host) => {
              contribute(host, id, (self) => {
                self.contribute(HarnessPlugins, [
                  defineExtension({
                    name: id,
                    hooks: [
                      hook(ToolTask, {
                        beforeTool: (call) =>
                          call.name === "bash" && String(call.arguments.command).includes("rm -rf")
                            ? { block: "rm -rf is not allowed" }
                            : undefined,
                      }),
                    ],
                  }),
                ]);
              });
            });
```

上の例のように、id は `hookPlugin` から取得してください。Pi Roam は、別のプラグインがすでに使っている id を持つプラグインをスキップします。その他の hook は [harness ガイド](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md) を参照してください。

実行中の Pi Roam は、読み込み済みのプラグインを保持します。同期した後、Pi Roam で **Apply** を押すか `pi-roam apply` を実行してください。Skillshare は Pi Roam の再起動も、コードがコンパイルできるかの確認もしません。Pi Roam はこれらのプラグインをマシン全体で読み込み、プロジェクト単位のものはないため、この binding はプロジェクトモード、`hooks.projects` の下、アカウントでは拒否されます。

この設定を共有するすべてのマシンには、`pi-roam` に対応した Skillshare のリリースが必要です。古いリリースは未対応の Agent と報告し、どの hook も同期しません。削除した hook を戻すには、もう一度追加してください。バックアップは 1 件につきフォルダ内のファイル 1 つを復元し、プラグイン全体は復元しません。

Skillshare が書き出すのは hook の `worker.ts` だけです。ページ、保存データ、承認プロンプトも持つプラグインは完全なプラグインなので、[`plugin add`](./plugin.md#pi-roam) でインストールしてください。自分で作ったプラグインフォルダは、その worker ファイルが hook を追加していれば `hooks list` に表示されますが、インポートも削除もされません。

### Oh My Pi のコード binding {#omp}

`bindings.omp.code` には、インストール済みの OMP バージョンの extension API に合わせたコードを指定します。
Skillshare はソースをそのままコピーし、シェルの event を変換したり、検証のために extension を実行したりはしません。OMP には project の信頼確認がないため、同期された project の extension は次回の OMP 起動時に実行される可能性があります。

OMP の `hooks/pre` と `hooks/post` の factory は、管理外の追加ソースのままです。
一覧には表示されますが、同じ factory を二重に読み込むおそれがあるため `extensions` にはインポートされません。ターゲットのディレクトリから直接（`--file` なしで）既存のスタンドアロン extension をインポートすると対象ファイルを引き継ぎ、次回の同期で `skillshare-NAME.ts` を書き出してバックアップ後に元のファイルを削除します（同名の `skillshare-NAME.ts` はその場で引き継ぎます）。元のファイルは `hooks restore` で復元できます（`--file` 指定時は元のファイルを削除しません）。

Pi と OMP はどちらも `PI_CODING_AGENT_DIR` に従います。binding が同じ出力ファイルに解決される場合、Skillshare は書き込み前に plan をブロックします。両方を管理する場合は、別々の明示的なアカウントディレクトリを使ってください。

command binding のスクリプトは Agent 設定ディレクトリの `hooks/skillshare/NAME/` に保存され、command 内の指定 macro／パスは変更しません。プレビューで完全なパスを確認してください。 global の binding は `targets` で宣言したアカウント target の名前も指定できます。

## ネイティブの保存先 {#native-destinations}

| Agent | Global | Project | Format |
|---|---|---|---|
| Git | `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig` | `<git-common-dir>/skillshare/hooks.gitconfig` | Git 2.54+ `hook.<name>` |
| [Claude Code](https://code.claude.com/docs/en/hooks) | `~/.claude/settings.json` | `.claude/settings.json` | `hooks` event map with matcher groups |
| [Codex](https://learn.chatgpt.com/docs/hooks) | `~/.codex/hooks.json` | `.codex/hooks.json` | Wrapped `hooks` event map |
| [Gemini CLI](https://geminicli.com/docs/hooks/reference/) | `~/.gemini/settings.json` | `.gemini/settings.json` | `hooks` event map |
| [Copilot CLI](https://docs.github.com/en/copilot/reference/hooks-reference) | `~/.copilot/hooks/skillshare-NAME.json` | `.github/hooks/skillshare-NAME.json` | Version 1, `hooks` event map |
| [Cursor](https://cursor.com/docs/hooks) | `~/.cursor/hooks.json` | `.cursor/hooks.json` | Version 1, native lowerCamelCase events |
| [Factory Droid](https://docs.factory.com/harness/hooks) | `~/.factory/hooks.json` | `.factory/hooks.json` | Unwrapped event map |
| [Qwen Code](https://qwenlm.github.io/qwen-code-docs/en/users/features/hooks/) | `~/.qwen/settings.json` | `.qwen/settings.json` | `hooks` event map |
| [Antigravity](https://antigravity.google/docs/hooks) | `~/.gemini/config/hooks.json` | `.agents/hooks.json` | hook ごとに 1 つの名前付きブロック |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/hooks/) | `$XDG_CONFIG_HOME/muse/settings.json`（既定 `~/.config/muse/…`） | `.muse/hooks.json` | `hooks` event map（matcher group 付き） |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md) | `~/.pi/agent/extensions/skillshare-NAME.ts` | `.pi/extensions/skillshare-NAME.ts` | Native extension code |
| [Pi Roam](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md) | `~/.config/pi/plugins/skillshare-NAME/`（Linux：`$XDG_CONFIG_HOME` 設定時は `$XDG_CONFIG_HOME/pi/plugins/…`） | なし | `worker.ts` を含むプラグインフォルダ（上記参照） |
| [Oh My Pi](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/extensions.md) | `~/.omp/agent/extensions/skillshare-NAME.ts` | `.omp/extensions/skillshare-NAME.ts` | Native OMP extension code |
| [Amp](https://ampcode.com/docs/plugin-api) | `~/.config/amp/plugins/skillshare-NAME.ts` | `.amp/plugins/skillshare-NAME.ts` | Native plugin code |
| [OpenCode](https://opencode.ai/docs/plugins/) | `~/.config/opencode/plugins/skillshare-NAME[.ts]` | `.opencode/plugins/skillshare-NAME[.ts]` | v1 file; v2 directory package (see below) |

アカウント target の `config_dir` を指す場合を除き、global scope はネイティブ設定ディレクトリの環境変数 override を使います。プロジェクトのネイティブ hook ファイルはプロジェクト内に書き込みます。`--trust` を確認すると、信頼は検証済みの各 Codex home に記録されます。Codex inline TOML など他のソースは別のままです。Antigravity とその CLI（`agy`）は同じ `hooks.json` を読みます。各 hook は名前付きの 1 ブロックで、インポートしても名前は変わりません。matcher group（`matcher` と `hooks` リスト）を使うのは `PreToolUse` と `PostToolUse` だけで、他のイベントは handler を直接並べます。他のイベントの下に `hooks` group があると Antigravity はファイル全体を無視するため、そのような entry はエラーになります。`hooks list` と dashboard にはそのまま表示され、修正が必要な印と、handler を直接並べた書き方が示されます。dashboard では確認後にその修正を適用できます。entry を修正または削除するまで、すべての hooks の書き込みと `sync --all` は停止し、ターゲットファイルは変更されません。CLI の `~/.gemini/antigravity-cli/settings.json` にある hooks は別のままです。Droid の独立 hooks ファイルは読み込むソースを変えるため、既存 inline hooks を先に確認してください。 Muse Code は user hooks を `settings.json` に保存します。同じファイルにある MCP サーバーと Muse 自身の `hooks.state` はそのまま残ります。Muse は `schema_version` のない設定ファイルを拒否するため、同期は、それがないファイルに `"schema_version": 1` を追加します。Muse は一覧にないフィールドを持つ handler をスキップし、フィールドの型が誤っているとそのファイル内のすべての hook を無視するため、そのような binding はエラーになります。handler で使えるのは `type: command`、`command` または `commandWindows`（`command_windows` も可）、秒単位の整数の `timeout`、`statusMessage`、`async`、`onFailure`、`outputCapabilities`、`silent`、そして `PreToolUse`、`PermissionRequest`、`PostToolUse` での `if` です。`UserPromptSubmit` と `Stop` は matcher を取りません。Muse は hooks をセッション開始時に読み込み、project hooks は信頼済みフォルダーでのみ読み込みます。 Copilot は `.github/hooks` のプロジェクト hooks を信頼済みフォルダーでのみ読み込みます。


Droid の inline hooks が有効な場合、同期は独立ファイルの作成を拒否します。インポートして確認し、元の inline hooks を削除してから同期してください。

## Agent の別のアカウント {#accounts}

`agent` と `config_dir` を持つ target は、その名前で hooks を受け取れます。Claude、Codex、Pi、OMP、Muse のアカウントは Agent のネイティブ binding 形式を使います。`git` キーは常に Git config hooks を指すため、`git` という名前のアカウントは hooks を受け取らず、`git` binding を使う entry があるとプランに警告が出ます。別の名前を付けてください。

```yaml
targets:
  codex-2:
    agent: codex
    config_dir: ~/.codex-2
    skills: {enabled: false}
hooks:
  entries:
    check:
      bindings:
        codex-2:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "echo checked"
```

| アカウントの Agent | 保存先 |
|---|---|
| `claude` | `<config_dir>/settings.json` |
| `codex` | `<config_dir>/hooks.json` |
| `pi` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `omp` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `muse` | `<config_dir>/settings.json` |

command のスクリプトは `<config_dir>/hooks/skillshare/NAME/` に入ります。アカウントは global のみです。project 設定と `hooks.projects` では、すべてのアカウントが同じプロジェクトファイルを読むため Agent 自体を指定します。`config_dir` がなければ警告してスキップし、アカウントのホームを作成しません。

`CODEX_HOME`、`CLAUDE_CONFIG_DIR`、`PI_CODING_AGENT_DIR` が宣言済みアカウントのディレクトリを指すと、通常の Agent binding は組み込みの既定ホームを使い、plan に警告が表示されます。各アカウントは自分の `config_dir` を使い続けます。それ以外の override は従来どおりです。Muse には専用の変数がありません。`XDG_CONFIG_HOME` により `$XDG_CONFIG_HOME/muse` がアカウントの `config_dir` になると、通常の `muse` binding はそのアカウントの `settings.json` に書き込むため、そうならないシェルから skillshare を実行してください。symlink を含め、同じディレクトリに 2 つの binding key を同期することはできません。

target が削除された、ホームが移動した、またはアカウントのホームが存在しない場合、所有出力とその記録をそのまま残し、警告します。target やディレクトリを戻せば管理を再開できます。ファイルを変えずに特定エントリの保留中の所有記録を解放するには、`skillshare hooks sync NAME --replace -g` をプレビューして実行します。target の削除時に binding がまだその名前を使っていれば警告します。次の hooks 同期前に binding も外してください。

`skillshare hooks import --from codex-2 -g --json` でアカウントからインポートできます。ダッシュボードには **codex-2 (Codex)** と表示され、Codex の event とエディターを使います。Codex の各ホームで変更された hooks を `/hooks` から確認し、信頼する必要があります。`--trust` を指定しない限り、同期は信頼を変更せず、hooks を実行しません。

### Codex の信頼 {#codex-trust}

Codex は信頼済みのユーザーレベル hook だけを実行し、その信頼を同じホームの `config.toml` に `hooks.state."<hooks.json>:<event>:<group>:<handler>".trusted_hash` として保存します。キーは hook の位置なので、Skillshare が追加または移動した hook は未信頼から始まり、`codex exec` はそれをスキップします。hook の削除や並べ替えなどで、ほかの hook の位置が変わる場合、Skillshare は再び信頼が必要だと警告します。

```bash
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
```

`--trust` はまず通常の同期と同じように hook ファイルを書き込みます。次に、Skillshare が管理するすべての Codex ホーム（アカウントのホームを含む）で、Skillshare が所有する hooks のうち信頼が必要なものを Codex に問い合わせます。各 hook の hash は `/hooks` の確認画面と同じ呼び出しで `codex app-server` から取得するため、`codex` が `PATH` 上に必要です。Skillshare 自身は hash を計算しません。

すでに信頼済みの hook は `unchanged` と報告され、回答は不要です。hook が新しい場合、または信頼した後に command が変わった場合は、該当する hooks を command とともに一覧表示し、1 回だけ確認します。信頼が必要な hook がなければ確認しません。

```
Codex trust
  stop  needs trust  codex  /home/me/.codex/hooks.json:stop:1:0
  /usr/local/bin/notify-done

? Trust 1 hook in Codex?  Yes  No
```

確認後：

```
Codex trust
✓ stop  trusted  codex  /home/me/.codex/hooks.json:stop:1:0
```

`--yes`（`-y`）は確認を省略します。Codex の確認は、実行前に人が command を目にするためにあります。端末がない場合に `--yes` がなければ、何も信頼せず、hooks を一覧表示して `--yes` を示すエラーで終了します。`--json` も確認を行いません。`--yes` がなければ hooks を `needed` として出力し、非ゼロ終了します。プロジェクトの JSON には理由を示す `codexTrustError` と各 hook の保存先 `home` が含まれます。`--yes` は `--trust` と併用する場合のみ有効です。`--json` の出力には `codexTrust` のリストがあります。各項目は `target`、`entry`、`key`、`command`、`action`（`needed`、`trusted`、`unchanged`）を持ち、無効の場合は `disabled` も持ちます。

書き込むのは `trusted_hash` だけで、追加のみです。Codex で無効にした hook は無効のまま報告されます。`enabled`、`config.toml` のその他の部分、Skillshare が所有しない hooks には触れません。hook が移動または削除されると、古いエントリは `config.toml` に残ります。このエントリは、その位置で event、matcher、handler が同じ hook にしか一致しないため、別の hook を信頼することはありません。

`codex` が `PATH` にない場合や Codex が失敗した場合も hook ファイルは書き込まれ、コマンドは "hook files were written, but Codex trust was not recorded" で失敗します。Codex home が複数ある場合、Codex が一覧できない home や書き込みに失敗した home があっても他の home の記録は続行され、エラーには記録できた home とできなかった home が示されます。`--trust` なしの `hooks sync` は Codex を起動せず、信頼も変更しません。`hooks sync -p --trust` は現在のプロジェクトのコマンドを確認し、各ユーザーの Codex home に信頼を記録します。フォルダーの信頼設定は変更しません。検証できないアカウントをスキップし、一部のみ完了した場合はエラーを返します。`sync hooks` と `hooks list` は `--trust` に対応しません。`hooks.projects` がプロジェクトに書き込む hook は対象外なので、Codex の `/hooks` で信頼してください。Dashboard の Hooks ページ（グローバル・プロジェクト両モード）にも同じ操作があり、信頼が必要な hooks を command とともに一覧表示し、ダイアログで確認した後にのみ信頼を記録します。

## Git hooks {#git-hooks}

`bindings.git.commands` は Git 2.54+ の名前付き config hook を宣言します。
各名前に `events: [pre-commit]`、1 行の `command`、任意の `parallel`
（Git 2.55+）を指定します。名前は Git event 名以外で、英数字から始まる
英数字・`_`・`-`・`.` の 128 文字以内です。`..` と末尾の `.` は使えません。
同じ出力先の有効な entry 間で名前が重複すると競合します。未知の event は警告です。

Git は event の引数を command に追加し、各 hook に stdin 全体を渡します。
複合シェル処理は UTF-8 の `files` に置き、`command: "{files}/check.sh"` で参照します。
`{files}` はマシンごとに引用済みの絶対パスへ展開され、files は LF・実行可能で出力されます。
`fi`、`done`、`esac`、`}`、`)` で終わる command は拒否します。
Dashboard は Git binding 全体を YAML で編集します。順序は entry 名、hook 名の順です。

global 出力は `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig`
（既定 `~/.config/git/…`）。include の書き込み先は絶対パスの `GIT_CONFIG_GLOBAL`、
既存の `~/.gitconfig`、既存の XDG `git/config`、新規 `~/.gitconfig` の順です。
project 出力は `<git-common-dir>/skillshare/hooks.gitconfig` で、common `config` に include します。
linked worktree は共通の出力先を共有するため、common directory ごとに root を 1 つ宣言します。
root は bare でない repository の最上位です。

通常の書き込み可能な config だけを native lock で更新します。symlink は辿って書き込みません。
include がなければ **inactive** と手動追加する正確な行を表示します。古い Git も inactive で、
dispatcher は生成しません。Git／root がなければ出力をスキップし、所有権記録は保持します。
手動の include／includeIf はユーザー所有のままで、条件を広げません。
conditional include の存在だけでは有効化を証明できません。`hooks list -g --json` の
`git`／`projectGit` で capability、include、`core.hooksPath` を確認します。

生成ファイルは全体を所有します。`--replace` はバックアップ後に全体を再生成し、外部編集を置換します。
同名の外部 hook は、書き込み可能な通常の対象 config 内だけで置換できます。
system／include 先の競合と別 config の有効な所有権は置換できません。
`enabled=false` は警告です。preview／section backup に無関係な private config は含めません。
削除・無効化の同期は所有する出力／include を削除し、手動 include と無関係な設定を残します。
restore は後からの無関係な変更を保ち、source は変更しません。
Git binding の `--keep-files` は共有ファイルのため拒否します。

Git hook を設定した linked worktree を削除しても、その hook はリポジトリの他の checkout で実行され続けることがあるため、そこで `hooks list -p` または `hooks sync -p` を実行すると、生成ファイルと存在しない config を警告で示します。そのファイルを確認してから、削除して hook を止めるか、使い続ける場合は残したい hook をすべて entry ファイルに宣言して `skillshare hooks add <name> -p --file <entry.yaml> --sync --replace` を実行してください。config は存在するのに今いる環境から見えない場合（コンテナにマウントされていない worktree など）も、同じ警告が出ます。その場合はファイルを残してください。削除すると、すべての checkout で hook が止まります。worktree やリポジトリを移動した場合は、代わりに移動先で `skillshare hooks sync <name> -p --replace` を実行してください。

config hook と hookdir の script は両方実行され得ます。移行前に重複を手動確認してください。
Git import、hookdir 認識、script mode、構造化 editor、doctor は後続 phase です。
Windows 形式のパスは描画しますが、Windows での実行は未検証です。

グローバルとプロジェクトでも別々のフレンドリ名を使ってください。Git は両方のスコープをマージします。無効な親条件の下にある入れ子の include も条件を保持します。読み取れない、または深すぎる include 宣言は安全のため同期を停止します。

plan は実際の `add`、`update`、`remove`、`unchanged` を維持し、実行できない理由を `inactiveReason` に分けて表示します。同期済みの inactive 出力は保留中の書き込みに数えません。

## プロジェクト、競合と復元

`hooks.projects` にあるフォルダーが存在しない場合、同期時にパスを含む警告を表示し、フォルダーを作成せずにスキップします。他のプロジェクトとグローバル項目は引き続き同期します。フォルダーが元の場所に戻ると、その項目の管理を再開します。

global 設定の `hooks.projects` は絶対プロジェクトパスを同じ Entry 形式の `entries` に対応づけます。**Projects → Hooks** で管理できます。そこで **ここでの hook の管理をやめる** を選ぶとルートが `hooks.projects` から外れ、次の同期で Skillshare がその下に書いた hook が削除されます。独自の `.skillshare/config.yaml` があるプロジェクトは project scope で管理します。プロジェクト同期はそのルートだけを適用します。

無関係な設定と所有していない hooks は保持します。内容の一致だけでは所有を判断しません。所有出力が外部編集されると、無効化、削除、復元も競合になります。あなたが追加した command を含むグループは `--replace` を付けても競合のままです。置換するとその command が消えるため、別のグループに移してください。`--replace` は、matcher が同じか元の位置にある hook のうち command が一致するものを、変更された hook とみなします。一致する command がなければ hook を追加し直し、ほかの hook はあなたのものかもしれないため残します。編集されたコピーは自分で削除してください。明示的な置換は指定した entry のみが対象で、ほかの entry に競合が残る間は同期がブロックされます。複数の hook が競合する場合は、すべての名前を指定します：`skillshare hooks sync NAME1 NAME2 --replace`。dashboard の同期プレビューでは、競合している行の **Take over native hooks** でその hook を、**Take over the conflicting native hooks** で引き継げる競合をすべて追加でき、1 回の同期でまとめて引き継ぎます。共有ファイルでは、plan の各行に entry が追加（`+`）、更新（`~`）、削除（`−`）する event を表示し、JSON plan の `events` にも含まれます。JSON plan の `commands` は各 event の背後にある command で、entry が書き込むもの、ファイルから外れる entry の場合は取り除くものです。`update` は entry がそのファイルに登録を残すこと、`remove` はファイルから完全に外れることを意味します。編集はファイルの書式（コンパクトまたはインデント）を保ち、Skillshare が追加した `hooks` キーは最後の hook が外れると削除します。Skillshare が作成したファイルは、ほかに何も残っていなければ、作成して空になったフォルダーとともに削除し、プレビューではファイルの削除として表示します。以前からあったファイルやフォルダー、あなたが追加した内容は残ります。

バックアップは後から加わった無関係な変更を保持してネイティブ出力を復元し、ソース定義は変更しません。**Settings → Backups → Hooks** または `hooks restore` でプレビューして復元します。

**Synced** は Skillshare が設定を書いた状態です。Agent の手順に従って再起動／再読み込みしてください。信頼、hooks の有効化、コード互換性は Agent が制御します。管理時に hook command を実行したり、ネイティブ信頼を自動変更したりしません。Codex の信頼を記録するのは、指定したときの [`--trust`](#codex-trust) だけです。


### OpenCode v2 ディレクトリパッケージ

Windows のフック用バージョン検出は、`opencode-ai`（後期 v1）と `@opencode/cli`（v2）の標準 npm `.cmd` ラッパーから、インストール済みの `bin/opencode.exe` をシェルなしで直接実行します。初期 v1 の Node ランチャーや独自のバッチラッパーは推測・実行しません。その場合は OpenCode アカウントの `cli` にインストール済みネイティブ `opencode.exe` の絶対パス（例：対応する `opencode-windows-x64-baseline` パッケージの `bin/opencode.exe`）を設定するか、そのディレクトリを `PATH` の先頭に置いてください。postinstall スクリプトの実行や欠落したバイナリの修復は行いません。

Skillshare が実行するのは `opencode --version`（またはアカウントの `cli`）のみです。[`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) でこのマシンだけ別の CLI を指定でき、`opencode` が `PATH` にないときは、Skillshare は OpenCode Desktop に同梱の CLI に問い合わせます。バイナリが見つからない、失敗する、またはメジャーバージョンが 1 でも 2 でもないなどでバージョンを検出できない場合、スキップされるのは OpenCode の binding だけです。プレビューに警告が表示され、既存の OpenCode の出力はそのまま残り、他の Agent は通常どおり同期されます。v1 は単一の `.ts` ファイルのままです。v2 は `plugins/skillshare-NAME/index.ts` と `package.json`（`@opencode/plugin: ^2.0.0` を宣言）を書き出し、そのディレクトリの `file://` URL を `opencode.json(c)` の `plugins` に追加します。プロジェクトの hook は `.opencode/opencode.json(c)` を使います。コメントと無関係な登録は変更しません。競合する JSON/JSONC ファイルや `OPENCODE_CONFIG`/`OPENCODE_CONFIG_CONTENT` の override は、hooks では拒否されます。`code` binding はどちらのバージョンでも指定どおりに書き出され、v1 と v2 のどちらのプラグイン API に合うかは確認しません。

完全な v2 パッケージには、`code`/`codeFile` の代わりに `bindings.opencode.package` を使います。`package.json` を含め、相対ファイル名を UTF-8 の内容に対応させたマップです。manifest と依存関係の要件はそのまま保持されます。ネストしたファイルは使えますが、パスの逸脱、シンボリックリンク、ファイルとディレクトリの衝突、`.git`、`node_modules` はパッケージの内容になりません。ネイティブエディタはこのファイルマップを JSON として表示します。server entry は、パッケージ名を持つ文字列の root または `./server` export、もしくはルートの `server`/`index` ファイル（`.ts`、`.tsx`、`.js`）である必要があります。条件付き・フォールバックの server export は推測せず拒否します。`package` binding には OpenCode v2 が必要で、v1 では警告を出してスキップされます。

`hooks import --from opencode` は、ネイティブの `plugins` フォルダ直下のパッケージディレクトリも読み込みます。ターゲットディレクトリからの単一ファイルコードの import（バックアップ後に元のファイルを自動削除）とは異なり、パッケージディレクトリの import はソースファイルを Skillshare の名前付き出力へコピーし、同期後に元のディレクトリと登録を手動で削除して二重読み込みを避けるよう警告します。インストール済みの `node_modules` と `.git` は import しません。読み込めないファイル（シンボリックリンクなど）を含むパッケージは、その問題とともに一覧に表示され、他のパッケージや単一ファイルは引き続き import できます。OpenCode v1 では、`plugins` 配下のディレクトリは hook として一覧表示されません。同期、編集、削除は他の hook と同じ所有権チェックとバックアップを使い、外部で編集されたパッケージファイルは上書きされず競合になります。

宣言された依存関係は、読み込む前にご自身で用意してください。パッケージファイルを書き出すときは、プレビューにもその旨が表示されます。Skillshare はプラグインコードを実行せず、依存関係もインストールせず、v1 コードを v2 に変換することもありません。登録されていても、プラグインが読み込まれた証拠にはなりません。2 つの API が異なるため、ダッシュボードは OpenCode のスターターコードを意図的に提供しません。
