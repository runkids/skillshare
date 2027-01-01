---
sidebar_position: 3
---

# check

변경 사항을 적용하지 않고, 추적 중인 저장소와 설치된 skill에 사용 가능한 업데이트가 있는지 확인합니다.

```bash
skillshare check                      # Check all repos and skills
skillshare check my-skill             # Check a single skill
skillshare check ./my-skill           # Check only the one at the top of the source
skillshare check a b c                # Check multiple skills
skillshare check --group frontend     # Check all skills in frontend/
skillshare check x -G backend         # Mix names and groups
skillshare check --json               # Machine-readable output
skillshare check my-skill --diff      # Show what you changed in a skill since install
```

## 언제 사용하나요

### 업데이트 전에

`update`를 실행하기 전에 무엇이 변경될지 미리 확인합니다.

```bash
skillshare check         # See what has updates
skillshare update --all  # Apply updates
skillshare sync          # Distribute changes
```

### CI/CD 파이프라인

CI에서 오래된 skill을 확인합니다.

```bash
result=$(skillshare check --json)
# Parse JSON to detect outdated skills
```

## 종료 상태

검사한 항목 중 하나라도 상태가 `error`이면(예: 원격 저장소에 연결할 수 없거나 로컬 소스가 없음) `check`는 코드 `1`로 종료합니다. 사용 가능한 업데이트, 오래된 항목, 로컬 수정만으로는 실패하지 않습니다. `--json`을 사용해도 stdout에 전체 결과가 출력됩니다. 각 항목의 `status`와 `message`를 확인하세요. 지정한 이름이나 group에 확인할 대상이 하나도 없으면 `check`는 코드 `1`로 종료하며, `--json`에서는 결과 대신 `{"error": "..."}`를 출력합니다. `--json`을 사용할 때 일부 이름만 건너뛰면 해당 이름은 결과의 `warnings` 배열에 포함됩니다. `--json`을 사용할 때의 다른 실패(잘못된 플래그 조합이나 설정 파일 없음 등)도 같은 `error` 객체로 보고됩니다. project 모드에서 skill을 검사할 때 `.skillshare/skills.lock.json`을 읽을 수 없으면 아무것도 확인하지 않고 코드 `1`로 종료합니다.

`--exit-code`를 지정하면 모든 항목을 확인할 수 있었더라도 최신이 아닌 항목이 있을 때 종료 코드 `1`로 종료합니다. 사용 가능한 업데이트, stale이거나 로컬에서 수정된 skill, 뒤처졌거나 커밋되지 않은 변경이 있거나 없어진 추적 저장소가 해당합니다. 제외되는 것은 상태가 `local`(비교 대상 없음)인 항목뿐입니다. 로컬 경로에서 설치한 skill의 소스가 변경되면 사용 가능한 업데이트로 셉니다. `check agents`와 `check --all`에도 동일하게 적용되며, 설치 이후 파일이 변경된 agent도 해당합니다. `--json`과 함께 사용할 수 있으며 `--diff`와는 함께 사용할 수 없습니다.

## 동작 내용

`check`는 source 디렉터리를 검사하여 다음 항목의 업데이트 상태를 보고합니다.

1. **추적 중인 저장소** — origin에서 fetch하고, 몇 커밋 뒤처져 있는지 표시. 기록된 브랜치가 아닌 다른 브랜치를 체크아웃한 저장소는 [`update`](./update.md#충돌-처리)가 건너뛰기 때문에 `checked out feature, tracking main` 같은 메시지와 함께 `"status": "error"`로 보고됩니다. [링크한 체크아웃](./link.md)은 기록된 브랜치가 아닌 다른 브랜치에 있거나, 커밋하지 않은 변경 사항이 없고 origin에 같은 이름의 브랜치가 없으면 대신 `"status": "local"`로 보고됩니다. 이때 `not checked: checked out feature, tracking main` 같은 메시지로 이유를 알려 주며, 실패로 처리되지 않습니다
2. **메타데이터가 있는 설치된 skill** — 설치된 버전을 remote HEAD와 비교. 서로 달라도 저장소 하위 폴더에서 설치한 skill은 그 폴더가 바뀌지 않았다면 up to date입니다
3. **오래된(stale) skill** — 업스트림 저장소에서 하위 디렉터리 또는 그 안의 `SKILL.md`가 삭제된 skill 감지
4. **로컬에서 수정된 skill** — 저장소에서 설치한 skill의 파일을 설치 시 기록된 파일과 비교하고, 파일을 편집·추가·삭제했다면 `"status": "modified"`로 보고
5. **로컬 경로 설치** — 설치한 경로의 파일을 설치 시 기록된 파일과 비교([로컬 경로 설치](#local-path-installs) 참고)
6. **로컬 skill** — 설치 메타데이터가 없는 skill을 "local source"로 표시(비교할 대상 없음)
7. **skill 수준 `targets` 검증** — SKILL.md의 `targets` frontmatter 필드에 있는 알 수 없는 target 이름에 대해 경고
8. **upstream에 새로 추가된 skill** — 마지막으로 설치하거나 업데이트한 뒤 소스 저장소에 추가된 skill을 나열합니다([upstream에 새로 추가된 Skill](#new-skills-upstream) 참고)
9. **HTTPS 아카이브 skill** — 기록된 URL마다 한 번만 다운로드하여 각 skill을 설치할 때의 파일을 해당 멤버의 현재 파일과 비교합니다. 아카이브를 다시 패킹하거나 다른 멤버가 바뀐 것은 보고하지 않으며, 아카이브에 없는 멤버는 오류입니다. `check <name> --diff`는 줄 단위 차이 없이 변경된 파일을 나열합니다. 쿼리가 있는 URL로 설치한 skill은 기록된 URL이 없으므로 확인하지 않습니다
10. **CLI에 포함된 skill** — 명령은 [`update`](./update.md#cli-skills)만 실행하므로 확인하지 않습니다. 행에 어떤 명령인지 표시됩니다

`update`와 달리 `check`는 어떤 파일도 수정하지 않습니다.

## 로컬 경로 설치 {#local-path-installs}

로컬 경로에서 개별적으로 설치한 스킬(`-s`로 선택한 스킬 포함)의 사본이 기록된 해시와 다르면 `check`가 **modified**로 표시합니다. `check <name> --diff`로 변경된 파일을 확인하세요. 기록된 커밋이 없어 `--merge`로도 업데이트를 건너뜁니다. 수정 내용을 다른 곳에 저장한 뒤 `update <name> --force`로 교체하세요.

디스크의 디렉터리에서 설치한 skill(`skillshare install /path/to/skill`)은 해당 경로와 복사한 모든 파일의 해시를 기록합니다. `check`는 그 경로의 파일을 다시 해시하여 다음과 같이 보고합니다.

- **up to date** — 파일이 설치 시점과 일치함
- **update available** — 원본 경로에서 파일이 변경, 추가 또는 삭제됨
- **error** — 원본 경로가 더 이상 존재하지 않음(`local source not found: <path>`)

앱 번들 안의 skill처럼 다른 애플리케이션이 배포하고 업데이트하는 skill에 유용합니다.

```bash
skillshare install /Applications/Surge.app/Contents/Resources/Skills/surge

# 앱 업데이트 후:
skillshare check surge     # → Update available
skillshare update surge    # 경로에서 다시 복사하고 보안 감사를 실행
skillshare sync
```

파일 해시가 기록되기 전에 설치된 skill은 update하거나 다시 설치할 때까지 "local source" 상태로 남습니다. Project mode에서는 상대 경로(`./vendor/my-skill` 등)를 project root 기준으로 해석합니다.

대시보드나 `install -s`로 하위 skill이 있는 디렉터리의 루트를 선택하면 그 루트의 `SKILL.md`만 복사합니다. 이 경우 `check`는 `SKILL.md`만 비교하고, `update`도 `SKILL.md`만 다시 복사합니다.

로컬 폴더에서 고른 skill과 agent(`skillshare install ./pack -s pdf -a tutor` 또는 대시보드에서 선택)는 그 폴더 안의 원본 파일과 비교합니다. 고른 skill 안에 있는 다른 skill은 포함되지 않습니다. `check`는 무시하고 `update`도 복사하지 않습니다.

## upstream에 새로 추가된 Skill {#new-skills-upstream}

skill이 지금 소스 저장소에 있고, 설치되어 있지 않으며, 마지막으로 그 소스에서 설치하거나 업데이트했을 때 저장소에 없었다면 새로운 skill로 봅니다. `check`는 이런 skill을 **New upstream** 섹션에 나열하고 마지막 줄에도 셉니다. `skillshare update --all --discover`가 이를 설치합니다([새 Skill 설치](/docs/reference/commands/update#discover) 참고).

skill을 설치하거나 업데이트할 때마다 그 시점에 저장소에 있던 skill이 기록됩니다. `check`는 저장소의 현재 목록을 이 기록과 비교하므로 다음과 같습니다.

- skill이 여러 개인 저장소에서 설치할 때 고르지 않은 skill은 새로운 것이 아닙니다. 저장소에 이미 있었기 때문입니다.
- 이 기록이 생기기 전에 설치한 소스는 다음에 설치하거나 업데이트할 때까지 아무것도 보고하지 않습니다.
- `--discover` 없이 업데이트하면 기록이 앞으로 이동하므로 그 skill들은 다시 나열되지 않습니다.
- Tracked 저장소(`_repo`)와 agent는 해당하지 않습니다. tracked 저장소는 안의 모든 skill을 체크아웃합니다.
- symlink로만 닿을 수 있는 skill은 `check`와 `--discover` 모두 보고하지 않습니다.

`check`는 업데이트 확인을 위해 이미 가져온 저장소 목록으로 찾으므로 추가 요청이 없고, 아무것도 설치하지 않습니다. 새 skill은 `--exit-code`에 포함되지 않습니다.

## 출력 예시

```
$ skillshare check
! _shared-rules   3 commits behind
! _design-system  uncommitted changes · 2 commits behind
! commit          update available · github.com/anthropics/skills
! old-helper      stale — no longer in the upstream repository

New upstream
  pptx  anthropics/skills · skills/pptx
  xlsx  anthropics/skills · skills/xlsx

! Updates available for 1 repo, 1 skill, 2 up to date, 1 local skipped, 1 stale, 1 repo with uncommitted changes, 2 new upstream · 3.4s

Next
  skillshare update --all            pull the updates
  skillshare update --all --prune    remove stale skills
  skillshare update --all --discover also install the 2 new skills
```

## 특정 skill 확인

전체를 스캔하는 대신 이름으로 하나 이상의 skill을 확인할 수 있습니다.

```bash
skillshare check my-skill                # Single skill
skillshare check skill-a skill-b         # Multiple skills
```

`follow_source_links: true`이면 연결된 Git 체크아웃도 링크 이름으로 확인할 수 있습니다. 예: `skillshare check _dev-skills`.

group 디렉터리 안의 업데이트 가능한 모든 skill을 확인하려면 `--group` / `-G`를 사용하세요.

```bash
skillshare check --group frontend        # All skills under frontend/
skillshare check -G frontend -G backend  # Multiple groups
skillshare check my-skill -G frontend    # Mix names and groups
```

위치 인자로 지정한 이름이 (저장소나 skill 자체가 아닌) group 디렉터리와 일치하면 자동으로 확장됩니다.

```bash
skillshare check frontend               # Auto-detected as group
```

메타데이터가 없는(로컬 전용) skill은 group을 확장할 때 건너뜁니다.

## 옵션

| Flag | Description |
|------|-------------|
| `--all` | skill과 함께 agent도 확인. 이름이나 `--group`과 함께 사용할 수 없음 |
| `--group`, `-G` `<name>` | group 안의 업데이트 가능한 모든 skill 확인(반복 가능) |
| `--project`, `-p` | project 수준 skill 확인(`.skillshare/`) |
| `--global`, `-g` | global skill 확인(`~/.config/skillshare`) |
| `--json` | JSON으로 출력(스크립팅/CI용) |
| `--diff` | 지정한 skill에 대해 설치 이후 변경된 각 파일을 설치된 버전과의 줄 단위 diff로 보여줍니다. 이름 또는 `--group`이 필요하며 `--json`과 함께 사용할 수 없습니다 |
| `--exit-code` | 최신이 아닌 항목이 하나라도 있으면 종료 코드 `1`로 종료합니다(CI용). `--diff`와 함께 사용할 수 없습니다 |
| `--help`, `-h` | 도움말 표시 |

:::tip Auto-detection
`--project`와 `--global` 중 어느 것도 지정하지 않으면 skillshare가 자동으로 감지합니다: 현재 디렉터리에 `.skillshare/config.yaml`이 존재하면 project mode를, 그렇지 않으면 global mode를 기본값으로 사용합니다.
:::

## JSON 출력

```bash
skillshare check --json
```

```json
{
  "tracked_repos": [
    {"name": "_team-skills", "status": "up_to_date", "behind": 0, "branch": "main"},
    {"name": "_shared-rules", "status": "behind", "behind": 3, "branch": "develop"}
  ],
  "skills": [
    {"name": "pdf", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "up_to_date", "installed_at": "2024-06-01T10:00:00Z"},
    {"name": "commit", "source": "anthropics/skills", "version": "x9y8z7w",
     "status": "update_available", "installed_at": "2024-05-15T08:30:00Z"},
    {"name": "old-helper", "source": "anthropics/skills", "version": "d4e5f6g",
     "status": "stale", "installed_at": "2024-03-10T09:00:00Z"},
    {"name": "my-review", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "modified", "installed_at": "2024-06-01T10:00:00Z",
     "message": "local changes since install"},
    {"name": "local-skill", "source": "", "version": "",
     "status": "local", "installed_at": "2024-04-20T12:00:00Z"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

`new_skills`는 [upstream에 새로 추가된 skill](#new-skills-upstream)을 나열하며, 없으면 `[]`입니다. 각 항목에는 skill의 `name`, 저장소의 clone URL(`source`), 저장소 안의 폴더(`path`, 저장소 루트이면 `.`)가 있고, 소스가 기본 branch가 아니면 `branch`가 추가됩니다.

`"status": "error"`인 skill에는 원인을 알 수 있을 때 `message` 필드가 포함됩니다. 예: `"message": "local source not found: /path/to/skill"`.

## 상태 표시자

| Icon | Meaning |
|------|---------|
| `✓` | 최신 상태 |
| `⬇` | 업데이트 사용 가능(추적 저장소: 뒤처진 커밋 수; skill: 새 버전) |
| `⚠` | Stale — 업스트림에서 하위 디렉터리 또는 그 안의 `SKILL.md`가 삭제되거나 이름이 변경됨 |
| `!` | 커밋되지 않은 변경 사항 있음(tracked repo) 또는 설치 이후 로컬 변경 사항 있음(skill) |
| `•` | 로컬 source(비교할 설치 메타데이터 없음) |

:::info Stale skills
skill의 하위 디렉터리가 업스트림에서 이름이 바뀌거나 삭제된 경우, 또는 skill이 더 작은 skill로 나뉘어 하위 디렉터리에 `SKILL.md`가 더 이상 없는 경우, `check`는 이를 **stale**로 보고합니다. stale skill을 정리하려면 `update --prune`을 사용하세요.
:::

:::info Git에서 설치한 뒤 로컬에서 수정한 스킬
설치한 뒤 편집한 skill은 upstream에 더 새로운 버전이 있어도 **modified**로 보고되며, 이때 `message`는 `update available upstream`으로 끝나고 `--json`에서는 `"upstream_changed": true`가 설정됩니다. `update`는 `skillshare update <name> --merge`(변경 사항을 유지한 채 upstream 변경 사항을 병합) 또는 `skillshare update <name> --force`(변경 사항을 버리고 다시 설치)를 실행하기 전까지 이 skill을 건드리지 않습니다. OS 메타데이터 파일(`.DS_Store`, `Thumbs.db`, `desktop.ini`)은 로컬 변경으로 보지 않습니다.

먼저 변경 사항을 보려면 `skillshare check <name> --diff`를 실행하세요. skill이 설치된 commit을 가져오므로 upstream이 앞서 나가 있어도 diff에는 직접 수정한 내용만 표시됩니다:

```
! my-skill  2 files changed since install
            modified SKILL.md
                # My Skill
              - Run the tests.
              + Run the tests with -race.
            added NOTES.md
              + my notes
```
:::

:::tip Monorepo awareness
하위 디렉터리에서 설치된 skill의 경우, `check`는 해당 특정 디렉터리가 변경되었을 때만 "update available"로 보고합니다 — 저장소의 관련 없는 부분에 새 커밋이 있는 경우는 해당하지 않습니다. `.agents/skills/<name>`처럼 폴더를 가리키는 링크로 설치한 skill은 링크가 가리키는 폴더가 기준입니다.
:::

## Project Mode

```bash
skillshare check -p                    # Check all project skills
skillshare check -p my-skill           # Check specific project skill
skillshare check -p --group frontend   # Check project group
skillshare check -p --json             # JSON output for project
```

## Agent 지원

`skillshare check agents`는 확인 범위를 agent로 한정하여, agent source 디렉터리의 `.md` 파일에 대한 drift와 업데이트 상태를 보고합니다.

```bash
skillshare check agents              # Check all agents
skillshare check agents reviewer -G team  # Check one agent plus all agents in team/
skillshare check agents --json       # JSON output for agents
skillshare check agents -p           # Check project agents
skillshare check --all               # Check skills and agents together
```

이름과 `--group`으로 agent를 선택하는 방식은 [`update agents`](/docs/reference/commands/update)와 같습니다. 둘 중 하나라도 일치하는 agent는 한 번씩 확인되며, 어떤 agent와도 일치하지 않는 이름이나 그룹이 하나라도 있으면 확인을 시작하기 전에 종료 코드 `1`로 종료됩니다.

각 agent는 설치한 branch 또는 로컬 폴더와 비교됩니다. 그 branch가 앞으로 나아갔어도 agent 파일이 바뀌지 않았다면 up to date로 유지됩니다. 설치 후 편집한 agent는 drifted로 보고됩니다. upstream에도 더 새로운 버전이 있으면 `message`가 `update available upstream`으로 끝나고, `--json`에는 `"upstreamChanged": true`가 설정되며, `skillshare update agents <name> --merge`로 병합할 수 있습니다. 이전 `update agents`로 기록된 source를 잃은 agent는 `error`를 보고하고 다시 설치하라고 안내합니다. [문제 해결](/docs/troubleshooting/common-errors#agent-source-lost)을 참고하세요.

`agents` 인자나 `--all` 없이 실행하면 `check`는 skill에 대해서만 동작합니다(기본 동작). 배경 지식은 [Agents](/docs/understand/agents)를 참고하세요.

`--all`을 지정하면 skill과 agent를 한 번에 확인합니다. 텍스트 출력은 Skills와 Agents 섹션으로 나뉘고, `--json`은 `tracked_repos`와 `skills` 옆에 `agents` 배열을 추가하며, `--exit-code`는 둘 다 셉니다. `--all`은 이름이나 `--group`과 함께 사용할 수 없습니다.

## 참고 항목

- [update](/docs/reference/commands/update) — 업데이트 적용
- [list](/docs/reference/commands/list) — 설치된 skill 확인
- [status](/docs/reference/commands/status) — 동기화 상태 표시
- [Agents](/docs/understand/agents) — agent 개념
