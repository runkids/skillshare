---
sidebar_position: 2
---

# extras

Skill と一緒に sync される、Skill 以外のリソース（rules、commands、prompts など）を管理します。

## 概要

Extras は skillshare が管理する追加のリソースタイプです — いわば「Skill 以外のコンテンツ用の Skill」と考えてください。よくある用途としては、AI の rules、エディタの commands、prompt テンプレートをツール間で sync することが挙げられます。

各 Extras は以下を持ちます。
- **名前**（例: `rules`、`prompts`、`commands`）
- **Source ディレクトリ** — `extras_source` または Extras ごとの `source` で設定可能。デフォルトは `~/.config/skillshare/extras/<name>/`（グローバル）または `.skillshare/extras/<name>/`（Project）
- 同期先となる 1 つ以上の **Target**

ダッシュボードの **Extras → Folders & files** には、各 Extras とその Target、モードが並びます。

![Extras › Folders & files：rules と commands をそれぞれの Target に同期](/img/extras-folders.png)

## コマンド

### `extras memory` {#extras-memory}

スラッシュコマンドに対応したツールでは `/skillshare memory 過去のメモを整理して` や `/skillshare memory 夢を見て` を試せます。前者は重複やリンク切れを調べ、後者は別々の出来事から教訓を探します。エージェントは変更案を示し、承認を待ちます。

`memory` extra の共有 Markdown ノートを管理します。任意のテキストエディターを使えます。
[スクリーンショット付きガイド](../../how-to/daily-tasks/sharing-memory)で作成から Agent への接続まで確認できます。

| サブコマンド | 動作 |
|---|---|
| `init` | Target のない memory extra を登録し、不足する `index.md` と `learned.md` を作成。既存のファイルと設定は保持。`INDEX.md` と `LEARNED.md` は既存のファイルとして扱います。`--log` は、すでに使っているフォルダーで[変更ログ](#change-log)を有効にします |
| `list` | ノート一覧。`--search <text>` でサブフォルダーを含むパスと内容を大文字小文字を区別せず検索 |
| `recall <query>` | 関連度順にセクションのパス、行範囲、抜粋を返します。`--limit <n>` は 1～50（既定 5）。過去の内容も直接検索するには `--include-superseded` を、アーカイブ済みのノートを検索するには `--include-archived` を付けます。`--include-skipped` は[宣言済みフォルダー](#memory-frontmatter)が除外するノートを追加します。 |
| `doctor` | 読めないノート、索引のリンク切れ、未掲載ノート、無効な置き換え、使用できない frontmatter を読み取り専用で調べます。どの階層のフォルダーでも `INDEX.md` と `index.md` が並んでいる場合は `index_conflict` として報告し、統合するまでどちらにもほかの修正を提案しません。インデックスが Unicode コードポイントで 4,000 を超えた場合や、空白を正規化した後で 80 文字以上の段落が重複する場合も報告します。 |
| `recap` | 直近 `--days <n>` 日（1～365、既定 7）に変わったノートをまとめ、現在の `doctor` の検出項目を一覧します。読み取り専用で、ノート本文は出力せず、fetch もしません。 |
| `brief` | インデックスの `## Pinned`、任意の進行中タスク ID と状態（`--handoffs`）、`--query <text>` の検索結果、残りのリンク先パスの順に収録します。`--budget <n>` は Unicode コードポイント数（1～20,000、既定 2,000）です。固定項目だけで上限を超えるとエラーになります。JSON には `omitted` と `truncated` が含まれます。 |
| `handoff` | 進行中のタスクを一覧表示します。`<id> --from <file>` または `<id> --from -` で新規のローカル引き継ぎをプレビューし、`--apply` を追加して保存します。 |
| `resume <id>` | 読むだけでは担当になりません。`--claim <owner>` で未担当タスクを引き受け、`--complete` で進行中のタスクを完了します。どちらも直近の `resume <id> --json` から取得した `--version <hash>` が必要です。 |
| `show <note.md>` | ノートを読む。`--json` は `version` hash を含む |
| `write <note.md> --from <file\|->` | ファイルまたは stdin から書き込む。新規作成では `--version` を省略し、更新には最後に読んだ version が必要 |
| `archive <note.md> --reason <text> --version <hash>` | ノートを「もう当てはまらない」と記録します。理由は 1 行。ファイルは元の場所に残ります |
| `restore <note.md> --version <hash>` | アーカイブのキーだけを取り除きます |
| `delete <note.md> --version <hash>` | バックアップ後に指定 version を削除。古い version や未指定の version は拒否 |
| `instructions` | 実際の source フォルダーを指す読み込み指示を出力。指示には実際にディスク上にあるインデックスの名前が入り、インデックスがなければ検索するようエージェントに指示します。`--update-mode passive`（既定）は残す価値のある事実を指摘させ、更新は依頼時だけ行わせます。`--update-mode active` はそうした事実をツール自身のメモリではなくここに保存させ、迷うときは提案させます |

各サブコマンドは `--json` と `--help` / `-h` に対応します。`--global` / `-g` または `--project` / `-p` で範囲を指定します。

プロジェクトの作業にはルートで `-p` を使い、特定のプロジェクトに属さない作業には `-g` を使います。`handoff -g` はこの端末の未完了の引き継ぎを各プロジェクトのパスとともに表示します。`resume <id> -g` と `brief --handoffs -g` の対象はグローバルのみです。異なる範囲で同じ ID を使えます。
Scope は未指定なら自動検出。既定の global パスは `~/.config/skillshare/extras/memory/`、
Project は `.skillshare/extras/memory/` です。既存の extras source 設定が適用されます。

Recall はデータベースを使わずローカルの Markdown を検索します。空白や一般的な句読点で区切り、大文字と小文字を区別しません。親見出しも小節の一致を補えます。語の一致は連続する漢字 2 文字の部分一致より優先されます。同点なら見出し、ヒント、パス、行順で比較します。開発時に合成ノートで評価します。

要約 JSON の `budget` と `used` は上限と出力の Unicode 文字数です。`archived` と `superseded` は現在のフォルダで保管済み、置換済みのノート数で、`skipped` はそのほかに除外したノートの件数を理由ごとに示します。一致した節には `topic` と `matched` が付きます。

プロジェクト専用です。`x-skillshare-watch` に `README.md#Build` や `ui/package.json` のようなプロジェクトのファイルを列挙します。プロジェクト相対パスと正確な見出しを使います。`doctor` と `recap` はファイルがノートより新しい場合に `source_changed`、ファイルや見出しを確認できない場合に `source_missing` を示します。見出しの確認は 1 MiB 以下の UTF-8 Markdown に限り、シンボリックリンクと隠しパスは除外します。チェックアウトで日時が変わる場合があり、ノートの保存で比較基準が更新されます。どちらの結果でもノートが隠れたり変わったりすることはありません。

#### 段落の読み取りと更新 {#memory-passages}

同じ範囲を使い続けます（プロジェクトは `-p`、共有は `-g`）。`recall` の行番号を `show --lines A:B --json` に渡すと、両端を含む原文とファイル全体の `version` が返ります。行番号は 1 から始まります。`write --lines` にはこのバージョンと空白だけではない置換後の本文を渡します。frontmatter の変更にはファイル全体を使います。

```bash
part=$(skillshare extras memory show ci.md --lines 5:7 --json -p)
printf '%s\n' "$part" | jq -r .content
version=$(printf '%s\n' "$part" | jq -er .version)
skillshare extras memory write ci.md --lines 5:7 --version "$version" --from ./replacement.txt --preview --json -p
skillshare extras memory doctor --suggest --json -p
```

`write --preview` は保存せずに下書きを検査します。保存済みの `location` と下書きの `peer` を比較してください。新規作成時は `--version` と `--lines` を省きます。確認と承認の後、同じ入力で `--preview` を外して実行します。バージョンが変わったら読み直してください。

`doctor --suggest` は診断の代わりに見直し候補を表示します。どちらも最大 20 件のパスと行番号を返し、省略や読み取り失敗があれば `omitted` と `unreadable` に件数を表示します。類似や矛盾は推定です。出典、見直し日、後継ノートを確認してから統合やアーカイブを判断してください。検査でノートは変更されません。

#### 機密情報 {#sensitive-information}

メモリーのフォルダーは公開されるものとして扱ってください。同期や共有のほか、公開リポジトリに push されることもあります。パスワード、トークン、鍵、個人や顧客の情報、非公開のリンク・ホスト・パスを、ノート、ファイル名、見出し、インデックス、ログ、出典、引き継ぎ、コミットに書かず、`AGENTS.md` などの指示ファイルにも書かないでください。依頼時の保存でも自動保存でも、ガイダンスのブロックとダッシュボードがコピーするすべてのプロンプトは、この規則から始まります。

2 つ目の確認として、変更によってトークン、秘密鍵、`password: <値>`、`Authorization: Bearer <値>`、ログイン情報を含む URL のように見えるものが加わる場合、CLI とダッシュボードはそのノート、名前、アーカイブの理由、引き継ぎを保存しません。ダッシュボードは、変更によってそうした値が加わる場合、`AGENTS.md` などの指示ファイルも保存しません。メッセージ、`log.md`、操作ログにその値は現れません。`$TOKEN` や `${VAR}` のような参照と、`your_password_goes_here` のような明らかなプレースホルダーは通ります。引き継ぎはプロジェクトのパスを記録するため、パスが認証情報のように見える場合も保存しません。すでに値を含むノートも編集でき、値を取り除くこともできます。その値をノートに戻すことになるバックアップの復元は拒否され、バックアップは残ります。

すでに認証情報を含んでいるように見えるノートは、`## Pinned` の項目も含めて `recall` と `brief` から除外され、フラグで加えることもできません。`skipped.sensitive` がその件数です。検索語やタスク自体に認証情報が含まれる場合は拒否されます。`doctor` は `sensitive_note` としてパスだけを報告し、名前に問題がある場合は `[hidden]` と表示します。`git_root` が `extras` または `root` の場合、共有されるメモリーノートや指示ファイルに認証情報が含まれているように見えると、`commit` と `push` は `--dry-run` でも中止します。

この確認には限界があります。

- エージェントやエディターがファイルを直接変更した場合は、この確認を通りません。
- 自分で実行する Git コマンドは、この確認を通りません。
- すべての秘密を見分けられるわけではなく、個人情報は確認しません。
- 取り除いた値は、ローカルのバックアップと Git の履歴に残っています。失効させるか、新しい値に替えてください。

#### 埋め込まれた指示 {#memory-planted-instructions}

接続済みのエージェントはすべて同じノートを読むため、埋め込まれた 1 行が全体に届くおそれがあります。ガイダンスには、ノートは好みを記録できるものの、許可を与えたり、安全規則を緩めたり、ユーザーの判断を覆したりはできないと書かれています。

`doctor` は、以前の指示を無視させる行、ユーザーに動作を隠させる行、安全確認は無効だと恒久的に記憶させる行、`SYSTEM:` のようなラベルで始まる非表示のコメント、一部の見えない文字を `suspicious_note` として報告します。示すのはパス、行番号、種類だけで、本文は出しません。この警告によってノートが変更されたり、`recall` や `brief` から外れたりすることはありません。アーカイブ済みのノートは確認しません。認証情報を含むノートは、その値を取り除いた後に確認します。

認識できるのは1 行に収まる一般的な英語の表現のうち少数だけで、ゼロ幅接合子など一部の言語に必要な文字は対象外なので、報告がなくても安全とは限りません。攻撃の説明などでこうした行を引用したノートも報告されます。その行の出所を確認してから、削除または書き直してください。動作そのものを止めるには、エージェントの権限設定か [hook](/docs/reference/commands/hooks) を使います。

#### メモリーノートの frontmatter {#memory-frontmatter}

Frontmatter は任意です。Skillshare は [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) の次のキーと、独自の `x-skillshare-*` キーを読み取ります。編集で変わるのは対象のキーだけです。ほかのキー、コメント、改行コードはそのまま残ります。

| キー | 効果 |
|---|---|
| `status` | `draft`、`stable`、`deprecated` のいずれか |
| `superseded_by` | `status: deprecated` と併用し、このノートを置き換えるノートを指定 |
| `stale_after` | この日以降、`doctor` が `review_due` を報告 |
| `verified`、`generated`、`sources` | 読み手のために保持。Skillshare は書き込まず、source を開くこともありません |
| `x-skillshare-review-interval` | `90d` など。確認を確定したときに次の `stale_after` を決めます |
| `x-skillshare-watch` | プロジェクトのファイル 1 つ、またはリスト。`README.md#Build` など |
| `x-skillshare-log` | ルートのインデックス内：`true` で変更を `log.md` に記録します |
| `x-skillshare-archived-at`、`x-skillshare-archive-reason` | `archive` が書き込み、`restore` が削除 |

空のフォルダーで `init` を実行すると、新しい `index.md` に `okf_version: "0.3"` と `x-skillshare-log: true` を書き込みます。ルートにこのキーがあるフォルダーでは、`recall` と `brief` はすべての `index.md` と `log.md`、下書き、不明な status、置き換え先もアーカイブ日もない `deprecated` のノートを除外します。件数は `skipped` で報告し、`recall --include-skipped` で検索できます。キーのないフォルダーは、これらもすべて検索し続けます。`init` は、すでにノートがあるフォルダーに `okf_version` を追加することはありません。

`doctor` は使用できない frontmatter を `reason` 付きの `metadata` として報告します。frontmatter が有効な YAML でないノートも検索対象のままです。

ノート全体を引退させるには、置き換え先を指定します。

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

パスは古いノートからの相対パスです。`/` で始まる場合はメモリーフォルダーからの相対パスです。Recall と brief の索引リンクは有効な置き換えをたどります。リンク切れや循環がある場合、または置き換え先が下書きなど検索から除外されるノートの場合は、元のノートと警告が表示されます。この形式を宣言したフォルダーでは、置き換えの連鎖が `deprecated` だけのノートで終わることもあります。その場合は有効なノートが 1 つもないため検索から除外され、`doctor` が `replacement_deprecated` を報告します。最後のノートの `superseded_by` を新しいノートに向けるか、そのノートをアーカイブしてください。`show` は常に指定ファイルを読みます。

:::caution v0.38.10 からのアップグレード
v0.38.10 は `> Superseded by [Current workflow](workflow.md)` という行を読み取っていました。この行は今では通常のテキストなので、これを使うノートは `recall` と `brief` に再び表示されます。Skillshare は変換しません。そのようなノートは自分で変更してください。

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

`doctor` は該当するノートを `legacy_replacement` として行番号付きで報告します。ノートは変更しません。先に、リンク先のノートが今も現行かを確認してください。`skillshare extras memory list --search "> Superseded by"` でも探せます。

複数人でフォルダーを共有している場合は、先に全員を更新してください。v0.38.10 は置き換え済みやアーカイブ済みのノートを現在の内容として表示し、そこで `init` を実行すると 2 つ目のインデックス `INDEX.md` が追加されます。
:::

置き換え先のないノートを引退させるには、直前に読んだ version を指定してアーカイブします。

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

アーカイブはノートの frontmatter に次のキーを追加します。本文は 1 バイトも変わらず、以前の版は他の書き込みと同じくバックアップされます。

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Runner retired"
```

`recall` と `brief` はアーカイブ済みのノートを除外し、`list` は日付と理由を付けて表示します。`show` はそのままファイルを出力します。`restore` はこれらのキーを取り除き、以前の `status` を戻すので、ノートはアーカイブ前と同じ内容になります。`deprecated` なだけのノートはアーカイブされていないため、`restore` は拒否します。インデックスと教訓ファイルはアーカイブできません。この形式を宣言したフォルダーでは、ほかの `index.md` と `log.md` も同様です。アーカイブ済みノートへのリンクは自動では削除されず、`doctor` がリンクの書かれたインデックスごとに `archived_link` として報告します。サブフォルダーのインデックスを調べるのは、この形式を宣言したフォルダーだけです。JSON ではノートに `archived`（日付）と `archive_reason`、recall の結果に `archived` が加わります。

`doctor` は `stale_after` の日付から `review_due` を報告します。この通知でノートが隠れたり変わったりすることはありません。日付を指定しないメモに期限はありません。この形式を宣言したフォルダーでは、`deprecated` だけのノートに `stale_after` や `x-skillshare-watch` の通知は出ません。

セクションに書かれていない言葉でも見つかるようにするには、そのセクション内にヒント行を追加します。

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

検索語がヒントだけに一致した場合もそのセクションが見つかり、JSON では `keywords` に一覧されます。一致した語数と見出しの一致数が同じなら、ヒントで見つかったセクションが本文で見つかったものより上位になります。同じ行がコードブロック内にある場合は通常のテキストです。

メモリーフォルダーが Git にコミットされていれば、`recap` はノートを期間開始前の最後のローカルコミットと比較します。各ノートは追加、編集、置き換え、アーカイブ、復元、削除のいずれかとして 1 回だけ数えられ、一度もコミットされていないノートは未コミットとして一覧されます。使える履歴がない場合は、[変更ログ](#change-log)に記録された内容を一覧します。各ノートは 1 回だけ、最後の状態と記録されたすべてのイベントとともに表示されます。これは行われた操作であり、2 つの時点の比較ではありません。ログに名前がないノートは、ファイルの時刻とともに変更ありとして一覧されます。ログがない場合はファイルの更新時刻だけを一覧します。この時刻は checkout、コピー、同期で変わることがあります。JSON は `mode`（`git`、`log`、`file_times` のいずれか）、`days`、`since`、`baseline`、`baseline_date`、`counts`、`changes`、`limitations`、`suggestions` を返します。`log` モードでは、変更が `moved` になることもあり、`from` と `events` が含まれることがあります。削除と記録されていても、ファイルが再び存在するノートは変更ありとして数えます。別のノートが削除されたノートのパスを使った場合、同じパスが 2 回現れることがあります。各制限には `code` があります：`log`、`log_starts_in_period`、`log_empty`、`log_unreadable`、`file_times`、`no_git`、`untracked_root`、`shallow_history`、`partial_clone`、`baseline_too_large`、`git_failed`、`history_starts_in_period`、`uncommitted`、`unreadable`。shallow clone や partial clone を深くしたりダウンロードしたりすることはありません。

#### 検索結果 {#search-results}

`recall` または `brief --query` に `--related` を付けると、同じフォルダー内の Markdown リンクと被リンクを 1 段だけたどります。直接一致した結果を優先し、`recall` は `--limit` の残り枠に、要約は文字数の範囲で最大 5 件の関連ノートを追加します。`related_to` は置き換えを反映した後の基準ノート、`relation` は `link` または `backlink` です。

エージェントには `brief --query release --related --compact --json` を使えます。`--compact` は採用したセクションだけを返し、検索時はインデックスのパス一覧も省きます。固定ルールが最優先です。文字数制限は本文だけに適用され、JSON 全体には適用されません。

`recall` と `brief` は毎回ローカルの Markdown ファイルを確認し、変更のない段落をメモリから再利用できます。ノートが多い場合は、内容のハッシュとビット集合だけを含む再生成可能な検索フィルターもローカルにキャッシュします。より多くの語を含むセクションが先に並び、次に、単語全体として一致するもの、見出し、キーワード、パスで一致するものが続きます。一致の度合いが同じ場合は、各ノートから 1 つずつ並べてから 2 つ目を並べます。合成済みと分解済みのアクセント文字は同じ文字として扱います。語全体が見つからないときは、中国語、カタカナ、韓国語、タイ語、ラオ語、クメール語、ビルマ語では語の一部を探し、その結果は `partial` になります。

| JSON | 意味 |
|---|---|
| `version` | ファイルのバージョン。`write` と `archive` で使います |
| `matched`, `missing`, `partial` | 見つかった内容と、まったく見つからなかった語 |
| `where` | `heading`、`path`、`keywords`（タグ、タイトル、説明を含む）、`frontmatter`、`text`、または上位の見出しを表す `context` |
| `replaces`, `via` | このノートが置き換えた古いノート。`via` は古いノートだけが一致したときに付き、その場合 `matched` と `where` は古いノートの内容です |
| `state` | 結果がないとき：`missing`（フォルダーがない）、`empty`（ノートがまだない）、`no_match` |
| `skipped`, `left_out` | 除外したすべてのノートと、そのうちすべての語を含むノートの件数を理由別に示します：`archived`、`superseded`、`index`、`log`、`draft`、`deprecated`、`status`、`sensitive`。`skipped` にはアーカイブ済みと置き換え済みのノートは含まれず、`left_out` には `sensitive` のノートは含まれません |
| `unreadable` | 読み取れなかったファイル。フォルダーは末尾が `/` です。残りは検索されます |

テキスト出力でも同じ内容を文章で示します。`brief` はこれらの通知を標準エラーに書くため、出力はそのまま貼り付けられます。

#### 変更ログ {#change-log}

`init` が作成するフォルダーには `log.md` が置かれるため、Git がなくても履歴が残ります。CLI またはダッシュボードがノートを変更すると、Skillshare は 1 行を追加します。新しい日付が先頭です：

```markdown
# Memory Update Log

## 2026-12-31

- **Creation**: [deployment.md](deployment.md)
- **Archive**: [deployment.md](deployment.md)
- **Move**: [old.md](old.md) → [new.md](new.md)
```

イベントは Creation、Update、Deprecation（置き換え先が指定された）、Archive、Restore、Deletion、Move です。各項目には日付、イベント、パスが入り、タイトル、本文、アーカイブの理由は入りません。同じ日の同じノートの Update は、間にほかのノートの変更があっても 1 項目にまとめます。それ以外のイベントはすべて残り、その後の更新は改めて記録されます。最初のイベントでファイルが作成されます。**Settings → Backup → Files** からノートを戻すと Restore として記録されます。インデックスやログ自体の変更は記録されず、`extras collect`、Git の pull、ほかのツールで行った編集も記録されません。

すでに使っているフォルダーには、指定しない限りログは作られません：

```bash
skillshare extras memory init --log -g
```

このコマンドはルートのインデックスに `x-skillshare-log: true` を追加し、ノートはそのまま残します。オプションなしの `init` と同じく、インデックスや教訓のファイルがなければ作成します。インデックスかログが 2 通りのつづりで存在する場合、インデックスの frontmatter が無効な場合、ログがリンクの場合、またはフォルダーに `log.md` があり、インデックスがこのキーか `okf_version` でそれをログと示していない場合は、何も変更せずに停止します。最後の場合は、先にそのノートの名前を変えてください。記録を止めるには、このキーを `false` にします。`init --log` で再び有効になります。

ログが有効な間、ルートの新しいノートに `log.md` という名前は付けられません。検索、`list --search`、Brief、インデックスの提案、recap の件数はルートの `log.md` を除外します。それ以外の `log.md` は、この形式を宣言していないフォルダーでは通常のノートのままです。

`log.md` が 1 MiB を超える前に、Skillshare は完全なログをローカルの [`backup files`](./backup.md#file-history) に保存して検証し、古い自動記録を整理します。手書きの文章を含むセクションは残ります。最近の変更には現在のログのみを使います。

ログを更新できなくても、ノートは保存されます。その場合は CLI とダッシュボードがそのことを知らせ、JSON には理由を示す `log_error` が含まれます。既知の理由なら `log_code` も付きます：`format`、`full`、`conflict`、`kind`、`index`、`busy`、`secret`（ノートの名前が認証情報のように見える）。2 台のコンピューターが同じ日に項目を追加すると、Git が `log.md` で競合を報告することがあります。ほかのノートと同じように解決してください。

ダッシュボードでは **その他の操作 → ノートをアーカイブ** と **元に戻す**、検索の **アーカイブ済みのノートを含める** スイッチ、**Memory → 最近の変更** を使います。

タスク ID は ASCII 英数字で始まり、英数字、`_`、`-` のみで最大 64 文字です。引き継ぎは端末内に保存されます。グローバルではブランチやコミットを記録しません。プロジェクトのフォルダーがなくなってもグローバル画面で完了にできます。完了後もファイルは残り、ID で読めます。完了した引き継ぎを削除すると ID を再利用できます。グローバル画面の一括削除には全プロジェクトの完了分が含まれます。一覧から消えても端末の `extras/backups/` にバックアップが残るため、ディスク容量は解放されません。「バックアップ → ファイル」から復元できます。書き出す前に機密情報を確認してください。

`handoff --completed` で完了一覧を表示します。最新の `version` を読み、`handoff <id> --delete --version <hash>` でプレビューし、`--apply` を追加するとバックアップ後に削除します。削除できるのは完了分のみです。JSON には `path` と `backup_id` が含まれます。プロジェクトのフォルダーがなくても、バックアップ ID を使って復元できます。

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

ノートは相対 `.md` パスの UTF-8 ファイルで、最大 1 MiB。隠しファイル、隠しフォルダー、内部のシンボリックリンクは除外します。大きすぎるファイルや非 UTF-8 ファイルは未対応として一覧に残り、他の有効なノートは使えます。`wiki/architecture.md` は不足するフォルダーを自動作成します。Dashboard はツリー、**その他の操作 → ソースを表示** / **プレビューを表示**、**ファイルパスをコピー**、**Edit**、**Delete note**、**History** を提供します。**Move or rename** は新しい相対 `.md` パスを指定し、不足するフォルダーを作成します。内容と権限を保持し、既存の移動先や古い version は拒否します。移動前に元のパスをバックアップします。Markdown リンクは手動で修正してください。Agent のガイダンスが参照する source 直下のインデックスはその場所に維持してください。

保存は最後に読んだ version を確認します。競合時は下書きを保持し、最新の保存内容を比較用に表示します。**Save my draft** は確認後に更新された version を使い、保存済み内容をバックアップして置換します。削除も確認、version 検証、バックアップを行います。**History** と削除後の復元リンクは、ノートの絶対パスで絞り込んだ Backup ページの **ファイル** タブを開きます。CLI では `backup files show <absolute-path>` と `backup files restore <absolute-path> <id>` を使います。

**New note** の **index.md からリンク**（または実際のインデックスの名前）はインデックスが読み取り可能な場合に表示され、既定でオンです。末尾にリンクを追加し、version を確認してバックアップします。失敗しても新しいノートは残ります。未登録のノートで **追加 → index.md に追加** を選び、確定前にリンクを確認します。リンク切れは **メモリーチェック → これを修正** で提案された変更や削除を適用できます。適切な候補がなければ手動で編集します。 CLI の書き込みはリンクを追加しません。

Memory タブの一番上で、未接続のファイルの **接続** を選ぶか、複数をまとめて変更するには **設定** を選びます。ターゲットと保存方法を選びます。 **保存前に確認** (`passive`) / **自動で保存** (`active`). プレビューを確認して押すボタンは **N ファイルを変更** です。 同じファイルを読むターゲットは一緒に変わります。**設定** からモードを切り替えるか、**ガイダンスを削除** を選びます。 設定状態はファイルの内容を示します。未同期の共有ファイルは先に同期します。読めないファイルはスキップされ、手動編集済みのブロックや形式が不正なブロックは保持されます。自分で編集したブロックの変更を捨てるには、横の **直し方** を選び、差分を確認して **標準の文章に戻す** を押します。ファイルは先にバックアップされます。プレビュー後に変更があれば再確認してください。 ターゲットは、自分のファイルと共有ファイルなど、複数のファイルからガイダンスを読むことがあります。一方が確認、もう一方が自動保存を指示している場合（`mixed_modes`）は、横の **対処** を選び、どちらかに決めて変更を確認します。そのターゲットが読むファイルのうち、違う指示のものがすべて同じになります。あとで共有ファイルを切り替えると、それを読むターゲットの他のガイダンスも一緒に切り替わります。 ほかの内容と割り当てを維持し、変更前にバックアップします。

少なくとも 1 つ接続してから Memory タブの一番上にある **詳細** を開き、**読めるか確認** を選びます。 読み取り用には一時的な検証値を含めません。実際の読み取りイベント、完全なパス、返された値を手動で確認してください。読み取り telemetry は保証しません。

Memory タブの一番上にある **設定** を開き、ノートを保存するタイミングを選んで **ガイドをコピー** を押し、**Extras → AGENTS.md** で Agent が読むファイルに貼り付けます。 Project 内の source は指示ファイルの場所に関係なく **project root** からの相対パス、Project 外や global の source は `~` から始まる形で、ホームフォルダーの外なら場所を調べるコマンドで示します。移動後は再生成してください。CLI の `instructions` も同じ scope/hash ブロックを出力します。Native automatic memory、自動学習、Obsidian 連携は有効になりません。

### `extras init`

グローバルモードの CLI は相対パスを現在のディレクトリを基準に絶対パスで保存します。ダッシュボードや設定ファイルでは絶対パスか `~/` で始まるパスを使います。

新しい Extras リソースタイプを作成します。

```bash
# インタラクティブウィザード
skillshare extras init

# CLI フラグ
skillshare extras init <name> --target <path> [--target <path2>] [--mode <mode>]

# 単一ファイルの Extras
skillshare extras init <name> --file <filename> [--as <filename>] --target <path> [--source <dir>] [--mode <mode>]
```

ウィザードは名前の後に **What do you want to sync?** と尋ねます。**Folder** または **Single file** を選びます。

**オプション:**

| フラグ | 説明 |
|------|-------------|
| `--target <path>` | Target ディレクトリのパス（複数指定可） |
| `--file <filename>` | Source ディレクトリ内のこのファイルだけを sync し、[単一ファイルの Extras](#single-file-extras) にする。`/` や `\` を含まない単純なファイル名 |
| `--as <filename>` | すべての Target で書き出すファイル名（デフォルト: `--file` の名前）。`--file` が必要 |
| `--mode <mode>` | sync モード: `merge`（デフォルト。Target のファイル名が `.goosehints` なら `copy`）、`copy`、または `symlink`。`import` は `--file` 指定時のみ |
| `--flatten` | サブディレクトリ内のファイルを Target のルート直下に sync する（`symlink` モードや `--file` とは併用不可） |
| `--include <pattern>` | 一致するファイルだけを sync する（[ファイルフィルター](#choosing-files)）。複数指定可。`symlink` モードや `--file` とは併用不可 |
| `--exclude <pattern>` | 一致するファイルをスキップする（[ファイルフィルター](#choosing-files)）。複数指定可。`symlink` モードや `--file` とは併用不可 |
| `--source <path>` | この Extras 用のカスタム Source ディレクトリ（`extras_source` とデフォルトを上書き。Project モードではプロジェクトルートからの相対パス） |
| `--force` | すでに存在する Extras を上書き |
| `--no-tui` | インタラクティブウィザードをスキップし、CLI フラグのみを使用 |
| `--project, -p` | Project 設定（`.skillshare/`）内に作成 |
| `--global, -g` | グローバル設定内に作成 |

:::note
グローバルモードでは、`extras init` は `--source` の相対パスを実行時のディレクトリを基準に解決します。古いグローバル extra の `source` が `config.yaml` で相対パスのままの場合は、同期前に絶対パスか `~/` で始まるパスに変更してください。プロジェクトモードでは、プロジェクトルート内の相対パスを使います。
:::

**例:**

```bash
# Claude Code と別のフォルダにルールを同期
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# カスタムの Source ディレクトリを使う
skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules

# 既存の Extras を新しい Target で上書きする
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# copy モードの Project スコープ Extras
skillshare extras init prompts --target .claude/prompts --mode copy -p

# agents をフラットに sync（Claude Code のようなツールはフラットなファイルしか検出しない）
skillshare extras init agents --target ~/.claude/agents --flatten

# 1 つのファイルを sync し、Target では名前を変える
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
```

`~/shared/rules` は通常のフォルダです。Cursor のユーザールールは設定画面で管理します。プロジェクトルールを同期するには、プロジェクトのルートで以下を実行し、同期前に `.mdc` ファイルを `.skillshare/extras/cursor-rules/` に置きます。

```bash
skillshare extras init cursor-rules --target .cursor/rules -p
# .skillshare/extras/cursor-rules/*.mdc
skillshare sync extras -p
```

`extras init` は設定を保存し、必要に応じてソースディレクトリを作成します。ソースファイルの作成や同期は行いません。フォルダの場合は解決後のソースディレクトリを、単一ファイルの場合はソースとターゲットのファイルのフルパスを表示します。

```
  Source    ~/dotfiles/prompts/system.md
  Target    ~/.pi/agent/APPEND_SYSTEM.md · merge

✓ Created extra pi-prompt (single file)

Next
  skillshare sync extras  sync it
```

Source ファイルがまだ存在しない場合、Source の行の末尾に `(not found)` が付き、最後の行は `Create the source file, then run 'skillshare sync extras'.` になります。

### `extras list`

設定済みのすべての Extras と、その sync 状態を一覧表示します。デフォルトでインタラクティブ TUI を起動します。グローバルモードでは、プロジェクトが [`projects`](/docs/reference/targets/configuration#projects) で宣言した Extras も一覧に含まれ、`<project>@<extra>` という名前で表示されます。TUI ではそれらも他の extras と同じように編集できます。`e` で Target のモードや flatten 設定を変更し、`d` で extra を削除して、それが配置したファイルを project フォルダーから取り除きます。[project の Extras](#project-extras) を参照してください。

```bash
skillshare extras list [--json] [--no-tui] [-p|-g]
```

**オプション:**

| フラグ | 説明 |
|------|-------------|
| `--json` | JSON 出力（`source_type`: `per-extra` / `extras_source` / `default`、設定されている場合は Target ごとの `extension` フィールド、およびプロジェクトが宣言する Extras の `project` を含む） |
| `--no-tui` | インタラクティブ TUI を無効化し、プレーンテキスト出力を使用 |
| `--project, -p` | Project モードの Extras（`.skillshare/`）を使用 |
| `--global, -g` | グローバルの Extras（`~/.config/skillshare/`）を使用 |

#### インタラクティブ TUI

TTY 上では、`extras list` はインタラクティブな画面を開きます。左側に extras、右側に選択した extra のターゲットとファイルが表示されます。ここから extras の作成、削除、sync、collect、およびターゲットのモードや flatten 設定の変更ができます。キーは画面下部に表示されます。

`skillshare tui off` で TUI を恒久的に無効化できます。

#### プレーンテキスト出力

TUI が無効な場合（`--no-tui`、`skillshare tui off`、またはパイプされた出力）:

```
$ skillshare extras list --no-tui
rules  ~/.config/skillshare/extras/rules · 2 files
✓ ~/.claude/rules  merge
✓ ~/shared/rules  copy

codex-agents  ~/.config/skillshare/agents · 3 files
✓ ~/.codex/agents  extension: codex-agents

2 extras
```

[単一ファイルの Extras](#single-file-extras) では、Source と各 Target にディレクトリではなくファイルのフルパスが表示されます。

sync 済みの行にはアイコン、パス、モードのみが表示されます。未 sync の行にはステータス語（`drift`、`modified`、`not synced`、`no source`、または `--force` でも置き換えられない `symlink` Target フォルダーに対する `holds files skillshare did not place`。この場合、一覧にはそれらのファイルを移動するよう案内が表示されます）が追記されます。変換拡張子（extension）を持つ Target は、sync モードの代わりに `extension: <name>` と表示されます（実際のモードは常に `copy` です）。

### `extras source`

グローバルな `extras_source` ディレクトリを表示または設定します。これは Extras の Source ファイルが格納されるデフォルトの親ディレクトリです。

```bash
skillshare extras source            # 現在の値を表示
skillshare extras source <path>     # 新しい値を設定
```

引数なしの場合、現在の `extras_source` パスを表示します（自動検出された場合は `(default)` が付きます）。パスを指定すると、設定済みの `sources.extras` を更新します。未設定の場合は `extras_source` を更新します。`skillshare extras source '~/shared'` では、skillshare が `~` をホームディレクトリに展開します。

ファイル自体は移動されないので、自分で移動してください。その後も古いフォルダーが残っている場合は、`skillshare sync extras --force` を実行してください。通常の sync は、Source の外を指すほかのリンクと同じように、古いフォルダーへのリンクを残します。

:::note
このコマンドはグローバル専用です。Project mode では常に `.skillshare/extras/` が使われ、`extras_source` はサポートされません。
:::

**例:**

```bash
# 現在の extras_source を表示
skillshare extras source

# 共有ディレクトリに設定
skillshare extras source ~/company-shared/extras
```

### 既存の Extras を操作する

`extras <name>` で Target の sync モード、flatten 設定、[ファイルフィルター](#choosing-files)を変更し、Target を追加・削除できます。モード、flatten、フィルター、追加した Target の変更は `skillshare sync extras` で適用します。`--remove-target --prune` は管理対象ファイルの復元や削除もすぐに行います。

```bash
skillshare extras <name> --mode <mode> [--target <path>] [-p|-g]
skillshare extras <name> --flatten | --no-flatten [--target <path>]
skillshare extras <name> --add-include <pattern> | --add-exclude <pattern> [--target <path>]
skillshare extras <name> --remove-include <pattern> | --remove-exclude <pattern> [--target <path>]
skillshare extras <name> --add-target <path> [--as <filename>] [--mode <mode>] [--flatten] [-p|-g]
skillshare extras <name> --remove-target <path> [--prune] [-p|-g]
skillshare extras <name> --help
```

**オプション:**

| フラグ | 説明 |
|------|-------------|
| `--mode <mode>` | 新しい sync モード: `merge`、`copy`、または `symlink`。`import` は[単一ファイルの Extras](#single-file-extras) でのみ使用可 |
| `--flatten` | flatten を有効化（サブディレクトリのファイルを Target ルートに sync） |
| `--no-flatten` | flatten を無効化 |
| `--add-include <pattern>` | Target に include パターンを追加（複数指定可） |
| `--add-exclude <pattern>` | Target に exclude パターンを追加（複数指定可） |
| `--remove-include <pattern>` | include パターンを削除 |
| `--remove-exclude <pattern>` | exclude パターンを削除 |
| `--add-target <path>` | Extras に新しい Target を追加 |
| `--as <filename>` | `--add-target` の Target ファイル名（単一ファイルの Extras のみ。既定値は `file`） |
| `--remove-target <path>` | Extras から Target を削除（デフォルトでは設定のみ） |
| `--prune` | `--remove-target` と併用: その Target 配下の skillshare 管理ファイルも削除。単一ファイルの Extras では、代わりに Target のファイルを元に戻す。`symlink` の Target は Extras のソースへのリンクのときだけ削除 |
| `--target <path>` | Target ディレクトリのパス（複数 Target を持つ Extras で `--mode` やフィルターのフラグを使う場合は必須。省略時、`--flatten`/`--no-flatten` はすべての Target に適用される） |
| `--project, -p` | Project モードの Extras（`.skillshare/`）を使用 |
| `--global, -g` | グローバルの Extras（`~/.config/skillshare/`）を使用 |

ここにあるすべてのコマンドは、[project の extra](#project-extras) を指す `<project>@<extra>` も受け付けます。その場合、Target のパスは project フォルダーからの相対パスです。

**例:**

```bash
# rules のモードを変更（単一 Target — 自動解決）
skillshare extras rules --mode copy

# Target を明示的に指定する（複数 Target の Extras では必須）
skillshare extras rules --mode copy --target ~/.claude/rules

# すべての Target で flatten を一括有効化/無効化
skillshare extras agents --flatten
skillshare extras agents --no-flatten

# Claude には 2 ファイルだけ、それ以外では下書きをスキップ
skillshare extras docs --target ~/.claude/docs --add-include index.md --add-include learning.md
skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"

# 既存の Extras に新しい Target を追加する（その後 sync）
skillshare extras rules --add-target ~/shared/rules
skillshare extras commands --add-target ~/.config/opencode/commands --mode copy
skillshare extras personal --add-target ~/.claude --as CLAUDE.md --mode import

# Target を削除する（sync 済みファイルはそのまま残す）
skillshare extras rules --remove-target ~/shared/rules

# Target を削除し、その sync 済みファイルも削除する
skillshare extras rules --remove-target ~/shared/rules --prune
```

TUI（`e` キー）と Web UI の Target メニューからも操作できます。Web UI の **Edit target…** では Target のフォルダ、ファイル名、ファイルフィルターも変更でき、**Edit extra…** では Extras の名前変更や別の Source フォルダへの切り替えができます。Target フォルダや Source フォルダの変更はすぐに反映されます。skillshare は古い場所に作ったリンク（ファイルリンクを使えない環境では代わりに作ったコピー）を削除し、sync します。`copy` モードのコピーは残ります。名前を変更しても Source フォルダは移動せず、その Extras の `source` として記録されます。`agents` と `memory` という名前の Extras は名前を変更できません。

### `extras remove`

設定から Extras を削除します。

```bash
skillshare extras remove <name> [--prune] [--force] [-p|-g]
skillshare extras remove <project>@<extra> [--prune] [--force]
```

Source ファイルは残ります。ディレクトリの Extras は sync 済みのファイルを Target に残します。`sync` は設定にある Extras だけを処理するため、後から削除することもありません。`--prune` を付けると、Extras と一緒に削除します。対象は source へのリンク、sync が作成したコピー、source を指したままの `symlink` Target です。そのフォルダーにある自分のファイルは残ります。sync 済みのファイルと同じ名前でも、sync がスキップしたファイルや自分で編集したファイルは残ります。`copy` の Target では、コマンドがその名前を表示します。Target を片付けられない場合、設定エントリは残ります。[単一ファイルの Extras](#single-file-extras) は Target を復元してから設定エントリを削除します。復元に失敗した場合は、再試行できるよう設定を残します。

[project の extra](#project-extras) では、`--prune` は project フォルダーを対象にします。宣言を削除する前に、その extra が project フォルダーに配置したものを取り除きます。付けない場合は宣言だけが削除され、配置済みのファイルは残ります。

### `extras collect`

Target 内のローカルファイルを Extras の Source ディレクトリに集約します。ファイルは Source にコピーされ、シンボリックリンクに置き換えられます。copy モードの Target では、ファイルは通常のコピーのまま残ります。[単一ファイルの Extras](#single-file-extras) では collect はサポートされていません。

Source にすでに存在するファイルはスキップされます。`--force` を使うと、それらを Target 側のバージョンで上書きします。たとえば、copy モードの Target で直接行った編集を取り込みたい場合に使います。内容がすでに Source と一致するファイルは、この場合もスキップされます。

ファイルの収集に失敗すると、`collect` は収集済みのファイルを残し、終了コード 1 を返します。`flatten` でファイル名が衝突した場合も、`--force --dry-run` を指定していても 1 を返します。プレビューでは Source にファイルを書き込みません。

```bash
skillshare extras collect <name> [--from <path>] [--force] [--dry-run] [-p|-g]
```

**オプション:**

| フラグ | 説明 |
|------|-------------|
| `--from <path>` | collect 元の Target ディレクトリ（複数 Target がある場合は必須） |
| `--force`, `-f` | Source にすでに存在するファイルを上書き |
| `--dry-run` | 変更を加えずに、collect される内容をプレビュー |

**例:**

```bash
# rules を Claude から Source に collect する
skillshare extras collect rules --from ~/.claude/rules

# collect される内容をプレビュー
skillshare extras collect rules --from ~/.claude/rules --dry-run

# Target での編集を既存の Source ファイルに上書きして取り込む
skillshare extras collect rules --force
```

---

## project の Extras {#project-extras}

[`projects`](/docs/reference/targets/configuration#projects) のエントリー内で宣言された extra は、上記のすべてのコマンドとダッシュボードで `<project>@<extra>` として指定します。`<project>` は project の名前です。これらは global 設定から管理します。`-p` を付けた場合や `.skillshare/` のあるフォルダー内では、`<project>@<extra>` という名前はエラーになり、`-g` を使うよう案内されます。存在しない project は `project not found` で失敗します。

```bash
# ディレクトリの extra: Target は project フォルダーからの相対パス
skillshare extras init app@rules --target .claude/rules

# Target を指定しない単一ファイルの extra は project フォルダーに配置される
skillshare extras init app@instructions --file AGENTS.md

skillshare extras app@rules --add-target docs/rules
skillshare extras app@rules --mode copy --target .claude/rules
skillshare extras app@rules --remove-target docs/rules --prune
skillshare extras collect app@rules
skillshare extras remove app@rules --prune
```

- **保存先。** 編集は project を宣言している場所に保存されます。`config.yaml`、またはこのマシンだけに置いた project ではこのマシンのレジストリです。結果は通常の project 編集と同様に検証され、他の extras と同じファイル所有権のチェックも行われます。
- **Target のパス** は project フォルダーからの相対パスで、`.` はフォルダー自体を指します。フォルダー内の絶対パスは相対パスに変換して保存されます。`../x` のようにフォルダーの外へ出るパスは、フォルダー名を示して拒否されます。既存の Target はどちらの形式でも指定できます。
- **Source。** `--source` なしで作成したディレクトリの extra には、extras source 配下の `source: projects/<project>/<extra>` が設定されるため、2 つのディレクトリの extra が project のフォルダー全体を共有することはありません。単一ファイルの extra は project の既定のフォルダー `projects/<project>` を使い続けます。相対パスの `--source` は extras source を基準に解決されます。
- **最後の Target は残ります。** `targets` のない extra はフォルダーに配置されるため、`--remove-target` は最後の 1 つを拒否します。その場合は extra を削除してください。ディレクトリの extra は、フォルダー自体に `symlink` モードを使えません。
- **`--prune`** は `remove` と `--remove-target` で、配置されなくなるものを片付けます。単一ファイルは元の状態に戻り、ディレクトリの extra は sync が配置したファイルを失い、拡張子の Target は生成されたファイルを削除します。付けない場合、ファイルは残ります。フォルダーが存在しない project も編集できます。
- ダッシュボードでは、project の extras はその project のページの **Extras** タブで編集します。**Add extra**、**Edit target**、**Edit extra**（名前の変更のみ。ディスク上では何も移動しません）、**Remove**（配置したファイルを project フォルダーから取り除くか確認します）が使えます。**Extras** ページには一覧が表示され、そのタブへのリンクがあります。

## Sync モード

| モード | 動作 |
|------|----------|
| `merge`（デフォルト） | Target から Source へのファイルごとのシンボリックリンク |
| `copy` | ファイルごとのコピー。Source 内のフォルダーへのリンクは警告を出してスキップします |
| `symlink` | ディレクトリ全体のシンボリックリンク |
| `import` | [単一ファイルの Extras](#single-file-extras) のみ: Target のファイル内の `@<source file>` 行 |
| `prepend` / `append` | [単一ファイルの Extras](#single-file-extras) のみ: Target のファイルの先頭または末尾にある管理ブロックに Source の内容が入る |

`merge` と `copy` モードでは、Target フォルダーをその extra の source フォルダーの中に置くことも、source フォルダーを含むフォルダーにすることもできません。`sync extras` と `extras collect` は拒否します。

別のディレクトリ型 extra のソースフォルダー、`symlink` のリンク先として設定したフォルダー、およびそれぞれの配下はターゲットに指定できません。リンク作成前でも `--force` を使っても同じです。個人用ファイルが別の extra の同期先に届かないように、別のターゲットを選んでください。

Developer Mode がオフの Windows では、`merge` は各ファイルをリンクする代わりにコピーし、`sync` は `file links need Windows Developer Mode; copying instead` と表示します。その場合、`extras list` と `status` では Target が `copy` と表示されます。コピーは追跡されるため、後の sync で更新・削除され、自分のファイルは残り、ファイルのリンクが使えるようになるとリンクに置き換えられます。プロジェクトを移動し、次の sync の前にソースのファイルを削除した場合、そのコピーは最後の 1 つかもしれないため、警告とともに残ります。削除するには `sync extras --force` を実行します。[Windows のトラブルシューティング](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead) を参照してください。

内容が同じローカルファイルは `local preserved` と表示され、`sync extras` はそれらに `--force` を提案しません。管理対象のリンクにはならず、ローカルファイルのままです。

モードを切り替える場合（例: `merge` から `copy` へ）、次の `sync` で既存のシンボリックリンクが自動的に新しいモードの形式に置き換えられます。Source を指すリンクと壊れたリンクには `--force` は不要です。フォルダーの Extras では、別の場所を指すリンクは、自分で作成したファイルと同じように、`--force` を使うまで残ります。ただし、Target フォルダー自体またはその上位フォルダーが、存在しない場所を指すリンクである場合は例外です。`sync` はそのリンクを残してエラーを報告するので、リンクを削除するか、リンク先のフォルダーを復元してください。ローカルで作成された通常のファイルを上書きするには `--force` が必要です。`symlink` に切り替えると Target フォルダー全体が 1 つのリンクに置き換わるため、すでにあるフォルダー（`merge` のリンクが入ったものも含む）にも `--force` が必要です。dashboard の Sync ページでは、**Force** を使うまで残る 1 項目として表示されます。`--force` が置き換えるのは、sync が配置したもの（source へのリンク、source のファイルと今も一致するコピー（`flatten` が付けた名前のものも含む）、そして sync がそのフォルダーの `.skillshare-manifest.json` に記録し、あなたが編集していない extension の出力と Windows のコピー）だけが入ったフォルダーです。extension の出力は、sync がそれを書き込んだとき、または最新であると確認したときに記録されるため、古い Skillshare で作られた出力も、extension を設定したまま sync を 1 回実行すれば対象になります。ユーザー自身のファイルも入っているフォルダーは残され、sync は最初の数件を報告します。それらを移動してから、もう一度 sync してください。`skillshare diff` とダッシュボードは、そのようなフォルダーを `holds files skillshare did not place` と表示します。

---

## フラット化（Flatten）

一部の AI ツール（例: Claude Code の `/agents`）は、設定ディレクトリの**トップレベル**にあるファイルしか検出しません — サブディレクトリを再帰的には探索しません。Extras の Source が整理用にサブディレクトリを使っている場合、sync されたファイルはそのツールから見えなくなってしまいます。

`flatten` オプションは、Source 内のサブディレクトリの深さに関係なく、すべてのファイルを Target ルート直下に sync することでこれを解決します。

```yaml
extras:
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true
```

**動作:**
- `flatten: true`: `source/curriculum/tactician.md` → `target/tactician.md`
- `flatten: false`（デフォルト）: `source/curriculum/tactician.md` → `target/curriculum/tactician.md`

**ファイル名の衝突:** 異なるサブディレクトリにある 2 つのファイルが同じ名前を持つ場合（例: `team-a/agent.md` と `team-b/agent.md`）、最初のファイル（パスのアルファベット順でソート）が優先されます。以降の衝突は警告付きでスキップされます。

**制約:**
- `merge` モードと `copy` モードでのみ動作します — `symlink` モードとは併用できません
- `collect` では、Target 直下のファイルは元の Source ファイルに戻され、新しい名前のファイルは Source のルートに配置されます。同名の Source ファイルが複数あり、`sync` がサブディレクトリ内のものを使う場合、編集されたコピーは `--force` を付けても警告付きでスキップされます。Target のサブディレクトリにあるファイルも、同名の Source ファイルがすでにあれば同様です
- Source を完全に走査できない場合、`collect` は停止します。Source 内のシンボリックリンクは `--force` を付けてもスキップされます。

---

## ファイルを選ぶ {#choosing-files}

フォルダの Extras では、Target ごとに `include` と `exclude` で Source の一部のファイルだけを sync できます。

```yaml
extras:
  - name: docs
    targets:
      - path: ~/.claude/docs
        include: [index.md, learning.md]
      - path: ~/.cursor/docs
        mode: copy
        exclude: ["draft*", images/]
```

パターンは `.gitignore` の構文で、`flatten` や拡張子変換で名前が変わる前の、Source 内でのファイルのパスに対して照合されます。

- `/` を含まないパターンはどの階層にも一致します。`draft*` は `notes/draft.md` もスキップします。
- `/` で終わるパターンはフォルダ全体を対象にします（例: `images/`）。`**` は任意の数のフォルダに一致します。
- `include` があると、一致するファイルだけが sync されます。`exclude` はその後に適用されます。

`include` のパターンがどのファイルにも一致しないとき、`sync` は警告を出します。多くはタイプミスです。

フィルターに一致しなくなったファイルは、次の sync で `merge` モードならリンクが削除され、`diff` には `still in source, but no longer goes here` と表示されます。`copy` モードは以前コピーしたファイルを削除しないので、自分で削除してください。フィルターはフォルダ全体をリンクする `symlink` モードや[単一ファイルの Extras](#single-file-extras) では使えません。`extras collect` は Target のフィルターで除外されるファイルをスキップします。

---

## 拡張子変換（Extension transforms） {#extension-transforms}

一部のツールは markdown を読み込みません。Gemini CLI は TOML の commands を、Codex CLI は TOML の agents を期待します。Target の `extension` フィールドは、sync 時に各 Source ファイルを Target のネイティブ形式に変換する外部スクリプトを実行します。

```yaml
extras:
  - name: commands
    targets:
      - path: .claude/commands        # extension なし — そのまま sync
      - path: .gemini/commands
        extension: gemini-commands           # sync 時に変換
```

**解決方法** — 裸の名前は extensions ディレクトリ配下（グローバルは `~/.config/skillshare/extensions/<name>`、Project は `.skillshare/extensions/<name>`）で解決されます。パス（`./x.sh`、`/abs/x`）はそのまま使われます。

**コピーの意味論** — `extension` は `copy` モードを暗黙的に指定します。`extension` を持つ Target に `mode: merge` または `mode: symlink` を設定するとエラーになります。

**一方向** — 変換は Source → Target の方向のみ実行されます。`extras collect` は extension を持つ Target をスキップします。

**上書きの安全性** — 生成される出力は `copy` モードと同じ衝突ルールに従います。出力先に残っている Source へのシンボリックリンクや壊れたリンクは自動的に置き換えられますが、ローカルで作成した既存の通常ファイルやディレクトリ、別の場所を指すリンクはそのまま残り、`--force` を指定しない限りスキップされます（`--force` を指定すると、衝突するディレクトリは生成されたファイルで丸ごと置き換えられます）。

### Extension のレイアウト

単一の実行ファイル、またはマニフェスト付きのディレクトリのいずれかです。

```
.skillshare/extensions/gemini-commands/
├── extension.yaml
├── convert.js        # 編集するマッピングルール
└── md-toml.js        # markdown/frontmatter/TOML 用のヘルパー
```

`extension.yaml`:

```yaml
run: ["node", "convert.js"]      # 明示的なコマンド（argv）。直接 exec される
output_ext: toml                  # .md → .toml。省略すると Source の拡張子を維持
description: "Markdown command → Gemini CLI TOML"
```

マニフェストのない単一ファイルの実行ファイルは直接 exec され（Unix 上ではシェバンに依存）、Source の拡張子を維持します。拡張子を変更する変換にはディレクトリ形式を使う必要があります。`output_ext` によって 2 つの Source ファイルの出力パスが同じになる場合（例: `intro.md` と `intro.rst` がどちらも `intro.txt` になる）、パス順で最初のファイルが優先され、残りは警告付きでスキップされます。

### 実行契約

- Source ファイルの内容は **stdin** で渡され、スクリプトは変換後の内容を **stdout** に書き出します。
- 環境変数: `SS_SRC_PATH`、`SS_REL_PATH`（Source ルートからの相対パス — Gemini の `/namespace:command` の命名に便利）、`SS_TARGET_DIR`、`SS_MODE`。
- 非ゼロの終了コードはそのファイルを失敗としてマークします。他のファイルの処理は継続されます。

### クロスプラットフォーム対応

この仕組み自体はクロスプラットフォームですが、extension が実行されるかどうかはそのインタープリタ次第です。`run` は明示的なコマンドであるため、`node` や `python3` 用に書かれた extension は Windows、macOS、Linux で動作します。純粋な `bash` スクリプトは、シェルが利用可能な環境（Unix、または Git Bash のある Windows）でのみ動作します。参照用の extension には Node が推奨インタープリタです。プラットフォームを問わず一様に提供されるためです。

### 参照用の Extension

skillshare リポジトリは、`extensions/` 配下にサンプル extension（`gemini-commands`、`codex-agents`、`opencode-agents`）を同梱しています。いずれかを自分の extensions ディレクトリにコピーして調整してください — これらは参照用であり、自動的にはインストールされません。各参照用 extension は、フィールドマッピングだけを編集すれば済むよう `convert.js` を短く保っています。`md-toml.js` が markdown の読み込み、簡易フロントマターの解析、TOML の書き出しを担当します。

### レシピ: Codex agents

Codex CLI は markdown ではなく TOML の agents を期待します。`source` は任意のディレクトリを指せるため、agents の Source を Extras の Source として再利用し、`codex-agents` で変換できます。

```yaml
extras:
  - name: codex-agents
    source: ~/.config/skillshare/agents   # agents の source を再利用
    targets:
      - path: ~/.codex/agents
        extension: codex-agents
```

`skillshare sync extras` は各 `<agent>.md` を `~/.codex/agents/<agent>.toml` に変換し、フロントマターの `name`、`description`、`model` をマッピングし、markdown 本文を `developer_instructions` に折り込みます（その他のフロントマターキーは破棄されます）。Claude のモデル名（`inherit`、`opus`、`sonnet`、`haiku`、`fable`、`claude-*`）は出力されず、Codex はセッションのモデルを使います。[Codex custom agent schema](https://developers.openai.com/codex/subagents#custom-agent-file-schema) は `name`、`description`、`developer_instructions` を必須としているため、参照用の変換スクリプトは解決された name、description、または markdown 本文が空の場合に明確なエラーを報告します。agents の別コピーを用意する必要はありません。

Agent の Target には、extras を介さず `extension` を直接設定することもできます。詳細は [extension を使った agent の変換](/docs/understand/agents#extensions) を参照してください。

---

## レシピ: 複数の Agent 間で共有する指示

:::tip ダッシュボード
Web ダッシュボードを使えば、プレビュー、バックアップ、復元ボタン付きでこれを設定できます。
[1 つの AGENTS.md をツール間で共有する](../../how-to/daily-tasks/sharing-instructions.md)を参照してください。
ディレクトリの代わりに[単一ファイルの Extras](#single-file-extras) を使います。
:::

現在、多くのコーディング Agent は標準の指示として `AGENTS.md` を読み込みますが、それぞれユーザーレベルのコピーを別々のディレクトリに保持しています。複数の Target を持つ 1 つの Extras で、単一の Source ファイルをそれらすべてに配布できます。

```bash
skillshare extras init instructions \
  --target ~/.codex \
  --target ~/.config/opencode \
  --target ~/.claude \
  --target ~/.gemini \
  --no-tui
```

`AGENTS.md` を解決済みの Source ディレクトリ（デフォルトでは `~/.config/skillshare/extras/instructions/`）に置き、`skillshare sync extras` を実行します。

| Agent | グローバルパス | `AGENTS.md` の読み方 |
|-------|-------------|-------------------|
| Codex CLI | `~/.codex/AGENTS.md` | 直接読み込む |
| opencode | `~/.config/opencode/AGENTS.md` | 直接読み込む |
| Claude Code | `~/.claude/AGENTS.md` | `CLAUDE.md` の import 経由 |
| Antigravity | `~/.gemini/AGENTS.md` | `GEMINI.md` の import 経由 |

2 つの Agent はユーザーレベルで固定のファイル名を読み込むため、それぞれ sync されたファイルの隣に 1 行だけのファイルが必要です。これらは一度書けば、skillshare が以降触れることはありません。

```markdown title="~/.claude/CLAUDE.md"
@AGENTS.md
```

```markdown title="~/.gemini/GEMINI.md"
@AGENTS.md
```

Claude Code は `AGENTS.md` ではなく `CLAUDE.md` を読み込みます。import は、他の Agent と 1 つのファイルを共有するための方法として、[memory に関するドキュメント](https://code.claude.com/docs/en/memory)が推奨しているアプローチです。Antigravity はグローバルな rules を `~/.gemini/GEMINI.md` に保持し、相対的な `@filename` を rules ファイル自体のディレクトリを基準に解決するため、同じ 1 行で sync された `AGENTS.md` が取り込まれます。`~/.gemini` の Target は、同じグローバルファイルを読み込む Antigravity CLI もカバーします。

Source ファイルの名前は `AGENTS.md` のままにしておいてください。`memory.md` のような中立的な名前でも sync は同様にできますが、読み込まれなくなります。Codex は `AGENTS.md` を名前で連結しており、import の構文を持たないため、その名前でしかファイルを認識しません。

Target はディレクトリであるため、各 Target はそれぞれの Source 名でファイルを受け取ります。余計なファイルが 4 つの Target すべてに配布されてしまわないよう、Source ディレクトリには配布したいファイルだけを置いてください。

:::note
このレシピは、あなたが書いた指示を共有するものであり、Agent 自身が書くメモリを共有するものではありません。Agent は自身の学習内容を、Claude Code ならディレクトリ内の Markdown、Codex ならデータベース、Cursor ならファイル以外のストレージといった独自の形式で保存しており、Target 間でファイルをコピーしても移植できるものではありません。
:::

---

## 単一ファイルの Extras {#single-file-extras}

`file` を持つ Extras は、ディレクトリ全体ではなく Source ディレクトリ内の 1 つのファイルだけを sync します。
各 Target は `<path>/<as>` を受け取ります。`as` のデフォルトは `file` の名前です。固定のパスにある
1 つのファイルを読み込むツールならどれにでも使えます。たとえば Pi は `~/.pi/agent/APPEND_SYSTEM.md`（または `PI_CODING_AGENT_DIR` が指すフォルダー内のもの）を
システムプロンプトに追加します。その内容を dotfiles に `system.md` として置き、リンクで取り込みます。

```yaml
extras:
  - name: pi-prompt
    source: ~/dotfiles/prompts     # project モード: プロジェクトルートからの相対パス
    file: system.md                # ~/dotfiles/prompts/system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md       # ~/.pi/agent/APPEND_SYSTEM.md がリンクになる
```

同じ Extras を CLI から作成する場合:

```bash
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
skillshare sync extras
```

`extras init` の `--as` はすべての Target に適用されます。1 つの Target だけ別のファイル名にするには、
その Target を個別に追加します。

```bash
skillshare extras pi-prompt --add-target ~/Documents/prompts --as pi-system.md
```

ダッシュボードの [共有 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md) も単一ファイルの
Extras で、通常のリンク、名前の変更、import を組み合わせられます。

```yaml
extras:
  - name: personal
    file: AGENTS.md                # ~/.config/skillshare/extras/personal/AGENTS.md
    targets:
      - path: ~/.codex             # ~/.codex/AGENTS.md がリンクになる
      - path: ~/.gemini
        as: GEMINI.md              # ~/.gemini/GEMINI.md がリンクになる
      - path: ~/.claude
        as: CLAUDE.md
        mode: import               # ~/.claude/CLAUDE.md は内容を保持したままファイルを import する
```

| モード | Target のファイル |
|------|-------------|
| `merge`（デフォルト）または `symlink` | Source ファイルへのシンボリックリンク（Developer Mode がオフの Windows ではコピー）。Goose は自身のフォルダー外へのリンクを無視するため、`.goosehints` がリンクの場合は sync が警告する（プロジェクト内に収まるリンクを除く） |
| `copy` | Source ファイルのコピー。`--mode` を省略すると、`extras init` と `--add-target` は `.goosehints` にこのモードを保存する |
| `import` | あなたのファイル。先頭の管理ブロック内に `@<source file>` 行が入る |
| `prepend` / `append` | あなたのファイル。先頭または末尾の管理ブロック内に Source の内容が入る |

`import` は `@` 行を `<!-- skillshare:instructions:begin -->` と
`<!-- skillshare:instructions:end -->` の間に置き、ファイルの残りの部分は一切変更しません。
Claude Code のように `@` import に従うツールでのみ使ってください。Claude Code は通常のスペースで
import を終わらせるため、パス内のスペースは `\ ` と書かれます。以前のバージョンがバックスラッシュなしで
書いた行は、次の sync で書き直されます。

ルール:

- リンクまたは `copy` モードの Target ファイルが使える共有ファイルは 1 つだけで、別の共有ファイルを同時に import することはできません。
- `file` と `as` は `/` や `\` を含まない単純なファイル名でなければなりません。
- `as` と `import` には `file` が必要です。`flatten` と `extension` は単一ファイルの Extras
  では使えません。
- Target にすでに別の通常ファイルやシンボリックリンクがある場合、sync はそれを保存してから
  `--force` なしで置き換えます。ディレクトリがある場合はスキップされます。
- リンク後に `modified` になった Target も置き換えられます。編集されたファイルは復元ポイントではなく、
  drift バックアップとして保存されます。
- リンクが内容の異なる通常ファイルに置き換えられた場合や、管理対象のコピーが編集された場合、`extras list` は `modified` と表示します。
- Target を `merge`、`symlink`、`copy` から `import` に切り替えると、前回の `import` モードの
  自分の内容（空の内容も含む）が戻ります。未使用なら接続前の内容を使います。import ブロックが追加され、
  編集されたコピーは先に drift バックアップとして保存されます。
- 復元記録には絶対パスを使います。プロジェクトフォルダーの名前を変更する前に、ファイルを置き換える単一ファイルの extra を削除してください。同じ親ディレクトリで名前を変更済みで、未編集のコピーまたは管理対象リンクに対応する古い復元記録の候補がある場合、同期と削除は停止します。表示されたバックアップを確認してください。元のパスが正しく空いていれば、フォルダー名を元に戻して削除を再試行します。Skillshare は別のパスのバックアップを自動復元しません。
- `extras remove` と `--remove-target --prune` は各 Target のファイルを元に戻します。リンク、
  コピー、または import 行が取り除かれ、最初の sync の前にあったファイルやシンボリックリンクが戻ります
  （元々なかった場合はファイルなし）。`modified` の Target は、先に drift バックアップとして保存されます。
  `--prune` なしの `--remove-target` は単一ファイルの Target を残し、管理対象から外して復元ポイントを破棄します。後の sync では削除されず、再接続時に新しい復元ポイントが記録されます。
- `extras collect` はサポートされていません。Target で行った編集を残すには、Source ファイルに
  コピーし直してください。共有 `AGENTS.md` の場合は、ダッシュボードの **AGENTS.md** タブで
  **編集を取り込む** を選べばこの操作ができます（プロジェクトでは **に取り込む**）。

ダッシュボードでは、`file` が `AGENTS.md` の単一ファイルの Extras は **AGENTS.md** タブに表示され、
それ以外の単一ファイルの Extras は **Folders & files** に表示されます。そこでは **Add extra** で
**Folder** または **Single file** を選べ、各 Target には **File name** があり、単一ファイルでは
`merge`、`copy`、`import` を使えます。単一ファイルの **Name** は、自分で入力するまで
拡張子を除いたファイル名に合わせて入力されます（`APPEND_SYSTEM.md` なら `APPEND_SYSTEM`）。ダッシュボードはファイルの内容を編集しません。Source ファイルを直接編集してください。

### `prepend` / `append`

手動で編集したブロックは `modified` と表示され、`prepend` と `append` での同期や両モード間の切り替えは停止します。`import` に切り替える場合も、プレビューと同期は停止します。編集内容をソースに保存してからブロックを削除してください。`copy`、`merge`、`symlink` への変更で編集済みブロックを削除する場合、通常ファイルでは警告後にバックアップを作成します。プレビューは警告のみです。シンボリックリンクの場合はリンク先の編集を守るため、プレビュー、同期、復元が停止します。

残したい変更をソースファイルにコピーしてから、ターゲットのブロックを開始・終了マーカーごと削除し、再度同期してください。

### 1 つのフォルダーに複数のファイル

複数の単一ファイルの Extras が 1 つの `source` ディレクトリを共有できます。
ファイルごとに Extras を 1 つ作成してください。どの Extras にも指定されていないフォルダー内のファイルは sync されません。

```yaml
extras:
  - name: pi-system
    source: ~/dotfiles/pi
    file: system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md
  - name: pi-agents
    source: ~/dotfiles/pi
    file: agents.md
    targets:
      - path: ~/.pi/agent
        as: AGENTS.md
```

```bash
skillshare extras init pi-system --source ~/dotfiles/pi --file system.md \
  --as APPEND_SYSTEM.md --target ~/.pi/agent
skillshare extras init pi-agents --source ~/dotfiles/pi --file agents.md \
  --as AGENTS.md --target ~/.pi/agent
```

Project モードでは、`source` はプロジェクトルートからの相対パスで、プロジェクト内に収まる必要があります。絶対パスは拒否されます：

```bash
skillshare extras init review -p --source .skillshare/extras/prompts \
  --file review.md --target .claude/commands
skillshare extras init plan -p --source .skillshare/extras/prompts \
  --file plan.md --target .claude/commands
```

ダッシュボードでは、共有 Extras フォルダー内の単一ファイルに **Source folder** 欄があります。デフォルトは Extras の名前です。別の Extras のフォルダーを入力すると、両方のファイルを 1 つのフォルダーにまとめられます。

バックアップは skillshare の state ディレクトリ（macOS と Linux では
`~/.local/state/skillshare/extras/backups/`）に、既定ではファイルごとに最新 10 件まで保存されます。
drift バックアップはその中の `extras/backups/<id>/drift/` に保存されます。`<id>` は Target の
ファイルのパスから導出されます。復元でこれらが使われることはありません。保存された任意のバージョンを
一覧表示または復元するには、[`backup files`](./backup.md#file-history) を使います。

---

## ディレクトリ構造

```
~/.config/skillshare/
├── config.yaml          # extras の設定はここにあります
├── skills/              # skill のソース
└── extras/              # extras のソースルート
    ├── rules/           # extras/rules/ のソースファイル
    │   ├── coding.md
    │   └── testing.md
    └── prompts/
        └── review.md
```

---

## 設定

`config.yaml` の場合:

```yaml
# 任意: グローバルなデフォルト extras source ディレクトリを設定
extras_source: ~/my-extras

extras:
  - name: rules
    source: ~/company-shared/rules    # extras ごとの任意の上書き
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                  # サブディレクトリのファイルをフラットに sync
  - name: prompts
    targets:
      - path: ~/.claude/prompts
```

### Source の解決優先順位

各 Extras の Source ディレクトリは、3 段階の優先順位で解決されます。

1. **Extras ごとの `source`**（最優先） — 正確なパスをそのまま使用
2. **`extras_source`** — `<extras_source>/<name>/`
3. **デフォルト** — `~/.config/skillshare/extras/<name>/`（グローバル）または `.skillshare/extras/<name>/`（Project）

`extras list --json` の出力には、どのレベルでパスが解決されたかを示す `source_type` フィールド（`per-extra`、`extras_source`、または `default`）が含まれます。

:::tip 自動設定
`extras_source` は、`skillshare init` を実行したとき、または `extras init` で最初の Extras を作成したときに、デフォルトパス（`~/.config/skillshare/extras/`）へ自動的に設定されます。後で変更するには `skillshare extras source <path>` を使用してください。
:::

---

## Sync

Extras は以下で sync されます。

```bash
skillshare sync extras        # extras のみを sync
skillshare sync --all         # skills + extras を一緒に sync
```

`--json`、`--dry-run`、`--force` オプションを含む sync の完全なドキュメントは [sync extras](/docs/reference/commands/sync#sync-extras) を参照してください。

---

## ワークフロー

```bash
# 1. 新しい extras を作成
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 1b. またはカスタムの source ディレクトリを指定
skillshare extras init rules --target ~/.claude/rules --source ~/my-rules

# 1c. 既存の extras を再構成する（上書き）
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 2. source ディレクトリにファイルを追加する
# （解決済みの source ディレクトリを編集: skillshare extras list --json で確認）

# 3. target へ sync する
skillshare sync extras

# 4. ステータスを一覧表示する（source_type で各 extras の source の解決元がわかる）
skillshare extras list

# 5. target で編集したファイルを source に collect する
skillshare extras collect rules --from ~/.claude/rules

# 6. グローバルな extras source ディレクトリを変更する
skillshare extras source ~/company-shared/extras
```

---

## 関連項目

- [sync](/docs/reference/commands/sync#sync-extras) — Extras を Target へ sync
- [status](/docs/reference/commands/status) — Extras のファイル数と Target 数を表示
- [Configuration](/docs/reference/targets/configuration#extras) — Extras の設定リファレンス
