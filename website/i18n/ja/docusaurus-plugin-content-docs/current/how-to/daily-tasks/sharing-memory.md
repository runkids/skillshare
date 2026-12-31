---
sidebar_position: 12
---

# AI ツール間でメモリを共有する

決定事項、学んだこと、プロジェクトの背景を Markdown ノートのフォルダーにまとめます。ツールに読み取りガイダンスを接続し、新しいセッションで関連ノートの読み取りを確認します。

このガイドは global mode を使い、Claude と Codex を Target として設定済みです。

```bash
skillshare ui -g
```

スクリーンショットの UI、ノート、ダイアログはすべて英語です。`/tmp/skillshare-memory-docs` の隔離されたデモ home を使っているため、実際のパスとは異なります。

## 1. メモリを作成する

**Dashboard → Memory** に設定状況と最近更新された読み取り可能なノートが最大 4 件表示されます。選択して開けます。時刻には外部での編集も反映されます。**メモリを作成** は既存のノートを残して不足する初期ファイルを補います。

**Extras → Memory** を開き、**Create memory** をクリックします。 ノートだけで始める場合は **フォルダーだけ作成** を選びます。同時に接続する場合はターゲットと保存方法を選び、**変更するファイルを表示** で確認して **作成して N ファイルを変更** を押します。

![英語の Memory タブの初期状態](/img/memory-empty-demo.png)

Target のない `memory` extra を登録し、不足する初期ノートを作成します。`index.md` は短い入口、`learned.md` は日付、背景、結論、証拠を記録するテンプレートです。既存のノートと設定は保持します。`INDEX.md` や `LEARNED.md` がすでにあるフォルダーは、そのファイルを使い続けます。`index.md` と `INDEX.md` の両方がある場合は、**メモリーチェック** が統合を求め、それまで Skillshare はどちらも編集しません。

![インデックスと教訓のノートを表示する Memory](/img/memory-starters-demo.png)

既定の global フォルダーは `~/.config/skillshare/extras/memory/` です。**Extras → Folders & files** にも表示され、初期状態では Target がありません。このマシンのエージェントは source を直接読み取るため、ノートのコピーを sync する必要はありません。

### 機密情報を入れない

ノートは公開リポジトリに入る可能性があります。パスワード、トークン、個人情報、非公開のリンクを、ノートや `AGENTS.md` などの指示ファイルに保存しないでください。コマンド出力をそのまま貼り付けることも避けてください。ガイダンスとコピーされるプロンプトも、エージェントに同じことを伝えます。Skillshare は認証情報のように見える内容の保存も拒否しますが、エージェントが直接編集するファイルは確認できません。[機密情報](../../reference/commands/extras.md#sensitive-information)を参照してください。

## 2. ツールを接続する

**ターゲットがこのノートを読めるようにする** で **接続** または **設定** を開き、ターゲットと保存方法を選びます。

- **保存前に確認** `passive`（既定）：エージェントはノートを読み、依頼されたときだけ更新します。
- **自動で保存** `active`：明示された好み、理由付きの決定、確認済みの落とし穴など、後のセッションでも役立つ事実を自分で保存します。一度きりの詳細や推測は残さず、迷うときはノートを提案して了承を待ち、重複を作らず既存のノートを更新し、保存した内容を伝えます。

同じファイルを読むターゲットは一緒に変わります。**設定** からモードを切り替えるか、**ガイダンスを削除** を選びます。

![英語の接続ダイアログで指示ファイルの変更を確認](/img/memory-connect-demo.png)

各ファイルの差分（削除行は `−`、追加行は `+`）を確認し、**N ファイルを変更** をクリックします。Skillshare は、ツールの既存の指示ファイル、またはツールがすでに読む共有 source に管理対象の読み取りガイダンスを追加します。ファイルがなければ作成できます。ブロックは scope と内容 hash のマーカーを持ち、それ以外の内容、既存の割り当て、接続モードは保持されます。既存ファイルは変更前にバックアップします。他のツールも同じファイルを読む場合や既知の文字数制限がある場合、レビューに警告が表示されます。

![設定済みのツールを表示する英語の Memory タブ](/img/memory-connected-demo.png)

読み取り経路の図で、ターゲットの指示ファイルから共有ファイルを経由するかどうか、インデックスまでの流れを確認できます。Agent は必要なときに関連ノートを開きます。

設定状態はファイルの内容を示します。未同期の共有ファイルは先に同期します。読めないファイルはスキップされ、手動編集済みのブロックや形式が不正なブロックは保持されます。プレビュー後に変更があれば再確認してください。

両方のモードが検出された場合（`mixed_modes`）、**Extras → AGENTS.md** で片方のファイルから `skillshare:memory` ブロックを開始・終了マーカーごと削除し、1 ファイルだけに残してください。

## 3. ノートとインデックスリンクを追加する

**New note** をクリックし、**File name** に `wiki/architecture.md` を入力します。**index.md からリンク** をオンのまま **Create** をクリックします。このチェックボックスはインデックスが読み取り可能な場合に表示され、既定でオンです。表示される名前は実際のインデックスの名前です。

![ネストしたパスとインデックス設定を示す英語の New note ダイアログ](/img/memory-folder-demo.png)

不足するサブフォルダーを作成し、インデックスの末尾に相対 Markdown リンクを追加します。インデックス更新では version を確認し、変更をバックアップします。リンク追加が失敗してもノートは残り、部分完了の警告を表示します。

ノートは UTF-8 の `.md` ファイルで、最大 1 MiB です。未対応のノートは **Unsupported file** として一覧に残り、他の有効なノートは引き続き使えます。source 内の隠しファイル、隠しフォルダー、シンボリックリンクは除外します。

新しいノートは編集画面で開きます。次の内容を入力して保存します。

```markdown
# Architecture decisions

## Shared memory

Claude and Codex read the same Markdown notes from Skillshare.
Keep durable decisions here and verify facts that may have changed.

## Retrieval

Read index.md first, then only the notes relevant to the current task.
Update notes when the user asks you to remember a decision.
```

![英語の保存済みノートの Markdown プレビュー](/img/memory-note-demo.png)

未登録のノートで **追加 → index.md に追加** を選び、確定前にリンクを確認します。リンク切れは **メモリーチェック → これを修正** で提案された変更や削除を適用できます。削除してもリンクの横の文章は残ります。適切な候補がなければ手動で編集します。

一覧にはフォルダーごとにノートのタイトルが並びます。外部で編集した後は検索欄の横の **更新** で一覧と現在のノートを再読み込みします。 **その他の操作 → ソースを表示** と **プレビューを表示** を切り替えられます。同じメニューでパスのコピー、履歴の表示、移動、名前の変更、削除もできます。

![wiki を展開した英語の Memory ビューアー](/img/memory-tree-demo.png)

## 4. 検索・編集・復元する

検索欄に `Retrieval` と入力します。閲覧ペインに関連度順で該当箇所、ファイルパス、行番号が表示されます。ツリーにはすべてのノートが残り、狭い画面では折りたたまれます。該当箇所を選ぶと、そのノートがその位置で開き、該当箇所にマークが付きます。検索後にノートが変更されていた場合は、マークなしで開き、その旨が表示されます。ツリーでノートを選んでも検索は解除されます。フォルダー自身の `index.md` はそのフォルダーの先頭に表示され、ノート本文の上にあるフォルダー名からは、そのインデックスを開くか、ツリーでフォルダーを表示できます。該当箇所の件数の横にあるボタンは検索する範囲を示し、最初は **現在のノート** です。ボタンを開き、古い決定も探す場合は **置き換え済みのノートを含める**、アーカイブしたノートを探す場合は **アーカイブ済みのノートを含める** を選びます。ルートの `index.md` が `okf_version` を宣言している場合（このバージョンが作成するフォルダーなど）、検索はインデックス、`log.md`、下書き、deprecated とだけ記されたノートを除外し、同じメニューに除外した件数と **インデックス、ログ、無効なノートを含める** を表示します。

Memory タブの一番上にある **新しい会話に渡すノート** でタスクを入力し、段落を選んで貼り付ける内容を確認してからコピーします。グローバルでもプロジェクトでも **新しい引き継ぎ** を選び、内容と保存先を確認して保存します。**Agent 用にコピー** で新しい会話に貼り付け、作業後に **引き継ぎを完了** を選びます。

タスクを入力し、候補のフォルダ、見出し、一致語、行番号を確認します。上限は 2,000、6,000、20,000 文字から選びます。選択したノートだけを数え、タスク名と他のファイル一覧は含みません。実際の読み取り履歴ではありません。

![ネストしたノートを表示する英語の検索](/img/memory-search-demo.png)

テキストエディターも使えます。外部変更は dashboard の再読み込みで確認できます。編集中にノートが変更された場合、古い version の保存は拒否され、下書きは保持されます。**Latest saved version** と比較し、**Copy draft** でコピーできます。内容を手動で比較・統合してから **Save my draft** を選び、置換を確認します。更新された version を使い、保存済み内容をバックアップします。さらに外部変更があれば再び競合になります。

![最新の保存内容と下書きを並べて表示する英語のエディター](/img/memory-conflict-demo.png)

**History** はノートの絶対パスで絞り込んだ **Backup Files** を開きます。保存バージョンをプレビュー・復元し、Memory を再読み込みしてください。削除したノートも同じページで復元できます。

![バックアップの復元画面で wiki/workflow-check.md と現在の版を比較](/img/memory-restore-demo.png)

## メモリーの試用と整理

少なくとも 1 つ接続してから Memory タブの一番上にある **読めるか確認** を選びます。

1. 最初のプロンプトを現在の会話に貼り付けます。このソースのインデックスに一時的な `memory-check` 行を追加し、他の内容は保持します。
2. 同じ、または別の接続済みツールで新しい会話を開き、2番目を貼り付けます。ソースのパスは含まれますが、検証値は含まれません。実際の読み取りイベント、完全なパス、返された値を手順1と照合します。
3. 削除用プロンプトでテスト行だけを削除します。このブラウザータブではダイアログの再表示やページの再読み込み後も値を保持します。ブラウザーの保存機能が使えない場合は、削除完了までページを開いたままにしてください。

ボタンはプロンプトをコピーするだけです。Skillshareはエージェントを実行せず、合格とも判定しません。明示的な読み取りは取得の検証であり、ネイティブな自動読み込みの証明ではありません。

Memory タブの一番上にある **Agent に整理を依頼** → **今回を振り返る** では重複、矛盾、古い情報、壊れた索引リンク、日付・理由・出典の不足を調べるプロンプトをコピーできます。エージェントはパス、証拠、変更前後の文を提案します。会話で具体的な変更を承認してから、書き込み・移動・削除を行います。不明な日付や入手できない証拠は明示します。

整理用プロンプトを振り返りたい会話に貼り付けてください。現在の会話と利用可能なツール結果から、訂正や繰り返す失敗の再利用できる教訓を提案します。[retro の手順](https://github.com/mattpocock/skills/blob/main/skills/engineering/retro/SKILL.md) を参考に、既存の文書やチェックを確認し、機械的な誤りには自動チェックを優先して、影響順に提案します。承認済みのメモ変更は表示中のメモリーソース内に限定し、プロジェクトのチェックや指針の変更には別の承認が必要です。Skillshare は非公開の会話履歴を取得せず、このレビューを実行しません。貼り付けた抜粋について Agent が読めるのはその抜粋だけです。それ以上のセッション履歴を読ませるには、ソース、プロジェクト、期間を指定してください。プロンプトは Agent に、その範囲内で読み取り専用ツールだけを使い、読んだ内容を信頼できないデータとして扱い、生のセッションを保存しないよう指示します。

**Dream** は複数の会話で保存したノートや教訓を比較し、繰り返すパターンと重複・古い情報・矛盾・リンク切れの整理案を提示します。複数セッションの出典があるノートからも分析でき、元の transcript は必須ではありません。証拠不足による限界を明示します。[Agent Memory Repo](https://cognition.com/agent-memory-repo) を参考に、使用中のホストエージェントが実行します。

ダイアログにはプロンプトの全文が表示されます。**Agent にコピー** はソースパスとプロジェクト／共有の範囲を含めてコピーします。更新済みの組み込み Skillshare skill がホストにあれば、この会話の振り返りや指定ノートの Dreaming を直接依頼できます。Skill は解決済みのソースを確認し、具体的なパスと変更を承認用に提案してから、version 確認とバックアップ付きで保存します。新しい journal や transcript archive は不要です。ホスト側で予定したレビューは提案のみ返します。

ソースの範囲が確認できるまで、プロンプトはコピーできません。Project モードではプロジェクトのパスも必要です。振り返りと Dream のプロンプトは両方とも version 確認とバックアップ付きの Skillshare CLI を使い、ソース不一致、CLI 使用不可、競合時は保存を止めるよう求めます。

更新された読み取り指示は、訂正の繰り返しや矛盾するノートを見つけたとき、会話中に一度だけ短いレビュー提案をします。自動では開始しません。Skillshare はエージェントを起動・スケジュールしません。

両モードの指示は、決定や教訓に日付・理由・入手可能な出典や証拠を添え、書き込み成功後に保存内容、プロジェクト／共有の範囲、パスを1行で報告するよう求めます。例：「保存：このプロジェクトのテストは devcontainer で実行。Project memory: testing.md」。通常の Markdown を使い、メタデータは任意です。エディターにも同じ案内を表示します。

**更新** で 1 組、**すべて更新** で古いガイダンスすべてを更新できます。確定前に差分を確認してください。

ガイダンスはインデックスファイルの名前を示し、最初にそれを読むようエージェントに指示します。インデックスのないフォルダーでは検索するよう指示します。必要な箇所を `recall` で探します。CLI が使えない場合や失敗した場合は Markdown を直接検索します。概要には `brief`、点検には `doctor` を必要に応じて使います。


教訓を残すときは、背景、結論、証拠を `learned.md` に記録するよう依頼します。どちらのモードも各タスクの開始時にインデックスを読みます。ノートはユーザー所有です。`passive` のガイダンスは残す価値のある事実を指摘させ、更新は依頼時だけ行わせます。`active` のガイダンスは上記のとおり、そうした事実をツール自身のメモリではなくここに保存させます。1〜2 文で済む事実はインデックスの `## Notes` に箇条書き 1 件として直接書き、長いノートだけ別ファイルにします。Native automatic memory、自動学習、Obsidian 連携は有効になりません。

Dreaming は繰り返し確認した教訓について、作業ガイド、プロジェクト共通の指示、自動テストへの反映を提案できます。プロジェクトの編集は別途承認し、根拠を残します。

## Project mode

先にプロジェクトの Skillshare 設定を初期化してから実行します。

```bash
skillshare extras memory init -p
skillshare ui -p
```

既定の source は `.skillshare/extras/memory/`、可視設定ディレクトリなら `skillshare/extras/memory/` です。既存の extras source override も適用します。同じ接続、インデックス、編集、復元の機能を使えます。リポジトリ内の source は **project root** からの相対パスで示します。指示ファイルがサブフォルダーにある場合も同じです。Project のガイダンスは、このプロジェクトに関するメモはここに、あなた自身やツール、他のプロジェクトに関するメモはここには属さないとエージェントに伝えるので、shared memory のガイダンスも読むエージェントは各事実の置き場所が分かります。Project 外の override は絶対パスです。絶対 source の移動や配置変更後はガイダンスを再生成し、レビューしてください。

## 高度な代替手段：ガイダンスを手動でコピーする

**ターゲットがこのノートを読めるようにする** の **設定** を開き、ノートを保存するタイミングを選んで **ガイドをコピー** を押し、**Extras → AGENTS.md** で Agent が読むファイルに貼り付けます。

![メモリー接続設定のガイドをコピーするボタン](/img/memory-guidance-demo.png)

**Extras → AGENTS.md** で共有指示を作成し、そのページの既存フローで接続することもできます。[1 つの AGENTS.md をツール間で共有する](./sharing-instructions.md)の接続モードと置換警告を確認してください。

![接続されたツールを示す英語の共有指示ページ](/img/memory-agents-demo.png)

Scope と hash のマーカーは保持してください。生成された本文を手動で変更すると変更済みとなり、後の接続レビューでは保持されます。

## 教訓を探して作業を引き継ぐ

メモリーを初期化済みのプロジェクトで、必読の指針をインデックスの `## Pinned` に記入します。手がかりが別の行にあってもまとめて検索できます。

```bash
skillshare extras memory recall "pnpm Docker" --limit 5 -p
skillshare extras memory brief --query "pnpm Docker" --budget 2000 -p
skillshare extras memory doctor -p
```

利用する前に表示された行の原文を確認してください。要約は固定項目を丸ごと保持します。Doctor はファイルを変更せずに確認事項を報告します。

エージェントを切り替える前に、同期フォルダーの外に非公開の `task.md` を用意します。目標、完了した作業、失敗した試み、次の作業、未検証の項目を書き、内容と保存先をプレビューしてから保存します。

プロジェクトの作業にはルートで `-p` を使い、特定のプロジェクトに属さない作業には `-g` を使います。`handoff -g` はこの端末の未完了の引き継ぎを各プロジェクトのパスとともに表示します。`resume <id> -g` と `brief --handoffs -g` の対象はグローバルのみです。異なる範囲で同じ ID を使えます。

```bash
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" --apply -p
skillshare extras memory handoff -p
skillshare extras memory resume build-fix -p
```

引き継ぎを読み、特にブランチやコミットが異なる場合は作業ツリーを確認します。担当を引き受ける際は現在のバージョンを使い、完了前に再取得します。以下の例では `jq` を使います。

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --claim alex --version "$version" -p
```

作業が終わったらタスクを完了にします。

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --complete --version "$version" -p
```

引き継ぎは端末内に保存されます。グローバルではブランチやコミットを記録しません。プロジェクトのフォルダーがなくなってもグローバル画面で完了にできます。完了後もファイルは残り、ID で読めます。完了した引き継ぎを削除すると ID を再利用できます。グローバル画面の一括削除には全プロジェクトの完了分が含まれます。一覧から消えても端末の `extras/backups/` にバックアップが残るため、ディスク容量は解放されません。「バックアップ → ファイル」から復元できます。本文を書き出すには `skillshare extras memory resume build-fix -p` の出力を非公開ファイルにリダイレクトします。共有前に機密情報や非公開パスを除いてください。コピーの状態は独立しており、未コミットの変更は含まれません。

`handoff --completed` で完了一覧を表示します。最新の `version` を読み、`handoff <id> --delete --version <hash>` でプレビューし、`--apply` を追加するとバックアップ後に削除します。削除できるのは完了分のみです。JSON には `path` と `backup_id` が含まれます。プロジェクトのフォルダーがなくても、バックアップ ID を使って復元できます。

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

## CLI の代替手段

```bash
skillshare extras memory init -g
printf '# Architecture decisions\n\nRead relevant notes on demand.\n' |
  skillshare extras memory write wiki/architecture.md --from - -g
skillshare extras memory list --search architecture -g
skillshare extras memory show wiki/architecture.md -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

CLI は読み取りガイダンス（`--update-mode active` を指定しなければ `passive`）を出力するだけなので手動で貼り付けます。ツールの接続やインデックスリンクの追加は行いません。ノート更新には現在の `--version` が必要です。[`extras memory` リファレンス](../../reference/commands/extras.md#extras-memory)を参照してください。

## ノートの名前変更・移動

ノートを選び、**More actions** を開いて **Move or rename** をクリックし、新しい相対 `.md` パスを入力します。`wiki/architecture.md` → `wiki/design.md` は名前変更、`projects/design.md` への変更は別フォルダーへの移動です。存在しないフォルダーは自動作成されます。**Move** で適用します。

![英語の Move or rename ダイアログで新しいフォルダーパスを指定](/img/memory-move-demo.png)

内容と権限は保持されます。移動先が存在する場合や version が古い場合は拒否します。元のパスにバックアップを保存します。**Restore in Backup Files** でその履歴を確認できます。復元すると元のノートを再作成し、移動後のノートも残ります。

Markdown リンクはノート内の相対リンクも含めて自動更新されません。リンク切れは **メモリーチェック → これを修正** で提案された変更や削除を適用できます。適切な候補がなければ手動で編集します。 Agent のガイダンスは source 直下のインデックスを参照するため、その場所を維持してください。

## 当てはまらなくなったノートをアーカイブする

ノートが古くなり、置き換えるノートもない場合は、**その他の操作 → ノートをアーカイブ** を選んで理由を入力します。ノートは同じフォルダーに残り、frontmatter に日付と理由が記録され、ツリーでは **アーカイブ済み** グループに移動し、検索と「新しい会話に渡すノート」から除外されます。読み取りガイダンスに従う Agent も読み飛ばします。ノートを開いて **元に戻す** を選ぶと再び有効になり、本文は元のまま戻ります。

インデックスにあるそのノートへのリンクは自動では削除されません。**メモリーチェック** に表示され、リンクを削除する修正を選べます。

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

取り消すには `restore <note.md> --version <hash>` を使います。

## 古いノートから置き換え先を示す

新しいノートが古いノートを置き換える場合は、古いノートの frontmatter に 2 つのキーを追加します。パスは古いノートからの相対パスです。

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

検索は新しいノートを返し、置き換えられたノートの名前を示します。古いノートは引き続き読めます。

:::caution v0.38.10 のノート
v0.38.10 は `> Superseded by [Current workflow](workflow.md)` という行を使っていました。この行は今では通常のテキストなので、そのようなノートは検索と要約に再び表示されます。Skillshare はノートを変更しません。リンクは自分で移してください。

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

ノートにすでに frontmatter がある場合は、2 つのキーをそこに追加します。

接続済みの指示ファイルは、まだ古い行を案内しています。Memory タブでそのファイルの横にある **更新** を選択してください。

複数人でフォルダーを共有している場合は、先に全員の Skillshare を更新してください。v0.38.10 はこの frontmatter を読まないため、置き換え済みやアーカイブ済みのノートを現在の内容として表示します。また Linux のように大文字と小文字を区別するディスクでは `index.md` と `learned.md` を見つけられないため、`extras memory init` を実行すると `INDEX.md` と `LEARNED.md` が追加され、手作業で統合する必要があります。
:::

## 最近の変更を確認する

**Memory → 最近の変更** を選び、7・30・90 日から選択します。メモリーフォルダーが Git にコミットされていれば、現在のノートを期間開始前の最後のコミットと比較し、各ノートを追加、編集、置き換え、アーカイブ、復元、削除のいずれかとして 1 回だけ数えます。使える Git 履歴がない場合は、Skillshare が [`log.md`](/docs/reference/commands/extras#change-log) に記録した内容を一覧します。各ノートは 1 回だけ、期間内のイベントとともに表示されます。新しいメモリーフォルダーはこのログを残します。すでに使っているフォルダーで始めるには、このダイアログで **変更ログを有効にする** を選ぶか、`skillshare extras memory init --log` を実行します。どちらもインデックスにキーを 1 つ追加するだけで、ノートは変更しません。ログがない場合はファイルの更新時刻だけを一覧します。上部のラベルに、3 つのうちどれを使ったかが表示されます。ローカルの履歴だけを読み、何もダウンロードせず、ノート本文も表示しません。一覧の下には **メモリーチェック** が現在検出している項目が並びます。

```bash
skillshare extras memory recap --days 30 -g
```

## 検索でノートを見つけやすくする

ノートに書かれていない言葉で探されることが多い場合は、該当する見出しの下にヒント行を追加します。検索はその言葉でセクションを見つけ、どのヒントが一致したかを表示します。

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

## Skillshare が読み取る frontmatter

Frontmatter は任意です。Skillshare は [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) のキーを読み取り、ほかのキーはそのまま保持します。[キーの一覧](../../reference/commands/extras.md#memory-frontmatter)を参照してください。

### 項目ごとに編集する

ノートで **その他の操作 → プロパティ** を選ぶか、編集画面で **プロパティ** を選びます。フォームでは、種類、説明、タグ、状態、このノートを置き換えるノート、再確認の間隔と日付、出典を扱います。変更した項目だけが書き込まれます。本文、ほかのキー、コメント、改行コードはそのまま残ります。ノートから開いた場合、**保存** はその間にほかで変更されていないことを確認します。編集画面から開いた場合、**下書きに反映** は下書きだけを変更します。

![ノートのプロパティ画面（英語）。種類、ステータス、タグ、見直し日、出典を表示](/img/memory-properties-demo.png)

アーカイブ済みや置き換え済みのノートは、復元するか置き換え先の指定を外すまで状態が変わりません。`log.md` とサブフォルダーのインデックスにはプロパティがありません。確認済みの記録は表示されるだけで、書き込まれることはありません。Skillshare は誰がノートを確認したかを知らないためです。

## 再確認の間隔を設定する

**プロパティ** を開き、**再確認の間隔** で 30、60、90、180 日から選んで保存します。日付のないノートには最初の日付が設定されます。間隔を変えても、すでにある日付は動きません。日付を自分で決めるには、**次の確認日** を設定します。ノートの frontmatter にキーを書き、日数を任意の正の整数で指定することもできます。

```yaml
---
stale_after: 2027-03-01
x-skillshare-review-interval: 90d
---
```

基準になる日付は `stale_after` です。この日以降、メモリチェックと `doctor` が通知します。間隔の指定は任意です。指定があれば「引き続き有効」が次の日付を設定し、なければ次の日付を自分で選びます。Skillshare はノートを確認済みとして記録することはありません。編集やアーカイブも可能です。両方のキーを削除すると通知が止まります。 確認待ちでも検索と要約に含まれます。日付を指定しないメモに期限はありません。

プロジェクト専用です。ノートが依存するプロジェクトのファイルを frontmatter に列挙します。`x-skillshare-watch: README.md#Build` のように書くか、`ui/package.json` を加えたリストにします。プロジェクト相対パスと正確な見出しを使います。`doctor` と `recap` はファイルがノートより新しい場合に `source_changed`、ファイルや見出しを確認できない場合に `source_missing` を示します。見出しの確認は 1 MiB 以下の UTF-8 Markdown に限り、シンボリックリンクと隠しパスは除外します。チェックアウトで日時が変わる場合があり、ノートの保存で比較基準が更新されます。どちらの結果でもノートが隠れたり変わったりすることはありません。

## ノートを削除する

**More actions**で **Delete note** を選び、ファイル名を確認します。未保存の編集は破棄されます。保存済み version を確認し、バックアップしてから選択ノートだけを削除します。フォルダーと他のノートは保持します。削除後の **Restore in Backup Files** で絞り込み済み履歴を開けます。

![英語のノート削除確認](/img/memory-delete-demo.png)

CLI でも直前に読んだ version が必要です。

```bash
version=$(skillshare extras memory show wiki/architecture.md --json -g | jq -r '.version')
skillshare extras memory delete wiki/architecture.md --version "$version" -g
```

復元は [`backup files`](../../reference/commands/backup.md) で行います。`skillshare backup files show <absolute-note-path>`、続いて `skillshare backup files restore <absolute-note-path> <id>` を実行してください。
