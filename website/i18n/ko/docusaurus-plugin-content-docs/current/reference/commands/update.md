---
sidebar_position: 2
---

# update

하나 이상의 skill 또는 tracked 저장소를 최신 버전으로 업데이트합니다.

```bash
skillshare update my-skill           # 단일 skill 업데이트
skillshare update ./my-skill         # 소스 최상위에 있는 것만 업데이트
skillshare update a b c              # 여러 개를 한 번에 업데이트
skillshare update --group frontend   # 그룹의 모든 skill 업데이트
skillshare update team-skills        # tracked 저장소 업데이트
skillshare update --all              # 전체 업데이트
skillshare update my-skill --merge   # 내 편집을 유지한 채 upstream 변경 사항을 병합
skillshare update agents --all       # 모든 tracked/updatable agent 업데이트
```

`./name`을 쓰면 소스 최상위의 `name` 폴더가 tracked 저장소 `_name`보다 우선합니다.

### HTTPS 아카이브 업데이트

`update`는 기록된 URL을 다운로드하고 설치할 때의 파일과 다른 경우에만 선택한 멤버를 다시 설치합니다. 다운로드, 압축 해제, 감사가 실패하면 설치된 내용은 그대로 남습니다. 로컬 수정은 평소처럼 보호되지만 아카이브 skill에서는 `--merge`로 병합할 수 없으며, `--force`는 upstream 내용으로 복원합니다. 쿼리가 있는 URL로 설치한 skill은 기록된 URL이 없으므로 `update`가 건너뜁니다. 대신 `--force`와 같은 `--name`, `--into`를 붙여 해당 URL을 다시 설치하세요.

## 사용 시점

- tracked 저장소에 새 커밋이 있는 경우(`check`로 발견)
- 설치된 skill에 더 새로운 버전이 있는 경우
- 원본 source에서 skill을 다시 다운로드하고 싶은 경우

```text
$ skillshare update pdf
✓ Update    pdf · from github.com/anthropics/skills/skills/pdf · 1.9s
✓ Audit     no findings

Next
  skillshare sync  link the changes into your targets
```

## 동작 방식

### Tracked 저장소의 경우

```mermaid
flowchart TD
    TITLE["skillshare update _team-skills"]
    S1["1. Check the branch and uncommitted changes"]
    S2["2. Pull into isolated candidate"]
    S3["3. Security audit gate"]
    S4["4. Publish audited commit"]
    TITLE --> S1 -- "clean, or already upstream files" --> S2 --> S3
    S3 -- pass --> S4
    S3 -- "At/above threshold" --> RB["Reject; checkout unchanged"]

    style RB fill:#ef4444,color:#fff
```

저장소의 일부 폴더만 추적하는데 업스트림에서 그 폴더가 모두 이름이 바뀌거나 삭제되면, `--force` 여부와 관계없이 업데이트가 거부되고 설치된 버전이 유지됩니다. 폴더가 옮겨졌다면 `skillshare install <repo>//<folder> --track --force`로 설치된 버전을 새 폴더로 바꾸세요. `update --all`은 그런 저장소의 이름을 알리고 나머지를 업데이트한 뒤 오류로 끝납니다.

### 일반 Skill의 경우

원격 source에서 설치한 skill은 해당 source에서 재설치됩니다. 로컬 경로에서 설치한 skill(`skillshare install /path/to/skill`)은 그 경로에서 다시 복사되므로 `update`가 그곳의 변경 사항을 반영합니다. 경로가 변경되었는지는 [`check`](./check.md#local-path-installs)가 알려 줍니다. `-s`나 `-a`로 로컬 폴더에서 고른 skill과 agent도 마찬가지입니다.

```mermaid
flowchart TD
    TITLE["skillshare update my-skill"]
    S1["1. Read metadata"]
    S2["2. Re-install from source"]
    S3["3. Security audit gate"]
    TITLE --> S1 --> S2 --> S3
```

### CLI에 포함된 skill {#cli-skills}

[`install --from-command`](./install.md#cli-skills)로 설치한 skill은 그 명령을 다시 실행해 업데이트합니다. CLI가 없거나 명령이 실패하거나 감사가 결과를 차단하면, 설치된 복사본은 그대로 두고 CLI의 메시지를 보여 줍니다. 이 컴퓨터에서 승인하지 않은 명령은 먼저 보여 줍니다. 터미널이 없거나 `--json`을 사용하면 그 skill을 건너뜁니다.

직접 복사했거나 [`collect`](./collect.md)로 source에 넣은 skill이라도, Skillshare는 다음 CLI를 알고 있습니다.

| CLI | 업데이트 출처 |
|-----|---------------|
| Orca | `github.com/stablyai/orca/skills` |
| Herdr | `github.com/herdrdev/herdr/skills` |
| Herdr Core (`hc`) | `github.com/herdrdev/herdr-core/skills` |
| Rex | `rex skill setup --agent claude --autostart=false` |
| Yaak | `yaak agent install` |
| msgvault | `msgvault skills install` |
| roborev | `roborev agent skills install` |

이런 skill에 설치 기록이 없고 해당 CLI가 이 컴퓨터에 있으면, `update <name>`과 `update --all`이 업데이트 출처를 보여 주고 한 번 묻습니다. 동의하면 기존 복사본은 휴지통으로 가고 CLI의 버전으로 바뀌며, 이후 업데이트에 포함됩니다. `--dry-run`, `--json`, 터미널 없는 실행은 skill 이름만 알려 줍니다. GitHub에서 받은 skill은 설치된 CLI 버전보다 조금 더 새것일 수 있습니다.

## 옵션

| Flag | 설명 |
|------|-------------|
| `--all, -a` | 모든 tracked 저장소/skill을 업데이트하거나, `update agents --all`로 사용 시 모든 agent를 업데이트. [따라간 source 링크](../targets/configuration.md#follow_source_links) 뒤의 tracked repo는 여러분 자신의 checkout이므로 경고와 함께 건너뜁니다. 이름을 지정해 update하세요 |
| `--group, -G <name>` | 그룹 내 업데이트 가능한 모든 skill을 업데이트하거나, agent 하위 디렉터리의 모든 agent를 업데이트 |
| `--force, -f` | 커밋되지 않은 변경 사항과 skill 또는 agent 편집 내용을 버리고 audit findings에도 불구하고 진행하며, 이미 upstream commit에 있는 원격 skill도 재설치. 기록된 브랜치가 아닌 다른 브랜치를 체크아웃한 tracked 저장소는 업데이트하지 않습니다. [충돌 처리](#충돌-처리) 참고 |
| `--merge` | 저장소에서 설치한 skill 또는 agent의 로컬 변경 사항을 유지한 채 upstream 변경 사항을 그 위에 병합합니다. [upstream 변경 사항 병합](#merging-upstream-changes)을 참고하세요. `--force`와 함께 사용할 수 없습니다 |
| `--dry-run, -n` | 변경하지 않고 업스트림도 확인하지 않는 미리보기. 로컬 소스가 없거나 그 안에 더 이상 skill이 없으면 오류로 보고되며, 종료 코드는 0이 아닙니다 |
| `--skip-audit` | 보안 audit gate를 건너뜀 |
| `--audit-threshold <t>`, `--threshold <t>`, `-T <t>` | update audit block threshold 재정의(`critical|high|medium|low|info`; 축약형: `c|h|m|l|i`, 그리고 `crit`, `med`) |
| `--diff` | skill/저장소 업데이트 후 파일 수준 변경 요약 표시 |
| `--audit-verbose` | batch mode에서 skill별 상세 audit findings 표시 |
| `--prune` | 경고 대신 stale skill(upstream에서 삭제됨)을 제거 |
| `--discover` | 마지막으로 설치하거나 업데이트한 뒤 소스 저장소에 추가된 skill도 설치합니다. [새 Skill 설치](#discover) 참고. `--dry-run`과 함께 쓸 수 없습니다 |
| `--project, -p` | 현재 디렉터리의 project 수준 config 사용 |
| `--global, -g` | global config 사용(`~/.config/skillshare`) |
| `--json` | JSON으로 출력 |
| `--help, -h` | 도움말 표시 |

`update agents`는 `--all`, `--group`, `--force`, `--merge`, `--dry-run`, `--skip-audit`, `--audit-threshold` / `--threshold` / `-T`, `--json`, 그리고 `--project` / `--global`을 지원합니다. `--diff`, `--audit-verbose`, `--prune`, `--discover`는 지원하지 **않습니다**.

## JSON 출력

```bash
skillshare update --all --json
```

```json
{
  "updated": 3,
  "skipped": 1,
  "security_failed": 0,
  "pruned": 0,
  "dry_run": false,
  "duration": "4.567s",
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "updated"},
    {"name": "my-skill", "type": "skill", "status": "updated"},
    {"name": "another-skill", "type": "skill", "status": "updated"},
    {"name": "local-only", "type": "skill", "status": "skipped"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

가능한 `status` 값: `updated`, `merged`, `conflict`, `skipped`, `failed`, `security_blocked`, 그리고 `--discover`가 설치한 새 skill은 `installed`입니다. 항목이 실패하면 `error` 필드가 포함됩니다. 로컬 변경 때문에 건너뛴 원격 skill은 `"error": "local changes since install"`이 있는 `skipped` 항목입니다. `--merge`를 사용하면 upstream 변경 사항이 편집 내용에 병합된 skill은 `merged` 항목이 되며 업데이트된 것으로 집계됩니다. 병합하지 못한 skill은 `conflict` 항목이 되고, 그 `error`에 충돌한 파일이 표시되며 건너뜀으로 집계됩니다. 직접 만든 커밋이 upstream과 충돌한 tracked 저장소도 `--force` 여부와 관계없이 `conflict` 항목이 됩니다.

배치 업데이트에서 원격 skill이나 tracked repo가 이미 upstream commit에 있으면 그대로 두고 `up_to_date` 필드에 집계합니다. 개수가 0이면 이 필드는 생략됩니다.

`up_to_date` 또는 `pruned`로 집계된 skill은 `items`에 포함되지 않습니다.

선택적 `warnings` 배열에는 지정한 이름을 찾지 못하거나 소스 링크가 끊어진 경우처럼 스킬 선택 중 발견한 문제가 표시됩니다. `--all`이 설치된 폴더를 건너뛴 이유도 여기에 표시됩니다. 이런 폴더는 `skipped`에 집계되고 자체 항목이 있습니다. 그 밖의 경고는 `skipped` 값을 늘리지 않으며, 어떤 경고도 성공한 업데이트를 실패로 처리하지 않습니다. 지정한 이름이나 그룹이 모두 거부되면 이유를 담은 `error`만 출력됩니다.

`new_skills`에는 update가 설치하지 않고 확인한 것으로 기록한 [upstream에 추가된 skills](/docs/reference/commands/check#new-skills-upstream)가 `check --json`과 같은 형식으로 들어갑니다. `--discover` 없이는 찾은 새 skill 전부, `--discover`가 있으면 감사에서 차단되었거나, 설치에 실패했거나, 실행이 중단되어 설치하지 못한 것입니다. 해당이 없거나 `--dry-run`일 때는 `[]`입니다. 이후의 `update`나 `check`는 이를 다시 보고하지 않으므로, `update --json`을 실행하는 스크립트는 이 목록으로 처리하세요.

tracked 저장소가 메타데이터에 선언되어 있지만 디스크에 없는 경우, 각각은 간결한 `error`(`clone directory absent` 또는 `files are here, Git data (.git) is missing`)와 함께 skipped `repo` 항목으로 보고되며, 집계된 `missing_tracked_repos` 요약에는 이름과 일회성 재수화(rehydration) 힌트가 포함됩니다:

```json
{
  "updated": 0,
  "skipped": 1,
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "skipped", "error": "clone directory absent"}
  ],
  "missing_tracked_repos": {
    "names": ["_team-skills"],
    "hint": "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
  }
}
```

누락된 tracked 저장소가 없으면 `missing_tracked_repos` 필드는 생략됩니다.

update 전체가 실패하면 0이 아닌 코드로 종료하고, 최상위 `error` 필드에 메시지가 들어갑니다. 프로젝트가 없는 폴더에서 실행한 `update -p --dry-run`처럼 시작하지 못한 update는 `{"error": "..."}`만 출력합니다.

### Agent JSON 출력

```bash
skillshare update agents --all --json
```

```json
{
  "agents": [
    {"name": "reviewer", "status": "updated", "source": "github.com/user/agents/reviewer.md"},
    {"name": "team/tutor", "status": "up_to_date", "source": "github.com/user/agents/team/tutor.md"}
  ],
  "dry_run": false,
  "duration": "1.234s"
}
```

가능한 agent `status` 값에는 `updated`, `merged`, `conflict`, `failed`, `skipped`, `up_to_date`, `update_available`, `dirty`, `drifted`, `local`, `error`가 포함됩니다. `error` agent는 remote에 연결할 수 없거나 metadata를 읽을 수 없는 등의 이유로 확인하지 못한 agent입니다. 이 경우 명령은 agent를 최신 상태로 보고하지 않고 0이 아닌 종료 코드로 끝납니다. skill과 마찬가지로 실패한 agent update에는 최상위 `error` 필드에 메시지가 들어갑니다.

## Agent 업데이트

독립형 `.md` agent만 업데이트하려면 `agents` kind selector를 사용하세요:

```bash
skillshare update agents reviewer
skillshare update agents --group team
skillshare update agents reviewer -G team  # Update one agent plus all agents in team/
skillshare update agents --all -T high
skillshare update agents --all --json
```

이름과 그룹을 함께 사용할 수 있으며, 둘 중 하나라도 일치하는 agent는 한 번씩 업데이트됩니다. 일치하지 않는 agent 이름이나 그룹이 하나라도 있으면 명령 전체가 실패하지만, 일치하지 않는 skill 이름은 다른 일치 항목이 있으면 경고만 표시됩니다.

Agent 업데이트는 skill과 동일한 audit gate를 따릅니다:

- tracked agent 저장소는 `git pull`을 실행한 후 업데이트된 저장소를 audit합니다
- metadata 기반의 단일 파일 agent는 source에서 재설치하고, staged된 `.md`를 audit하며, 성공한 경우에만 로컬 파일을 교체합니다

## 여러 개 업데이트

여러 skill을 한 번에 업데이트:

```bash
skillshare update skill-a skill-b skill-c
```

업데이트 가능한 skill(tracked 저장소 또는 metadata가 있는 skill)만 처리됩니다. 찾을 수 없는 skill은 경고만 표시되고 실패로 이어지지 않습니다. 다만 어떤 skill이든 **보안 audit gate에 의해 차단**되면 batch 명령은 0이 아닌 코드로 종료됩니다.

skill 또는 tracked 저장소의 업데이트가 실패하면 명령은 이유를 표시하고 나머지 업데이트를 계속한 후 종료 코드 1로 종료합니다. `--group`과 `--all`도 마찬가지입니다.

### Glob 패턴

skill 이름은 batch 작업을 위해 glob 패턴(`*`, `?`, `[...]`)을 지원합니다:

```bash
skillshare update "core-*" -p           # 프로젝트에서 일치하는 skill 업데이트
skillshare update "core-*"              # core-*와 일치하는 모든 skill 업데이트
skillshare update "_team-?"             # 단일 문자 와일드카드
skillshare update "core-*" "util-*"     # 여러 패턴
```

glob 패턴은 각 skill 또는 tracked 저장소의 **basename**(경로의 마지막 구성 요소)과 일치합니다. 예를 들어 `"react-*"`는 basename이 `react-hooks`이기 때문에 `frontend/react-hooks`와 일치합니다.

glob 매칭은 대소문자를 구분하지 않습니다: `"Core-*"`는 `core-auth`, `CORE-DB` 등과 일치합니다.

정확히 일치하는 이름이 패턴보다 우선합니다. `b[2]`와 `b2`라는 skill이 있으면 `update "b[2]"`는 `b[2]`만 업데이트합니다.

:::tip Shell glob 보호
셸이 현재 디렉터리의 파일 이름으로 `*`를 확장하지 않도록 glob 패턴(`"core-*"`)은 항상 따옴표로 감싸세요.
:::

## 그룹 업데이트

그룹 디렉터리 내의 업데이트 가능한 모든 skill을 업데이트:

```bash
skillshare update --group frontend        # frontend/의 전체 업데이트
skillshare update -G frontend -G backend  # 여러 그룹
skillshare update x -G backend            # 이름과 그룹 혼합
```

그룹 내의 local skill(metadata나 `.git`이 없는)은 알림 없이 건너뜁니다.

그룹 디렉터리와 일치하는(저장소나 skill이 아닌) positional argument는 자동으로 확장됩니다:

```bash
skillshare update frontend   # --group frontend와 동일
# ℹ 'frontend'는 그룹입니다 — 업데이트 가능한 skill 3개로 확장
```

:::note
`--all`은 skill 이름이나 `--group`과 함께 사용할 수 없습니다.
:::

## 전체 업데이트

한 번에 전체 업데이트:

```bash
skillshare update --all
```

이는 다음을 업데이트합니다:
1. 모든 tracked 저장소(git pull)
2. source metadata가 있는 모든 skill(upstream이 바뀌었을 때 재설치). 여러 skill이 들어 있는 폴더는 로컬 경로에서 왔든 저장소에서 왔든 하나의 항목으로 업데이트합니다. [`--all`이 건너뛰는 폴더](#folders-skipped-by---all)를 참고하세요.

`update --all`과 `update --group`은 원격 skill을 저장소별로 묶어 저장소마다 한 번만 가져옵니다. 다시 설치할 skill의 폴더만 다운로드하므로 큰 저장소라도 해당 skill에 필요한 만큼만 시간이 걸립니다. 이것으로 부족할 때만 저장소 전체를 clone합니다. skill이 저장소 루트에 있거나, 링크를 통해 설치되었거나 폴더 밖의 파일을 가리키는 링크가 있거나, Git 버전 또는 서버가 폴더 단위 다운로드를 지원하지 않는 경우입니다. upstream에서 폴더가 바뀌지 않은 skill은 그대로 두고 up to date로 집계합니다. 단, 폴더에 symlink가 있는 skill은 예외입니다. 폴더가 바뀌지 않아도 파일이 바뀔 수 있으므로 upstream commit이 바뀔 때마다 다시 설치합니다. `.agents/skills/<name>`처럼 폴더를 가리키는 링크로 설치한 skill은 링크가 가리키는 폴더로 비교합니다. 한 명령에서 여러 skill을 이름으로 지정해도 같습니다. 모든 skill을 다시 설치하려면 `--force`를 사용하세요. skill이 하나뿐이면 항상 다시 설치합니다. 저장소 하위 폴더에서 같은 파일을 다시 설치하면 `.metadata.json`은 바뀌지 않으므로, Git으로 관리하는 skills source는 깨끗하게 유지됩니다. 설치 후 파일을 변경한 skill은 어떤 경우에도 `--merge` 또는 `--force`를 추가하기 전까지 건너뜁니다([충돌 처리](#충돌-처리) 참고). 저장소를 가져오지 못하면 해당 skill은 skipped로 집계되고, 저장소와 오류를 알려 주는 경고가 표시됩니다. URL에 포함된 인증 정보는 제거됩니다.

skillshare는 하나의 git checkout을 한 번에 한 프로세스만 업데이트합니다. 같은 tracked 저장소나 git으로 설치한 skill을 다른 `update`나 대시보드가 이미 업데이트하고 있으면 끝날 때까지 기다립니다. 1분이 지나도 끝나지 않으면 `another skillshare process is still updating <path>`와 함께 중단합니다.

`pull`, `push --pull`, 대시보드의 pull도 Skill 저장소에 같은 잠금을 사용하므로, 시작할 때 pull하는 여러 터미널은 차례대로 실행됩니다.

### 출력 예시

```
$ skillshare update --all

✓ Audit     3 skills, no findings

✓ Updated 4, 12 up to date, 1 skipped · 6.2s

Next
  skillshare sync  link the changes into your targets
```

업데이트에서 소스 저장소에 추가되었지만 설치되지 않은 skill을 발견하면, 요약 위에 알리고 건드리지 않습니다. 업데이트는 이를 확인한 것으로 기록하므로 `check`와 이후의 `update --discover`에는 더 이상 표시되지 않습니다. Next에는 이를 추가하는 `install` 명령이 표시됩니다.

```
  2 new skills upstream were not installed

✓ Updated 4, 12 up to date · 6.2s

Next
  skillshare sync                                          link the changes into your targets
  skillshare install github.com/acme/skills/skills/review  install review
  skillshare install github.com/acme/skills/skills/deploy  install deploy
```

### 누락된 Tracked 저장소

`.metadata.json`이 tracked 저장소(`tracked: true`)를 선언했지만 클론 디렉터리가 디스크에 없는 경우 — 클론 디렉터리가 관리되는 `.gitignore` 블록에 있기 때문에 새 머신에서 흔히 발생합니다 — `update --all`은 더 이상 이를 조용히 건너뛰지 않습니다. 누락된 각 저장소를 보고하고 재수화 방법을 안내합니다:

```
! 1 tracked repo with Git data missing on disk
! _team-skills  clone directory absent
  Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration
```

이는 global mode와 project(`-p`) mode 모두에 적용됩니다. metadata로부터 클론을 다시 생성하려면 인수 없이 [install](/docs/reference/commands/install)을 실행하세요([Rehydrating After a Fresh Clone](/docs/understand/tracked-repositories#rehydrating-after-a-fresh-clone) 참고).

폴더는 있지만 `.git`이 없는 repo도 `files are here, Git data (.git) is missing`이라는 이유와 함께 같은 방식으로 보고되며, 인수 없는 `install`이 [Git 데이터를 추가](/docs/understand/tracked-repositories#files-without-git)합니다.

global mode에서는 checkout이 없는 불필요한 선언을 `skillshare uninstall <name> -g`로 제거할 수도 있습니다. trash로 이동하지 않으므로 trash에서 복원할 수 없습니다. project mode에서는 `skillshare uninstall <name> -p`로 공유 `config.yaml`에서도 제거할 수 있습니다.

### `--all`이 건너뛰는 폴더 {#folders-skipped-by---all}

여러 skill이 들어 있는 폴더를 업데이트하면 로컬 경로에서 왔든 저장소에서 왔든 폴더 전체가 교체됩니다. 따라서 `update --all`은 다음과 같은 경우 `--force`를 사용해도 폴더를 그대로 두고 이유를 표시합니다.

- 설치할 때 없던 skill, Git 저장소 또는 폴더 링크가 들어 있는 경우
- 설치할 때 있던 skill을 제거하거나 옮기거나 삭제했지만 소스에는 아직 있는 경우
- 디스크가 마운트되지 않은 경우처럼 소스에 일부 또는 모든 skill이 더 이상 없는 경우
- 아주 오래된 설치처럼 설치 기록에 파일 목록이 없는 경우
- skill 없이 설치된 경우(이전 버전에서는 경고만 표시하고 설치했습니다). `skillshare uninstall <name>`으로 제거할 수 있습니다

별도로 설치한 다른 skill이 들어 있는 skill 폴더도 건너뜁니다. 먼저 추가한 내용을 다른 곳으로 옮기세요. skill은 `skillshare move`로 옮길 수 있습니다. 폴더 전체를 소스와 같게 하려면 이름을 지정하세요: `skillshare update team/pack`. 이렇게 하면 제거했던 skill은 다시 생기고 소스에서 없어진 skill은 삭제됩니다. 저장소에서 온 폴더를 변경했다면 `--force`도 필요하며, skill을 빼낸 것도 변경으로 봅니다. 위 첫 번째 항목에 해당하는 내용이나 별도로 설치한 skill이 폴더에 있거나 소스에 skill이 하나도 없으면 `--force`를 사용해도 업데이트를 거부합니다. `--group`도 마찬가지입니다. 아주 오래된 설치 기록에는 파일 목록이 없으므로 소스에서 없어진 skill도 추가한 것으로 취급합니다. 이 skill도 다른 곳으로 옮기세요. 직접 추가한 skill과 Git 저장소까지 포함해 폴더를 교체하려면(추가한 내용은 삭제됩니다) 같은 `--into`를 지정해 `skillshare install <source> --force`로 다시 설치하세요. 루트에 `SKILL.md`가 없는 로컬 모음 전체를 업데이트하면 수정한 파일을 덮어쓰고 추가한 파일을 삭제합니다.

로컬 경로에서 개별적으로 설치한 스킬(`-s`로 선택한 스킬 포함)의 사본이 기록된 해시와 다르면 `check`가 **modified**로 표시합니다. `check <name> --diff`로 변경된 파일을 확인하세요. 기록된 커밋이 없어 `--merge`로도 업데이트를 건너뜁니다. 수정 내용을 다른 곳에 저장한 뒤 `update <name> --force`로 교체하세요.

대시보드의 **모두 업데이트**와 **선택 항목 업데이트**도 같은 규칙을 따릅니다. 폴더 행 메뉴의 **업데이트**는 이름을 지정했을 때처럼 폴더를 교체합니다.

`--dry-run`은 아무것도 다운로드하지 않습니다. 따라서 저장소에서 skill 하나가 없어져 실제 업데이트에서는 건너뛸 폴더도 미리보기에는 업데이트 대상으로 표시됩니다.

## 압축 해제한 플러그인의 Skill

압축 해제한 플러그인(`bundles:`에 기록)이 추가한 Skill은 플러그인과 함께 `skillshare plugin update <name>`으로 업데이트합니다. `skillshare update`와 `skillshare check`는 이를 건드리지 않습니다. `--all`과 `--group`은 건너뛰고, 그 Skill이나 플러그인 이름을 지정하면 `plugin update`(또는 `plugin check`) 명령을 알려 주는 힌트와 함께 실패합니다. 플러그인과 이름이 같은 Skill, 그룹, 추적 저장소가 있으면 그쪽이 먼저 처리됩니다. 편집한 Skill은 더 이상 플러그인과 함께 업데이트되지 않으므로 대시보드에서도 SKILL.md를 저장할 수 없습니다.

## 새 Skill 설치 (`--discover`) {#discover}

`update`는 이미 가진 skill만 업데이트합니다. `--discover`를 붙이면 마지막으로 설치하거나 업데이트한 뒤 소스 저장소에 추가된 skill도 설치합니다.

```bash
skillshare check                      # See what is new upstream
skillshare update --all --discover    # Update everything and install the new skills
skillshare update my-skill --discover # Scan only the source of my-skill
```

```text
$ skillshare update --all --discover
...

New upstream
✓ pptx  anthropics/skills · skills/pptx
✓ xlsx  anthropics/skills · skills/xlsx
! docx  anthropics/skills · skills/docx · name already in use
```

- **대상 skill.** [`check`](/docs/reference/commands/check#new-skills-upstream)가 나열하는 것과 같습니다. `--all`이나 `--group`을 쓰면 업데이트하는 skill의 모든 소스를, 이름을 지정하면 그 skill의 소스만 스캔합니다.
- **설치 위치.** 각 skill은 같은 소스에서 이미 설치된 skill 옆에 들어갑니다. 그 skill들이 한 폴더를 공유하면 그곳에, 아니면 skills source의 최상위에 들어갑니다.
- **보안.** 모든 skill은 `skillshare install`과 같은 설치와 audit을 거칩니다. 터미널에서는 임계값 이상의 발견이 있으면 그래도 설치할지 묻습니다. 터미널이 없거나 `--json`이면 해당 skill을 차단하고 첫 번째 발견과 함께 `✗`로 표시하며(`--audit-verbose`를 쓰면 모든 발견), 명령은 0이 아닌 코드로 종료합니다. 임계값 미만의 발견은 skill 이름과 함께 행 아래에 나열됩니다. `--skip-audit`과 `-T`는 업데이트와 같게 동작합니다. `--force`는 이 skill들의 audit을 건너뛰게 하지 않습니다. Next는 차단된 skill마다 `skillshare install`을 알려 주며, 이 명령은 발견을 보여 주고 터미널에서는 다시 묻습니다. 발견을 읽은 뒤 `--force`로 설치할 수도 있습니다.
- **이미 사용 중인 이름.** 이미 가진 skill과 이름이 같은 skill은 건너뛰고 나열하며, 아무것도 덮어쓰지 않습니다.
- **한 번만.** 업데이트가 저장소의 기록을 앞으로 옮기므로, 설치되었거나 건너뛰었거나 차단된 skill은 다음 `check`나 `update --discover`에서 다시 제안되지 않습니다. Next는 차단된 skill, 설치에 실패한 skill, 실행이 중단되어 설치하지 못한 skill의 설치 명령을 알려 줍니다. 건너뛴 skill은 `skillshare install`로 직접 설치하세요.

`--discover`는 `--dry-run`과 함께 쓸 수 없습니다. skill에만 적용되며 agent와 tracked 저장소는 스캔하지 않습니다.

## Stale Skill 정리 (`--prune`)

upstream 저장소가 skill의 이름을 바꾸거나 제거하거나, 해당 폴더에서 `SKILL.md`를 제거하면(예: 더 작은 skill로 나눈 경우), `update`는 이를 **stale**로 감지하고 경고합니다:

```
Deleted upstream
! frontend/old-skill  stale — no longer in the upstream repository
  Run with --prune to remove them
```

stale skill을 자동으로 제거하려면(영구 삭제가 아니라 trash로 이동) `--prune`을 추가하세요:

```bash
skillshare update --all --prune
```

`check`도 stale skill을 보고합니다:

```bash
skillshare check --all
# ⚠ stale skill 1개(upstream에서 삭제됨) — 제거하려면 'skillshare update --all --prune' 실행
```

여러 skill이 들어 있는 폴더는 폴더 전체가 저장소에서 사라졌을 때만 stale입니다. 이때 `--prune`은 폴더 전체를 휴지통으로 옮깁니다. 변경한 폴더는 `--force`를 추가하기 전까지 남고, 직접 추가한 skill, Git 저장소 또는 폴더 링크가 들어 있는 폴더는 항상 남습니다.

:::note
tracked 저장소(`_repo`)는 `--prune`의 영향을 받지 않습니다. tracked 저장소가 내부적으로 skill을 제거하면, `sync`는 `PruneOrphanLinks`를 통해 orphan symlink를 자동으로 정리합니다.
:::

## 보안 Audit Gate {#security-audit-gate}

Tracked 업데이트를 게시하기 전에 `update`는 격리된 후보 checkout을 감사합니다. 승인 전에는 기존 checkout과 target 링크가 이전 콘텐츠를 계속 제공합니다:

- **Tracked 저장소(`git pull`)**는 비공개 checkout에서 pull과 감사를 실행하고 활성 threshold(`audit.block_threshold`, 없으면 `audit.profile`의 레벨, 기본값 `CRITICAL`)로 승인한 정확한 commit을 게시합니다. upstream에서 다시 pull하지 않습니다
- **일반 skill(재설치 경로)**은 동일한 threshold 정책을 사용합니다
- 모든 업데이트 유형에서 검토를 위해 risk label/score가 표시됩니다

```
→ risk: LOW (12/100)
```

### 대화형 Mode (TTY) {#interactive-mode}

findings가 활성 threshold 이상에서 감지되면 결정하라는 프롬프트가 표시됩니다. tracked 저장소, 일반 skill, agent에 적용되며, `update --all` 및 `update --group`의 각 skill도 포함됩니다:

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Source repository link detected — may be used for supply-chain redirects (SKILL.md:5)
? Apply anyway?   Yes   No
```

- **Yes** — findings에도 불구하고 업데이트를 수락. findings는 수락된 것으로 기록되므로([수락된 Findings](#accepted-findings) 참고) 해당 skill의 다음 업데이트에서는 같은 findings에 대해 다시 묻지 않음
- **No**(기본값) — 후보를 폐기하고 `Cancelled. Nothing was applied.`를 출력. 설치된 skill 또는 checkout은 그대로 유지됨. 명령은 여전히 0이 아닌 코드로 종료. `update --all`과 `update --group`의 마지막 요약에서는 해당 skill을 차단된 skill로 다시 나열하지 않고 declined로 집계

`--force`는 여전히 묻지 않고 재정의하며, `--skip-audit`은 여전히 스캔을 건너뜁니다.

### 비대화형 Mode (CI/CD)

터미널이 없거나 `--json`을 사용하면 아무것도 묻지 않습니다. 차단 대상 findings가 후보를 거부하고 명령은 0이 아닌 코드로 종료됩니다. 스캔 오류도 기존 checkout과 metadata를 변경하지 않으며 `--force`로 무시할 수 없습니다. 게시는 여러 파일의 원자적 전환이 아닙니다.

```bash
# source를 신뢰하는 경우 audit gate를 우회
skillshare update --all --skip-audit
```

:::caution
`--skip-audit`는 보안 스캔을 완전히 비활성화합니다. source를 신뢰하거나 외부 audit 프로세스가 있는 경우에만 사용하세요. 다만 tracked repository나 저장소 전체 skill이 저장소 밖이나 `.git` 폴더를 가리키는 symlink가 있는 새 commit을 받는 것은 허용하지 않습니다. 그런 update는 오류로 멈추며, `--force`로도 무시할 수 없습니다.
:::

### 수락된 Findings {#accepted-findings}

`--force`로 gate를 재정의하거나(또는 프롬프트에서 `y`로 응답하면), 수락한 findings는 `.metadata.json`의 `audit_accepted` 아래에 기록됩니다. 이후 동일한 skill의 업데이트는 정확히 동일한 findings에서 더 이상 차단되지 않으므로, `update --all`을 실행할 때마다 `--force`를 반복할 필요가 없습니다. 대시보드 **Updates** 탭의 Force Retry도 같은 방식으로 기록하며, 어느 쪽에서 수락한 findings든 양쪽 모두에서 적용됩니다.`skillshare audit --respect-accepted`와 대시보드의 **Audit** 페이지도 이를 적용하며, Audit 페이지에서는 finding을 하나씩 승인하거나 승인을 취소할 수도 있습니다. [audit — 수락된 Findings](/docs/reference/commands/audit#accepted-findings)를 참고하세요.

```
  1 previously accepted finding skipped
```

승인 키는 줄 번호를 무시하고 rule, 파일, 일치한 텍스트와 탐지기별 증거를 포함합니다. `whitespace-padding`은 패딩된 내용이 바뀌면 새 키를 만듭니다. 밀도 finding은 파일의 조건에 맞는 전체 내용을 증거로 사용합니다. 새로운 finding이나 증거가 바뀐 finding은 다시 차단됩니다. 공격 문자열을 예시로 정당하게 인용하는 skill(보안 스캐너, red-team 문서)에 적합하면서도 이후 버전의 새 payload를 계속 탐지합니다.

`--audit-threshold`, `--threshold`, 또는 `-T`로 명령별로 threshold를 재정의할 수 있습니다:

```bash
skillshare update _team-skills --threshold high
skillshare update --all -T h
```

## 파일 변경 요약 (`--diff`)

각 업데이트 후 파일 수준 변경 요약을 보려면 `--diff`를 사용하세요:

```bash
skillshare update team-skills --diff
skillshare update --all --diff
```

**tracked 저장소**의 경우, diff는 `git diff`를 사용하며 줄 수준 통계를 포함합니다:

```
Files changed
  ~ SKILL.md (+12 -3)
  + scripts/deploy.sh (+45 -0)
  - old-helper.sh (+0 -22)
  ~ utils/format.md (+5 -2)
```

**일반 skill**(원격 source에서 설치된 경우)의 경우, diff는 재설치 전후의 파일 해시를 비교합니다:

```
Files changed
  ~ SKILL.md
  + new-helper.sh
```

마커: `+` 추가됨, `-` 삭제됨, `~` 수정됨. 최대 20개 파일까지 표시하며, 추가 파일은 "... and N more file(s)"로 요약됩니다.

## 충돌 처리

tracked 저장소에 커밋되지 않은 변경 사항이 있는 경우:

```bash
# 옵션 1: 먼저 변경 사항을 commit
cd ~/.config/skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update _team-skills

# 옵션 2: 버리고 강제 업데이트
skillshare update _team-skills --force
```

`--merge`는 여기에 적용되지 않습니다. 직접 변경한 내용이 있는 repo는 함께 사용해도 그대로 유지되며, `--all`을 사용할 때도 그 사실을 알려 줍니다. `--force`는 repo의 커밋되지 않은 변경 사항을 모두 버리고, 감사 결과가 있어도 업데이트를 진행합니다. 저장소에 직접 만들고 아직 푸시하지 않은 커밋은 유지하고, `--force` 없는 `update`처럼 upstream을 병합합니다. 양쪽이 같은 줄을 바꿨다면 `update`는 아무것도 바꾸지 않고 파일 이름을 알려 준 뒤, `--all`일 때도 오류로 종료합니다. checkout에서 git으로 직접 병합하세요. 그런 커밋이 없으면 upstream이 기록을 다시 썼더라도 `--force`는 저장소를 upstream에 맞춥니다.

커밋되지 않은 변경 사항이 이미 upstream 파일과 같다면 업데이트를 막지 않습니다. Syncthing 같은 파일 동기화 도구가 repo의 파일만 다른 컴퓨터로 옮기고 `.git`은 옮기지 않을 때 이런 상태가 됩니다. `update`는 fetch한 뒤 checkout 전체를 upstream과 비교합니다. 모든 파일이 일치하고, stage된 변경이 없고, checkout에만 있는 commit도 없으면 새 commit을 감사한 다음 파일을 쓰지 않고 branch만 그 commit으로 옮기고 업데이트됨으로 보고합니다. 그렇지 않으면 업데이트를 거부하고, 직접 변경한 항목을 먼저, 나머지는 `(already matches upstream)` 표시와 함께 보여 줍니다. `--dry-run`은 fetch하지 않으므로 이런 repo도 커밋되지 않은 변경 사항이 있다고 보고합니다. 감사에서 차단되더라도 파일은 다른 도구가 둔 것이므로 checkout에 남습니다.

skillshare가 repo의 git status를 읽을 수 없으면 해당 repo의 업데이트는 `failed to check git status`로 실패합니다. `--force`를 사용하면 이 확인을 건너뜁니다.

tracked 저장소는 clone한 브랜치를 기록합니다. `--branch`로 지정한 브랜치이며, 지정하지 않았다면 remote의 기본 브랜치입니다. 체크아웃이 다른 브랜치나 detached HEAD 상태이면 pull할 때 upstream이 현재 체크아웃한 브랜치에 병합되므로 `update`는 pull하지 않습니다. `checked out feature, tracking main`과 같은 이유를 표시하며 해당 저장소를 건너뛰고 오류로 종료합니다. `--all`이나 `--force`를 사용해도 마찬가지이며, `--dry-run`도 같은 방식으로 보고합니다. 원래 브랜치로 되돌린 뒤 다시 업데이트하세요:

```bash
cd ~/.config/skillshare/skills/_team-skills
git switch main
skillshare update _team-skills
```

`install --track --update`도 같은 방식으로 해당 저장소를 거부하고, 대시보드의 **Updates** 탭도 같은 이유로 건너뛰며, [`check`](./check.md)는 이를 오류로 보고합니다. 대시보드의 추적 저장소 목록은 각 저장소가 기록한 브랜치를 보여 주고, 이런 저장소에는 **다른 브랜치** 표시를 붙입니다. metadata에 브랜치가 기록되지 않은 저장소는 현재 체크아웃한 브랜치를 계속 따라갑니다.

저장소에서 설치한 skill도 같은 방식으로 보호됩니다. 파일이 설치 시 기록된 파일과 더 이상 일치하지 않으면 `update`는 해당 skill을 건너뛰고 `local changes since install`을 보고하며, `skillshare check`는 이를 modified로 나열하고, `skillshare check <name> --diff`는 변경한 내용을 보여줍니다. 변경 사항을 보존하려면 다른 곳에 복사해 둔 뒤 버리세요.

```bash
skillshare update my-skill --force
```

`-g` 또는 `-p`를 명시하면 `update`와 `check`가 제안하는 명령에도 해당 범위가 유지됩니다. 프로젝트에서 전역 변경 사항만 버리려면 `skillshare update my-skill --force -g`를 사용하세요. `-g`를 생략하면 프로젝트의 변경 사항이 삭제됩니다.

편집 내용을 유지하면서 upstream 변경 사항도 가져오려면 대신 `--merge`를 사용하세요. [upstream 변경 사항 병합](#merging-upstream-changes)을 참고하세요.

대시보드의 **Updates** 탭에서는 해당 skill이 **Modified locally**로 표시되고, 변경 사항을 보여 주고 **Merge** 또는 **Force overwrite local edits**를 선택할 수 있는 **View changes** 버튼이 나타납니다. 업데이트하기 전에 **Force overwrite local edits**를 선택하거나, 건너뛴 행의 **Merge** 또는 **Force Retry**를 사용하세요. skill 자체 페이지에서 업데이트하면 변경 사항을 보여 주고, 버리기 옵션 옆에 **Merge**도 제공합니다. `update --dry-run`은 이름을 지정하든 `--all`을 쓰든 이 skill을 건너뛸 대상으로 보고합니다. upstream은 확인하지 않으므로, 다른 skill이 upstream에서 변경되거나 삭제되었는지는 미리보기로 알 수 없습니다. upstream에서도 삭제된 modified skill은 `--prune`을 사용해도 `--force`를 추가하기 전까지 유지됩니다.

폴더 안에 따로 설치한 다른 skill이 있는 skill은 교체하면 그 skill까지 삭제되므로, `update`와 `install --force`가 교체를 거부합니다. 안쪽 skill이 플러그인을 unpack한 것이면 다른 `--into`로 플러그인을 다시 unpack한 뒤 남아 있는 편집된 복사본을 `skillshare move`로 옮기세요. 안쪽 폴더가 tracked repo이면 변경 사항을 push하거나 복사해 둔 뒤 제거하고 skill 밖에 다시 설치하세요. 그 외에는 안쪽 skill을 `skillshare move`로 밖으로 옮기세요.

설치 후 편집한 agent도 같은 방식으로 보호됩니다. 새 버전이 편집 내용을 덮어쓰게 되는 경우 업데이트를 건너뜁니다. `skillshare check agents`는 해당 agent를 `update available upstream`으로 보고하고, `update agents`는 **Modified locally** 아래에 나열합니다. `skillshare update agents <name> --merge`로 병합하거나, 대시보드에서는 건너뛴 행의 **Merge** 또는 **Force Retry**를 사용하거나 agent 자체 페이지에서 업데이트하세요. 로컬 폴더에서 설치한 agent에는 병합의 기준이 될 버전 기록이 없습니다. 편집 내용을 바꾸려면 `skillshare update agents <name> --force`를 실행하거나 대시보드에서 **Force Retry**를 사용하세요. `update agents --force`는 upstream이 바뀌지 않았어도 upstream 버전으로 되돌립니다.

`skillshare update agents <name> --force --dry-run`으로 어떤 변경 사항이 사라질지 미리 확인하세요. Git은 추적 중인 저장소 전체를 초기화하므로 선택 범위 밖의 추적 파일에 커밋하지 않은 변경 사항이 있으면 명령이 중단됩니다. 먼저 해당 변경 사항을 커밋하거나 stash하세요. Git이 무시하는 파일을 포함해 추적되지 않은 파일을 덮어쓰게 되는 경우에도 업데이트가 중단됩니다.

### upstream 변경 사항 병합 {#merging-upstream-changes}

`--merge`는 둘 중 하나를 고르는 대신 내 편집과 upstream의 변경을 합칩니다. skill 또는 agent가 설치된 시점의 commit을 가져와 3-way 병합의 base로 사용하고, `git merge`처럼 파일 단위로 병합합니다.

```text
$ skillshare update my-skill --merge
✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
```

- 나만 변경한 파일은 내 버전이 유지되고, upstream만 변경한 파일은 upstream 버전을 따르며, 양쪽이 모두 변경한 파일은 줄 단위로 병합됩니다.
- 양쪽이 같은 줄을 변경했거나, 한쪽이 다른 쪽이 변경한 파일을 삭제했거나, 같은 바이너리 파일을 변경한 경우에는 아무것도 기록하지 않습니다. skill은 그대로 유지되고, `update`는 충돌한 파일을 나열한 뒤 오류로 종료하며, 직접 해결하거나 `--force`로 내 편집을 버릴 수 있습니다.
- 깔끔하게 병합된 뒤에도 skill은 upstream이 게시한 것과 다르므로 **modified** 상태로 남습니다. 일반 `update`는 계속 건너뛰고, 다음 `update --merge`는 새 버전을 기준으로 병합합니다.
- upstream이 skill에서 아무것도 변경하지 않았다면 파일은 그대로 두고 skill은 최신 상태로 보고됩니다.
- 파일만 병합 대상입니다. skill에 추가한 디렉터리 symlink나 빈 디렉터리는 일반 업데이트와 마찬가지로 유지되지 않습니다.
- 로컬 변경이 없는 skill은 평소처럼 업데이트됩니다. `--merge`는 tracked 저장소(`_repo`)에는 적용되지 않습니다. 그곳에서는 변경 사항을 commit하고 `git pull`이 병합하도록 하세요.

`update --all --merge`와 `update --group <name> --merge`는 modified 상태인 모든 skill을 병합하고 나머지는 업데이트합니다. 충돌한 skill은 **Not merged** 아래에 나열됩니다. `--merge`는 base를 다시 만들기 위해 설치 시점의 commit이 필요합니다. 기록된 파일을 그 commit에서 재현할 수 없는 skill은 `cannot rebuild the installed version to merge against` 오류로 실패합니다. [따라간 source 링크](../targets/configuration.md#follow_source_links) 뒤의 skill은 여러분 자신의 checkout이므로 그곳에서 git으로 병합하세요.

## 업데이트 후

모든 target에 변경 사항을 배포하려면 `skillshare sync`를 실행하세요:

```bash
skillshare update --all --diff   # 파일 수준 변경 요약과 함께 업데이트
skillshare sync
```

## Project Mode

프로젝트에서 skill과 tracked 저장소 업데이트:

```bash
skillshare update pdf -p              # 단일 skill 업데이트(재설치)
skillshare update a b c -p            # 여러 skill 업데이트
skillshare update --group frontend -p # 그룹의 전체 업데이트
skillshare update team-skills -p      # tracked 저장소 업데이트(git pull)
skillshare update --all -p            # 전체 업데이트
skillshare update --all -p --dry-run  # 미리보기
skillshare update --all -p --diff     # 파일 변경 요약과 함께 업데이트
skillshare update --all -p --skip-audit  # 보안 audit gate 건너뛰기
```

### 동작 방식

| Type | Method | 감지 방법 |
|------|--------|-------------|
| **Tracked repo**(`_repo`) | `git pull` | `_`로 시작하고 `.git/` 디렉터리가 있는 폴더 |
| **Remote skill**(metadata 포함) | upstream이 바뀌었을 때 source에서 재설치 | `.metadata.json`에 등록됨 |
| **로컬 경로 설치** | 기록된 경로에서 다시 복사 | `.metadata.json`에 `type: local`로 등록됨 |
| **Local skill** | 건너뜀 | `.metadata.json`에 등록되지 않음 |

`_` 접두사는 경로의 마지막 구간에서도 선택 사항입니다 — `skillshare update team-skills -p`는 `_team-skills`를 자동으로 감지하고, `skillshare update devops/team-skills -p`는 `--into devops`로 설치한 `devops/_team-skills`를 찾습니다.

### Lockfile

`update -p`는 고정된 커밋을 앞으로 이동시키는 방법입니다. 새 커밋으로 이동한 각 skill 또는 tracked repo는 `.skillshare/skills.lock.json`의 항목이 다시 쓰이며, 변경되지 않은 skill은 고정을 그대로 유지합니다. 팀원이 다음 `skillshare install -p`에서 동일한 커밋을 받을 수 있도록 lockfile을 커밋하세요. [Lockfile](/docs/understand/project-skills#lockfile)을 참고하세요.

`update agents --all -p`는 `.skillshare/agents.lock.json`의 agent에 대해 같은 일을 합니다. [project agent를 팀과 공유하기](/docs/understand/agents#share-project-agents)를 참고하세요.

### 충돌 처리

커밋되지 않은 변경 사항이 있는 tracked 저장소는 기본적으로 차단됩니다. 단, 글로벌 모드와 마찬가지로 모든 파일이 이미 upstream과 일치하면 업데이트됩니다:

```bash
# 옵션 1: 먼저 변경 사항 commit
cd .skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update team-skills -p

# 옵션 2: 버리고 강제 업데이트
skillshare update team-skills -p --force
```

skillshare가 repo의 git status를 읽을 수 없으면 해당 repo의 업데이트는 `failed to check git status`로 실패합니다. `--force`를 사용하면 이 확인을 건너뜁니다.

기록된 브랜치가 아닌 다른 브랜치를 체크아웃한 tracked 저장소는 [전역 모드](#충돌-처리)와 마찬가지로 건너뜁니다.

### 일반적인 워크플로

```bash
skillshare update --all -p
skillshare sync
git add .skillshare/ && git commit -m "Update remote skills"
```

## 참고

- [install](/docs/reference/commands/install) — skill 설치
- [upgrade](/docs/reference/commands/upgrade) — CLI 및 built-in skill 업그레이드
- [sync](/docs/reference/commands/sync) — target으로 sync
- [Project Skills](/docs/understand/project-skills) — Project mode 개념
