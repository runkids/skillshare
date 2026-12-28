---
sidebar_position: 3
---

# restore

バックアップから target を復元します。

```bash
skillshare restore                                     # 対話式 TUI（参照 + 復元）
skillshare restore claude                              # 最新のバックアップ
skillshare restore claude --from 2026-01-19_10-00-00   # 特定のバックアップ
skillshare restore claude --dry-run                    # プレビュー
```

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
    CMD["skillshare restore claude"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

入れ替えに失敗した場合、元に戻そうとします。戻せなければエラーに元のデータの場所が表示されます。

新しいバックアップにはリソースの種類と対象ディレクトリのフィンガープリントが記録されます。種類やディレクトリが異なる場合、`--force` を付けても復元できません。古いバックアップにはこのチェックがないため、特にターゲット名を再利用した場合は復元前に内容を確認してください。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--all` | skills と agents の両方を復元 |
| `--project, -p` | project mode を使用（`.skillshare/backups/`）；**agents のみ** |
| `--global, -g` | global mode を使用（skills のデフォルト） |
| `--from, -f <timestamp>` | 特定のバックアップから復元 |
| `--force` | 確認なしで上書き |
| `--dry-run, -n` | 変更を加えずにプレビュー |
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
skillshare restore claude

# 特定のバックアップから復元
skillshare restore claude --from 2026-01-19_10-00-00

# 復元をプレビュー
skillshare restore claude --dry-run

# 強制復元（確認をスキップ）
skillshare restore claude --force
```

## 復元後

`restore` は target ディレクトリをスナップショットの内容で置き換えます。バックアップには sync された Skill へのリンクが含まれないため（[What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up) を参照）、それらを戻すには、その後に `sync` を実行してください。

```bash
skillshare restore claude    # バックアップからローカルコンテンツを復元
skillshare sync              # sync された Skill のシンボリックリンクを再作成
```

復元されたローカルファイルは通常のファイルになり、自分で作成したリンクはリンクとして戻ります。target がローカルの Skill しか保持していなかった場合は、restore だけで十分です。

## ユースケース

### 誤削除

Skill を誤って削除してしまった場合:

```bash
skillshare restore claude --from 2026-01-19_10-00-00
```

### 変更を元に戻す

sync が失敗した場合:

```bash
skillshare restore claude  # sync 前の状態に戻す
```

### テスト

古い Skill バージョンをテストするために復元します。

```bash
skillshare restore claude --from 2026-01-15_10-00-00
# 古い skills をテスト...
skillshare sync  # 現在の状態に戻す
```

### Agent の復元

Agent の restore は skill の restore と同様に動作しますが、`backup agents`（および `sync agents` の前に実行される自動バックアップ）によって作成された並行する `<target>-agents` バックアップエントリに対して操作します。

```bash
skillshare restore agents claude                       # claude の最新 agent バックアップ
skillshare restore agents claude --from 2026-01-19_10-00-00
skillshare restore agents claude -p                    # Project agents
skillshare restore --all claude -p                     # Project agents のみ
skillshare restore --all claude                        # skills + agents を一度に
```

`--all -g` では、skills と agents のどちらかにバックアップがない場合、その側は復元対象なしと表示され、もう一方の復元はそのまま実行されます。たとえば、同期された skills へのリンクだけを持つ target には skills のバックアップがありません。どちらのバックアップもない場合にのみ、コマンドは失敗します。設定済みの skills target が agent バックアップと同じ名前（例: `claude-agents`）の場合、global の agent 復元はこの曖昧なエントリを拒否し、エラーを報告します。

project mode では、restore は backup と同様に agents のみを操作します。`agents` または `--all` を使用してください。両方とも省略すると次のエラーになります。

```
restore is not supported in project mode (except for agents)
```

`skillshare backup --list` でバックアップを一覧表示する際、agent バックアップは `-agents` サフィックス（例: `claude-agents`）付きの別エントリとして表示されます。

## 関連項目

- [backup](/docs/reference/commands/backup) — バックアップの作成と管理
- [sync](/docs/reference/commands/sync) — 復元後に再 sync
- [Agents](/docs/understand/agents) — Agent リソースモデル
