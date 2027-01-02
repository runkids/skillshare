---
sidebar_position: 2
---

# extras

skill과 함께 동기화되는 skill이 아닌 리소스(rules, commands, prompts 등)를 관리합니다.

## Overview

Extras는 skillshare가 관리하는 추가 리소스 유형입니다 — "skill이 아닌 콘텐츠를 위한 skill"이라고 생각하면 됩니다. 일반적인 사용 사례로는 AI rules, 에디터 commands, prompt 템플릿을 여러 도구에 걸쳐 동기화하는 것이 있습니다.

각 extra는 다음을 가집니다:
- **name** (예: `rules`, `prompts`, `commands`)
- **source directory** — `extras_source` 또는 extra별 `source`로 설정 가능하며, 기본값은 `~/.config/skillshare/extras/<name>/` (전역) 또는 `.skillshare/extras/<name>/` (프로젝트)
- 파일이 동기화되는 하나 이상의 **target**

대시보드의 **Extras → Folders & files**에는 각 extra와 그 Target, 모드가 표시됩니다.

![Extras › Folders & files: 각 Target에 동기화된 rules와 commands](/img/extras-folders.png)

## Commands

### `extras memory` {#extras-memory}

슬래시 명령을 지원하는 도구에서 `/skillshare memory 지난 메모 정리해 줘` 또는 `/skillshare memory 꿈을 꿔 줘`를 사용해 보세요. 전자는 중복 및 깨진 링크를 찾고 후자는 서로 다른 사건의 교훈을 비교합니다. 에이전트가 변경을 제안하고 승인을 기다립니다.

`memory` extra의 공유 Markdown 노트를 관리합니다. 원하는 텍스트 편집기를 사용할 수 있습니다.
[스크린샷 가이드](../../how-to/daily-tasks/sharing-memory)에서 생성부터 Agent 연결까지 확인하세요.

| 하위 명령 | 동작 |
|---|---|
| `init` | Target이 없는 memory extra를 등록하고 누락된 `index.md`, `learned.md`를 생성. 기존 파일과 설정 유지. `INDEX.md`와 `LEARNED.md`는 기존 파일로 간주. `--log`는 이미 사용 중인 폴더에서 [변경 로그](#change-log)를 켭니다 |
| `list` | 노트 목록. `--search <text>`로 하위 폴더를 포함한 경로와 내용을 대소문자 구분 없이 검색 |
| `recall <query>` | 관련도 순으로 섹션의 경로, 줄 범위와 발췌문을 반환합니다. `--limit <n>` 범위는 1~50(기본 5)입니다. `--include-superseded`를 추가하면 이전 내용을, `--include-archived`를 추가하면 보관된 노트를 검색합니다. `--include-skipped`는 [선언된 폴더](#memory-frontmatter)가 제외하는 노트를 추가합니다. |
| `doctor` | 읽을 수 없는 노트, 끊어진 색인 링크, 색인에 없는 노트, 잘못된 대체 관계, 사용할 수 없는 frontmatter를 읽기 전용으로 검사합니다. 어느 단계의 폴더든 `INDEX.md` 옆에 `index.md`가 있으면 `index_conflict`로 보고하며, 합치기 전에는 두 파일에 다른 수정을 제안하지 않습니다. 색인이 유니코드 코드 포인트 4,000개를 초과하거나 공백 정규화 후 80개 이상인 문단이 중복될 때도 알립니다. |
| `recap` | 최근 `--days <n>`일(1~365, 기본 7) 동안 바뀐 노트를 요약하고 현재 `doctor` 검사 결과를 나열합니다. 읽기 전용이며 노트 본문을 출력하지 않고 fetch도 하지 않습니다. |
| `brief` | 색인의 `## Pinned`, 선택한 활성 작업 ID와 상태(`--handoffs`), `--query <text>` 검색 결과, 남은 링크 경로 순으로 담습니다. `--budget <n>`은 유니코드 코드 포인트 수(1~20,000, 기본 2,000)입니다. 고정 항목만으로 한도를 초과하면 오류가 발생합니다. JSON에는 `omitted`와 `truncated`가 포함됩니다. |
| `handoff` | 활성 작업을 나열합니다. `<id> --from <file>` 또는 `<id> --from -`로 새 로컬 인계 기록을 미리 보고 `--apply`를 추가해 저장합니다. |
| `resume <id>` | 읽기만 하면 담당자가 바뀌지 않습니다. `--claim <owner>`로 대기 중인 작업을 맡거나 `--complete`로 활성 작업을 완료합니다. 두 변경 모두 최신 `resume <id> --json`의 `--version <hash>`가 필요합니다. |
| `show <note.md>` | 노트 읽기. `--json`에는 `version` hash 포함 |
| `write <note.md> --from <file\|->` | 파일 또는 stdin에서 내용 읽기. 새 노트는 `--version`을 생략하고 업데이트는 마지막으로 읽은 version 필요 |
| `archive <note.md> --reason <text> --version <hash>` | 노트를 더 이상 해당하지 않는 것으로 표시합니다. 이유는 한 줄입니다. 파일은 제자리에 남습니다 |
| `restore <note.md> --version <hash>` | 보관 키만 제거합니다 |
| `delete <note.md> --version <hash>` | 백업 후 지정 version 삭제. 오래되거나 누락된 version은 거부 |
| `instructions` | 실제 source 폴더를 가리키는 읽기 지침 출력. 지침에는 디스크에 있는 색인의 실제 이름이 들어가며, 색인이 없으면 에이전트에게 검색하라고 지시합니다. `--update-mode passive`(기본값)는 남길 만한 사실을 알려 주되 요청할 때만 노트를 업데이트하게 하고, `--update-mode active`는 그런 사실을 도구 자체 메모리 대신 여기에 저장하고 확실하지 않으면 제안하게 합니다 |

각 하위 명령은 `--json`과 `--help` / `-h`를 지원합니다. `--global` / `-g` 또는 `--project` / `-p`로 범위를 선택하세요.

프로젝트 작업은 프로젝트 루트에서 `-p`를 사용하고 단일 프로젝트에 속하지 않는 작업은 `-g`를 사용하세요. `handoff -g`는 이 컴퓨터의 미완료 인계와 각 프로젝트 경로를 표시합니다. `resume <id> -g`와 `brief --handoffs -g`는 전역 인계만 읽습니다. 범위가 다르면 같은 ID를 사용할 수 있습니다.
Scope는 생략하면 자동 감지합니다. 기본 global 경로는 `~/.config/skillshare/extras/memory/`,
Project는 `.skillshare/extras/memory/`입니다. 기존 extras source 설정이 적용됩니다.

Recall은 데이터베이스 없이 로컬 Markdown을 검색합니다. 공백과 일반적인 문장 부호로 단어를 나누고 대소문자를 구분하지 않습니다. 상위 제목도 하위 섹션의 일치에 반영합니다. 단어 일치는 인접한 한자 두 글자의 부분 일치보다 우선합니다. 동점이면 제목, 힌트, 경로, 줄 순으로 비교합니다. 개발 시 합성 노트로 검색 품질을 평가합니다.

요약 JSON의 `budget`과 `used`는 한도와 출력의 유니코드 문자 수입니다. `archived`와 `superseded`는 현재 폴더에서 보관되거나 대체된 노트 수이며, `skipped`는 그 밖에 제외한 노트를 이유별로 셉니다. 일치하는 섹션에는 `topic`과 `matched`가 포함됩니다.

프로젝트 메모리에서만 `x-skillshare-watch`에 `README.md#Build`나 `ui/package.json` 같은 프로젝트 파일을 나열합니다. 프로젝트 상대 경로와 정확한 제목을 사용하세요. `doctor`와 `recap`은 파일이 노트보다 최신이면 `source_changed`, 파일이나 제목을 확인할 수 없으면 `source_missing`을 표시합니다. 제목 검사는 1 MiB 이하 UTF-8 Markdown만 읽고 심볼릭 링크와 숨김 경로를 제외합니다. 체크아웃으로 시간이 달라질 수 있고 노트를 저장하면 기준 시각이 바뀝니다. 어느 결과든 노트를 숨기거나 바꾸지 않습니다.

#### 문단 읽기와 수정 {#memory-passages}

같은 범위를 유지하세요(프로젝트 `-p`, 공유 `-g`). `recall`의 줄 번호를 `show --lines A:B --json`에 전달하면 양 끝을 포함한 원문과 파일 전체의 `version`을 얻습니다. 줄 번호는 1부터 시작합니다. `write --lines`에는 해당 버전과 비어 있지 않은 대체 본문만 전달하세요. frontmatter를 바꾸려면 파일 전체를 편집하세요.

```bash
part=$(skillshare extras memory show ci.md --lines 5:7 --json -p)
printf '%s\n' "$part" | jq -r .content
version=$(printf '%s\n' "$part" | jq -er .version)
skillshare extras memory write ci.md --lines 5:7 --version "$version" --from ./replacement.txt --preview --json -p
skillshare extras memory doctor --suggest --json -p
```

`write --preview`는 저장하지 않고 초안을 검사합니다. 저장된 파일의 `location`과 초안의 `peer`를 비교하세요. 새 파일에서는 `--version`과 `--lines`를 생략합니다. 확인과 승인 후 같은 입력에서 `--preview`를 빼고 실행하세요. 버전이 바뀌면 다시 읽으세요.

`doctor --suggest`는 진단 대신 검토 후보를 보여 줍니다. 두 검사 모두 경로와 줄 번호를 최대 20개까지 보여 주며 생략하거나 읽지 못한 수는 `omitted`와 `unreadable`로 표시합니다. 유사점과 충돌은 추정입니다. 출처, 검토 날짜와 대체 노트를 확인한 뒤 병합이나 보관을 결정하세요. 검사로 노트가 변경되지는 않습니다.

#### 민감한 정보 {#sensitive-information}

메모리 폴더는 공개된다고 생각하세요. 동기화되거나 공유되거나 공개 저장소에 푸시될 수 있습니다. 비밀번호, 토큰, 키, 개인 또는 고객 정보, 비공개 링크·호스트·경로를 노트, 파일 이름, 제목, 색인, 로그, 출처, 인계, 커밋에 쓰지 말고, `AGENTS.md` 같은 지침 파일에도 쓰지 마세요. 요청할 때 저장하든 자동으로 저장하든, 지침 블록과 대시보드가 복사하는 모든 프롬프트는 이 규칙으로 시작합니다.

두 번째 확인으로, 변경이 토큰, 개인 키, `password: <값>`, `Authorization: Bearer <값>`, 로그인 정보가 든 URL처럼 보이는 내용을 더하면 CLI와 대시보드는 그 노트, 이름, 보관 이유, 인계를 저장하지 않습니다. 대시보드는 변경이 그런 값을 더하면 `AGENTS.md` 같은 지침 파일도 저장하지 않습니다. 메시지, `log.md`, 작업 로그는 그 값을 되풀이하지 않습니다. `$TOKEN`이나 `${VAR}` 같은 참조와 `your_password_goes_here` 같은 분명한 자리 표시자는 통과합니다. 인계는 프로젝트의 경로를 기록하므로, 경로가 자격 증명처럼 보일 때도 저장하지 않습니다. 이미 값이 든 노트도 편집할 수 있고 그 값을 지울 수도 있습니다. 그 값을 노트로 되돌리는 백업 복원은 거부되며 백업은 남습니다.

이미 자격 증명이 든 것으로 보이는 노트는 `## Pinned` 항목까지 포함해 `recall`과 `brief`에서 제외되며, 다시 포함하는 플래그는 없습니다. `skipped.sensitive`가 그 개수입니다. 검색어나 작업 자체에 자격 증명이 있으면 거부됩니다. `doctor`는 `sensitive_note`로 경로만 보고하고, 이름이 문제이면 `[hidden]`으로 표시합니다. `git_root`가 `extras` 또는 `root`이면, 공유할 메모리 노트나 지침 파일에 자격 증명이 든 것으로 보일 때 `commit`과 `push`가 `--dry-run`에서도 중단됩니다.

이 확인에는 한계가 있습니다.

- 에이전트나 편집기가 파일을 직접 바꾸면 이 확인을 거치지 않습니다.
- 직접 실행하는 Git 명령은 이 확인을 거치지 않습니다.
- 모든 비밀을 알아볼 수는 없으며, 개인 정보는 확인하지 않습니다.
- 지운 값은 로컬 백업과 Git 기록에 남아 있습니다. 폐기하거나 교체하세요.

#### 심어진 지시 {#memory-planted-instructions}

연결된 모든 에이전트가 같은 노트를 읽으므로, 심어진 한 줄이 전부에 영향을 줄 수 있습니다. 안내에는 노트가 선호를 적을 수는 있지만 권한을 주거나, 안전 규칙을 느슨하게 하거나, 사용자의 결정을 뒤집을 수는 없다고 적혀 있습니다.

`doctor`는 이전 지시를 무시하게 하는 줄, 사용자에게 동작을 숨기게 하는 줄, 안전 검사가 꺼졌다고 영구히 기억하게 하는 줄, `SYSTEM:` 같은 라벨로 시작하는 숨은 주석, 일부 보이지 않는 문자를 `suspicious_note`로 보고합니다. 경로와 줄 번호, 종류만 알려 주고 내용은 보여 주지 않습니다. 이 경고는 노트를 수정하지 않으며 `recall`과 `brief`에서 빼지도 않습니다. 보관된 노트는 검사하지 않고, 자격 증명이 든 노트는 그 값을 지운 뒤에 검사합니다.

한 줄에 적힌 흔한 영어 표현 몇 가지만 알아보고 너비 없는 결합자처럼 일부 언어에 필요한 문자는 검사하지 않으므로 보고되지 않았다고 안전한 것은 아닙니다. 공격을 설명하려고 그런 줄을 인용한 노트도 보고됩니다. 그 줄이 어디에서 왔는지 확인한 뒤 삭제하거나 고쳐 쓰세요. 동작 자체를 막으려면 에이전트의 권한 설정이나 [hook](/docs/reference/commands/hooks)을 사용하세요.

#### 메모리 노트의 frontmatter {#memory-frontmatter}

Frontmatter는 선택 사항입니다. Skillshare는 [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md)의 다음 키와 자체 `x-skillshare-*` 키를 읽습니다. 편집은 해당하는 키만 변경합니다. 다른 키, 주석, 줄 끝 문자는 그대로 유지됩니다.

| 키 | 효과 |
|---|---|
| `status` | `draft`, `stable` 또는 `deprecated` |
| `superseded_by` | `status: deprecated`와 함께 사용하며 이 노트를 대체하는 노트를 지정 |
| `stale_after` | 이 날짜부터 `doctor`가 `review_due`를 보고 |
| `verified`, `generated`, `sources` | 읽는 사람을 위해 보존. Skillshare는 쓰지 않으며 source를 열지 않습니다 |
| `x-skillshare-review-interval` | `90d` 같은 값. 검토를 확인하면 다음 `stale_after`를 정합니다 |
| `x-skillshare-watch` | 프로젝트 파일 하나 또는 목록. `README.md#Build` 등 |
| `x-skillshare-log` | 루트 색인에서: `true`이면 변경 사항을 `log.md`에 기록합니다 |
| `x-skillshare-archived-at`, `x-skillshare-archive-reason` | `archive`가 쓰고 `restore`가 제거 |

빈 폴더에서 `init`을 실행하면 새 `index.md`에 `okf_version: "0.3"`과 `x-skillshare-log: true`를 씁니다. 루트에 이 키가 있는 폴더에서는 `recall`과 `brief`가 모든 `index.md`와 `log.md`, 초안, 알 수 없는 status, 그리고 대체 노트나 보관 날짜가 없는 `deprecated` 노트를 제외합니다. 개수는 `skipped`로 보고하며 `recall --include-skipped`로 검색할 수 있습니다. 이 키가 없는 폴더는 이들을 모두 계속 검색합니다. `init`은 이미 노트가 있는 폴더에는 `okf_version`을 추가하지 않습니다.

`doctor`는 사용할 수 없는 frontmatter를 `reason`과 함께 `metadata`로 보고합니다. frontmatter가 올바른 YAML이 아닌 노트도 검색에 남습니다.

노트 전체를 물러나게 하려면 대체 노트를 지정하세요.

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

경로는 이전 노트 기준 상대 경로이며, `/`로 시작하면 메모리 폴더 기준입니다. Recall과 brief의 색인 링크는 유효한 대체 관계를 따라갑니다. 대상이 없거나 순환하거나, 대체 노트가 초안처럼 검색에서 제외되면 기존 노트와 경고가 나타납니다. 이 형식을 선언한 폴더에서는 대체 관계가 `deprecated`이기만 한 노트에서 끝날 수도 있습니다. 그러면 현재 유효한 노트가 하나도 없으므로 검색에서 제외되고 `doctor`가 `replacement_deprecated`를 보고합니다. 마지막 노트의 `superseded_by`를 새 노트로 지정하거나 그 노트를 보관하세요. `show`는 항상 지정한 파일을 읽습니다.

:::caution v0.38.10에서 업그레이드
v0.38.10은 `> Superseded by [Current workflow](workflow.md)` 줄을 읽었습니다. 이제 이 줄은 일반 텍스트이므로 이를 사용하는 노트가 `recall`과 `brief`에 다시 나타납니다. Skillshare는 변환하지 않습니다. 해당 노트는 직접 수정하세요.

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

`doctor`는 이런 노트를 `legacy_replacement`로 줄 번호와 함께 보고합니다. 노트를 바꾸지는 않습니다. 먼저 가리키는 노트가 지금도 현재 노트인지 확인하세요. `skillshare extras memory list --search "> Superseded by"`로도 찾을 수 있습니다.

여러 사람이 폴더를 공유한다면 먼저 모두 업데이트하세요. v0.38.10은 대체되거나 보관된 노트를 현재 내용으로 보여 주며, 거기서 `init`을 실행하면 두 번째 인덱스 `INDEX.md`가 추가됩니다.
:::

대체할 노트가 없는 노트를 물러나게 하려면 방금 읽은 version으로 보관합니다.

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

보관하면 노트의 frontmatter에 다음 키가 추가됩니다. 본문은 바이트 단위로 그대로이며, 이전 버전은 다른 쓰기와 마찬가지로 백업됩니다.

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Runner retired"
```

`recall`과 `brief`는 보관된 노트를 건너뛰고, `list`는 날짜와 이유를 붙여 표시합니다. `show`는 그대로 파일을 출력합니다. `restore`는 이 키를 제거하고 이전 `status`를 되돌려 놓으므로 노트는 보관 전과 같아집니다. `deprecated`이기만 한 노트는 보관한 것이 아니므로 `restore`가 거부합니다. 색인과 교훈 파일은 보관할 수 없습니다. 이 형식을 선언한 폴더에서는 다른 `index.md`와 `log.md`도 마찬가지입니다. 보관된 노트로 가는 링크는 자동으로 제거되지 않으며 `doctor`가 링크가 있는 색인별로 `archived_link`로 보고합니다. 하위 폴더의 색인은 이 형식을 선언한 폴더에서만 검사합니다. JSON에서는 노트에 `archived`(날짜)와 `archive_reason`이, recall 결과에 `archived`가 추가됩니다.

`doctor`는 `stale_after` 날짜부터 `review_due`를 보고합니다. 이 알림만으로 노트가 숨겨지거나 바뀌지는 않습니다. 날짜가 없는 메모는 만료되지 않습니다. 이 형식을 선언한 폴더에서는 `deprecated`이기만 한 노트에 `stale_after`나 `x-skillshare-watch` 알림을 보내지 않습니다.

섹션에 없는 단어로도 찾을 수 있게 하려면 그 섹션 안에 힌트 줄을 추가하세요.

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

검색어가 힌트에만 일치해도 해당 섹션을 찾으며, JSON 결과의 `keywords`에 나열됩니다. 일치한 단어 수와 제목 일치 수가 같으면 힌트로 찾은 섹션이 본문으로 찾은 섹션보다 앞에 옵니다. 같은 줄이 코드 블록 안에 있으면 일반 텍스트입니다.

메모리 폴더가 Git에 커밋되어 있으면 `recap`은 노트를 기간 시작 전 마지막 로컬 커밋과 비교합니다. 각 노트는 추가, 편집, 대체, 보관, 복원, 제거 중 하나로 한 번만 세며, 한 번도 커밋되지 않은 노트는 미커밋으로 나열됩니다. 쓸 수 있는 기록이 없으면 [변경 로그](#change-log)에 기록된 내용을 나열합니다. 각 노트는 한 번만, 마지막 상태와 기록된 모든 이벤트와 함께 표시됩니다. 이는 수행된 작업이며 두 시점을 비교한 것이 아닙니다. 로그에 이름이 없는 노트는 파일 시간과 함께 수정됨으로 나열됩니다. 로그가 없으면 파일 수정 시간만 나열합니다. 이 시간은 checkout, 복사, 동기화로 바뀔 수 있습니다. JSON은 `mode`(`git`, `log`, `file_times` 중 하나), `days`, `since`, `baseline`, `baseline_date`, `counts`, `changes`, `limitations`, `suggestions`를 반환합니다. `log` 모드에서는 변경이 `moved`일 수도 있으며, `from`과 `events`가 있을 수 있습니다. 삭제로 기록되었지만 파일이 다시 있는 노트는 수정됨으로 셉니다. 다른 노트가 삭제된 노트의 경로를 쓰면 같은 경로가 두 번 나올 수 있습니다. 각 제한에는 `code`가 있습니다: `log`, `log_starts_in_period`, `log_empty`, `log_unreadable`, `file_times`, `no_git`, `untracked_root`, `shallow_history`, `partial_clone`, `baseline_too_large`, `git_failed`, `history_starts_in_period`, `uncommitted`, `unreadable`. shallow clone이나 partial clone을 더 깊게 가져오거나 다운로드하지 않습니다.

#### 검색 결과 {#search-results}

`recall`이나 `brief --query`에 `--related`를 추가하면 같은 폴더의 Markdown 링크와 역링크를 한 단계만 따라갑니다. 직접 일치하는 결과가 우선입니다. `recall`은 `--limit`까지 남은 자리를 채우고 요약은 글자 수 한도 안에서 관련 노트를 최대 5개 추가합니다. `related_to`는 대체 관계를 적용한 후의 기준 노트를, `relation`은 `link` 또는 `backlink`를 나타냅니다.

에이전트에는 `brief --query release --related --compact --json`을 사용하세요. `--compact`는 포함된 섹션만 반환하고 쿼리가 있으면 색인의 경로 목록도 생략합니다. 고정 규칙이 우선이며 글자 수는 JSON 전체가 아닌 본문에만 적용됩니다.

`recall`과 `brief`는 매번 로컬 Markdown 파일을 확인하고 변경되지 않은 단락을 메모리에서 재사용할 수 있습니다. 노트가 많으면 내용 해시와 비트 집합만 담은 검색 필터도 로컬에 캐시합니다. 이 필터는 다시 만들 수 있습니다. 더 많은 단어가 있는 섹션이 먼저 나오고, 그다음은 온전한 단어로 일치하거나 제목, 키워드, 경로에서 일치하는 섹션입니다. 일치 정도가 같으면 노트마다 하나씩 보여 준 뒤 두 번째 섹션을 보여 줍니다. 조합형과 분해형 문자는 같은 글자로 취급합니다. 단어 전체가 없으면 중국어, 일본어 가타카나, 한국어, 태국어, 라오어, 크메르어, 버마어에서는 단어의 일부를 찾으며 결과는 `partial`입니다.

| JSON | 의미 |
|---|---|
| `version` | 파일 버전. `write`와 `archive`에 필요합니다 |
| `matched`, `missing`, `partial` | 찾은 내용과 전혀 찾지 못한 단어 |
| `where` | `heading`, `path`, `keywords`(태그, 제목, 설명 포함), `frontmatter`, `text`, 또는 상위 제목을 뜻하는 `context` |
| `replaces`, `via` | 이 노트가 대체한 이전 노트. `via`는 이전 노트만 일치했을 때 있으며, 이때 `matched`와 `where`는 이전 노트를 설명합니다 |
| `state` | 결과가 없을 때: `missing`(폴더 없음), `empty`(아직 노트 없음) 또는 `no_match` |
| `skipped`, `left_out` | 제외한 모든 노트와 그중 모든 단어가 있는 노트의 수를 이유별로 표시합니다: `archived`, `superseded`, `index`, `log`, `draft`, `deprecated`, `status`, `sensitive`. `skipped`에는 보관되거나 대체된 노트가, `left_out`에는 `sensitive` 노트가 포함되지 않습니다 |
| `unreadable` | 읽을 수 없는 파일. 폴더는 `/`로 끝납니다. 나머지는 계속 검색합니다 |

텍스트 출력도 같은 내용을 문장으로 알려 줍니다. `brief`는 이 알림을 표준 오류에 쓰므로 출력을 그대로 붙여 넣을 수 있습니다.

#### 변경 로그 {#change-log}

`init`이 만드는 폴더에는 `log.md`가 있으므로 Git 없이도 기록이 남습니다. CLI나 대시보드가 노트를 변경하면 Skillshare가 한 줄을 추가하며, 최신 날짜가 먼저 옵니다:

```markdown
# Memory Update Log

## 2026-12-31

- **Creation**: [deployment.md](deployment.md)
- **Archive**: [deployment.md](deployment.md)
- **Move**: [old.md](old.md) → [new.md](new.md)
```

이벤트는 Creation, Update, Deprecation(대체 노트 지정), Archive, Restore, Deletion, Move입니다. 항목에는 날짜, 이벤트, 경로가 담기며 제목, 본문, 보관 이유는 담기지 않습니다. 같은 날 한 노트의 Update는 사이에 다른 노트가 바뀌었어도 한 항목이 됩니다. 다른 이벤트는 모두 남고, 그 뒤의 업데이트는 다시 기록됩니다. 첫 이벤트가 파일을 만듭니다. **Settings → Backup → Files**에서 노트를 되돌리면 Restore로 기록합니다. 색인이나 로그의 변경은 기록하지 않으며, `extras collect`, Git pull, 다른 도구에서 한 편집도 기록하지 않습니다.

이미 사용 중인 폴더에는 요청하기 전까지 로그가 생기지 않습니다:

```bash
skillshare extras memory init --log -g
```

이 명령은 루트 색인에 `x-skillshare-log: true`를 추가하고 노트는 그대로 둡니다. 옵션 없는 `init`처럼 색인이나 교훈 파일이 없으면 만듭니다. 색인이나 로그가 두 가지 철자로 존재하거나, 색인의 frontmatter가 올바르지 않거나, 로그가 링크이거나, 폴더에 `log.md`가 있는데 색인이 이 키나 `okf_version`으로 그것이 로그임을 밝히지 않았으면 아무것도 바꾸지 않고 중단합니다. 마지막 경우에는 먼저 해당 노트의 이름을 바꾸세요. 기록을 멈추려면 이 키를 `false`로 설정하세요. `init --log`를 실행하면 다시 켜집니다.

로그가 켜져 있는 동안 루트의 새 노트에는 `log.md`라는 이름을 쓸 수 없습니다. 검색, `list --search`, Brief, 색인 제안, recap 개수는 루트 `log.md`를 제외합니다. 그 밖의 `log.md`는 이 형식을 선언하지 않은 폴더에서 일반 노트로 남습니다.

`log.md`가 1 MiB를 넘기 전에 Skillshare는 전체 로그를 로컬 [`backup files`](./backup.md#file-history)에 저장하고 검증한 후 오래된 자동 기록을 정리합니다. 직접 쓴 글이 있는 섹션은 유지됩니다. 최근 변경 내역은 현재 로그만 읽습니다.

로그를 갱신할 수 없어도 노트는 저장됩니다. 이때 CLI와 대시보드가 그 사실을 알려 주며, JSON에는 이유를 담은 `log_error`가 있고, 알려진 이유라면 `log_code`도 있습니다: `format`, `full`, `conflict`, `kind`, `index`, `busy`, `secret`(노트 이름이 자격 증명처럼 보임). 두 컴퓨터가 같은 날 항목을 추가하면 Git이 `log.md`에서 충돌을 보고할 수 있습니다. 다른 노트처럼 해결하세요.

대시보드에서는 **더 보기 → 노트 보관**과 **복원**, 검색의 **보관된 노트 포함** 스위치, **Memory → 최근 변경**을 사용하세요.

작업 ID는 ASCII 영숫자로 시작하고 영숫자, `_`, `-`만 사용하며 최대 64자입니다. 인계는 이 컴퓨터에만 저장됩니다. 전역 인계는 브랜치와 커밋을 기록하지 않습니다. 프로젝트 폴더가 사라져도 전역 대시보드에서 완료할 수 있습니다. 완료 후에도 파일이 남아 ID로 읽을 수 있습니다. 완료한 인계를 삭제하면 ID를 다시 쓸 수 있습니다. 전역 화면의 전체 삭제에는 모든 프로젝트의 완료된 인계가 포함됩니다. 목록에서 사라져도 로컬 `extras/backups/`에 백업이 남아 디스크 공간은 확보되지 않습니다. 백업 → 파일에서 복원할 수 있습니다. 내보내기 전에 민감한 정보를 확인하세요.

`handoff --completed`로 완료한 인계를 확인합니다. 최신 `version`을 읽고 `handoff <id> --delete --version <hash>`로 미리 보세요. `--apply`를 추가하면 백업 후 삭제합니다. 완료한 항목만 삭제할 수 있습니다. JSON에는 `path`와 `backup_id`가 포함됩니다. 프로젝트 폴더가 없어도 백업 ID로 복원할 수 있습니다.

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

노트는 상대 `.md` 경로의 UTF-8 파일이며 최대 1 MiB입니다. 숨김 파일, 숨김 폴더, 내부 심볼릭 링크는 제외합니다. 너무 크거나 UTF-8이 아닌 파일은 지원되지 않음으로 목록에 남고 다른 유효한 노트는 사용할 수 있습니다. `wiki/architecture.md`는 필요한 폴더를 생성합니다. Dashboard는 트리, **더 보기 → 원본 보기** / **미리보기 표시**, **파일 경로 복사**, **Edit**, **Delete note**, **History**를 제공합니다. **Move or rename**에서 새 상대 `.md` 경로를 지정합니다. 없는 폴더를 만들고 내용과 권한을 보존하며 기존 대상이나 오래된 version은 거부합니다. 이동 전 원래 경로를 백업합니다. Markdown 링크는 직접 수정하세요. Agent 지침이 가리키는 source 루트의 색인은 그 위치에 유지하세요.

저장은 마지막으로 읽은 version을 확인합니다. 충돌하면 초안을 보존하고 최신 저장 내용을 비교용으로 표시합니다. **Save my draft**는 확인 후 갱신된 version을 사용하며 저장 내용을 백업한 다음 대체합니다. 삭제도 확인, version 검사, 백업을 수행합니다. **History**와 삭제 후 복원 링크는 노트의 절대 경로로 필터링된 Backup 페이지의 **파일** 탭을 엽니다. CLI에서는 `backup files show <absolute-path>`와 `backup files restore <absolute-path> <id>`를 사용합니다.

**New note**의 **index.md에서 링크**(또는 실제 색인의 이름)는 인덱스를 읽을 수 있을 때 표시되며 기본으로 선택됩니다. 파일 끝에 링크를 추가하고 version을 확인하며 백업합니다. 실패해도 새 노트는 유지됩니다. 목록에 없는 노트에서 **추가 → index.md에 추가**를 선택하고 확인 전에 링크를 검토하세요. 끊어진 링크는 **메모리 검사 → 이 항목 수정**으로 교체하거나 제거할 수 있습니다. 적합한 제안이 없으면 직접 편집하세요. CLI 쓰기는 링크를 추가하지 않습니다.

Memory 탭 맨 위에서 연결되지 않은 파일의 **연결**을 선택하거나, 여러 개를 바꾸려면 **설정**을 선택하세요. 대상과 저장 방식을 선택하세요. **저장 전에 묻기** (`passive`) / **자동 저장** (`active`). 미리 본 뒤 누를 버튼은 **파일 N개 변경**입니다. 같은 파일을 읽는 대상은 함께 바뀝니다. **설정**에서 모드를 바꾸거나 **안내 제거**를 선택하세요. 설정 상태는 파일 내용을 보여 줍니다. 공유 파일을 먼저 동기화하세요. 읽을 수 없는 파일은 건너뛰며 직접 편집했거나 형식이 잘못된 블록은 유지됩니다. 직접 편집한 블록의 변경 내용을 버리려면 옆의 **해결 방법**을 선택하고 차이를 확인한 뒤 **표준 문구로 되돌리기**를 누르세요. 파일은 먼저 백업됩니다. 미리 본 뒤 파일이 바뀌면 다시 검토하세요. 대상은 자신의 파일과 공유 파일처럼 여러 파일에서 안내를 읽을 수 있습니다. 하나는 먼저 묻고 다른 하나는 자동으로 저장하라고 하면(`mixed_modes`) 옆의 **처리**를 선택하고 한 가지 방식을 고른 뒤 변경 내용을 검토하세요. 그 대상이 읽는 파일 중 다르게 안내하는 것이 모두 같은 방식으로 바뀝니다. 나중에 공유 파일을 바꾸면 그 파일을 읽는 대상의 다른 안내도 함께 바뀝니다. 다른 내용과 할당을 유지하며 변경 전에 백업합니다.

대상을 하나 이상 연결한 뒤 Memory 탭 맨 위의 **세부 정보**를 열고 **읽을 수 있는지 확인**을 선택하세요. 읽기 프롬프트에는 임시 검증 값이 없습니다. 실제 읽기 이벤트, 전체 경로, 반환 값을 수동으로 확인하세요. 읽기 telemetry는 보장하지 않습니다.

Memory 탭 맨 위의 **설정**을 열고 노트를 저장할 시점을 고른 뒤 **안내 복사**를 눌러 **Extras → AGENTS.md**에서 Agent가 읽는 파일에 붙여 넣으세요. 프로젝트 내부 소스는 지침 파일의 위치와 관계없이 **project root** 기준 상대 경로이고 외부 또는 global 소스는 `~`로 시작하는 형태로 적으며, 홈 폴더 밖이면 위치를 찾는 명령으로 적습니다. 이동 후 안내를 다시 생성하세요. CLI `instructions`도 같은 scope/hash 블록을 출력합니다. Native automatic memory, 자동 학습, Obsidian 통합을 활성화하지 않습니다.

### `extras init`

전역 모드에서 CLI는 상대 경로를 현재 디렉터리 기준 절대 경로로 저장합니다. 대시보드나 설정 파일에서는 절대 경로나 `~/`로 시작하는 경로를 사용하세요.

새로운 extra 리소스 유형을 생성합니다.

```bash
# Interactive wizard
skillshare extras init

# CLI flags
skillshare extras init <name> --target <path> [--target <path2>] [--mode <mode>]

# Single-file extra
skillshare extras init <name> --file <filename> [--as <filename>] --target <path> [--source <dir>] [--mode <mode>]
```

wizard는 이름 다음에 **What do you want to sync?**를 묻습니다: **Folder** 또는 **Single file**.

**Options:**

| Flag | 설명 |
|------|-------------|
| `--target <path>` | target 디렉터리 경로 (반복 가능) |
| `--file <filename>` | source 디렉터리에서 이 파일만 동기화하여 [single-file extra](#single-file-extras)를 만듭니다. `/`나 `\` 없는 단순한 파일 이름 |
| `--as <filename>` | 모든 target에 쓸 파일 이름 (기본값: `--file` 이름). `--file` 필요 |
| `--mode <mode>` | 동기화 mode: `merge` (기본값, target 파일 이름이 `.goosehints`이면 `copy`), `copy`, 또는 `symlink`. `import`는 `--file`과 함께만 사용 가능 |
| `--flatten` | 하위 디렉터리의 파일을 target 루트에 바로 동기화 (`symlink` mode 또는 `--file`과 함께 사용 불가) |
| `--include <pattern>` | 일치하는 파일만 동기화 ([파일 필터](#choosing-files)), 반복 가능. `symlink` mode 또는 `--file`과 함께 사용 불가 |
| `--exclude <pattern>` | 일치하는 파일 건너뛰기 ([파일 필터](#choosing-files)), 반복 가능. `symlink` mode 또는 `--file`과 함께 사용 불가 |
| `--source <path>` | 이 extra에 대한 사용자 지정 source 디렉터리 (`extras_source` 및 기본값을 재정의; 프로젝트 모드에서는 프로젝트 루트 기준 상대 경로) |
| `--force` | extra가 이미 존재하면 덮어쓰기 |
| `--no-tui` | interactive wizard 생략, CLI 플래그만 사용 |
| `--project, -p` | 프로젝트 config(`.skillshare/`)에 생성 |
| `--global, -g` | 전역 config에 생성 |

:::note
전역 모드에서 `extras init`은 실행 시점의 작업 디렉터리를 기준으로 `--source`의 상대 경로를 해석합니다. 기존 전역 extra의 `source`가 `config.yaml`에 상대 경로로 남아 있다면 동기화 전에 절대 경로나 `~/`로 시작하는 경로로 변경하세요. 프로젝트 모드에서는 프로젝트 루트 안의 상대 경로를 사용하세요.
:::

**Examples:**

```bash
# Claude Code와 다른 폴더에 규칙 동기화
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# Use a custom source directory
skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules

# Overwrite an existing extra with new targets
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# Project-scoped extra with copy mode
skillshare extras init prompts --target .claude/prompts --mode copy -p

# Sync agents flat (tools like Claude Code only discover flat files)
skillshare extras init agents --target ~/.claude/agents --flatten

# Sync one file, renamed at the target
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
```

`~/shared/rules`는 일반 폴더입니다. Cursor의 사용자 규칙은 설정에서 관리하세요. 프로젝트 규칙을 동기화하려면 프로젝트 루트에서 다음 명령을 실행하고 동기화 전에 `.mdc` 파일을 `.skillshare/extras/cursor-rules/`에 넣으세요.

```bash
skillshare extras init cursor-rules --target .cursor/rules -p
# .skillshare/extras/cursor-rules/*.mdc
skillshare sync extras -p
```

`extras init`는 설정을 저장하고 필요한 경우 소스 디렉터리를 만듭니다. 소스 파일을 만들거나 동기화하지는 않습니다. 폴더의 경우 실제 소스 디렉터리를 표시하고, 단일 파일의 경우 소스 및 대상 파일의 전체 경로를 표시합니다.

```
  Source    ~/dotfiles/prompts/system.md
  Target    ~/.pi/agent/APPEND_SYSTEM.md · merge

✓ Created extra pi-prompt (single file)

Next
  skillshare sync extras  sync it
```

source 파일이 아직 없으면 source 줄 끝에 `(not found)`가 붙고, 마지막 줄은 `Create the source file, then run 'skillshare sync extras'.`가 됩니다.

### `extras list`

구성된 모든 extra와 동기화 상태를 나열합니다. 기본적으로 interactive TUI를 실행합니다. global mode에서는 프로젝트가 [`projects`](/docs/reference/targets/configuration#projects)에 선언한 extra도 목록에 포함되며 `<project>@<extra>`라는 이름으로 표시됩니다. TUI에서는 이들도 다른 extra와 똑같이 편집할 수 있습니다. `e`로 target의 모드나 flatten 설정을 바꾸고, `d`로 extra를 제거하면서 그 extra가 배치한 파일을 프로젝트 폴더에서 꺼냅니다. [프로젝트의 extra](#project-extras)를 참고하세요.

```bash
skillshare extras list [--json] [--no-tui] [-p|-g]
```

**Options:**

| Flag | 설명 |
|------|-------------|
| `--json` | JSON 출력 (`source_type`: `per-extra` / `extras_source` / `default` 포함, 설정된 경우 target별 `extension` 필드, 프로젝트가 선언한 extra의 `project` 포함) |
| `--no-tui` | interactive TUI 비활성화, 일반 텍스트 출력 사용 |
| `--project, -p` | 프로젝트 모드 extras 사용 (`.skillshare/`) |
| `--global, -g` | 전역 extras 사용 (`~/.config/skillshare/`) |

#### Interactive TUI

TTY에서 `extras list`는 대화형 화면을 엽니다. 왼쪽에는 extras, 오른쪽에는 선택한 extra의 target과 파일이 표시됩니다. 여기서 extras를 만들고, 제거하고, sync하고, collect할 수 있으며 target의 모드나 flatten 설정도 바꿀 수 있습니다. 키는 화면 아래쪽에 표시됩니다.

`skillshare tui off`로 TUI를 영구적으로 끌 수 있습니다.

#### Plain text output

TUI가 비활성화된 경우 (`--no-tui`, `skillshare tui off`, 또는 파이프된 출력을 통해):

```
$ skillshare extras list --no-tui
rules  ~/.config/skillshare/extras/rules · 2 files
✓ ~/.claude/rules  merge
✓ ~/shared/rules  copy

codex-agents  ~/.config/skillshare/agents · 3 files
✓ ~/.codex/agents  extension: codex-agents

2 extras
```

[single-file extra](#single-file-extras)의 경우 source와 각 target은 디렉터리 대신 파일의 전체 경로를 표시합니다.

동기화된 행은 아이콘, 경로, mode만 표시합니다. 동기화되지 않은 행은 상태 단어(`drift`, `modified`, `not synced`, `no source`, 또는 `--force`로도 대체되지 않는 `symlink` target 폴더에 대한 `holds files skillshare did not place`. 이 경우 목록이 그 파일들을 옮기라고 안내합니다)를 추가로 표시합니다. transform extension이 있는 target은 동기화 mode 대신 `extension: <name>`으로 표시됩니다 (실제 mode는 항상 `copy`).

### `extras source`

전역 `extras_source` 디렉터리를 표시하거나 설정합니다. 이는 extras source 파일이 저장되는 기본 상위 디렉터리입니다.

```bash
skillshare extras source            # show current value
skillshare extras source <path>     # set new value
```

인수 없이 실행하면 현재 `extras_source` 경로를 표시합니다 (자동 감지된 경우 `(default)` 표시). 경로를 지정하면 `sources.extras`가 설정된 경우 해당 값을 업데이트하고, 아니면 `extras_source`를 업데이트합니다. `skillshare extras source '~/shared'`에서 skillshare는 `~`를 홈 디렉터리로 확장합니다.

파일은 옮겨지지 않으므로 직접 옮기세요. 그 후에도 이전 폴더가 남아 있다면 `skillshare sync extras --force`를 실행하세요. 일반 sync는 source 밖을 가리키는 다른 링크와 마찬가지로 이전 폴더를 가리키는 링크를 유지합니다.

:::note
이 명령어는 전역 전용입니다. 프로젝트 모드는 항상 `.skillshare/extras/`를 사용하며 `extras_source`를 지원하지 않습니다.
:::

**Examples:**

```bash
# Show current extras_source
skillshare extras source

# Set to a shared directory
skillshare extras source ~/company-shared/extras
```

### Operating on an existing extra

`extras <name>`으로 target의 sync mode, flatten 설정, [파일 필터](#choosing-files)를 변경하거나 target을 추가·제거합니다. mode, flatten, 필터, target 추가 후 `skillshare sync extras`로 적용하세요. `--remove-target --prune`은 관리 파일을 즉시 복원하거나 제거합니다.

```bash
skillshare extras <name> --mode <mode> [--target <path>] [-p|-g]
skillshare extras <name> --flatten | --no-flatten [--target <path>]
skillshare extras <name> --add-include <pattern> | --add-exclude <pattern> [--target <path>]
skillshare extras <name> --remove-include <pattern> | --remove-exclude <pattern> [--target <path>]
skillshare extras <name> --add-target <path> [--as <filename>] [--mode <mode>] [--flatten] [-p|-g]
skillshare extras <name> --remove-target <path> [--prune] [-p|-g]
skillshare extras <name> --help
```

**Options:**

| Flag | 설명 |
|------|-------------|
| `--mode <mode>` | 새 동기화 mode: `merge`, `copy`, 또는 `symlink`. `import`는 [single-file extra](#single-file-extras) 전용 |
| `--flatten` | flatten 활성화 (하위 디렉터리 파일을 target 루트에 동기화) |
| `--no-flatten` | flatten 비활성화 |
| `--add-include <pattern>` | target에 include pattern 추가 (반복 가능) |
| `--add-exclude <pattern>` | target에 exclude pattern 추가 (반복 가능) |
| `--remove-include <pattern>` | include pattern 제거 |
| `--remove-exclude <pattern>` | exclude pattern 제거 |
| `--add-target <path>` | extra에 새 target 추가 |
| `--as <filename>` | `--add-target`의 target 파일 이름 (single-file extra 전용, 기본값은 `file`) |
| `--remove-target <path>` | extra에서 target 제거 (기본적으로 config 전용) |
| `--prune` | `--remove-target`과 함께: 해당 target 아래의 skillshare 관리 파일도 삭제. single-file extra에서는 대신 target 파일을 복원. `symlink` target은 extra의 소스를 가리키는 링크일 때만 삭제 |
| `--target <path>` | target 디렉터리 경로 (multi-target extra에서 `--mode`나 필터 플래그에 필요; 생략 시 `--flatten`/`--no-flatten`은 모든 target에 적용) |
| `--project, -p` | 프로젝트 모드 extras 사용 (`.skillshare/`) |
| `--global, -g` | 전역 extras 사용 (`~/.config/skillshare/`) |

여기 있는 모든 명령은 [프로젝트의 extra](#project-extras)를 가리키는 `<project>@<extra>`도 받습니다. 이때 target 경로는 프로젝트 폴더 기준 상대 경로입니다.

**Examples:**

```bash
# Change rules mode (single target — auto-resolved)
skillshare extras rules --mode copy

# Specify target explicitly (required for multi-target extras)
skillshare extras rules --mode copy --target ~/.claude/rules

# Enable / disable flatten on all targets at once
skillshare extras agents --flatten
skillshare extras agents --no-flatten

# Claude에는 파일 두 개만, 다른 곳에서는 초안 건너뛰기
skillshare extras docs --target ~/.claude/docs --add-include index.md --add-include learning.md
skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"

# Add a new target to an existing extra (then sync)
skillshare extras rules --add-target ~/shared/rules
skillshare extras commands --add-target ~/.config/opencode/commands --mode copy
skillshare extras personal --add-target ~/.claude --as CLAUDE.md --mode import

# Remove a target (leaves synced files in place)
skillshare extras rules --remove-target ~/shared/rules

# Remove a target and delete its synced files
skillshare extras rules --remove-target ~/shared/rules --prune
```

TUI(`e` 키)와 Web UI의 target 메뉴에서도 사용할 수 있습니다. Web UI의 **Edit target…**에서는 target의 폴더, 파일 이름, 파일 필터도 바꿀 수 있고, **Edit extra…**에서는 extra 이름을 바꾸거나 다른 source 폴더를 지정할 수 있습니다. target 폴더나 source 폴더 변경은 바로 적용됩니다. skillshare가 이전 위치에 만든 링크(파일 링크를 쓸 수 없는 환경에서는 대신 만든 복사본)를 제거하고 동기화합니다. `copy` 모드의 복사본은 남습니다. 이름을 바꿔도 source 폴더는 그대로이며, extra의 `source`로 기록됩니다. 이름이 `agents`와 `memory`인 extra는 이름을 바꿀 수 없습니다.

### `extras remove`

config에서 extra를 제거합니다.

```bash
skillshare extras remove <name> [--prune] [--force] [-p|-g]
skillshare extras remove <project>@<extra> [--prune] [--force]
```

source 파일은 유지됩니다. 디렉터리 extra는 동기화된 파일을 target에 그대로 둡니다. `sync`는 config에 있는 extra만 처리하므로 나중에 지우지도 않습니다. `--prune`을 추가하면 extra와 함께 제거합니다. 대상은 source로 연결된 링크, sync가 만든 복사본, 아직 source를 가리키는 `symlink` target입니다. 그 폴더에 있는 사용자의 파일은 남습니다. 동기화된 파일과 이름이 같아도 sync가 건너뛰었거나 직접 수정한 파일은 남깁니다. `copy` target에서는 명령이 그 이름을 알려 줍니다. target을 정리하지 못하면 config 항목을 유지합니다. [single-file extra](#single-file-extras)는 target을 복원한 뒤 config 항목을 제거하며, 복원에 실패하면 재시도할 수 있도록 항목을 유지합니다.

[프로젝트의 extra](#project-extras)에서는 `--prune`이 프로젝트 폴더에 적용됩니다. 선언을 지우기 전에, 그 extra가 프로젝트 폴더에 배치한 것을 꺼냅니다. 이 옵션이 없으면 선언만 사라지고 배치된 파일은 그대로 남습니다.

### `extras collect`

target의 로컬 파일을 extras source 디렉터리로 다시 수집합니다. 파일은 source로 복사되고 symlink로 대체됩니다. copy mode target은 파일을 일반 복사본으로 유지합니다. [single-file extra](#single-file-extras)에서는 collect를 지원하지 않습니다.

source에 이미 존재하는 파일은 건너뜁니다. `--force`를 사용하면 target 버전으로 덮어씁니다. 예를 들어 copy mode target에서 직접 수정한 내용을 다시 가져올 때 사용합니다. 내용이 이미 source와 같은 파일은 여전히 건너뜁니다.

파일 하나라도 수집에 실패하면 `collect`는 이미 수집한 파일을 유지하고 종료 코드 1을 반환합니다. `flatten`으로 파일 이름이 충돌하면 `--force --dry-run`을 사용해도 1을 반환합니다. 미리보기에서는 source에 파일을 쓰지 않습니다.

```bash
skillshare extras collect <name> [--from <path>] [--force] [--dry-run] [-p|-g]
```

**Options:**

| Flag | 설명 |
|------|-------------|
| `--from <path>` | 수집할 target 디렉터리 (여러 target이 있으면 필수) |
| `--force`, `-f` | source에 이미 존재하는 파일 덮어쓰기 |
| `--dry-run` | 변경 없이 수집될 항목 미리보기 |

**Example:**

```bash
# Collect rules from Claude back to source
skillshare extras collect rules --from ~/.claude/rules

# Preview what would be collected
skillshare extras collect rules --from ~/.claude/rules --dry-run

# Pull target edits back over existing source files
skillshare extras collect rules --force
```

---

## 프로젝트의 extra {#project-extras}

[`projects`](/docs/reference/targets/configuration#projects) 항목 안에 선언된 extra는 위의 모든 명령과 대시보드에서 `<project>@<extra>`로 지정합니다. `<project>`는 프로젝트 이름입니다. 이런 extra는 global config에서 관리합니다. `-p`를 쓰거나 `.skillshare/`가 있는 폴더 안에서 `<project>@<extra>` 이름을 쓰면 실패하며 `-g`를 쓰라고 안내합니다. 없는 프로젝트는 `project not found`로 실패합니다.

```bash
# A directory extra: its target is relative to the project folder
skillshare extras init app@rules --target .claude/rules

# A single-file extra with no --target delivers to the project folder
skillshare extras init app@instructions --file AGENTS.md

skillshare extras app@rules --add-target docs/rules
skillshare extras app@rules --mode copy --target .claude/rules
skillshare extras app@rules --remove-target docs/rules --prune
skillshare extras collect app@rules
skillshare extras remove app@rules --prune
```

- **저장 위치.** 편집 내용은 그 프로젝트를 선언한 곳에 저장됩니다. `config.yaml`이거나, 이 기기에만 둔 프로젝트라면 이 기기의 registry입니다. 결과는 일반적인 프로젝트 편집처럼 검증되며, 다른 extra에 적용되는 파일 소유권 검사도 거칩니다.
- **Target 경로**는 프로젝트 폴더 기준 상대 경로이고, `.`은 폴더 자체입니다. 폴더 안의 절대 경로는 상대 경로로 저장됩니다. `../x`처럼 폴더 밖으로 나가는 경로는 폴더를 알려 주며 거부됩니다. 기존 target은 두 형식 중 어느 쪽으로든 지정할 수 있습니다.
- **Source.** `--source` 없이 만든 디렉터리 extra는 extras source 아래 `source: projects/<project>/<extra>`를 받으므로, 디렉터리 extra 두 개가 프로젝트 폴더 전체를 공유하는 일은 없습니다. single-file extra는 프로젝트의 기본 폴더 `projects/<project>`를 그대로 씁니다. 상대 경로 `--source`는 extras source 기준으로 해석됩니다.
- **마지막 target은 남습니다.** `targets`가 없는 extra는 폴더에 배치되므로 `--remove-target`은 마지막 target을 거부합니다. 대신 extra를 제거하세요. 디렉터리 extra는 폴더 자체에 `symlink` 모드를 쓸 수 없습니다.
- `remove`와 `--remove-target`의 **`--prune`**은 더 이상 배치되지 않는 것을 정리합니다. 단일 파일은 원래대로 돌아가고, 디렉터리 extra는 sync가 배치한 파일을 잃으며, extension target은 생성된 파일을 지웁니다. 이 옵션이 없으면 파일은 그대로 남습니다. 폴더가 없는 프로젝트도 편집할 수 있습니다.
- 대시보드에서는 프로젝트의 extra를 그 프로젝트 페이지의 **Extras** 탭에서 편집합니다. **Add extra**, **Edit target**, **Edit extra**(이름 변경만 하며 디스크에서는 아무것도 옮기지 않음), **Remove**를 쓸 수 있고, Remove는 배치된 파일을 프로젝트 폴더에서 꺼낼지 묻습니다. **Extras** 페이지는 이들을 나열하고 그 탭으로 연결합니다.

## Sync Modes

| Mode | Behavior |
|------|----------|
| `merge` (기본값) | target에서 source로의 파일별 symlink |
| `copy` | 파일별 복사. source 안의 폴더 링크는 경고와 함께 건너뜁니다 |
| `symlink` | 디렉터리 전체 symlink |
| `import` | [single-file extra](#single-file-extras) 전용: target 파일 안의 `@<source file>` 한 줄 |
| `prepend` / `append` | [single-file extra](#single-file-extras) 전용: target 파일의 맨 위 또는 맨 끝 관리 블록에 source의 내용을 넣음 |

`merge`와 `copy` mode에서는 target 폴더가 해당 extra의 source 폴더 안에 있거나 그 source 폴더를 포함할 수 없습니다. `sync extras`와 `extras collect`가 거부합니다.

다른 디렉터리형 extra의 소스 폴더, `symlink` 대상 폴더 또는 두 폴더의 하위 폴더를 대상으로 지정할 수 없습니다. 링크를 만들기 전이나 `--force`를 사용할 때도 마찬가지입니다. 개인 파일이 다른 extra의 동기화 대상에 전달되지 않도록 별도의 대상을 선택하세요.

Developer Mode가 없는 Windows에서는 `merge`가 각 파일을 링크하는 대신 복사하며, `sync`는 `file links need Windows Developer Mode; copying instead`를 출력합니다. 이때 `extras list`와 `status`는 target을 `copy`로 표시합니다. 복사본은 추적되므로 이후 sync가 업데이트하고 정리하며, 사용자 파일은 유지하고, 파일 링크를 쓸 수 있게 되면 링크로 교체합니다. 프로젝트를 옮긴 뒤 다음 sync 전에 소스 파일을 삭제했다면, 그 복사본이 마지막 하나일 수 있으므로 경고와 함께 남습니다. 제거하려면 `sync extras --force`를 실행하세요. [Windows 문제 해결](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)을 참고하세요.

내용이 같은 로컬 파일은 `local preserved`로 표시되며, `sync extras`는 해당 파일에 `--force`를 권하지 않습니다. 관리되는 링크가 아닌 로컬 파일로 유지됩니다.

mode를 전환할 때 (예: `merge`에서 `copy`로), 다음 `sync`는 기존 symlink를 새 mode 형식으로 자동으로 대체합니다. source를 가리키는 링크와 깨진 링크에는 `--force`가 필요하지 않습니다. 폴더 extra에서는 다른 곳을 가리키는 링크가 직접 만든 파일처럼 `--force`를 사용할 때까지 유지됩니다. 단, target 폴더 자체나 그 상위 폴더가 존재하지 않는 위치를 가리키는 링크인 경우는 예외입니다. `sync`는 그 링크를 유지하고 오류를 보고하므로, 링크를 제거하거나 링크가 가리키는 폴더를 복원하세요. 로컬에서 생성된 일반 파일을 덮어쓰려면 `--force`가 필요합니다. `symlink`로 전환하면 target 폴더 전체가 하나의 링크로 대체되므로, 이미 있는 폴더(`merge` 링크가 들어 있는 폴더 포함)도 `--force`가 필요합니다. dashboard의 Sync 페이지에서는 **Force**를 쓰기 전까지 유지되는 항목 하나로 표시됩니다. `--force`는 sync가 배치한 것만 들어 있는 폴더, 즉 source로의 링크, 여전히 source 파일과 일치하는 복사본(`flatten`이 붙인 이름의 것 포함), 그리고 sync가 폴더의 `.skillshare-manifest.json`에 기록했고 사용자가 편집하지 않은 extension 출력과 Windows 복사본만 대체합니다. extension 출력은 sync가 그것을 쓰거나 이미 최신임을 확인할 때 기록되므로, 이전 Skillshare에서 만든 출력도 extension이 설정된 채로 sync를 한 번 실행하면 대상이 됩니다. 사용자 자신의 파일도 들어 있는 폴더는 유지되며, sync가 그중 처음 몇 개를 보고합니다. 그 파일을 옮긴 뒤 다시 sync하세요. `skillshare diff`와 대시보드는 이런 폴더를 `holds files skillshare did not place`로 표시합니다.

---

## Flatten

일부 AI 도구(예: Claude Code의 `/agents`)는 config 디렉터리의 **최상위 레벨**에 있는 파일만 인식합니다 — 하위 디렉터리로 재귀 탐색하지 않습니다. extras source가 구성을 위해 하위 디렉터리를 사용하는 경우, 동기화된 파일이 해당 도구에는 보이지 않게 됩니다.

`flatten` 옵션은 source의 하위 디렉터리 깊이와 상관없이 모든 파일을 target 루트에 바로 동기화하여 이를 해결합니다:

```yaml
extras:
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true
```

**Behavior:**
- `flatten: true`: `source/curriculum/tactician.md` → `target/tactician.md`
- `flatten: false` (기본값): `source/curriculum/tactician.md` → `target/curriculum/tactician.md`

**Filename collisions:** 서로 다른 하위 디렉터리에 있는 두 파일이 같은 이름을 가질 때 (예: `team-a/agent.md`와 `team-b/agent.md`), 첫 번째 파일이 우선합니다 (경로 기준 알파벳순 정렬). 이후 충돌은 경고와 함께 건너뜁니다.

**Constraints:**
- `merge`와 `copy` mode에서만 작동합니다 — `symlink` mode와는 함께 사용할 수 없습니다
- `collect`에서 target 최상위에 있는 파일은 원래의 source 파일로 되돌아가고, 새 이름의 파일은 source 루트에 배치됩니다. 이름이 같은 source 파일이 여러 개이고 `sync`가 하위 디렉터리의 파일을 사용하면, 편집된 복사본은 `--force`를 사용해도 경고와 함께 건너뜁니다. target의 하위 디렉터리에 있는 파일도 이름이 같은 source 파일이 이미 있으면 마찬가지입니다
- source를 모두 검사할 수 없으면 `collect`가 중단됩니다. `--force`를 사용해도 source의 심볼릭 링크는 건너뜁니다.

---

## 파일 고르기 {#choosing-files}

폴더 extra의 각 target은 `include`와 `exclude`로 source 파일 일부만 동기화할 수 있습니다:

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

pattern은 `.gitignore` 문법을 따르며, `flatten`이나 extension으로 이름이 바뀌기 전의 source 안 파일 경로와 비교합니다:

- `/`가 없는 pattern은 모든 깊이에서 일치합니다. `draft*`는 `notes/draft.md`도 건너뜁니다.
- `/`로 끝나는 pattern은 폴더 전체를 가리킵니다(예: `images/`). `**`는 여러 단계의 폴더와 일치합니다.
- `include`가 있으면 일치하는 파일만 동기화됩니다. `exclude`는 그다음에 적용됩니다.

`include` pattern이 어떤 파일과도 일치하지 않으면 `sync`가 경고합니다. 대개 오타입니다.

필터가 더 이상 어떤 파일과 일치하지 않으면 `merge` mode에서는 다음 sync 때 그 링크를 제거하며, `diff`에는 `still in source, but no longer goes here`로 표시됩니다. `copy` mode는 이전에 복사한 파일을 삭제하지 않으므로 직접 지워야 합니다. 필터는 폴더 전체를 링크하는 `symlink` mode나 [단일 파일 extra](#single-file-extras)에는 사용할 수 없습니다. `extras collect`는 target 필터에서 빠진 파일을 건너뜁니다.

---

## Extension transforms

일부 도구는 markdown을 읽지 않습니다. Gemini CLI는 TOML commands를, Codex CLI는 TOML agents를 요구합니다. target의 `extension` 필드는 동기화 중 각 source 파일을 target의 네이티브 형식으로 변환하는 외부 스크립트를 실행합니다.

```yaml
extras:
  - name: commands
    targets:
      - path: .claude/commands        # no extension — synced as-is
      - path: .gemini/commands
        extension: gemini-commands           # transform during sync
```

**Resolution** — 단순 이름은 extensions 디렉터리(`~/.config/skillshare/extensions/<name>` 전역, `.skillshare/extensions/<name>` 프로젝트) 아래에서 해석됩니다. 경로(`./x.sh`, `/abs/x`)는 그대로 사용됩니다.

**Copy semantics** — `extension`은 `copy` mode를 암시합니다. `extension`이 있는 target에 `mode: merge` 또는 `mode: symlink`를 설정하면 오류입니다.

**One-way** — transform은 source → target 방향으로만 실행됩니다. `extras collect`는 extension target을 건너뜁니다.

**Overwrite safety** — 생성된 출력은 `copy` mode와 동일한 충돌 규칙을 따릅니다. 출력 경로에 남아 있는 source를 가리키는 symlink나 깨진 symlink는 자동으로 대체됩니다. 사용자가 직접 만든 기존 일반 파일이나 디렉터리, 다른 곳을 가리키는 링크는 그대로 유지되며 `--force`를 전달하지 않으면 건너뜁니다 (`--force`를 사용하면 충돌하는 디렉터리가 생성된 파일로 완전히 대체됩니다).

### Extension layout

단일 실행 파일이거나, manifest가 있는 디렉터리입니다:

```
.skillshare/extensions/gemini-commands/
├── extension.yaml
├── convert.js        # mapping rules you edit
└── md-toml.js        # helper for markdown/frontmatter/TOML
```

`extension.yaml`:

```yaml
run: ["node", "convert.js"]      # explicit command (argv), execed directly
output_ext: toml                  # .md → .toml; omit to keep the source extension
description: "Markdown command → Gemini CLI TOML"
```

manifest가 없는 단순 단일 파일 실행 파일은 직접 exec됩니다 (Unix에서는 shebang에 의존) 그리고 source 확장자를 유지합니다. 확장자 이름을 변경하는 transform은 디렉터리 형식을 사용해야 합니다. `output_ext` 때문에 두 source 파일의 출력 경로가 같아지면 (예: `intro.md`와 `intro.rst`가 모두 `intro.txt`가 되는 경우), 경로 순서상 첫 번째 파일이 우선하며 나머지는 경고와 함께 건너뜁니다.

### Execution contract

- source 파일 내용은 **stdin**으로 전달되며, 스크립트는 변환된 내용을 **stdout**으로 씁니다.
- 환경 변수: `SS_SRC_PATH`, `SS_REL_PATH` (source 루트 기준 상대 경로 — Gemini의 `/namespace:command` 네이밍에 유용), `SS_TARGET_DIR`, `SS_MODE`.
- 0이 아닌 종료 코드는 해당 파일을 실패로 표시합니다. 다른 파일은 계속 처리됩니다.

### Cross-platform

이 메커니즘은 크로스 플랫폼입니다. extension이 실행되는지 여부는 해당 인터프리터에 따라 달라집니다. `run`이 명시적인 명령어이기 때문에, `node`나 `python3`용으로 작성된 extension은 Windows, macOS, Linux에서 모두 작동합니다. 순수 `bash` 스크립트는 셸을 사용할 수 있는 환경(Unix, 또는 Git Bash가 설치된 Windows)에서만 실행됩니다. 모든 플랫폼에 균일하게 제공되므로 참조용 extension에는 Node가 선호되는 인터프리터입니다.

### Reference extensions

skillshare 저장소는 `extensions/` 아래에 예제 extension(`gemini-commands`, `codex-agents`, `opencode-agents`)을 제공합니다. 하나를 extensions 디렉터리로 복사하여 조정하세요 — 이들은 참조용이며 자동으로 설치되지 않습니다. 각 참조 extension은 `convert.js`를 짧게 유지하여 필드 매핑만 편집하면 되도록 하며, `md-toml.js`가 markdown 읽기, 단순 frontmatter 파싱, TOML 작성을 처리합니다.

### Recipe: Codex agents

Codex CLI는 markdown이 아닌 TOML agents를 요구합니다. `source`가 임의의 디렉터리를 가리킬 수 있으므로, agents source를 extras source로 재사용하고 `codex-agents`로 변환할 수 있습니다:

```yaml
extras:
  - name: codex-agents
    source: ~/.config/skillshare/agents   # reuse the agents source
    targets:
      - path: ~/.codex/agents
        extension: codex-agents
```

`skillshare sync extras`는 각 `<agent>.md`를 `~/.codex/agents/<agent>.toml`로 변환하여, frontmatter의 `name`, `description`, `model`을 매핑하고 markdown 본문을 `developer_instructions`로 접어 넣습니다 (다른 frontmatter 키는 제거됩니다). Claude 모델 이름(`inherit`, `opus`, `sonnet`, `haiku`, `fable`, `claude-*`)은 출력에서 제외되므로 Codex는 세션의 모델을 사용합니다. [Codex custom agent schema](https://developers.openai.com/codex/subagents#custom-agent-file-schema)는 `name`, `description`, `developer_instructions`를 요구하므로, 참조 transform은 해석된 name, description, 또는 Markdown 본문이 비어 있을 경우 명확한 오류를 보고합니다. agents의 별도 사본은 필요하지 않습니다.

Agent target은 extra 없이도 `extension`을 직접 사용할 수 있습니다. [extension으로 agent 변환하기](/docs/understand/agents#extensions)를 참고하세요.

---

## Recipe: shared instructions across agents

:::tip Dashboard
웹 대시보드에서 미리보기, 백업, 복원 버튼과 함께 이 설정을 대신 해 줍니다.
[여러 도구에서 하나의 AGENTS.md 공유하기](../../how-to/daily-tasks/sharing-instructions.md)를
참고하세요. 디렉터리 대신 [single-file extra](#single-file-extras)를 사용합니다.
:::

현재 대부분의 코딩 agent는 표준 지침을 위해 `AGENTS.md`를 읽지만, 각 agent는
사용자 레벨 사본을 서로 다른 디렉터리에 보관합니다. 여러 target을 가진 extra 하나로
단일 source 파일을 모두에게 배포할 수 있습니다:

```bash
skillshare extras init instructions \
  --target ~/.codex \
  --target ~/.config/opencode \
  --target ~/.claude \
  --target ~/.gemini \
  --no-tui
```

`AGENTS.md`를 해석된 source 디렉터리
(기본값 `~/.config/skillshare/extras/instructions/`)에 넣은 다음
`skillshare sync extras`를 실행하세요.

| Agent | Global path | `AGENTS.md` 읽는 방식 |
|-------|-------------|-------------------|
| Codex CLI | `~/.codex/AGENTS.md` | 직접 |
| opencode | `~/.config/opencode/AGENTS.md` | 직접 |
| Claude Code | `~/.claude/AGENTS.md` | `CLAUDE.md` import를 통해 |
| Antigravity | `~/.gemini/AGENTS.md` | `GEMINI.md` import를 통해 |

두 agent는 사용자 레벨에서 자신만의 고정된 파일명을 읽으므로, 각각 동기화된 파일 옆에
한 줄짜리 파일이 필요합니다. 이것을 한 번만 작성하면 skillshare는 다시 건드리지
않습니다:

```markdown title="~/.claude/CLAUDE.md"
@AGENTS.md
```

```markdown title="~/.gemini/GEMINI.md"
@AGENTS.md
```

Claude Code는 `AGENTS.md`가 아니라 `CLAUDE.md`를 읽으며, 이 import 방식은
[memory documentation](https://code.claude.com/docs/en/memory)에서 다른 agent와 하나의
파일을 공유하기 위해 권장하는 방법입니다. Antigravity는 전역 rules를
`~/.gemini/GEMINI.md`에 보관하며 상대 경로 `@filename`을 rules 파일 자체의
디렉터리를 기준으로 해석하므로, 동일한 한 줄이 동기화된 `AGENTS.md`를 인식합니다.
`~/.gemini` target은 동일한 전역 파일을 읽는 Antigravity CLI도 함께 커버합니다.

source 파일 이름은 `AGENTS.md`로 유지하세요. `memory.md`와 같은 중립적인 이름도
동기화는 똑같이 되지만 더 이상 읽히지 않게 됩니다: Codex는 이름으로 `AGENTS.md`
파일들을 연결하며 import 문법이 없으므로, 그 이름으로만 파일을 인식합니다.

target은 디렉터리이므로, 모든 target은 각 파일을 source 이름 그대로 받습니다.
source 디렉터리는 모든 곳에 배포하고 싶은 파일로만 유지하세요 — 여분의 파일이
있으면 네 개의 target 모두에 그대로 전달됩니다.

:::note
이 레시피는 사용자가 작성한 지침을 공유하는 것이지, agent가 스스로 작성하는
메모리를 공유하는 것이 아닙니다. Agent는 자신만의 학습 내용을 비공개 형식으로
저장합니다 — Claude Code는 Markdown 디렉터리, Codex는 데이터베이스, Cursor는
파일이 아닌 저장소를 사용하며, 이러한 것들은 target 간 파일 복사로 이식할 수
없습니다.
:::

---

## Single-file extras {#single-file-extras}

`file`이 있는 extra는 source 디렉터리 전체가 아니라 그 안의 파일 하나만 동기화합니다.
각 target은 `<path>/<as>`를 받으며, `as`의 기본값은 `file` 이름입니다. 고정된 경로의 파일
하나를 읽는 도구라면 어디에나 사용할 수 있습니다. 예를 들어 Pi는 `~/.pi/agent/APPEND_SYSTEM.md`(또는 `PI_CODING_AGENT_DIR`이 가리키는 폴더의 파일)를
system prompt에 덧붙입니다. 그 내용을 dotfiles에 `system.md`로 두고 링크하세요:

```yaml
extras:
  - name: pi-prompt
    source: ~/dotfiles/prompts     # 프로젝트 모드: 프로젝트 루트 기준 상대 경로
    file: system.md                # ~/dotfiles/prompts/system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md       # ~/.pi/agent/APPEND_SYSTEM.md becomes a link
```

같은 extra를 CLI로 만들려면:

```bash
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
skillshare sync extras
```

`extras init`의 `--as`는 모든 target에 적용됩니다. 특정 target에서만 다른 파일 이름을 쓰려면
그 target을 따로 추가하세요:

```bash
skillshare extras pi-prompt --add-target ~/Documents/prompts --as pi-system.md
```

대시보드의 [공유 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)도 single-file extra이며,
일반 링크, 이름 변경, import를 함께 사용할 수 있습니다:

```yaml
extras:
  - name: personal
    file: AGENTS.md                # ~/.config/skillshare/extras/personal/AGENTS.md
    targets:
      - path: ~/.codex             # ~/.codex/AGENTS.md becomes a link
      - path: ~/.gemini
        as: GEMINI.md              # ~/.gemini/GEMINI.md becomes a link
      - path: ~/.claude
        as: CLAUDE.md
        mode: import               # ~/.claude/CLAUDE.md keeps its content and imports the file
```

| Mode | Target 파일 |
|------|-------------|
| `merge` (기본값) 또는 `symlink` | source 파일에 대한 symlink (Developer Mode가 없는 Windows에서는 복사본). Goose는 자체 폴더 밖을 가리키는 링크를 무시하므로, `.goosehints`가 링크이면 sync가 경고함(프로젝트 안에 머무는 링크는 제외) |
| `copy` | source 파일의 복사본. `--mode`를 생략하면 `extras init`과 `--add-target`은 `.goosehints`에 이 mode를 저장함 |
| `import` | 사용자의 파일 그대로, 맨 위 관리 블록에 `@<source file>` 한 줄 추가 |
| `prepend` / `append` | 사용자의 파일 그대로, 맨 위 또는 맨 끝 관리 블록에 source의 내용 추가 |

`import`는 `@` 줄을 `<!-- skillshare:instructions:begin -->`과
`<!-- skillshare:instructions:end -->` 사이에 두며, 파일의 나머지 부분은 절대 바꾸지
않습니다. Claude Code처럼 `@` import를 따르는 도구에만 사용하세요. Claude Code는 일반 공백에서
import를 끝내므로 경로의 공백은 `\ `로 기록됩니다. 이전 버전이 백슬래시 없이 쓴 줄은 다음 sync에서
다시 작성됩니다.

규칙:

- 링크 또는 `copy` mode의 target 파일은 공유 파일 하나만 사용할 수 있으며 다른 공유 파일을 동시에 import할 수 없습니다.
- `file`과 `as`는 `/`나 `\` 없는 단순한 파일 이름이어야 합니다.
- `as`와 `import`에는 `file`이 필요합니다. `flatten`과 `extension`은 single-file
  extra와 함께 쓸 수 없습니다.
- target에 이미 다른 일반 파일이나 symlink가 있으면, sync는 `--force` 없이도 그것을
  백업한 뒤 교체합니다. 그 자리에 디렉터리가 있으면 건너뜁니다.
- 링크된 뒤 `modified`가 된 target도 교체됩니다. 편집된 파일은 복원 지점이 아니라
  drift 백업으로 보관됩니다.
- 링크가 내용이 다른 일반 파일로 바뀌거나 관리 중인 복사본이 편집되면 `extras list`에 `modified`로 표시됩니다.
- target을 `merge`, `symlink`, `copy`에서 `import`로 바꾸면 마지막 `import` mode의 자체 내용
  (빈 내용 포함)을 복원합니다. 사용한 적이 없다면 연결 전 내용을 사용합니다. import 블록을 추가하며
  편집된 복사본은 먼저 drift 백업으로 보관합니다.
- 복원 기록은 절대 경로를 사용합니다. 프로젝트 폴더 이름을 바꾸기 전에 파일을 대체하는 단일 파일 extra를 제거하세요. 같은 상위 디렉터리에서 이미 이름을 바꾼 경우, 수정하지 않은 복사본이나 관리 중인 링크에 해당하는 이전 복원 기록 후보가 있으면 동기화와 제거가 중단됩니다. 표시된 백업을 확인하세요. 원래 경로가 맞고 사용 중이 아니면 폴더 이름을 원래대로 바꾸고 제거를 다시 시도하세요. Skillshare는 다른 경로의 백업을 자동으로 복원하지 않습니다.
- `extras remove`와 `--remove-target --prune`은 각 target 파일을 복원합니다. 링크,
  복사본 또는 import 줄이 사라지고, 첫 sync 전에 있던 파일이나 symlink가 돌아옵니다
  (원래 없었다면 파일도 없습니다). `modified` target은 먼저 drift 백업으로 보관됩니다.
  `--prune` 없는 `--remove-target`은 single-file target을 그대로 두고 관리를 중단하며 복원 지점을 잊습니다. 이후 sync는 이를 정리하지 않으며, 다시 연결할 때 새 복원 지점을 기록합니다.
- `extras collect`는 지원하지 않습니다. target에서 한 편집을 유지하려면 source 파일에 다시
  복사하세요. 공유 `AGENTS.md`의 경우 대시보드 **AGENTS.md** 탭의 **수정 내용 반영**이
  이 작업을 대신합니다(프로젝트에서는 **에 반영**).

대시보드에서 `file`이 `AGENTS.md`인 single-file extra는 **AGENTS.md** 탭에 표시되고, 그 밖의
single-file extra는 **Folders & files**에 표시됩니다. 그곳의 **Add extra**에서 **Folder** 또는
**Single file**을 고를 수 있고, 각 target에는 **File name**이 있으며, 단일 파일은 `merge`, `copy`,
`import`를 사용할 수 있습니다. 단일 파일의 **Name**은 직접 입력하기 전까지 확장자를 뺀 파일 이름으로
채워집니다(`APPEND_SYSTEM.md`는 `APPEND_SYSTEM`). 대시보드는 파일 내용을 편집하지 않으므로 source 파일을 직접 편집하세요.

### `prepend` / `append`

직접 편집한 블록은 `modified`로 표시되며 `prepend`와 `append` 모드에서 동기화와 두 모드 간 전환이 중단됩니다. `import`로 전환할 때도 미리보기와 동기화가 중단됩니다. 수정 내용을 원본에 저장한 후 블록을 제거하세요. `copy`, `merge`, `symlink`로 전환하면서 편집한 블록을 제거해야 하면 일반 파일은 경고 후 백업됩니다. 미리보기는 경고만 표시합니다. 심볼릭 링크라면 연결된 파일의 편집 내용을 보호하기 위해 미리보기, 동기화, 복원이 중단됩니다.

보관할 변경 내용을 소스 파일에 복사한 다음 대상 파일에서 시작 및 끝 마커를 포함한 블록 전체를 삭제하고 다시 동기화하세요.

### 폴더 하나, 여러 파일

여러 single-file extra가 하나의 `source` 디렉터리를 공유할 수 있습니다. 파일마다
extra를 하나씩 만드세요. 어떤 extra에도 지정되지 않은 폴더 안의 파일은 동기화되지 않습니다:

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

프로젝트 모드에서 `source`는 프로젝트 루트 기준 상대 경로이며 프로젝트 안에 있어야 합니다.
절대 경로는 거부됩니다:

```bash
skillshare extras init review -p --source .skillshare/extras/prompts \
  --file review.md --target .claude/commands
skillshare extras init plan -p --source .skillshare/extras/prompts \
  --file plan.md --target .claude/commands
```

대시보드에서는 공유 extras 폴더의 single file에 **Source folder** 필드가 있습니다. 기본값은
extra 이름이며, 다른 extra의 폴더를 입력하면 두 파일을 한 폴더에 둘 수 있습니다.

백업은 skillshare의 state 디렉터리(macOS와 Linux에서는
`~/.local/state/skillshare/extras/backups/`)에 기본적으로 파일당 최근 10개까지 보관됩니다.
drift 백업은 그 안의 `extras/backups/<id>/drift/`에 저장되며, `<id>`는 target 파일
경로에서 만들어집니다. 복원에는 절대 사용되지 않습니다. 저장된 버전을 조회하거나
복원하려면 [`backup files`](./backup.md#file-history)를 사용하세요.

---

## Directory Structure

```
~/.config/skillshare/
├── config.yaml          # extras config lives here
├── skills/              # skill source
└── extras/              # extras source root
    ├── rules/           # extras/rules/ source files
    │   ├── coding.md
    │   └── testing.md
    └── prompts/
        └── review.md
```

---

## Configuration

`config.yaml`에서:

```yaml
# Optional: set a global default extras source directory
extras_source: ~/my-extras

extras:
  - name: rules
    source: ~/company-shared/rules    # optional per-extra override
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                  # sync subdirectory files flat
  - name: prompts
    targets:
      - path: ~/.claude/prompts
```

### Source Resolution Priority

각 extra의 source 디렉터리는 세 단계 우선순위로 해석됩니다:

1. **Per-extra `source`** (최우선) — 정확한 경로, 있는 그대로 사용
2. **`extras_source`** — `<extras_source>/<name>/`
3. **Default** — `~/.config/skillshare/extras/<name>/` (전역) 또는 `.skillshare/extras/<name>/` (프로젝트)

`extras list --json` 출력에는 어느 단계에서 경로가 해석되었는지를 나타내는
`source_type` 필드(`per-extra`, `extras_source`, 또는 `default`)가 포함됩니다.

:::tip Auto-populated
`skillshare init`을 실행하거나 `extras init`으로 첫 extra를 생성하면 `extras_source`는
자동으로 기본 경로(`~/.config/skillshare/extras/`)로 설정됩니다. 나중에 변경하려면
`skillshare extras source <path>`를 사용하세요.
:::

---

## Syncing

Extras는 다음으로 동기화됩니다:

```bash
skillshare sync extras        # sync extras only
skillshare sync --all         # sync skills + extras together
```

`--json`, `--dry-run`, `--force` 옵션을 포함한 전체 동기화 문서는
[sync extras](/docs/reference/commands/sync#sync-extras)를 참고하세요.

---

## Workflow

```bash
# 1. Create a new extra
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 1b. Or with a custom source directory
skillshare extras init rules --target ~/.claude/rules --source ~/my-rules

# 1c. Reconfigure an existing extra (overwrite)
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 2. Add files to the source directory
# (edit the resolved source dir — check with: skillshare extras list --json)

# 3. Sync to targets
skillshare sync extras

# 4. List status (source_type shows where each extra's source is resolved from)
skillshare extras list

# 5. Collect a file edited in a target back to source
skillshare extras collect rules --from ~/.claude/rules

# 6. Change the global extras source directory
skillshare extras source ~/company-shared/extras
```

---

## See Also

- [sync](/docs/reference/commands/sync#sync-extras) — extras를 target에 동기화
- [status](/docs/reference/commands/status) — extras 파일 및 target 수 표시
- [Configuration](/docs/reference/targets/configuration#extras) — Extras config 레퍼런스
