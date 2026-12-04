---
sidebar_position: 3
type: Reference
title: upgrade
description: skillshare CLI バイナリ、組み込みの skillshare Skill、またはその両方をアップグレードする skillshare upgrade のリファレンスです。
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:36Z" }
---

# upgrade

skillshare CLI バイナリおよび／または組み込みの skillshare Skill をアップグレードします。

```bash
skillshare upgrade              # CLI と Skill の両方をアップグレード
skillshare upgrade --cli        # CLI のみ
skillshare upgrade --skill      # Skill のみ
```

## 使うタイミング

- 新しいバージョンの skillshare CLI が利用可能なとき
- 組み込みの skillshare Skill を更新する必要があるとき
- `doctor` が利用可能な更新を報告した後

```text
skillshare upgrade --skill --dry-run
  Skill     v0.21.12 → v0.21.13 · would download

Dry run — nothing was written
```

## 実行される処理

```mermaid
flowchart TD
    TITLE["skillshare upgrade"]
    CLI["1. Upgrade CLI binary"]
    SKILL["2. Upgrade built-in skill"]
    TITLE --> CLI --> SKILL
```

## オプション

| フラグ | 説明 |
|------|-------------|
| `--cli` | CLI のみアップグレード |
| `--skill` | Skill のみアップグレード（未インストールの場合はプロンプトを表示） |
| `--force, -f` | 確認プロンプトをスキップ |
| `--dry-run, -n` | 変更を加えずにプレビュー |
| `-h`, `--help` | ヘルプを表示 |

## Homebrew ユーザー

Homebrew でインストールした場合、`skillshare upgrade` は自動的に `brew upgrade` に処理を委譲します。

```bash
skillshare upgrade
# → brew update && brew upgrade skillshare
```

Homebrew を直接使うこともできます。

```bash
brew upgrade skillshare
```

## Nix ユーザー {#nix-users}

Nix でインストールした場合、Nix store 内のファイルを置き換えると store が壊れるため、`skillshare upgrade` は CLI を更新しません。新しいバージョンがある場合は、代わりに更新方法を表示します。`nix profile add` でインストールした場合は次のコマンドです。

```bash
nix profile upgrade skillshare
```

NixOS、Home Manager、overlay の設定で skillshare を提供している場合は、その設定で skillshare を更新し（flake input なら `nix flake update skillshare`）、リビルドしてください。ダッシュボードの更新ボタンも同じ案内を表示します。

組み込みスキルは引き続き `skillshare upgrade --skill` で更新できます。

## PyPI ユーザー {#pypi-users}

`skillshare-cli` パッケージを uv、pipx、pip、pixi でインストールした場合、`skillshare upgrade` は CLI を更新しません。インストーラーがインストール済みのバージョンを記録しており、バイナリを置き換えるとその記録が食い違うためです。PyPI に新しいバージョンがある場合は、代わりにインストーラーの更新コマンドを表示します。

```bash
uv tool upgrade skillshare-cli                # uv tool install
pipx upgrade skillshare-cli                   # pipx
pip install --upgrade skillshare-cli          # pip
uv pip install --upgrade skillshare-cli       # uv pip, in a uv venv without pip
uvx --from skillshare-cli@latest skillshare   # uvx
pixi upgrade skillshare-cli                   # pixi add --pypi, in a pixi project
```

GitHub ではなく PyPI と比較するため、インストーラーがまだ取得できないリリースを提案することはありません。

ダッシュボードの更新ボタンも同じ案内を表示します。`skillshare upgrade --skill` は引き続き組み込みの Skill を更新します。

Windows では uv と pipx が `skillshare.exe` のコピーを PATH に置くため、skillshare は手動インストールと区別できず、`skillshare upgrade` がそのコピーを直接更新します。記録を正しく保つには、代わりにインストーラーの更新コマンドを実行してください。

## pixi ユーザー {#pixi-users}

`skillshare` conda パッケージは、prefix.dev の実験的な [`github-releases`](https://prefix.dev/channels/github-releases/packages/skillshare) チャンネルが GitHub リリースのバイナリを再パッケージしたものです。すべてのリリースが収録されるとは限りません。pixi でインストールした場合、pixi がインストール済みのバージョンを記録しているため、`skillshare upgrade` は CLI を更新せず、代わりに pixi の更新コマンドを表示します。

```bash
pixi global update skillshare   # pixi global install; use your environment's name if you chose one
pixi upgrade skillshare         # pixi add, in a pixi project
```

GitHub のリリースと比較しますが、チャンネルが取り込むのは公開からしばらく後なので、pixi では最新バージョンがすぐに見えないことがあります。ダッシュボードの更新ボタンも同じ案内を表示します。`skillshare upgrade --skill` は引き続き組み込みの Skill を更新します。

## 例

```bash
# 標準的なアップグレード（CLI と Skill の両方）
skillshare upgrade

# アップグレードされる内容をプレビュー
skillshare upgrade --dry-run

# プロンプトなしで強制アップグレード
skillshare upgrade --force

# CLI バイナリのみアップグレード
skillshare upgrade --cli

# skillshare Skill のみアップグレード
skillshare upgrade --skill
```

## アップグレード後

Skill をアップグレードした場合、`skillshare sync` を実行して配布してください。

```bash
skillshare upgrade --skill
skillshare sync  # すべての Target に配布
```

## アップグレードされるもの

### CLI バイナリ

`skillshare` 実行ファイル自体です。GitHub releases からダウンロードされます。

実行中のバイナリを置き換える前に、リリースの `checksums.txt` と照合してアーカイブを検証します。そのため、破損したり一致しないダウンロードはインストールされるのではなく、アップグレードが中止されます。現在のバイナリはそのまま残り、エラーが不一致を示します。

ターミナルでは、ダウンロード済みの量が表示されるため、回線が遅くてもハングしたようには見えません。下記の Web UI アセットでも同じ表示になります。

```
Downloading v0.21.4...  3.2 MB / 9.1 MB
```

インストールスクリプトのデフォルトは `~/.local/bin` になり、通常の更新に `sudo` は不要です。既存のインストール先は変わりません。

バイナリが保護されたディレクトリ（例: `/usr/local/bin`）にある場合、skillshare は `sudo` を使ってバイナリの置き換えだけを行います — 手動でのプレフィックス指定は不要です。組み込み skill、UI アセット、ログはあなたのユーザーとして書き込まれるため、アップグレード全体を `sudo` で実行しないでください。skill ソースに root 所有のファイルが残り、後の `git pull` が `Permission denied` で失敗します。

以前のアップグレードですでにそのようなファイルが残っている場合、組み込み skill の更新は `permission denied` で失敗し、エラーに skill ソースの所有者を自分に戻すコマンドが表示されます。例:

```bash
sudo chown -R "$(id -un)" ~/.config/skillshare/skills
```

パスワードを尋ねるための端末がない場合（Dashboard の **今すぐ更新** ボタン、CI など）、アップグレードは入力を待たずに即座に停止し、代わりにターミナルで `skillshare upgrade` を実行するよう案内します。キャッシュされた `sudo` の認証情報や `NOPASSWD` 設定がある場合は、プロンプトなしでアップグレードが続行されます。

### Web UI アセット

アップグレード後、skillshare は新しいバージョンの Web UI フロントエンドアセットを事前にダウンロードします。これらは `~/.cache/skillshare/ui/<version>/` にキャッシュされ、`skillshare ui` を実行したときに提供されます。

事前ダウンロードでは、新しいバージョンとアップグレード前の CLI バージョンのアセットを保持するため、実行中の UI サーバーは引き続きファイルを読み込めます。他のキャッシュ済みバージョンは削除されます。アップグレードの間にアプリまたは UI サーバーを再起動してください。再起動せずに 2 回アップグレードすると、最も古いサーバーのアセットが削除される場合があります。

事前ダウンロードが失敗した場合（ネットワークの問題など）、代わりに次回の `skillshare ui` 起動時にアセットがダウンロードされます。

### skillshare Skill

AI CLI に `/skillshare` コマンドを追加する組み込みの `skillshare` Skill です。以下に配置されています。
```
~/.config/skillshare/skills/skillshare/SKILL.md
```

ダッシュボードなどでフォルダに移動した場合も、`upgrade --skill`、`status`、`doctor`、ダッシュボードは移動先で見つけ、`upgrade --skill` はその場で更新します。

#### 各マシンのローカルに置く {#local-only}

複数のマシンで Git 経由の Skills ソースを共有している場合、組み込み Skill を更新すると追跡対象のファイル（Skill フォルダーと `.metadata.json` 内のエントリ）が変わります。pull するだけのマシンや、pull request しか受け付けないブランチでは、ローカルの変更が残ってしまいます。代わりに各マシンが自分のコピーを持つようにするには、いずれか 1 台のマシンで、Skill をリポジトリから一度だけ外します。

1. Skill フォルダーを `.gitignore` に追加します。リポジトリが設定フォルダー全体の場合（`git_root: root`）は `skills/skillshare/`、Skills フォルダーの場合は `skillshare/` です。
2. 追跡をやめます。例: `git rm -r --cached skills/skillshare`。ファイルはディスク上に残ります。
3. `skillshare upgrade --skill --force` を実行します。Git がこの Skill を無視するようになったため、これで `.metadata.json` からそのエントリが削除されます。

変更をコミットし、共有ブランチに反映します。それらを pull したら、ほかの各マシンで `skillshare upgrade --skill` を一度実行し、インストールを確認します。ターミナルがないと答えは「いいえ」になるため、スクリプトでは `--force` が必要です。以降は、`skillshare upgrade` とダッシュボードまたは app の更新ボタンが、そのマシン上に新しいバージョンをインストールし、`.metadata.json` には触れないため、チェックアウトは clean のままです。結果には `local to this machine` と表示されます。`skillshare update` はこの Skill を更新せず、`skillshare init` は新しいマシンでも同じ方法でインストールします。

Git がまだこの Skill を追跡している間は、これまでどおり更新のたびに Skill とそのエントリが書き込まれます。

## 関連項目

- [update](/docs/reference/commands/update) — 他の Skill やリポジトリを更新
- [status](/docs/reference/commands/status) — 現在のバージョンを確認
- [doctor](/docs/reference/commands/doctor) — 問題を診断
