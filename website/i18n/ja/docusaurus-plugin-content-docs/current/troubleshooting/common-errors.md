---
sidebar_position: 2
---

# よくあるエラー

エラーメッセージとその解決方法です。

## Config エラー

### `config not found: run 'skillshare init' first`

**原因:** Config ファイルが存在しません。

**解決策:**
```bash
skillshare init
```

カスタムパスにしたい場合は `--source` を追加してください。
```bash
skillshare init --source ~/my-skills
```

---

### `relative source folder in <config.yaml> (...)` {#relative-source-folder}

**原因:** グローバルの `config.yaml` で source フォルダーが相対パスになっています。相対パスは `skillshare` を実行する場所によって別のフォルダーを指し、別のリポジトリの `skills/` になることもあります。v0.38.9 までの `init --source ./skills` は、エージェントのフォルダーも含めてこの形で保存していました。修正するまで、`sync` や `install` など source フォルダーを使うコマンドは停止し、ダッシュボードも起動しません。

**解決策:** メッセージに示されたファイルを開き、挙げられた各パスを絶対パスか `~/` で始まるパスに変更します。保存されていた相対パスの起点は、`init` を実行したフォルダーです。その後 `skillshare sync` を実行します。

`symlink` モードでは、`sync` が `too many levels of symbolic links` で失敗することがあります。その場合は、メッセージに示されたリンク(`~/.claude/skills` など)を削除して、もう一度同期してください。

```yaml
# 誤り: 現在のフォルダーによって変わる
sources:
  skills: ./skills
  agents: agents

# 正しい
sources:
  skills: ~/dotfiles/skills
  agents: ~/dotfiles/agents
```

---

### `failed to load project config: ...`

**原因:** `.skillshare/config.yaml` は存在するがパースできません（不正な YAML、型の間違いなど）。
変更を伴うコマンド（`uninstall`、`new`、`enable`/`disable`、`check`）は、カスタムの `sources`
設定がある場合にデフォルトの `.skillshare/skills/` ディレクトリを誤って操作しないよう、
この状態では処理を拒否します。

**解決策:** YAML を修正してコマンドを再実行してください。よくある問題:

```yaml
# 誤り — targets はリストでなければならない
targets: {}

# 正しい
targets: []
```

```yaml
# 誤り — skills はリストでなければならない
skills: my-skill

# 正しい
skills:
  - name: my-skill
    source: github.com/org/my-skill
```

任意の YAML リンターでファイルを検証するか、`.skillshare/backups/` があれば一時的にそこから
復元してください。

---

### `target "<name>": skills target path X overlaps skills source Y`

**原因:** `sources.skills` が、ある Target の Skill パスと同じディレクトリに解決されている
（または一方がもう一方を含んでいる）。例えば `sources.skills: .claude/skills` を `claude`
Target と一緒に設定すると、両方が `.claude/skills/` を指すことになります。このガードが
なければ、`sync --force` は Source を Target ディレクトリとして扱い、その内容を削除して
しまいます。

**解決策:** どの Target ともエイリアスにならない Source パスを選んでください。よくある安全な
選択肢:

```yaml
# プロジェクトのドキュメントと同じ場所に置く
sources:
  skills: ./docs/skills

# .skillshare/ 配下に維持する（デフォルト — sources キーを完全に削除する）
```

同じチェックが、Agent の Target パスに対する `sources.agents` にも適用されます。

---

### `target folder X is the same folder as the source Y`

**原因:** Target フォルダと Source が、ディスク上で同じフォルダになっています。多くの場合、Source が
そのフォルダへの symlink になっているためです。中の項目を置き換えると唯一のファイルが消えてしまう
ため、`sync` はその Target を変更する前に停止します。`--force` や `--dry-run` を付けても同じです。
symlink モードでは、一方のフォルダがもう一方の中にある場合も停止します
（`target folder X overlaps the source Y`）。このチェックは Skill、Agent、Extras が対象で、
グローバルモードとプロジェクトモードの両方で働きます。

**解決策:** Source 専用のフォルダを用意してください。Source のリンクを実際のフォルダに置き換え、
ファイルをそこへ移動します。ツールに今のフォルダをそのまま読ませたい場合は、代わりに
`skillshare target remove <name>` で Target を削除してください。Extras の場合は
`skillshare extras remove <name>` を使います。

`target entry X holds the source of that skill` と `target file X is the same file as the source Y` は、同じ問題が
1 つの Skill または 1 つのファイルで起きたことを示します。

---

### `source entry X links into the target folder Y`

**原因:** symlink モードでは、`sync` は Target フォルダ全体を Source へのリンクに置き換えます。
Source 内の項目がそのフォルダの中身へのリンクになっているため、リンク先のファイルも一緒に削除されて
しまいます。

**解決策:** Source 内のリンクを、リンク先のファイルそのものに置き換えるか、その Target で `merge` または
`copy` モードを使ってください。

extension を使う場合の `X is the source file itself, which the converted file would overwrite` も同じ方法で解決できます。
リンクを実際のファイルに置き換えてください。Target フォルダ自体がリンクの場合は、そのリンクを削除します。

---

## Target エラー

### `invalid path: path does not exist`

**原因:** Skill ディレクトリがまだ存在しません。

**解決策:**
```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### `path doesn't end with 'skills' or 'skill'`

**原因:** パスが規約に従っていないという警告。

**解決策:** これはエラーではなく警告です。意図的なパスであればそのまま進めるか、修正してください。
```bash
skillshare target add myapp ~/.myapp/skills  # 推奨
```

### Target ディレクトリに既存のファイルがある

**原因:** Target に上書きされる可能性のある既存のファイルがある。

**解決策:**
```bash
skillshare backup
skillshare sync
```

---

## Sync エラー

### `deleting a symlinked target removed source files`

**原因:** symlink モードの Target に対して `rm -rf` を実行した。

**解決策:**
```bash
# git が初期化されている場合
cd ~/.config/skillshare/skills
git checkout -- .
```

`skillshare restore` ではファイルは戻りません。restore が書き込むのは Target のフォルダで source ではなく、symlink モードの Target はリンクにすぎないため `backup` は何も保存しません。この削除から source を守れるのは Git だけです。trash に残るのは skillshare 自身が削除したもの（`uninstall` や `update --prune` など）で、手動やリンク経由で削除したものは残りません。

**予防策:** 手動で削除する代わりに `skillshare target remove` を使用してください。

### `sync` が同じ変更を表示し続ける {#sync-keeps-showing-the-same-changes}

**原因:** 2 つの Target が、`include` / `exclude` フィルター、`mode`、`target_naming` のいずれかが異なる状態で（両方の Target が `symlink` モードの場合はフォルダ全体をリンクするため、フィルターと命名は影響しません）同じフォルダに Skill を Sync している。各 Sync が一方の Target の設定どおりにフォルダを書き直し、もう一方の結果を打ち消す（フィルター対象の Skill の追加や削除、名前の変更、リンクとコピーの切り替え）ため、フォルダの状態が安定しません。`sync` は該当する Target を表示します:

```
! codex and universal sync skills to ~/.agents/skills with different settings, so each sync undoes the other
  keep one: skillshare target codex --skills=false
```

**解決策:** 一方の Target にフォルダへの書き込みを任せ、もう一方の Skill をオフにしてください。その Target の agents、MCP サーバー、instructions は引き続き管理され、ツールは共有フォルダ内の Skill を引き続き読み込みます:

```bash
skillshare target codex --skills=false --dry-run
skillshare target codex --skills=false
```

ダッシュボードの **Sync** ページにも同じ警告が表示され、その Target の Skill の Sync を停止するボタンがあります。両方の Target に同じフィルター、mode、target naming を設定する方法でも解決できます。

そのうち一方が Skill を宣言していない登録済みプロジェクトの Target の場合、何も書き込みませんが sync のたびにフォルダーを prune するため、`sync` はそのことを示します。解決策は他の Target を止めることです：

```
! app@claude syncs no skills to ~/work/app/.claude/skills, so each sync prunes what mine links there
  keep one: skillshare target mine --skills=false
```

登録済みプロジェクトの Target（`<project>@<tool>`）には個別の Skill スイッチがありません。プロジェクトの skills 設定がすべての Target に適用されるためです。その場合のコマンドは、そのツールだけをプロジェクトから外す `skillshare project edit <root> --target <残りのツール>` か、それがプロジェクト唯一の Target なら `skillshare project edit <root> --no-skills` です。

### `sync seems stuck or slow`

**原因:** skills ディレクトリ内に大きなファイルがある。

**解決策:** ignore パターンを追加してください。
```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

### Sync 中の `no space left on device` / `ENOSPC`

**原因:** 何かがボリュームを圧迫している。まずバックアップディレクトリを確認し、次に Source を
確認してください。

**解決策:**
```bash
df -h ~                                     # ボリュームが満杯であることを確認する
du -sh ~/.local/share/skillshare/backups    # バックアップの使用量
du -sh ~/.config/skillshare/skills          # Source の使用量
```

バックアップが大きい場合は整理してください — 保持ポリシーは各 `sync` の後に自動的に実行されますが、
それ以前に肥大化したディレクトリはオンデマンドでクリアできます。

```bash
skillshare backup --cleanup --dry-run   # プレビュー
skillshare backup --cleanup
```

ボリュームが100%に張り付いている場合、少し空き容量ができるまで `rm` が「Permission denied」で
失敗することがあります。まず大きなファイルを1つ解放してから、整理してください。

**Source** が大きい場合、そのアーティファクトは Skill の中にあります。バックアップはそれらを
コピーしません（シンボリックリンクされた Skill はスキップされる）が、copy モードのすべての Target
はコピーします。ランタイムキャッシュ、モデルの重み、ブラウザプロファイルは Skill ツリーの外に
移動するか、`ignore:` で除外してください。

バックアップの範囲が `.gitignore` や `ignore:` とどう違うかについては
[Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space) を参照してください。

---

### `the managed block of <source> in <target> was edited by hand`

残したい変更をソースファイルにコピーしてから、ターゲットのブロックを開始・終了マーカーごと削除し、再度同期してください。

## Extras エラー {#extras-errors}

これらは `prepend` または `append` モードの単一ファイル extras で発生します。これらのモードは、source の内容を Target ファイル内の管理ブロックに保持します。[単一ファイルの Extras](/docs/reference/commands/extras#single-file-extras) を参照してください。

### `the managed block of <source> in <target> was edited by hand`

**原因:** ブロックのマーカーに挟まれたテキストが、skillshare が書き込んだ内容と一致しません。`prepend` と `append` モードでは、sync は編集を上書きせずに停止します。Target がシンボリックリンクの場合は、別のモードに切り替えた後も sync が停止します。バックアップにはリンクしか保存されないためです。

**解決策:** 編集を残すには source ファイルにコピーします。次に、両方のマーカーを含めてブロックを Target から削除し、再度 sync してください。この方法はすべてのモードで使えます。

Target が `prepend` または `append` モードの共有 `AGENTS.md` では、ダッシュボードの **AGENTS.md** タブで代わりに実行できます。**編集を取り込む** は編集を共有ファイルに入れ、**元に戻す** は編集を破棄します（プロジェクトでは **ブロックを … に取り込む** と **… でブロックを書き直す**）。CLI や config ですでにモードを切り替えた場合は、先に同じ方法で元に戻してください。

```bash
skillshare extras <name> --mode append --target <path>   # または prepend
```

### `<target> has a damaged managed block`

**原因:** ブロックのマーカーが手動で削除または変更されました。たとえば終了マーカー `<!-- /skillshare:extra -->` が削除された場合です。skillshare はブロックとあなた自身の行を区別できないため、その Target では sync、モード変更、復元がすべて停止します。

**解決策:** 欠けているマーカーを戻すか、開始マーカーを含むブロック全体を削除してから、再度 sync してください。

### `<target> ends inside an open code fence`

**原因:** Target ファイルが、閉じられていない Markdown コードブロックの中で終わっています（対になる行のない ```` ``` ```` 行）。その後ろに追加したブロックはコードとして読まれてしまいます。

**解決策:** Target ファイルのコードブロックを閉じるか、その Target では `prepend` を使ってください。

### `<source> has lines that read as skillshare block markers`

**原因:** source ファイルに、コードブロックの外の `<!-- /skillshare:extra -->` のような、ブロックマーカーに見える行があります。ブロックに書き込むと、ブロックがそこで終わってしまいます。

**解決策:** その例をフェンス付きコードブロックに入れるか、その行を変更してください。

---

## Git エラー

### `Could not read from remote repository`

**原因:** SSH キーが設定されていない、またはリモート URL が間違っている。

**解決策:**
```bash
# SSH アクセスを確認する
ssh -T git@github.com

# SSH が設定されていない場合は代わりに HTTPS を使う
git -C ~/.config/skillshare/skills remote set-url origin https://github.com/you/my-skills.git

# または SSH キーを設定する
ssh-keygen -t ed25519 -C "you@example.com"
# その後、公開鍵を GitHub → Settings → SSH keys に追加する
```

### `Remote may have newer changes`

**原因:** リモートリポジトリがローカルより先行している。

**解決策:**
```bash
skillshare pull   # まずリモートの変更を取得する
skillshare push   # これで push できる
```

### `local changes must be pushed or stashed before pulling`

ソースリポジトリに未コミットの変更があります。変更を確認してから `skillshare push` を実行し、`skillshare pull` を再試行してください。変更をローカルに残す場合は、CLI に表示されたリポジトリで `git stash -u` を実行し、pull 後に同じ場所で `git stash pop` を実行します。

### `pull stopped: this machine and the remote both changed ...`

**原因:** 同じファイルが2台のマシンで編集された。`pull` はマージを取り消したため、リポジトリは変更されていない。`.metadata.json` だけの競合ではこのエラーは起きない（自動で解決される）。

**解決策:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # マージをやり直し、競合を残す
# 競合したファイルを編集する
git add .
git commit --no-edit
skillshare push
skillshare sync
```

### `Git had no identity`

**原因:** `skillshare init` が source repo を作成したとき、git に `user.name` / `user.email` が設定されていなかった。skillshare は commit できるよう、その repo 自身の設定にフォールバック（`skillshare@local`）を書き込みます。repo の設定は `git config --global` より優先されるため、後から global の identity を設定しても置き換わりません。

自分で作成した repo は変更されません。skillshare がフォールバックを使うのは最初の 1 回の commit だけです。

**解決策:** その repo で identity を設定します（パスはメッセージに表示されたものを使ってください。以下はデフォルト）:
```bash
git -C ~/.config/skillshare/skills config user.name "Your Name"
git -C ~/.config/skillshare/skills config user.email "you@example.com"
```

または repo の設定を削除して global の identity を使います: `git -C ~/.config/skillshare/skills config --unset user.name`（`user.email` も同様）。

### `Git root mismatch`

**原因:** `config.yaml` の `git_root` が git リポジトリのないスコープディレクトリを指しているが、
別のスコープディレクトリにはリポジトリがある。これは、`config.yaml` の `git_root` を直接
編集した場合や、既存のリポジトリが `root` にある場合の `skills` のように、すでに別のリポジトリの内側にある
ディレクトリに対して `skillshare init --git-root <scope>` を実行した場合に発生します。後者では、このコマンドはそこに
新しいリポジトリを作成しません。スコープの切り替えは「別のディレクトリのバージョン管理を開始する」
ことであり、「既存の履歴を移動する」ことではありません。
[`git_root`](/docs/reference/targets/configuration#git-root) を参照してください。

**解決策:** `git_root` を戻して履歴を保持するか、新しいリポジトリを開始してください。
```bash
# 既存のリポジトリを履歴ごと使い続ける: config.yaml の git_root を戻す
#   git_root: <scope-that-has-the-repo>

# または設定されているスコープに新しいリポジトリを開始する（履歴なし）
skillshare init --git-root <scope>
```

スコープディレクトリが別のリポジトリの内側にある場合、エラーに `skillshare init` のオプションは表示されません。
そこで新しく開始するには、init コマンドの前に `git init "<scope-dir>"` を実行してください。必要な Git の identity も含め、
詳細は [init 後にスコープを変更する](/docs/reference/targets/configuration#git-root) を参照してください。

### `tracked repository clone is missing`

**原因:** Tracked リポジトリが `.metadata.json` に宣言されているが、clone されたディレクトリ
（例: `skills/_team-skills/`）がローカルに存在しない。これは、Tracked リポジトリのディレクトリが
意図的に管理された `.gitignore` ブロックに列挙されているため、新しいマシンで skillshare の Source
リポジトリを clone した後によく発生します。

**解決策:** メタデータから欠けている Tracked リポジトリの clone を復元してください。
```bash
skillshare install
skillshare sync
```

プロジェクトモードの場合:
```bash
skillshare install -p
skillshare sync -p
```

`status --json`、`check`、`update`、`doctor --json` はこの状態を報告し、`skillshare install` を
提案します。

Global の checkout を手動で削除しても、宣言と監査の承認記録は残ります。再び使いたい場合だけ、ソースにアクセスでき、復元先が空いているか、[`.git` のないリポジトリのファイル](#tracked-files-without-git)がある状態で復元してください。ソースにアクセスできなくても、宣言を削除できます。

```bash
skillshare uninstall _team-skills -g
```

通常のフォルダや Git checkout ではないリンクがパスを占めている場合は、`devops/_team-skills` など `_` を含む記録された完全な正式名を指定してください。tracked 宣言のままであればメタデータのみが削除され、その場所のフォルダやリンクと `.gitignore` は変更されず、復元できる trash エントリも作られません。`install` などの reconcile がその追跡対象の非 checkout リンクを走査した後は通常の記録となり、通常の uninstall はその内容を trash に移動します。[uninstall](../reference/commands/uninstall.md) を参照してください。

### `files are here, Git data (.git) is missing` {#tracked-files-without-git}

**原因:** Tracked リポジトリのファイルはこのマシンにあるが、`.git` がない。多くの場合、Syncthing などのファイル同期がファイルだけをコピーしたことが原因です。

**解決策:** `skillshare install -g`、プロジェクトでは `skillshare install -p` を実行してください。ファイルが upstream と一致すれば、ファイルを書き換えずに `.git` を追加します。

`files differ from upstream: ...` で止まった場合、何も変更されていません。表示されたファイルを upstream と一致させてから、もう一度実行してください。サブディレクトリからインストールしたリポジトリの場合は、ファイルをリポジトリ全体に一致させるのではなく、`skillshare install <url>//<subdir> --track --name <name> --force` で再インストールしてください。[`.git` なしで同期されたファイル](../understand/tracked-repositories.md#files-without-git)を参照してください。

### `nested git repositories must be disabled first`

**原因:** `git_root` が選ぶフォルダの中で、Git が無視していないサブディレクトリ（例: 手動で clone した
Skill）が独自の `.git` を持っている。Git はこれを **空のサブモジュール** として
アップロードし、そのファイルを黙って失ってしまうため、それぞれのネストされたリポジトリが無効化
されるまで `commit`/`push` は中止されます。`--track` でインストールした Tracked リポジトリは
管理対象の `.gitignore` ブロックに記載されるため、すでにコミット済みでない限りスキップされます。
`.gitmodules` で宣言されたサブモジュールもスキップされます。

**解決策:**
```bash
# 報告された各ネストされたリポジトリを無効化する（可逆的 — 名前を戻せば再度有効化できる）
mv <git root>/<dir>/.git <git root>/<dir>/.git.disabled
```
または Web UI の Git Sync ページでワンクリック無効化を使ってください。skillshare は、
（マシン固有のパスを保持しているため）`config.yaml` を root スコープのリポジトリから自動的に
除外します。

### `refusing to commit: this would delete N file(s)` {#source-moved-out-of-git}

**原因:** Source（Skill、Agent、extras、または `sources.mcp` が指す `mcp.yaml`）を、Git リポジトリの
外へ移動した。Git からは元のファイルが削除されたように見えるため、コミットするとリポジトリから削除され、
他のマシンでも次の `pull` で失われます。`commit` と `push` は何もステージせずに中止し、既存の
セットアップでの `init --remote` はコミットをスキップします。

**解決策:** ここでのバックアップを続けるには、元の場所に戻し（リンクが残っていれば置き換え）、
`config.yaml` のパスを変更した場合は元に戻してください。やめる場合は、エラーの最後に表示された
2 つのコマンドを実行してください。元の場所にリンクが残っていると `push` がそれをアップロードするため、
先にエラーに示されたパスを末尾のスラッシュなしで `.gitignore` に追加し、表示された
`git rm -r --cached` コマンドを実行してください。`git commit -a` は、追跡中のファイルに対する他の未コミットの変更もすべてコミットします。移動した
ファイルはそのまま残りますが、他のマシンでは次の `pull` で元のファイルが失われます。以後、`push` は
成功し、その Source をバックアップしないことを警告します（移動した `mcp.yaml` には警告しません）。

### `Invalid git_root`

**原因:** `config.yaml` の `git_root` が認識できない値に設定されている（例: タイプミス）。

**解決策:** `skills`、`agents`、`extras`、`root` のいずれかを使うか、空のままにしてください
（デフォルトは `skills`）。

---

## Install エラー

### `already exists. To overwrite, run the same install again with --force`

**原因:** 同じ名前の Skill がすでにインストールされている。

**解決策:**
```bash
# 既存の Skill を更新する
skillshare install <source> --update

# または強制的に上書きする
skillshare install <source> --force
```

`--update` が使えるのは、インストール済みの Skill が同じ source から来ている場合だけです。自分で作成した Skill を残すには、`--name` で別の名前を付けてインストールしてください。

### `git failed (exit 128): repository not found or authentication required`

**原因:** リポジトリの URL が間違っている、リポジトリが存在しない、または認証情報が不足している。

skillshare は現在、一般的な git の失敗に対して生の終了コードの代わりに実用的なエラーメッセージを
提供します。エラーメッセージには提案が含まれます。

```
Error: git failed (exit 128): repository not found or authentication required
```

トークンが使用されたが拒否された場合:

```
Error: git failed (exit 128): authentication token was rejected — check permissions and expiry
```

**解決策:** 下記の認証オプションを参照してください。

### `Authentication failed` / `Access denied`

**原因:** HTTPS の認証情報が不足している、期限切れである、またはトークンの種類が間違っている。

**解決策 — オプション1: トークンの環境変数を設定する:**

```bash
# GitHub
export GITHUB_TOKEN=ghp_xxxx

# GitLab（Personal Access Token でなければならない。プレフィックスは glpat-）
export GITLAB_TOKEN=glpat-xxxx

# Bitbucket
export BITBUCKET_TOKEN=your_app_password
```

**Windows（PowerShell）:**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxx"

# 永続化（再起動後も残る）
[Environment]::SetEnvironmentVariable("GITLAB_TOKEN", "glpat-xxxx", "User")
```

**解決策 — オプション2: SSH URL を使う:**
```bash
skillshare install git@github.com:team/private-skills.git
skillshare install git@gitlab.com:team/skills.git
skillshare install git@bitbucket.org:team/skills.git
```

**解決策 — オプション3: git credential helper を使う:**
```bash
gh auth login          # GitHub CLI
git credential approve # またはプラットフォーム固有の credential manager
```

**必要なトークンの権限:**

| プラットフォーム | トークンの種類 | スコープ / 権限 |
|----------|-----------|---------------------|
| GitHub | Personal Access Token（`ghp_`） | `repo`（プライベートリポジトリ）、なし（パブリック） |
| GitLab | Personal Access Token（`glpat-`） | `read_repository` + `write_repository` |
| Bitbucket | Repository Access Token | Read + Write |
| Bitbucket | App Password + `BITBUCKET_USERNAME` | Repositories: Read + Write |

:::warning GitLab のトークンの種類
git 操作に使えるのは **Personal Access Token**（`glpat-`）のみです。Feed Token（`glft-`）には
git アクセス権限が **ありません**。
:::

[環境変数](/docs/reference/appendix/environment-variables#git-authentication) と
[プライベートリポジトリ](/docs/reference/commands/install#private-repositories) を参照してください。

### `SSL certificate problem` / `certificate verification failed`

**原因:** Git サーバーが自己署名証明書、またはシステムが信頼していない内部 CA を使用している。
セルフホストの GitLab、Gitea、Gogs インスタンスでよく見られます。

**解決策 — オプション1: カスタム CA バンドル（推奨）:**
```bash
export GIT_SSL_CAINFO=/path/to/company-ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**解決策 — オプション2: 代わりに SSH を使う（SSL を完全に回避する）:**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

**解決策 — オプション3: SSL 検証を無効化する（非推奨）:**
```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

:::warning
SSL 検証を無効化するのはセキュリティリスクです。オプション1か2を優先してください。
:::

[環境変数 — Git SSL / TLS](/docs/reference/appendix/environment-variables#git-ssl--tls) を
参照してください。

### `this repository keeps large files in Git LFS, which is not installed on this computer`

**原因:** このリポジトリは動画などの大きなファイルを [Git LFS](https://git-lfs.com) で保存しています。Git の設定がそれらを Git LFS でダウンロードするよう求めていますが、`git-lfs` がインストールされていないため、ダウンロードが止まります。

**解決策:** Git LFS をインストールしてから、もう一度インストールしてください。

```bash
brew install git-lfs        # macOS
sudo apt install git-lfs    # Debian / Ubuntu
```

Git for Windows には Git LFS が含まれています。

メッセージが *could not be downloaded* の場合は、Git LFS はインストール済みですが、リポジトリのストレージがダウンロードを拒否しています。たとえば所有者の Git LFS 容量が上限に達している場合です。時間をおいて再試行するか、リポジトリの所有者に連絡してください。

### `no skill found in <path>, so nothing was installed`

**原因:** Source に有効な SKILL.md ファイルがない。

**解決策:** Source のパスが正しく、Skill ディレクトリを指していることを確認してください。

---

## Update エラー

### `your commits conflict with upstream in ...`（Tracked リポジトリ）

**原因:** Tracked リポジトリに自分のコミットがあり、upstream が同じ行を変更した。`update` は何も変更せず、エラーで終了する。`--force` は自分のコミットを残すため、同じ競合で停止する。

**解決策:** メッセージに示されたフォルダで git を使ってマージする:
```bash
cd ~/.config/skillshare/skills/_repo-name
git pull --no-rebase
# 競合したファイルを編集してから
git add . && git commit --no-edit
```

### `the installed commit is not on the upstream branch ...`（Tracked リポジトリ）

**原因:** Upstream が履歴を書き換えたか、`skills.lock.json` が別のブランチのコミットを固定していて、2 つのバージョンが競合している。リポジトリに自分のコミットはない。マージは取り消された。

**解決策:** リポジトリを新しい upstream のバージョンに移す。未コミットの変更も破棄され、監査の検出があってもインストールされる:
```bash
skillshare update _repo-name --force
```

### `checked out <branch>, tracking <branch>`（Tracked リポジトリ）

**原因:** Tracked リポジトリのチェックアウトが、記録されているブランチとは別のブランチ、または detached HEAD になっている。pull すると upstream がチェックアウト中のブランチにマージされてしまうため、`update` はそのリポジトリをスキップし、`--force` を付けてもエラーで終了する。`check` も同じ理由を報告する。

**解決策:**
```bash
cd ~/.config/skillshare/skills/_repo-name
git switch main   # "tracking" の後ろのブランチ
skillshare update _repo-name
```

:::tip
`skillshare update` と `skillshare install` は現在、git の失敗（認証、SSL、分岐したブランチ）に
対して、生の終了コードの代わりに実用的なエラーメッセージを表示します。
:::

---

## Audit エラー

### `blocked by security audit (use --force to override)`

検出結果がブロックのしきい値（既定値は `CRITICAL`）に達しました。再試行する前に、ソースの該当ファイルと行を確認してください。ローカルフォルダなら `skillshare audit /path/to/skill` を実行します。

### `HIGH: Hidden zero-width Unicode characters detected`

**原因:** Skill にコピー&ペーストの痕跡、または意図的な難読化である可能性のある不可視の
Unicode 文字が含まれている。2 つの絵文字の間にあるゼロ幅接合子（家族などの絵文字の組み立てに使われる）は報告されない（[Audit エンジン](/docs/understand/audit-engine)を参照）。

**解決策:** 隠し文字を表示できるエディタでファイルを開いて削除するか、Source を信頼する場合は
強制インストールしてください。

### `audit scan failed`

**原因:** Audit を実行できなかった。たとえば `audit-rules.yaml` を解析できない、またはパターンのいずれかをコンパイルできない場合です。エラーには該当ファイルが表示されます。`install` は Skill、Agent、tracked repository のインストールを拒否し、インストールした内容を削除します。`update` と `upgrade --skill` はインストール済みのコピーを残します。`--force` では解決しません。`--force` は検出結果を承認するもので、実行されなかったスキャンには承認する検出結果がありません。

**解決策:** エラーに表示されたファイルを修正してください（[audit rules](/docs/reference/commands/audit-rules) を参照）。Source を信頼する場合は、スキャンせずにインストールできます。

```bash
skillshare install <source> --skip-audit
```

---

## Upgrade エラー

### `couldn't check for a newer version`

**原因:** skillshare が github.com（PyPI からのインストールでは PyPI）から最新バージョンを読み取れませんでした。`CLI` の行に表示された場合、CLI のバージョンは変わらず、コマンドは失敗で終了します。`Skill` の行だけに表示された場合、組み込みスキルは変わらず、コマンドは成功します。

**解決策:** ネットワーク接続を確認し、`skillshare upgrade` を再実行してください。

v0.39.0 までのバージョンは `(rate limited)` も表示し、エラーにせずに終了します。これらは GitHub の API を使いますが、トークンがない場合、1 つのネットワークから 1 時間に 60 回しか照会できません。今回のアップグレードにトークンを使うか、この制限のないインストールスクリプトを再実行してください。

```bash
# オプション1: GitHub トークンを使う（スコープ不要）
GITHUB_TOKEN=ghp_your_token_here skillshare upgrade

# オプション2: インストールスクリプトを実行する（既定は ~/.local/bin、INSTALL_DIR で別のフォルダーを指定可能）
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

```powershell
# Windows でのオプション2（PowerShell）
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

---

## Skill エラー

### `skill not appearing in AI CLI`

**原因:**
1. Skill が Sync されていない
2. SKILL.md のフォーマットが無効
3. AI CLI がキャッシュしている

**解決策:**
```bash
# 1. Sync する
skillshare sync

# 2. フォーマットを確認する
skillshare doctor

# 3. AI CLI を再起動する
```

### Antigravity が Sync された Skill を読み込まない {#antigravity-does-not-load-synced-skills}

**原因:** Antigravity アプリの Skill スキャナーは **実際のディレクトリ** のみを検出します —
シンボリックリンクはスキップされます。skillshare のデフォルトの `merge` モードは Skill ごとに
1つのシンボリックリンク（Windows では NTFS ジャンクション）を作成するため、そのどれも検出されません。
Windows ではこれが `Incorrect function` エラーとして表面化し、macOS と Linux では Skill が
黙って表示されません。

これは Antigravity 側の制限であり、skillshare のバグではありません。対象は `antigravity` ターゲット（アプリ、`~/.gemini/config/skills`）のみで、スタンドアロンの `agy` CLI は `~/.gemini/antigravity-cli/skills` を読む別の `antigravity-cli` ターゲットです。回避策は2つあります。

**オプション1 — Target を `copy` モードに切り替える**

```bash
skillshare target antigravity --mode copy
skillshare sync --force
```

シンボリックリンクの代わりに実際のディレクトリが書き込まれます。トレードオフ: Source の Skill を
編集した後は `skillshare sync` を再実行する必要があります。

**オプション2 — Antigravity に Source ディレクトリを指定する**

Antigravity で: **Settings → Customizations → Skill Custom Paths → 「+ Add」** を開き、
skillshare の Source への**絶対**パス（例: `/Users/you/.config/skillshare/skills`）を入力して
ください。`~` の省略形は展開されないため、完全なパスが必要です。

どちらの方法でも、Skill を再読み込みするために Antigravity を再起動してください。

### Sync 後に Forge の設定、プロバイダー、Skill が消えた {#forge-lost-settings}

**原因:** 以前のバージョンの skillshare が `~/forge` を作成しました。Forge は `~/forge` があると、`~/.forge` ではなくそちらを使います。何も削除されておらず、ファイルは `~/.forge` に残っています。

これは skillshare が `~/forge` を作成した場合だけに当てはまります。以前から Forge で `~/forge` を使っている場合は、そのままにしてください。後で `forge config migrate` を使って `~/.forge` に移行した場合は、次の Sync の前に手順 2～4 を行ってください。行わないと、その Sync で `~/forge` が再び作成されることがあります。

**解決策:**

1. `~/forge` の名前を変更します。Forge が新しい会話やログイン情報を保存している可能性があるため、削除しないでください。
2. `~/.config/skillshare/config.yaml` で、forgecode の skills のパスを `~/forge/skills` から `~/.forge/skills` に変更します。ホームディレクトリの完全なパスで書かれている場合もあります。変更しないと、次の Sync で `~/forge` が再び作成されます。
3. Forge と `AGENTS.md` を共有している場合は、`extras` にあるその `path` も `~/forge` から `~/.forge` に変更します。
4. もう一度 Sync します。

```bash
skillshare sync -g
```

`extras` のパスを変更した場合は、`skillshare sync extras -g` も実行してください。

### `duplicate skill names`

同じ Target で複数の Skill が同じ名前に解決されます。`prefixed` では元の名前が違っても衝突することがあります。ローカルの Skill の名前を変更するか、`include` と `exclude` で絞り込んでください。追跡中の Skill にはフィルターを使います。`prefixed` の場合に限り、`--name` を指定してリポジトリを再追跡し、接頭辞を変更します。

```yaml
# オプション1: フォルダ名と SKILL.md の名前を一緒に変える
name: team-a-skill-name

# オプション2: フィルターでルーティングする（グローバル Config）
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]

# オプション2: フィルターでルーティングする（プロジェクト Config）
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

:::tip
フィルターがすでに重複を分離している場合、sync はそれについて何も出力しません —
対応は不要です。
完全な構文は [Target フィルター](/docs/reference/targets/configuration#include--exclude-target-filters)
を参照してください。
:::

---

## Agent エラー

### 警告: `No agents folder: <targets>`

**原因:** `skillshare sync --all`、`skillshare sync agents`、または `skillshare project add`、`edit`、`sync` を実行したが、Target のうち1つ以上に Agent ディレクトリが定義されていない。組み込みの Agent パスを持つのは
[Agents — Supported Targets](/docs/understand/agents#supported-targets) に載っている Target のみで、他の Target はスキップされます。

**解決策:**

1. それらの Target に Agent が不要であれば、警告は無視してください。
2. `config.yaml` の Target に `agents:` サブキーを追加して、その Target の Agent Sync を
   有効にしてください。

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

その後 `skillshare sync agents` を再実行してください。

3. [`skillshare project`](/docs/reference/commands/project) に登録したプロジェクトでは、警告は、どのツールにもプロジェクトの agents フォルダーがなく、agents の配置先がないことを意味します。それらのフォルダーは組み込みのため、`config.yaml` で追加することはできません。警告をそのままにするか、`skillshare project edit <name> --target ...` でそのツールを外すか、`--no-agents` で agents をオフにしてください。

### `backup is not supported in project mode (except for agents)`

**原因:** `agents` フィルターなしで `skillshare backup -p`（または
`skillshare backup -p <target>`）を実行した。プロジェクトモードでは Agent のバックアップのみが
対応しており、Skill のバックアップはグローバルモード限定です。

**解決策:** `agents` の位置引数を追加するか、`--all` を使用してください。

```bash
skillshare backup -p agents          # プロジェクトの Agent Target
skillshare backup -p agents claude   # 特定の Target
skillshare backup -p --all           # 上と同じ（Agent に絞り込まれる）
```

同じルールが `restore` にも適用されます:
`restore is not supported in project mode (except for agents)`

### `invalid agent name`

プロジェクトの `config.yaml` でエージェントの設定を確認してください。個別のエージェント名は空にせず、先頭のドットや名前に含まれるスラッシュ、バックスラッシュを取り除きます。フォルダは `group` に指定します。

### `source was lost by an earlier update; reinstall this agent` {#agent-source-lost}

**原因:** 古いバージョンの `update agents` は、Agent に記録された source を `/agents/<name>.md` に書き換え、リポジトリ URL を失っていました（[#777](https://github.com/runkids/skillshare/issues/777)）。リポジトリがないため、この Agent は確認も更新もできません。

**解決策:** リポジトリから Agent を再インストールすると、source が正しく記録されます:

```bash
skillshare install <repo> --kind agent --all --force
```

### `.agentignore` パターンが反映されない

**原因:**

1. ファイルが間違った場所にある。Agent Source のルート、つまり
   `~/.config/skillshare/agents/.agentignore`（グローバル）または
   `.skillshare/agents/.agentignore`（プロジェクト）に置かなければなりません。
2. パターンが想定と異なるセグメントにマッチしている — このファイルは
   [gitignore 構文](https://git-scm.com/docs/gitignore) を使用します。

**解決策:** `skillshare doctor` でファイルパスを確認し、パターンを再チェックしてください。
パターンは `.md` を含む Agent のファイルパスにマッチします。`draft-*` は `draft-experiment.md` に
マッチしますが、手書きの `draft-experiment` 行は何にもマッチしません。CLI にエントリを書き込ませるには
`skillshare disable <agent> --kind agent` を使用してください。`.md` は CLI が付けます。

---

## Plugin エラー {#plugin-errors}

### `<agent> CLI is not installed or not on PATH` {#plugin-cli-not-on-path}

**原因:** Plugin コマンドは Skillshare を実行するマシン上で Agent のネイティブ CLI（`claude`、`codex` など）を実行しますが、その CLI が見つかりませんでした。スケジュールされたジョブやサービスから起動した dashboard は、ターミナルより `PATH` が短いことがよくあります。

**解決策:**

1. そのマシンに Agent の CLI をインストールします。
2. インストール済みなら、Skillshare を起動するもの（スケジュールされたジョブの環境など）の `PATH` にそのディレクトリを追加します。
3. [account target](/docs/reference/commands/plugin#accounts) の場合は、代わりに `cli` に実行ファイルの絶対パスを設定できます。

### `Codex CLI not found on the machine running Skillshare` {#plugin-codex-not-found}

**原因:** Skillshare は `PATH`、Homebrew のフォルダー、Codex デスクトップ app の中で Codex CLI を探しましたが、見つかりませんでした。メッセージには探したすべての場所が表示されます。

**解決策:**

1. そのマシンに Codex app または Codex CLI をインストールします。
2. Codex が別の場所にある場合は、Skillshare を起動する環境（スケジュールされたジョブなど）で [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) にそのパスを設定します。この設定はそのマシンだけに残るため、他の OS と共有する config には影響しません。

### `<agent> timed out or was cancelled` {#plugin-agent-timeout}

**原因:** Skillshare は Agent の CLI 呼び出しを 3 分で打ち切ります。Codex の場合は、プラグインカタログのダウンロードが原因のことがあります。キャッシュが 3 時間より古いと `codex plugin list` はカタログ全体をダウンロードし直し、途中で止まったダウンロードは何も保存されません。

プラグインの追加、sync、check、update、削除はこのカタログを読みません。ただし、対象のプラグインに Codex 自身の `openai-curated-remote` marketplace のものが含まれる場合や、Codex が marketplace を 1 つずつ一覧表示できない場合は読みます。`plugin list`、`plugin inspect`、プラグイン TUI の一覧とインポートの画面、dashboard の Plugins ページは、Skillshare の外でインストールされたものも表示するため、引き続きカタログを読みます。

**解決策:**

1. Codex の場合は、ターミナルで `codex plugin list --json` を実行し、完了するまで待ちます。ターミナルでは時間制限がありません。Codex アカウントの場合は、カタログのキャッシュがアカウントごとに分かれているため、先に `CODEX_HOME` をそのフォルダに設定します。その後、3 時間以内に再試行してください。ターミナルに `codex` コマンドがない場合は、Codex デスクトップアプリに含まれる CLI をフルパスで実行します。場所は [Skillshare が検索する場所](/docs/reference/appendix/environment-variables#skillshare_codex_cli)にあります。
2. 他の Agent の場合は、その CLI をターミナルで実行し、何を待っているのかを確認します。

### `The native marketplace X is gone` {#plugin-marketplace-gone}

このマシンにはローカルのインポート記録がありますが、元の marketplace が登録されていません。Skillshare は処理をスキップします。記録だけではレビュー済みの再インストール元にはなりません。ネイティブクライアントで marketplace を復元し、プラグインをインストールまたは更新してください。再関連付けが必要なら、宣言されたパッケージ名でローカル ID をインポートします。または、その Agent の関連付けを削除してソースから追加し直します。別のマシンにローカル記録がない場合はインポートが必要と表示され、sync はスキップします。そこでネイティブにインストールし、宣言されたパッケージ名でローカル ID をインポートしてください。Claude または Codex の plugin は、代わりに[ネイティブ ID を共有](/docs/reference/commands/plugin#native-ids)すれば、sync が各マシンにインストールします。

---

## Command エラー

### `unknown option: ...` / `unexpected argument: ...` {#unknown-option}

**原因:** そのコマンドにはそのオプションや引数がありません。0.38.9 より前は、無視してそのまま実行するコマンドがあったため、以前は動いていたスクリプトがここで止まることがあります。たとえば `skillshare sync --dryrun` は実際に sync を行い、`skillshare sync claude` はすべての target を sync していました。

**解決策:** 削除するか、正しいものに直してください。使えるオプションは、コマンドに `--help` を付けて確認できます。

---

## Binary エラー

### `integration tests cannot find the binary`

**原因:** バイナリがビルドされていない、またはパスが間違っている。

**解決策:**
```bash
go build -o bin/skillshare ./cmd/skillshare
# または設定する
export SKILLSHARE_TEST_BINARY=/path/to/skillshare
```

---

## まだ問題がありますか？

体系的なデバッグ方法については
[トラブルシューティングワークフロー](./troubleshooting-workflow.md) を参照してください。
