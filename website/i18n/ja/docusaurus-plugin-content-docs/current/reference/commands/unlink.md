---
sidebar_position: 3
---

# unlink

[`skillshare link`](./link.md) で作成したリンク、または Skill の source にある第1階層のリンクを削除します。trash に移動するのはリンクだけで、リンク先のフォルダは残ります。

```bash
skillshare unlink _dev-skills              # リンクを削除
skillshare unlink dev-skills               # 同じリンク（先頭の _ は省略可能）
skillshare unlink _team -p                 # project の source のリンクを削除
skillshare unlink -- -local                # - で始まる名前の前でオプション解析を終了
```

## 使うタイミング

- リンクしたチェックアウトを、そのファイルに触れずに使うのをやめる
- 別の名前でリンクし直す前にリンクを削除する

```text
$ skillshare unlink _dev-skills
✓ Unlinked _dev-skills → trash, kept 7 days; its target is untouched

Next
  skillshare sync                                remove its skills from your targets
  skillshare trash restore _dev-skills --global  undo
```

## 実行内容

`unlink` はリンクのエントリのみを trash に移動します。リンク先フォルダーの直下に `SKILL.md` がある場合も同じです。`<name>` が `_` で始まらず source に完全一致するエントリがない場合、`_` を付けた第1階層のリンク `_<name>` を対象にします（指定した名前の既存エントリが優先されます）。この省略形は CLI 専用です。ダッシュボードでは選択したリンクだけを削除します。復元には保存名を使います（例：`skillshare trash restore _dev`）。trash にはそれが `link → <target>` として一覧表示され、`skillshare trash restore <name>` はリンク（またはジャンクション）を再作成し、リンク先のコピーにはしません。その後 `skillshare sync` を実行すると、その Skill が target から削除されます。 `unlink` はそのリンク名とその配下のインストール記録、監査の承認記録、target の上書き設定も削除します。リンク先の内容は変更しません。Project mode では `config.yaml` のエントリと `skills.lock.json` の固定は残るため、宣言済みの Skill のフォルダーがなければ、後の `install -p` で再びインストールされることがあります。同じ名前でリンクした別のフォルダーに入ることもあります。このようなエントリと固定を削除するには、その名前で別のフォルダーをリンクする前に `skillshare uninstall <name>/<skill> -p` を実行して確認に答えてください。スクリプトでは `--force` を付けないと削除されません。同じフォルダーを記録ごとリンクし直すには、`link` ではなく `skillshare trash restore <name>` を使ってください。

リンクを trash に移動した後でメタデータの削除に失敗すると、CLI とダッシュボードは記録が残っている可能性を警告します。リンクの削除は完了しています。存在しないリンクへの操作を再試行せず、再インストール前にメタデータのエラーを解決してください。

第1階層のリンクではない名前は拒否されるため、通常の Skill やフォルダを削除することはありません。

```text
$ skillshare unlink my-skill
✗ cannot unlink my-skill: my-skill is not a link
```

| 理由 | 原因 |
|--------|-------|
| `<name> not found in source` | その名前のものが source の直下にない |
| `<name> is not a link` | エントリが通常のディレクトリまたはファイルである。[`uninstall`](./uninstall.md) を使用してください |
| `"<name>" is not a first-level name` | 名前にパス区切り文字が含まれている、または `.` / `..` である |

プロジェクトモードでは、同名のスキルまたは追跡リポジトリが設定に残っていない限り、リンクの解除時に管理対象の `.gitignore` ルールを削除します。リンクの復元時にルールも再作成します。

## オプション

| フラグ | 説明 |
|------|-------------|
| `--project, -p` | カレントディレクトリの project レベルの config を使用 |
| `--global, -g` | global config を使用（`~/.config/skillshare`） |
| `--` | オプションの終わり。`-` で始まる名前を指定できる |
| `--help, -h` | ヘルプを表示 |

## 関連項目

- [link](./link.md) — リンクを作成
- [trash](./trash.md) — 削除したリンクを復元
- [Configuration — `follow_source_links`](../targets/configuration.md#follow_source_links) — discovery の動作とリンク経由の書き込み
