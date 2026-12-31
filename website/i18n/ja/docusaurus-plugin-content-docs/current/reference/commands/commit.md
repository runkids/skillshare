---
sidebar_position: 1
---

# commit

source skills をプッシュせずにローカルの git commit を作成します。

```bash
skillshare commit                         # デフォルトメッセージでコミット
skillshare commit -m "Update skill"       # カスタムメッセージ
skillshare commit --dry-run               # プレビュー
```

## 使うタイミング

- Skill の編集を試す前にローカルのチェックポイントを保存する
- リモートが設定されていないマシンや source リポジトリで変更をコミットする
- マシン間で変更を共有せず、ローカルの履歴を分けて管理する

**コミット**と**プッシュ**の両方を git remote に対して行いたい場合は [`push`](./push.md) を使ってください。

## 実行内容

```mermaid
flowchart TD
    CMD["skillshare commit"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    CMD --> CHECK --> STAGE --> COMMIT
```

Git 未追跡の `.skillignore.local` と `.agentignore.local` はローカルに残ります。追跡済みなら変更も含まれます。ドライランでも先にマージの競合を解消してください。

Skillshare は Python キャッシュ（`__pycache__/` と `*.pyc`）を警告なしで除外します。次のコミットでこのパターンに一致する通常ファイルの追跡を解除し、ローカルのコピーは残します。他のマシンでは pull 時にコピーが削除されることがあります。

スキルフォルダー内に Git が無視する未追跡ファイルがある場合、ドライランでも警告に最大 5 件のパスが表示されます。これらのファイルはローカルに残ります。別のマシンでも必要な場合は、スキルの `.gitignore` と Git のグローバルな除外設定を確認してください。

`commit` は 設定した Git リポジトリ内の対象の変更（書き込みの中断で残ったフォルダーを除く）を stage し、git commit を作成します。remote は不要で、`git push` は一切実行されません。マージに未解決のコンフリクトがある間、`commit` は停止して該当ファイルを表示します。先に `git add` と `git commit` でマージを完了してください。

## オプション

| フラグ | 説明 |
|------|-------------|
| `-m, --message <msg>` | コミットメッセージ（デフォルト: "Update skills"） |
| `--dry-run, -n` | 変更を加えずにプレビュー |

## Git Root スコープ {#git-root-scope}

`commit` は `git_root` の設定フィールド（デフォルト: `skills` source）で選択されたディレクトリに対して動作します。バージョン管理対象のディレクトリを変更するには `skillshare init --git-root <scope>` を使用します。有効なスコープ:

| スコープ | ディレクトリ |
|-------|-----------|
| `skills`（デフォルト） | Skills source（`~/.config/skillshare/skills/`） |
| `agents` | Agents source（`~/.config/skillshare/agents/`） |
| `extras` | Extras source（`~/.config/skillshare/extras/`） |
| `root` | 設定ルート（`~/.config/skillshare/`）— skills + agents + extras を 1 つのリポジトリでバージョン管理 |

`git_root` を変更したのに git リポジトリが別のスコープのディレクトリに残っている場合、`commit` は "Git root mismatch" エラーを表示し、修正方法を示します。`git_root` をリポジトリのあるスコープに戻すか、可能な場合は、設定されているスコープで新しいリポジトリを開始します。詳細は [Changing the scope after init](/docs/reference/targets/configuration#git-root) を参照してください。

Source（Skill、Agent、extras、または `sources.mcp` が指す `mcp.yaml`）をこの Git リポジトリの外へ移動した場合、コミットするとそのファイルがリポジトリから削除されるときは、`commit` は何もステージせずに中止します。`--dry-run` にも適用されます。[対処方法](/docs/troubleshooting/common-errors#source-moved-out-of-git)を参照してください。

`git_root` が `extras` または `root` の場合、メモリーノートや指示ファイルに認証情報が含まれているように見えると、`commit` は `--dry-run` でも中止します。ファイル名は示しますが、値は表示しません。値を取り除き、失効させてください。自分で実行する Git コマンドは確認されません。[機密情報](./extras.md#sensitive-information)を参照してください。

## 前提条件

skills source ディレクトリが git リポジトリである必要があります。

```bash
skillshare init
```

source が git リポジトリでない場合、`commit` はセットアップのヒントを表示し、ファイルを変更せずに終了します。

## 例

```bash
# デフォルトメッセージでコミット
skillshare commit

# カスタムメッセージでコミット
skillshare commit -m "Update review skill"

# コミットせずにステージされたファイルとメッセージをプレビュー
skillshare commit --dry-run
```

## 関連項目

- [push](./push.md) — コミットして git remote にプッシュ
- [pull](./pull.md) — remote からプルして targets に sync
- [status](./status.md) — git と sync の状態を確認
