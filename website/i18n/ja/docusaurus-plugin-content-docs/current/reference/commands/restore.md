---
sidebar_position: 3
---

# restore

バックアップから target を復元します。

```bash
skillshare restore                                            # 対話式 TUI（参照 + 復元）
skillshare restore claude --force                             # 最新のバックアップ
skillshare restore claude --from 2026-01-19_10-00-00 --force  # 特定のバックアップ
skillshare restore claude --dry-run                           # プレビュー
```

target フォルダにすでにファイルがある場合、`--force` を付けないと `restore` は停止します。`--force` はフォルダ全体を置き換えるため、バックアップ後に追加したファイルは削除されます。先に `--dry-run` を付けて実行し、使われるバックアップを確認してください。`symlink` モードの target では `--force` は不要です。

## 使うタイミング

- sync が失敗し、target を以前の状態に戻す必要がある
- 誤って target から Skill を削除してしまった
- バックアップバージョンを対話的に参照し、現在の状態と比較する

## 対話式 TUI

TTY 上で引数なしの `skillshare restore` を実行すると、まずバックアップとゴミ箱のどちらから復元するかを尋ねます。バックアップを選ぶと、ターゲットを選んでそのバックアップバージョンを閲覧できます。各バージョンには日付、サイズ、現在のターゲットと比べて追加・削除される項目が表示され、古いバージョンをここから削除することもできます。ゴミ箱を選ぶと trash TUI が開きます。キーは画面下部に表示されます。

TUI をスキップしてプレーンなバックアップ一覧を表示するには `--no-tui` を使用します。

## 実行内容

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

入れ替えに失敗した場合、元に戻そうとします。戻せなければエラーに元のデータの場所が表示されます。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all` | skills と agents の両方を復元 |
| `--project, -p` | project mode を使用（`.skillshare/backups/`）；**agents のみ** |
| `--global, -g` | global mode を使用（skills のデフォルト） |
| `--from, -f <timestamp>` | 特定のバックアップから復元 |
| `--force` | target フォルダの中身を置き換える。フォルダが空でない場合は必須 |
| `--yes, -y` | 別のフォルダから作成されたバックアップを確認なしで復元（[別のフォルダのバックアップ](#other-folder)を参照） |
| `--dry-run, -n` | 変更を加えずにプレビュー（`--force` は不要） |
| `--no-tui` | 対話式 TUI をスキップし、バックアップ一覧を表示 |

`restore` は位置引数として kind も受け付けます: `skillshare restore agents claude` は `claude` target の agent バックアップを復元します。

## バックアップを探す

利用可能なバックアップを一覧表示します。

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

## 例

```bash
# 最新のバックアップから復元
skillshare restore claude --force

# 特定のバックアップから復元
skillshare restore claude --from 2026-01-19_10-00-00 --force

# 復元をプレビュー
skillshare restore claude --dry-run
```

## 復元後

`restore` は target ディレクトリをスナップショットの内容で置き換えます。バックアップには sync された Skill へのリンクが含まれないため（[What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up) を参照）、それらを戻すには、その後に `sync` を実行してください。

```bash
skillshare restore claude --force  # バックアップからローカルコンテンツを復元
skillshare sync                    # sync された Skill のシンボリックリンクを再作成
```

復元されたローカルファイルは通常のファイルになり、自分で作成したリンクはリンクとして戻ります。target がローカルの Skill しか保持していなかった場合は、restore だけで十分です。

## 別のフォルダのバックアップ {#other-folder}

各バックアップには、作成元のフォルダが記録されます。target のパスが変わった、または同じ名前が別のプロジェクトに使われたなどの理由で、target が今は別のフォルダを指している場合、`restore` は両方のフォルダを表示し、置き換える前に確認します。`--force` はこの確認の回答にはなりません。`--yes` で回答でき、ターミナルのないスクリプトでは `--yes` が必要です。

```bash
skillshare restore claude --dry-run # 確認せずに両方のフォルダを表示
skillshare restore claude --force --yes     # 新しいフォルダに復元
```

`.skillshare/` フォルダごと移動または名前変更したプロジェクトは、同じフォルダとして扱われます。この記録が導入される前のバックアップは、確認なしで復元されます。

## ユースケース

### 誤削除

Target のフォルダにしかなかった Skill を誤って削除してしまった場合:

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

`merge` モードでは Sync された Skill はリンクにすぎないため、バックアップには含まれません。Git で復旧するか、`skillshare uninstall` を実行した場合は [trash](/docs/reference/commands/trash) から復元してください。`copy` モードではバックアップにコピーが含まれますが、`restore` が戻す先は Target で、source ではありません。

### 変更を元に戻す

sync が失敗した場合:

```bash
skillshare restore claude --force  # sync 前の状態に戻す
```

### テスト

古い Skill バージョンをテストするために復元します。先に現在の状態をバックアップしてください。`--force` は古いバックアップの後に追加したファイルを削除し、`sync` だけでは元に戻りません。`backup` で保存するものがなかった場合、2 回目の復元は不要です。

```bash
skillshare backup claude  # 表示されるタイムスタンプを控える
skillshare restore claude --from 2026-01-15_10-00-00 --force
# 古い skills をテスト...
skillshare restore claude --from <new-timestamp> --force
skillshare sync  # 現在の状態に戻す
```

### Agent の復元

Agent の restore は skill の restore と同様に動作しますが、`backup agents`（および `sync agents` の前に実行される自動バックアップ）によって作成された並行する `<target>-agents` バックアップエントリに対して操作します。

```bash
skillshare restore agents claude --force               # claude の最新 agent バックアップ
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
skillshare restore agents claude -p --force            # Project agents
skillshare restore --all claude -p --force             # Project agents のみ
skillshare restore --all claude --force                # skills + agents を一度に
```

`--all -g` では、skills と agents のどちらかにバックアップがない場合、その側は復元対象なしと表示され、もう一方の復元はそのまま実行されます。たとえば、同期された skills へのリンクだけを持つ target には skills のバックアップがありません。どちらのバックアップもない場合にのみ、コマンドは失敗します。

`claude` の agents と、`claude-agents` という名前の target の skills は、同じ名前で保存されます。各バックアップにはどちらの内容かが記録され、`restore` が一方をもう一方として使うことはありません。この記録が導入される前のバックアップは、両方の target が設定されている間は拒否され、ファイルのコピー元となるフォルダがエラーに表示されます。

project mode では、restore は backup と同様に agents のみを操作します。`agents` または `--all` を使用してください。両方とも省略すると次のエラーになります。

```
restore is not supported in project mode (except for agents)
```

`skillshare backup --list` でバックアップを一覧表示する際、agent バックアップは `-agents` サフィックス（例: `claude-agents`）付きの別エントリとして表示されます。そのような名前の target の skills は `claude-agents (skills)` と表示されます。

## 関連項目

- [backup](/docs/reference/commands/backup) — バックアップの作成と管理
- [sync](/docs/reference/commands/sync) — 復元後に再 sync
- [Agents](/docs/understand/agents) — Agent リソースモデル
