---
sidebar_position: 4
---

# 追跡リポジトリ

チーム共有と簡単な更新のために `--track` でインストールされた Git リポジトリです。

:::tip これはいつ重要ですか？
追跡リポジトリは、組織が共有 Skill を配布する方法です。`--track` で一度インストールすれば、あとは 1 つのコマンドで更新できます。変更はメンテナーのリポジトリからすべてのチームメンバーへと伝わります。
:::

## 概要

追跡リポジトリは、`.git` ディレクトリを保持したまま Source にクローンされる git リポジトリです。これにより次のことが可能になります。

- **チーム共有**: 全員が同じリポジトリをインストールします
- **簡単な更新**: `skillshare update <name>` が git pull を実行します
- **バージョン管理**: どのコミットにいるかを追跡できます

```mermaid
flowchart TD
    GH["GitHub: team/shared-skills"]
    SRC["Source: _team-skills/"]
    GH -->|"install --track"| SRC
```

---

## 通常の Skill vs 追跡リポジトリ

| 項目 | 通常の Skill | 追跡リポジトリ |
|--------|---------------|--------------|
| Source | Source にコピーされる | `.git` 付きでクローンされる |
| 更新 | `install --update` | `update <name>`（git pull） |
| プレフィックス | なし | `_` プレフィックス |
| ネストされた Skill | フラット化される | `__` でフラット化される |

---

## 追跡リポジトリのインストール {#installing-a-tracked-repo}

```bash
skillshare install github.com/team/shared-skills --track
skillshare sync
```

**何が起こるか:**
1. リポジトリが `~/.config/skillshare/skills/_team-shared-skills/` にクローンされます
2. `.git` ディレクトリが保持されます
3. クローンディレクトリは管理対象の `.gitignore` ブロックに追加され、マシンローカルにとどまり、ネストされた git リポジトリとしてコミットされないようになります
4. リポジトリ全体が、有効なインストールしきい値（`--threshold`、指定がなければ `audit.block_threshold`、それもなければ `audit.profile` のレベル）を使ってセキュリティ監査されます
5. ネストされた Skill は AI CLI 向けにフラット化されます

検出結果がしきい値に達した場合、`--force` を使わない限りインストールはブロックされます。スキャンを実行できない場合も、`--force` を使ってもブロックされます。ブロックされた場合、skillshare はクローンされたリポジトリを自動的に削除します。クリーンアップに失敗した場合は、手動でクリーンアップするための正確なパスがコマンドから報告されます。

サブディレクトリ付きのソース（例: `github.com/team/shared-skills/skills/pdf`）は、そのサブディレクトリだけを clone し（sparse checkout）、保存先は引き続き `_team-shared-skills` です。1 つのリポジトリにつき追跡されるフォルダは 1 つなので、同じリポジトリの別のサブディレクトリを追跡しようとすると拒否されます。エラーには、その Skill を `--track` なしでインストールする方法が表示されます。`--track --force` は checkout を新しいサブディレクトリに置き換え、破棄されるサブディレクトリを警告します。1 つのリポジトリから複数の Skill を保持するには、`--track` なしでインストールします（例: `skillshare install team/shared-skills --skill pdf,docx`）。

---

## アンダースコアのプレフィックス

追跡リポジトリは、通常の Skill と区別するために `_` がプレフィックスとして付けられます。

```
~/.config/skillshare/skills/
├── my-skill/           # Regular skill (no prefix)
├── code-review/        # Regular skill
└── _team-skills/       # Tracked repo (underscore prefix)
```

ディレクトリ名はオーナーとリポジトリ名から付けられます（`_<owner>-<repo>`）。そのため `alice/skills` と `bob/skills` はそれぞれ `_alice-skills` と `_bob-skills` としてインストールされ、衝突しません。別の名前にするには `--name` を使います。以前にインストールしたリポジトリは今の名前のままです。

`--into` でインストールした追跡リポジトリは、`devops/_team-skills/` のようにフォルダの中に置かれます。それでも 1 つのリポジトリとして扱われます。中の Skill はその下にまとめられ、`status` でも数えられ、更新やアンインストールには `devops/_team-skills` という名前を使います。`_` フォルダが追跡リポジトリとみなされるのは、git clone されたものか、最上位にあり Git データがなくても追跡対象として記録が残っている場合だけなので、`_drafts/` や `devops/_drafts/` のような普通のフォルダは通常のフォルダのままです。

---

## ネストされた Skill と自動フラット化 {#nested-skills--auto-flattening}

Skill リポジトリでは、Skill をフォルダで整理することがよくあります。skillshare はそれらを AI CLI 向けに自動的にフラット化します。

```
SOURCE                              TARGET
(your organization)                 (what AI CLI sees)
────────────────────────────────────────────────────────────
_team-skills/
├── frontend/
│   ├── react/          ───►   _team-skills__frontend__react/
│   └── vue/            ───►   _team-skills__frontend__vue/
├── backend/
│   └── api/            ───►   _team-skills__backend__api/
└── devops/
    └── deploy/         ───►   _team-skills__devops__deploy/

• Tracked repository names start with _ (local names can too)
• __ (double underscore) = path separator
```

### なぜ自動フラット化するのか？

| メリット | 説明 |
|---------|------|
| **AI CLI との互換性** | ほとんどの AI CLI は、ネストされたフォルダではなくフラットなディレクトリに Skill があることを想定しています |
| **整理構造の維持** | CLI の要件を満たしながら、Source 内では論理的なフォルダ構造を保てます |
| **追跡可能性** | フラット化された名前から元のパスがわかります（例: `_team__frontend__react` → `_team/frontend/react/` 由来） |
| **手作業不要** | skillshare が Sync 時に変換を自動的に処理します |

**あなたが整理し、skillshare が適応します。** どんなフォルダ構造で Skill を書いても、どこでも動作します。

:::tip
自動フラット化は追跡リポジトリだけでなく、**すべての Skill** で機能します。個人の Skill もフォルダで整理できます。詳しくは [フォルダで整理する](/docs/understand/source-and-targets#organize-with-folders-auto-flattening) を参照してください。
:::

追跡リポジトリ内の `.claude/skills/` や `.agents/skills/` などのターゲットディレクトリには通常リポジトリの Skill のコピーが置かれるため、sync はそれらをスキップします。例外は Skill がルートの `.agents/skills/` にしかないリポジトリで、その Skill は検出されます。たとえば `_psychopomp/.agents/skills/explainer-motion/` は `_psychopomp__.agents__skills__explainer-motion` として同期されます。

---

## 新規クローン後の復元 {#rehydrating-after-a-fresh-clone}

追跡リポジトリのクローンディレクトリは、独自の `.git` ディレクトリを含むため、意図的に git から無視されます。新しいマシンで skillshare の Source リポジトリをクローンまたは pull した場合、`.metadata.json` にはすでに追跡リポジトリが宣言されているのに、`_team-skills/` のクローンディレクトリがまだ存在しないという状態になることがあります。

引数なしで install を実行すると、メタデータから不足している追跡リポジトリのクローンを再作成できます。

```bash
skillshare install
skillshare sync
```

Project mode の場合は、次を実行します。

```bash
skillshare install -p
skillshare sync -p
```

`status --json`、`check`、`update`、`doctor --json` は、クローンまたは `.git` が不足している追跡リポジトリを黙って無視するのではなく報告し、`skillshare install` の実行を提案します。

### `.git` なしで同期されたファイル {#files-without-git}

Syncthing などのファイル同期は、追跡リポジトリのファイルだけを別のマシンに運び、`.git` を運ばないことがあります。その場合は、同じ `install` コマンドで Git データを追加できます。フォルダを upstream（`-p` ではロックファイルの commit）と比較して監査し、無視対象のファイル、`.DS_Store` などの未追跡の OS ファイル、リポジトリ直下の未追跡の `.skillignore.local`（いずれもそのまま残ります）を除くすべてのファイルが一致すれば、リポジトリのファイルを書き換えずに `.git` を追加します。一致しなければフォルダには手を加えず、異なるパスを最大 20 件表示します。`--force` で上書きできるのは監査だけで、この比較は上書きできません。

古い commit から同期されたためにファイルが異なる場合は、`.git` のあるマシンで `skillshare update` を実行し、同期が終わってから、もう一度 `install` を実行してください。サブディレクトリからインストールしたリポジトリの場合は、ファイルをリポジトリ全体に一致させるのではなく、`skillshare install <url>//<subdir> --track --name <name> --force` で再インストールしてください。

---

## 追跡リポジトリの更新

### 単一のリポジトリ

```bash
skillshare update _team-skills
skillshare sync
```

### すべての追跡リポジトリ

```bash
skillshare update --all
skillshare sync
```

**何が起こるか:**
```text
ブランチの確認 → 隔離候補 → git pull → 監査 → 承認済み commit の公開
```

記録されているブランチとは別のブランチ、または detached HEAD をチェックアウトしているリポジトリはスキップされます。pull すると upstream がそのブランチにマージされてしまうためです。[update — コンフリクトの処理](/docs/reference/commands/update#コンフリクトの処理)を参照してください。

**更新時のセキュリティ動作:**
- 隔離された候補で pull と監査を実行し、既存の target リンクは既存の checkout を読み続けます。
- Sparse-checkout の選択範囲と既存の integrity hashes は維持されます。リンク先が候補内にあって存在しない symlink（sparse checkout で除外されたディレクトリを指すルートのファイルなど）は受け入れます。候補の外を指すリンクや、ループなど別の理由で解決できない symlink はスキャンエラーとして更新を拒否します。候補の外や `.git` フォルダを指すリンクは、初回インストールと同様に `--skip-audit` を指定しても更新を拒否します。
- ブロックには有効なしきい値を使用します（デフォルトは `audit.block_threshold`、未設定なら `audit.profile` のレベル。または `--threshold`/`-T`）。
- TTY モードでは、しきい値以上の検出結果について確認を求めます。非 TTY モードではデフォルトで候補を拒否します。
- 拒否またはスキャンエラーの場合、既存の checkout と metadata は変更されません。`--force` でスキャンエラーは上書きできず、`--skip-audit` はスキャンを無効にします。
- 承認された正確な commit を公開し、上流から再度 pull しません。公開は複数ファイルのアトミックな切り替えではありません。

---

## アンインストール

```bash
skillshare uninstall _team-skills
```

既存の checkout（Git checkout へのリンクを含む）の場合:

**何が起こるか:**
1. 未コミットの変更がないか確認し、変更がある場合や git status を読み取れない場合は中止します（`--force` で上書き）
2. ディレクトリをゴミ箱に移動します（7 日間保持）
3. 次の `sync` で Target からシンボリックリンクが削除されます

Global mode では、checkout のない tracked 宣言（パスが存在しない、通常フォルダ、Git checkout ではないリンク）を名前で明示して削除できます。ソースへの接続は不要で、アクセスできない場合も使えます。記録と監査の承認記録だけを削除し、その場所の内容と `.gitignore` は変更しません。Git の確認も trash への移動もなく、`trash restore` では元に戻せません。`skillshare uninstall devops/_team-skills -g` のように `_` を含む正式名または記録された完全なパスを指定してください。省略名は既存の Skill やフォルダを選択することがあります。glob、`--all`、`--group` は checkout のない宣言を選択しません。 project mode については[フォルダーのない Skill](../reference/commands/uninstall.md#skills-without-a-folder)を参照してください。

checkout を手動で削除しても global の宣言は残ります。宣言の削除ではなく復元を望む場合は、ソースにアクセスでき、復元先が空いているか、[`.git` のないリポジトリのファイル](/docs/understand/tracked-repositories#files-without-git)がある状態で `skillshare install -g` を実行してください。その後の `install` や reconcile が宣言のパスにある追跡対象の非 checkout リンクを走査すると、通常の記録（`Tracked=false`）に正規化されます。その後の通常の uninstall はその場所の内容を trash に移動します。通常フォルダ、存在しないパス、追跡しないリンク、利用できないリンクはこの正規化の対象外です。

`unlink` はそのリンク名とその配下のインストール記録、監査の承認記録、target の上書き設定も削除します。リンク先の内容は変更しません。Project mode では `config.yaml` のエントリと `skills.lock.json` の固定は残るため、宣言済みの Skill のフォルダーがなければ、後の `install -p` で再びインストールされることがあります。同じ名前でリンクした別のフォルダーに入ることもあります。

---

## Project mode

追跡リポジトリは Project mode でも動作します。リポジトリは `.skillshare/skills/` にクローンされ、`.skillshare/.gitignore` に追加されます（これにより、追跡リポジトリの git 履歴がプロジェクトの git と競合しなくなります）。プロジェクトのログ（`.skillshare/logs/`）、trash（`.skillshare/trash/`）、バックアップ（`.skillshare/backups/`）、インストールメタデータ（`.skillshare/skills/.metadata.json`）もデフォルトで無視されます。

追跡リポジトリをインストールすると、`.skillshare/config.yaml` に `tracked: true` が自動的に記録されるため、新しいチームメンバーは `skillshare install -p` を通じて正しいクローン動作を得られます。

```yaml
skills:
  - name: _team-shared-skills
    source: github.com/team/shared-skills
    tracked: true
```

```bash
# Install tracked repo into project
skillshare install github.com/team/shared-skills --track -p
skillshare sync

# Update via git pull
skillshare update team-skills -p
skillshare sync

# Force update (discard uncommitted changes)
skillshare update team-skills -p --force

# Uninstall
skillshare uninstall team-skills -p
```

**ディレクトリ構造:**

```
<project-root>/
└── .skillshare/
    ├── .gitignore           # Contains: /logs/, /trash/, skills/.metadata.json, and skills/_team-skills
    └── skills/
        └── _team-skills/    # Tracked repo with .git/ preserved
            ├── .git/
            ├── frontend/ui/
            └── backend/api/
```

プロジェクトのログを意図的にコミットしたい場合は、`.skillshare/.gitignore` の管理対象ブロックの後に `!logs/` と `!logs/*.log` を追加してください。

ネストされた Skill は、global mode と同じ方法で自動的にフラット化されます — `_team-skills/frontend/ui` は Target 上で `_team-skills__frontend__ui` になります。

---

## カスタム名

```bash
skillshare install github.com/team/skills --track --name acme-skills
# Installed as: _acme-skills/
```

`--track --name` の名前に関する制約:
- `_` で始まる追跡リポジトリのディレクトリ名に解決される必要があります。
- パス区切り文字（`/`、`\`）や親ディレクトリへのトラバーサル（`..`）を含んではいけません。
- 無効な名前はクローン前に拒否されます。

---

## ブランチのトラッキング

リポジトリの特定のブランチを追跡できます。

```bash
skillshare install github.com/team/skills --track --branch frontend
```

追跡リポジトリは指定されたブランチをクローンし、それに追従します。`skillshare update` による更新は、そのブランチがチェックアウトされている間はそのブランチから pull します。チェックアウトを別のブランチに切り替えると、元に戻すまで `update` はそのリポジトリをスキップします。`--branch` を指定しない場合、リポジトリはリモートのデフォルトブランチを記録します。

同じリポジトリを複数のブランチにインストールするには、名前の衝突を避けるために `--name` を使用します。

```bash
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

ブランチは、通常の（追跡されない）インストールでも機能します。

```bash
skillshare install github.com/team/skills --branch develop --all
```

ブランチは Skill のメタデータに永続化されるため、`skillshare update` と `skillshare check` は自動的に正しいブランチを使用します。

再現可能なインストールのために、`--branch` はタグや commit SHA も受け付けます。

```bash
skillshare install github.com/team/skills --branch v1.2.0 --all
skillshare install github.com/team/skills --branch 8f14e45 --all
```

タグと commit SHA は `--track` と組み合わせられません。トラックされたリポジトリはブランチから pull しますが、detached なチェックアウトには pull するものがありません。タグや SHA を固定する場合は通常のインストールを使用してください。

---

## 衝突の検出

複数の Skill が同じ `name` フィールドを共有している場合、sync は `include`/`exclude` フィルターの適用後に、それらが実際に同じ Target に配置されるかどうかを確認します。

**フィルターによって衝突が分離される場合** — 何も出力されません。これらの Skill が同じ Target に配置されることはありません。

**衝突が同じ Target に達する場合** — 対応が必要な警告:

```
! 1 duplicate skill names detected; those skills sync under their full path name
  ui                              _team-a/ vs _team-b/
  Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters
```

2 つの Skill はどちらも `_team-a__ui` と `_team-b__ui` として Target に届きます。

`target_naming: prefixed` では、tracked Skill が、すでにその prefixed 名を持つ Skill と衝突することもあります（`_alpha/prototype` は `alpha-prototype` になります）。tracked Skill は `SKILL.md` で名前を変更できないため、sync はもう一方の Skill の名前を変えるか、`--name` で repo を再度 track することを提案します。

**ベストプラクティス** — Skill に名前空間を付けるか、フィルターを使用します:

```yaml
# オプション1: フォルダ名と SKILL.md の名前を一緒に変える
name: team-a-ui

# Option 2: Route with filters (global config)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]
```

```yaml
# Option 2: Route with filters (project config)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

完全な構文と例については、[Target フィルター](/docs/reference/targets/configuration#include--exclude-target-filters) を参照してください。

---

## 関連項目

- [install](/docs/reference/commands/install) — `--track` でインストール
- [update](/docs/reference/commands/update) — 最新の変更を pull
- [check](/docs/reference/commands/check) — 利用可能な更新を確認
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — チーム共有ガイド
