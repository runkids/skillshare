---
sidebar_position: 2
---

# backup

ターゲットディレクトリのバックアップを作成、一覧表示、管理します。

```bash
skillshare backup              # すべての Skill ターゲットをバックアップ
skillshare backup claude       # 特定のターゲットをバックアップ
skillshare backup agents       # すべての agent ターゲットをバックアップ
skillshare backup --all        # Skill と agent をバックアップ
skillshare backup --list       # すべてのバックアップを一覧表示
skillshare backup --cleanup    # 古いスナップショットと放置された未完成ディレクトリを削除
skillshare backup --delete 2026-01-19_10-00-00  # 1 つのバックアップを削除
skillshare backup files        # skillshare が書き換えた単一ファイルのバージョン
```

## こんなときに使う

- 危険な変更を行う前に手動でバックアップを作成する
- 既存のバックアップを一覧表示して復元の選択肢を確認する
- 古いスナップショットと放置された未完成ディレクトリをクリーンアップする、または不要になったバックアップを 1 つ削除する
- `AGENTS.md` や `CLAUDE.md` などのファイルの以前のバージョンを取り戻す

## 自動バックアップ

バックアップは、以下の前に **自動的に** 作成されます。
- `skillshare sync`（Skill ターゲットと agent ターゲット）
- `skillshare sync agents`（agent ターゲットのみ）
- `skillshare target remove`

保存場所: `~/.local/share/skillshare/backups/<timestamp>/`（グローバル）、`.skillshare/backups/`（プロジェクトモード、agent のみ）

同じ秒に複数回バックアップすると、内容が変わったバージョンには後のタイムスタンプが付きます。単一の Target に変更がなければ最新のスナップショットを再利用できます。一括バックアップでは全 Target が同じタイムスタンプを共有するため、クリーンアップ時もまとめて保持されます。

保持ポリシーは、自動バックアップのたびに `--cleanup` と同じポリシーで自動的に適用されます。スナップショットを手動で整理する必要はありません。

## コマンド

### バックアップの作成

```bash
skillshare backup              # すべてのターゲット
skillshare backup claude       # 特定のターゲット
skillshare backup --dry-run    # プレビュー
```

### バックアップの一覧表示

```bash
skillshare backup --list
```

```
Backups  ~/.local/share/skillshare/backups
  2026-01-20_15-30-00  claude, cursor · 4.2 MB
  2026-01-19_10-00-00  claude · 2.1 MB
  2026-01-18_09-00-00  claude, cursor · 4.0 MB

3 backups, 10.3 MB

Next
  skillshare restore <target> --from <timestamp>  roll a target back
```

### 古いバックアップのクリーンアップ

```bash
skillshare backup --cleanup           # 古いスナップショットと放置された未完成ディレクトリを削除
skillshare backup --cleanup --dry-run # クリーンアップをプレビュー
```

完了したスナップショットのデフォルト保持ポリシー:
- 直近 10 個のバックアップを保持
- 30 日以上前のバックアップを削除
- 合計サイズの上限を 500 MB に設定

件数とサイズの上限は、グローバル設定、またはダッシュボードの **ターゲットフォルダー** タブにある保持の概要から変更できます。`0` は無制限です。30 日の上限は固定で、プロジェクトのスナップショットはデフォルトのままです。

```yaml
backup:
  max_count: 20      # デフォルト 10
  max_size_mb: 1000  # デフォルト 500
```

最新のスナップショットは、30 日を過ぎていても、それ単体でサイズ上限を超えていても、常に保持されます — 復元ポイントがまったくない状態にはなりません。1 回の `sync` で作成される target のバックアップはすべて同じスナップショットに入るため、ファイルを置き換える前に、これらの制限によって一部だけが削除されることはありません。

このポリシーはすべての `sync` の後に自動的に実行されるため、`--cleanup` はオンデマンドで整理したいときにのみ必要です。

クリーンアップは、中断されたバックアップが残した未完成の `.snapshot-*` ディレクトリも削除します。完了したスナップショットがない場合も対象です。これらのディレクトリは `--list` に表示されず、その合計サイズにも含まれません。`--cleanup --dry-run` では削除せずにプレビューに含めます。バックアップの書き込み中は、そのバックアップディレクトリのクリーンアップをスキップします。完了後にクリーンアップを再実行してください。

### バックアップの削除

```bash
skillshare backup --delete 2026-01-19_10-00-00            # 1 つのスナップショットを削除
skillshare backup --delete 2026-01-19_10-00-00 --dry-run  # 削除される内容を表示
skillshare backup --delete 2026-01-19_10-00-00 -p         # プロジェクトの .skillshare/backups/ から削除
```

タイムスタンプは `--list` が表示するフォルダ名です。スナップショット全体が、含まれるすべてのターゲットとともに削除されます。

### ファイル履歴 {#file-history}

skillshare は、単一ファイル（`AGENTS.md` や `CLAUDE.md` などの指示ファイル、[共有ファイル](/docs/how-to/daily-tasks/sharing-instructions#backups)の配置先、ダッシュボードのエディターで保存する `config.yaml`、またはダッシュボードのエディター、ダッシュボードの target 設定、MCP [`apply_skill_edit`](/docs/reference/commands/mcp#edit-skills-over-mcp) が変更する source 内の Skill や Agent のファイル）を書き換えたり置き換えたりする前に、古い内容を保存します。`backup files` はそれらのバージョンを一覧表示し、復元します。 `sync extras --force` が置き換えるローカルファイルも同じように保存されます。

```bash
skillshare backup files                                   # 保存済みバージョンがあるファイル
skillshare backup files show ~/.claude/CLAUDE.md          # 1 つのファイルのバージョン（新しい順）
skillshare backup files restore ~/.claude/CLAUDE.md origin
skillshare backup files restore ./CLAUDE.md 1769000000000000000.shim --dry-run
```

```
Versions  ~/.claude/CLAUDE.md
  1769000000000000000.edit        2026-01-21 12:53:20  history/edit          2.1 KB  # Team rules
  drift:1768900000000000000.mode  2026-01-20 09:06:40  drift/mode            1.9 KB  # Team rules
  origin                          2026-01-10 08:00:00  origin                1.2 KB  # My notes
```

各バージョンには ID があります。

| ID | 種類 | 意味 |
|----|------|---------|
| `<time>[.<reason>]` | `history` | skillshare がファイルに書き込む前に保存したもの |
| `drift:<time>[.<reason>]` | `drift` | skillshare が置き換えた、あなた自身の編集 |
| `origin` | `origin` | 共有ファイルを最初につないだ時点のファイル。その配置先を削除すると自動的に復元されます。ファイルがなかった場合、復元すると現在のファイルが削除されます |

理由（reason）は、skillshare が何をしようとしていたかを示します。

| 種類 | 理由 | 保存されるタイミング |
|------|--------|--------------|
| `history` | `convert` | ファイルを `AGENTS.md` に変換する、または `AGENTS.md` に名前変更する前 |
| `history` | `shim` | プロジェクトのファイルに `@AGENTS.md` を追加する前 |
| `history` | `edit` | ダッシュボードまたは MCP で編集を保存する前 |
| `history` | `collect` | ターゲットの変更を共有ファイルに取り込む前 |
| `history` | `attach` | 最初につないだときに共有ファイルで置き換える前 |
| `history` | `delete` | ノートまたは完了した引き継ぎを削除する前 |
| `history` | `restore` | 古いバージョンを復元する前 |
| `history` | `pull` | `init` が接続先リポジトリのファイルで置き換える前 |
| `history` | `migrate` | 0.23.0 で廃止された MCP 設定を除いて sync が config を保存する前。[0.22 からの Pi のアップグレード](/docs/reference/commands/mcp#pi-migration)を参照 |
| `drift` | `overwrite` | ファイルを直接編集し、**上書き** を選んだとき |
| `drift` | `mode` | 配置先のモードを切り替える前 |
| `drift` | `restore` | 配置先を復元する前 |

以前のリリースで保存されたバージョンには理由がありません。既定ではファイルごとに各種類の最新 10 件を保持します。

`restore` は、まず現在の内容を理由 `restore` の新しいバージョンとして保存してから、選んだバージョンを書き込みます。パスがシンボリックリンクの場合は、`--unlink` を付けない限り拒否されます。`--unlink` はリンクを置き換え、リンク先のファイルは変更しません。

`backup files` はモードに従います。プロジェクト内（または `-p` 指定時）では、そのプロジェクト内と、その skills・agents・設定済みの memory source（別の場所にある場合もあります）内のファイルに加え、そのプロジェクトの引き継ぎのバックアップを一覧表示し、`show` / `restore` はそれ以外のパスを拒否します。`-g` はすべてのファイルが対象です。`files` はサブコマンドなので、文字どおり `files` という名前のターゲットをバックアップするには `skillshare backup -t files` を使います。

`retention` で端末の設定を確認できます。変更はグローバルモード `-g` でのみ可能です。`--keep` はファイルごとの種類別件数、`--days` は日数、`--max-mb` は合計容量（MiB）です。0 は無制限です。設定時には削除せず、次回のバックアップ時にそのファイルを、容量制限があれば端末全体を整理します。上限を超えても各種類の最新の 1 件は残ります。

```bash
skillshare backup files retention -g
skillshare backup files retention --keep 10 --days 30 --max-mb 500 -g
skillshare backup files cleanup -p
skillshare backup files cleanup --missing -p
skillshare backup files delete ./AGENTS.md 1769000000000000000.shim -p
skillshare backup files purge ./AGENTS.md -p
```

`cleanup` で対象範囲の削除候補を確認します。`--missing` を付けると親フォルダーが残っている消失ファイルの全履歴が対象になり、引き継ぎとリンクは除外されます。`delete` は指定の 1 件、`purge` は 1 ファイルの全履歴を対象とします。この 3 操作では最後の 1 件も削除できます。パス、ID、容量を確認し、表示された `--confirm <token>` を付けて再実行します。競合や一部失敗の後は再確認してください。原本、`origin`、Git 履歴は残ります。

## ダッシュボード {#dashboard}

[`skillshare ui`](/docs/reference/commands/ui) の **設定 › バックアップ** には 3 つのタブがあります。

- **ターゲットフォルダー** — 上記のスナップショットを日付ごとに表示します。ターゲットまたは **agents のみ** でフィルタできます。スナップショットを開くと各フォルダーのファイル数とサイズが表示され、どれか 1 つを **復元**（Skill と agent のエントリのどちらも）したり、**パスをコピー** や **このバックアップを削除** ができます。**今すぐバックアップ** と **古いバックアップを整理** は、`backup` と `--cleanup` に相当します。その横の保持の概要から件数とサイズの上限を変更でき、**すべて削除** は確認後にすべてのスナップショットを削除します。ファイル、MCP、Hooks のバックアップには影響しません。
- **ファイル** — 上記のファイル履歴。ファイルを選ぶと理由付きでバージョンが表示され、**プレビューして復元** で現在のファイルとの差分、またはバージョン全体を確認できます。リンクは、**復元してリンクを切る** を確認した後にのみ置き換えられます。グローバルモードでは一覧の上の要約から保持上限を変更できます。プロジェクトモードでは閲覧のみ可能です。**古いバックアップを整理** は上限を超えたバックアップを表示します。**残ったバックアップを削除** は元のファイルがなく、親フォルダーにアクセスできる場合のみバックアップを表示します。引き継ぎファイルとリンクは対象外です。ゴミ箱ボタンは 1 つのバージョンを、**すべて削除** は 1 つのファイルの全バージョンを削除します。どれも先に対象を一覧で示し、ファイルを開くとバージョン ID、日時、サイズを確認できます。接続時の `origin` は残ります。
- **MCP** — MCP 設定の書き込み前に毎回取られるバックアップ。Agent の設定ごとにグループ化され、それぞれで追加・変更・削除されたサーバーが表示されます。**プレビューして復元** は **MCP** ページと同じ復元ダイアログを開きます（コマンドラインでは [`mcp restore`](/docs/reference/commands/mcp)）。

![設定 › バックアップ › ファイル: 復元前に以前の CLAUDE.md を確認する](/img/backup-files-preview.png)

プロジェクトモードでは、このページはプロジェクトのみを対象とします。`.skillshare/backups/` にある agent のスナップショット、プロジェクト内のファイル、その引き継ぎ、プロジェクトの MCP 設定のバックアップです。削除した Skill と agent はここにはありません。**スキル** と **エージェント** の **ゴミ箱** タブに移動します。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all` | Skill と agent の両方をバックアップ |
| `--project, -p` | プロジェクトモードを使用（`.skillshare/backups/`）。**agent のみ** |
| `--global, -g` | グローバルモードを使用（Skill のデフォルト） |
| `--list, -l` | すべてのバックアップを一覧表示（`-p` ではプロジェクトのもの） |
| `--cleanup, -c` | 古いスナップショットと放置された未完成ディレクトリを削除（`-p` ではプロジェクトのもの） |
| `--delete <timestamp>` | 1 つのバックアップを削除。`-p` 指定時、またはプロジェクト内での `backup agents` では `.skillshare/backups/` から削除 |
| `--target, -t <name>` | 特定のバックアップを対象にする（位置引数の代替） |
| `--dry-run, -n` | 変更を加えずにプレビュー |

[ファイル履歴](#file-history)

```text
backup files [-p | -g]
backup files restore <path> <id> [--unlink] [--dry-run | -n]
backup files retention [--keep N] [--days N] [--max-mb N]
backup files cleanup [--missing] [--dry-run | -n | --confirm <token>]
backup files delete <path> <id> [--dry-run | -n | --confirm <token>]
backup files purge <path> [--dry-run | -n | --confirm <token>]
```

`backup` は位置引数として種類も受け付けます。`skillshare backup agents` は、バックアップを agent ターゲットのみに限定します。

## バックアップの構造

```
~/.local/share/skillshare/backups/
├── 2026-01-20_15-30-00/
│   ├── claude/
│   │   ├── skill-a/
│   │   └── skill-b/
│   └── cursor/
│       ├── skill-a/
│       └── skill-b/
└── 2026-01-19_10-00-00/
    └── claude/
        └── ...
```

存在する Skill ディレクトリは、ターゲットのモードによって異なります — [何がバックアップされるか](#what-gets-backed-up) を参照してください。

## 何がバックアップされるか {#what-gets-backed-up}

バックアップが保護するのは、`sync` が破壊し得るものだけです。すなわち **ターゲットには存在するがソースには存在しないローカルコンテンツ** です。

- ターゲット内の通常のファイルやディレクトリはバックアップされます
- merge モードのターゲットにあるシンボリックリンクは **スキップ** されます — これらはソース（唯一の信頼できる情報源）を指しており、すでに安全だからです。`skillshare sync` がこれらを再作成します
- それ以外のリンク（作業フォルダの Skill へ自分で張ったリンクや、ローカル Skill の中のリンク）は**リンクのまま**保存されます。リンク先のファイルはコピーされず、`restore` がリンクを作り直します

つまり:
- merge モードでは: ローカル（シンボリックリンクされていない）Skill のみがバックアップされます。sync 済みの Skill はソースに存在します
- copy モードでは: 管理下のすべての Skill ディレクトリがバックアップされます（実体ファイルであるため）
- symlink モードでは: 何もバックアップされません（ディレクトリ全体が単一のシンボリックリンクであるため）
- target フォルダーが別のツールのリンク（dotfiles manager）である場合は、リンク先のディレクトリからバックアップされます。`restore` はそのディレクトリの内容を置き換え、リンクはそのまま残します

ターゲットにシンボリックリンク、skillshare 自身の `.skillshare-manifest.json`、`.DS_Store` などの OS ファイルしか含まれていない場合、バックアップは作成されず、`backup` は「何もすることがない」と報告します — 中身のない復元ポイントは意味がないからです。

## バックアップとディスク容量 {#backups--disk-space}

スナップショットはソースをコピーしないため、サイズは小さく保たれます。[ファイル履歴](#file-history)が保存するのは、skillshare 自身が書き換えた単一のソースファイルだけです。混同しやすい 3 つの独立した仕組みがあります。

| 仕組み | 範囲 | 制御する対象 |
|-----------|-------|------------------|
| ソース内の `.gitignore` | Git のみ | Git が追跡する対象。無視されたファイルもディスク上には存在する |
| `config.yaml` の `ignore:` | `sync` | `sync` がターゲットにコピーするファイル（主に copy モード）。[sync](/docs/reference/commands/sync) を参照 |
| Backup | スナップショット | ローカルのターゲットコンテンツのみ — シンボリックリンクはたどらないため、ソースの成果物は除外される |

シンボリックリンクされた Skill は辿られないため、ソース Skill 内にある重いアーティファクト（モデルの重み、`.venv`、ブラウザプロファイル、メディアなど）は、`.gitignore` や `ignore:` に記載されているかどうかにかかわらず、スナップショットに **決して** コピーされません。

保持処理はすべての `sync` の後に、以下のデフォルトポリシーで自動的に実行されます。使用状況を手動で調べるには:

```bash
du -sh ~/.local/share/skillshare/backups   # ディスク上の合計サイズ
skillshare backup --list                   # スナップショットごとのサイズ
skillshare backup --cleanup --dry-run      # 放置された未完成ディレクトリを含めてクリーンアップをプレビュー
```

Copy モードのターゲットは、スナップショットが依然として大きくなり得る唯一のケースです。これらは実体ファイルであるため、Skill ディレクトリ配下のあらゆるものがコピーされます。ランタイムキャッシュや大きなアーティファクトは Skill ツリーの外に置くか、`ignore:` で除外して、そもそもターゲットに届かないようにしてください。

## Agent のバックアップ {#agent-backup}

Agent には、Skill のバックアップと並行して動作する独自のバックアップフローがあり、知っておくべき 2 つの違いがあります。

**エントリの命名。** Agent のバックアップは、各タイムスタンプディレクトリ内の `<target>-agents/` に、Skill のバックアップと並んで保存されます。例えば、`skillshare backup --all` の後のレイアウトは次のようになります。

```
~/.local/share/skillshare/backups/2026-01-20_15-30-00/
├── claude/          # Skills backup for claude
├── claude-agents/   # Agents backup for claude
└── cursor/
```

各フォルダの隣にある小さな隠しファイル（`.claude-agents.origin.json` など）には、skills と agents のどちらの内容か、どのフォルダから作成されたかが記録されます。`restore` はこれを使い、[別のフォルダに復元する前に確認します](/docs/reference/commands/restore#other-folder)。

**プロジェクトモードは Skill と逆になります。** プロジェクトモード（`-p`）では、`backup` は Skill ターゲットのバックアップを拒否しますが、agent ターゲットのバックアップは **行います**。`agents` フィルタを忘れると、次のエラーが表示されます。

```
backup is not supported in project mode (except for agents)
```

そのため、プロジェクトモードでは `skillshare backup -p agents` または `skillshare backup -p --all` のいずれかを指定する必要があります。`--list -p` と `--cleanup -p` は指定不要で、`.skillshare/backups/` を対象にします。

```bash
skillshare backup agents                  # すべての agent ターゲット（グローバル）
skillshare backup agents claude           # claude の agent のみ
skillshare backup agents -p               # プロジェクトの agent ターゲット
skillshare backup --all                   # 一度に Skill と agent の両方
```

agent のリソースモデルについては [Agents](/docs/understand/agents) を、復旧については [restore](/docs/reference/commands/restore) を参照してください。

## 関連項目

- [restore](/docs/reference/commands/restore) — バックアップから復元
- [sync](/docs/reference/commands/sync) — 自動的にバックアップを作成
- [target remove](/docs/reference/commands/target) — 自動的にバックアップを作成
