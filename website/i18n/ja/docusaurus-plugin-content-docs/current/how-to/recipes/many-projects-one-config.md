---
sidebar_position: 8
---

# レシピ: 多数の Project を 1 つの Config で

> global config から、1 回の sync で複数の project フォルダーに Skill と MCP サーバーを配布する。


## シナリオ {#scenario}

`~/.claude/skills` のような global Target はすべての project で読み込まれるため、どの project からも同じ Skill が見えます。それで構わないなら、このレシピは必要ありません。

このレシピは、project ごとに**異なる**ものを持たせたい場合のためのものです:

- 多くの Skill をインストールしていて、frontend の project では `frontend-*` だけが必要な場合。セッション内の Skill が少ないほど、説明文に使われるコンテキストが減り、誤った選択も少なくなります。
- クライアントのリポジトリのように、他では問題なくても、ある project では読み込んではいけない MCP サーバーがある場合。
- Skillshare の config はコミットせず、Skill の実体だけを project 内に置いてコミットできるようにしたい場合。
- 使っているツールが project 内の特定のフォルダーしか読まない場合。

global config の `projects` で、1 回の同期から各フォルダーに個別の設定を配信できます。

| | Global targets | Registered projects | Project mode |
|---|---|---|---|
| **Skill を受け取るのは** | すべての project、同じセット | 列挙したフォルダー、それぞれ別のセット | その project だけ |
| **セットアップの置き場所** | global config | global config、またはこのマシンだけ | project のリポジトリ |
| **チームメイトに渡るか** | いいえ | いいえ | はい、クローンすれば |
| **project に追加されるファイル** | なし | sync された Skill と Agent のみ | `.skillshare/` と sync されたファイル |
| **Sync** | どこからでも `sync` を 1 回 | どこからでも `sync` を 1 回 | 各 project 内で `sync` |

セットアップをリポジトリと一緒に持ち運びたいなら project mode を選んでください。自分だけの project や、`.skillshare/` を追加できないクライアント・OSS のリポジトリで、1 回の `sync` ですべてを更新したい場合は `projects` を選んでください。

## 解決策

### Skill と Agent: `projects`

以下のコマンドは project を global の `config.yaml` の `projects` に保存するため、そのファイルを使うすべてのマシンに反映されます。このマシンにしかないフォルダーには `--machine-local` を付けてください。これをデフォルトにするには [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage) を設定します。保存済みの project は `skillshare project localize` または `skillshare project share` で移動できます。`origin` と `originPath` は `project list --json` で確認できます。[project の保存先](/docs/reference/commands/project#local-registrations)を参照してください。

```bash
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents --dry-run
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents
```

```bash
skillshare sync --dry-run   # プレビュー
skillshare sync
```

- `targets` は、その project で使うツールを指定します。Skillshare は各ツールの project パス（ここでは `.claude/skills` と `.agents/skills`）に書き込むため、パスを入力する必要はありません。
- `skills` と `agents` がその部分を有効にします。空のままなら全部を sync し、`include` と `exclude` で絞り込めます。[Skill のフィルタリング](/docs/how-to/daily-tasks/filtering-skills)を参照してください。
- `copy` は実ファイルを書き込むため、project 側でコミットできます。シンボリックリンクで問題なければ、デフォルトの `merge` のままにしてください。

```bash
skillshare project list --json
skillshare project edit project01 --skills-include= --skills-include 'core-*'
skillshare project sync project01 --dry-run --json
skillshare project sync project01
```

[`skillshare project`](/docs/reference/commands/project) でプロジェクトの追加・編集・同期・削除を行うか、ダッシュボードの **プロジェクト** ページを使用してください。各フィールドは [`projects`](/docs/reference/targets/configuration#projects) を参照してください。

### MCP サーバー: `mcp.projects`

MCP サーバーは各 Agent 自身の config ファイルに書き込まれるため、パスではなく project フォルダーごとに列挙します。

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [opencode]
  projects:
    ~/work/project01:
      servers:
        context7:            # 他の場所では読み込まれ、ここではオフ
          disabled: true
          targets: [opencode]
```

```bash
skillshare sync mcp --dry-run   # すべてのファイルをプレビューする
skillshare sync mcp
```

サーバーを一度だけ定義して、選んだ project にだけ読み込ませるには、`global: false` を指定して `use` に列挙します。

```yaml
mcp:
  targets: [claude]
  servers:
    internal-docs:
      global: false          # loads in no project unless a root uses it
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
```

`internal-docs` を一度編集すれば、次の `skillshare sync mcp` で両方の project が更新されます。ダッシュボードでは、
project の **MCP** タブの **Opt-in MCPs** からオンにします。

フィールドと制限事項については、[`mcp`: 複数の project を管理する](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)を参照してください。

## 確認

- `skillshare sync` が project の Target を報告する（例: `project01@claude  1 copied`）
- `~/work/project01/.claude/skills/` に `include` に一致した Skill だけが含まれている
- `skillshare sync mcp --dry-run` が project のファイルごとに 1 行ずつ表示する
- 2 回目の `skillshare sync mcp` がすべてのエントリを `unchanged` と報告する

## バリエーション

- **ツールのパス以外のフォルダー**: Target は名前とパスの組にすぎないため、どのツールの project パスにも当てはまらないフォルダーには `skillshare target add project01 ~/work/project01/some/folder` がそのまま使えます。そうした Target がツールの project パスを指している場合、ダッシュボードの **プロジェクト** ページから変換を提案されます。
- **コピーとマニフェストを一緒にコミットする**：`copy` モードでは各ターゲットの `.skillshare-manifest.json` をコピーと一緒にコミットします。新しいクローンでも管理対象のコピーを更新・削除できます。チェックアウト時刻の違いだけで Git 追跡中のマニフェストが変わることはありません。マニフェストがないと sync は既存のフォルダーをローカルのものとして扱います。コピーもローカル専用の場合に限り、マニフェストを無視してください。 このマシンだけで、sync が配置したものすべてを `git status` に出さないようにするには、[`git_exclude`](/docs/reference/commands/project#git-exclude) を有効にします。
- **パス重複の警告**: project のフォルダーが、別の Target がすでに使っているものと同じ場合、`sync` はパス重複の警告を表示します。どの Target が共有しているかは `skillshare doctor` で確認できます。
- **複数の project で同じサーバーを使う**: project ごとにコピーを置く代わりに、上記のとおり `global: false` と `use` を使います。[選んだ project とサーバーを共有する](/docs/reference/commands/mcp#share-a-server-with-chosen-projects)を参照してください。既存のコピーは変換されないため、手動で移してください。
- **1 つの project だけ設定を変える**: コピーを置く代わりに、その root の `overrides` に共有サーバーを書きます（Pi の `exposure: direct` など）。接続設定は共有のままです。[1 つの project だけで共有サーバーを変える](/docs/reference/commands/mcp#override-a-shared-server)を参照してください。すべての project で読み込まれるサーバーに override できるのは Pi の exposure だけです。[1 つの project だけで global サーバーの Pi の exposure を変える](/docs/reference/commands/mcp#override-a-global-server)を参照してください。
- **共有される project**: project をクローンしたチームメイトには、あなたの global config は渡りません。セットアップをリポジトリと一緒に持ち運ぶ必要がある場合は、[project mode](/docs/how-to/recipes/skill-per-project-workflow) を使ってください。

## 関連項目

- [`target` コマンドリファレンス](/docs/reference/commands/target)
- [`mcp` コマンドリファレンス](/docs/reference/commands/mcp)
- [MCP サーバーの共有](/docs/how-to/daily-tasks/sharing-mcp)
