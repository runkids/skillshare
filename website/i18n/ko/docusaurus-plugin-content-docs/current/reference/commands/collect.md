---
sidebar_position: 1
---

# collect

target에서 로컬 skill이나 agent를 source로 다시 수집합니다.

```bash
skillshare collect claude           # From specific target
skillshare collect --all            # From all targets
skillshare collect claude --dry-run # Preview
skillshare collect agents claude    # Collect agents instead of skills
```

## 언제 사용하나요

target 디렉터리에서 직접 리소스를 생성하거나 수정했고, 이를 source of truth로 다시 가져오고 싶을 때 `collect`를 사용합니다.

1. 공유를 위해 source에 추가
2. 다른 AI CLI로 동기화
3. git으로 백업

예시:

- Skill: `~/.claude/skills/my-skill/`
- Agent: `~/.claude/agents/tutor.md`

스킬 폴더에는 `SKILL.md`가 있어야 합니다. 타깃의 다른 폴더(임시 작업 디렉터리 등)는 collect되지 않습니다. 다른 도구가 설치한 것처럼 skillshare가 만들지 않은, source 밖 스킬로 향하는 링크는 해당 도구에 그대로 남으며 마찬가지로 collect되지 않습니다. `diff`와 대시보드는 이를 **From another tool**로 표시합니다. 타깃을 copy mode에서 merge mode로 전환한 뒤에는 다음 `sync` 전이거나 원본 스킬이 source에 더 이상 없더라도 skillshare가 만든 편집되지 않은 복사본은 collect되지 않습니다. `target_naming: prefixed` 때문에 `name:`이 다시 쓰인 복사본은 편집된 것으로 간주됩니다. 먼저 `sync`하면 편집과 함께 제거되지만, 동명의 source 스킬이 있거나 source 링크가 끊기면 남습니다. 폴더 이름이 source 루트의 `.skillignore` 또는 `.skillignore.local`에서 [비활성화](/docs/reference/commands/enable)된 스킬은 `--force`를 사용해도 collect되지 않습니다. [Target Naming](/docs/understand/sync-modes#target-naming)이 `standard` 또는 `prefixed`이면 `frontend/foo`처럼 경로로 비활성화된 중첩 스킬은 타깃의 폴더 이름으로 인식되지 않으므로, 로컬 `foo`는 별개의 스킬로 여전히 collect됩니다. agent source의 `.agentignore` 또는 `.agentignore.local`에서 비활성화된 agent도 마찬가지로 collect되지 않습니다.

Collect는 스킬을 찾을 때까지 하위 폴더를 재귀적으로 검색합니다. `mlops/axolotl`은 소스에 `mlops__axolotl`이라는 이름으로 복사됩니다. 한 대상에서 두 경로의 이름이 같아지면 해당 대상의 스캔이 실패합니다. 폴더 하나의 이름을 바꾸고 다시 시도하세요.

## 동작 방식

```mermaid
flowchart TD
    CMD["skillshare collect claude"]
    FIND["1. Find local items in target"]
    CONFIRM["2. Confirm collection"]
    COPY["3. Copy to source"]
    CMD --> FIND --> CONFIRM --> COPY
```

:::tip
`.git/` 디렉터리는 수집 과정에서 자동으로 제외됩니다. skill 저장소를 target 디렉터리에 직접 git clone한 경우, skill 내용만 복사되고 저장소 메타데이터는 그대로 남습니다.
:::

## 옵션

| Flag | Description |
|------|-------------|
| `--all, -a` | 모든 target에서 수집 |
| `--force, -f` | source의 기존 항목을 덮어쓰고 확인 절차 건너뛰기 |
| `--dry-run, -n` | 변경 없이 미리보기 |
| `--json` | JSON 출력 및 확인 절차 건너뛰기; source의 기존 항목을 덮어쓰려면 여전히 `--force` 필요 |

## JSON 출력

```bash
skillshare collect claude --json
```

```json
{
  "pulled": ["new-skill", "another-skill"],
  "skipped": [],
  "failed": {},
  "dry_run": false,
  "duration": "0.123s"
}
```

읽을 수 없는 target(예: skill 폴더 자리에 파일이 있는 경우)은 `scan_errors`에 target 이름별로 표시됩니다. 모든 target을 읽었다면 이 필드는 출력되지 않습니다. 나머지 target은 계속 수집됩니다.

변경 없이 미리보려면 `--dry-run`과 함께 사용하세요.

```bash
skillshare collect claude --json --dry-run
skillshare collect -p --json
skillshare collect -p agents --json
```

## 출력 예시

```bash
$ skillshare collect claude
Local skills in targets
  another-skill  claude · ~/.claude/skills/another-skill
  new-skill      claude · ~/.claude/skills/new-skill
? Collect these skills to source? [y/N] y

✓ another-skill  copied to source
✓ new-skill      copied to source

✓ Collected 2 skills · 0.1s

Next
  skillshare sync    link them into every target
  skillshare commit  save them in git
```

## 실패한 경우

target을 읽지 못했거나 항목 복사에 실패하면 `collect`는 `--json` 사용 여부와 관계없이 종료 상태 1로 끝납니다. 건너뛴 항목은 실패로 치지 않습니다.

복사에 실패해도 source는 그대로 유지됩니다. 새 항목은 아무것도 추가되지 않으며, `--force`를 사용해도 기존 항목이 남습니다. 원인을 해결한 뒤 `collect`를 다시 실행하세요.

## 충돌 처리 {#handling-conflicts}

항목이 source에 이미 존재하는 경우, 수집은 기본적으로 이를 건너뜁니다.

```bash
$ skillshare collect claude
Local skills in targets
  my-skill  claude · ~/.claude/skills/my-skill
? Collect these skills to source? [y/N] y

! my-skill  already exists in source · use --force to overwrite

! Collected 0 skills, 1 skipped · 0.0s

# To overwrite:
$ skillshare collect claude --force

$ skillshare collect agents claude
Local agents in targets
  tutor.md  claude · ~/.claude/agents/tutor.md
? Collect these agents to source? [y/N] y

! tutor.md  already exists in source · use --force to overwrite

! Collected 0 agents, 1 skipped · 0.0s
```

source 폴더가 그룹(자체 `SKILL.md` 없이 skill을 모아 둔 폴더)이거나, target 쪽 사본에는 없는 skill이 안에 들어 있는 skill이면, 폴더를 교체할 때 안에 있는 skill이 삭제될 수 있으므로 `collect`는 `--force`를 사용해도 해당 항목을 건너뜁니다. 그래도 수집하려면 target에서 폴더 이름을 바꾸고 `SKILL.md`의 `name:`도 같은 이름으로 맞추세요.

여러 target에 같은 이름의 항목이 있으면 `collect --all`은 target 이름순으로 첫 번째 target의 항목을 수집하고 나머지는 건너뜁니다. `--force`를 사용해도 마찬가지입니다.

다른 target의 항목을 사용하려면 `skillshare collect cursor`(agent는 `skillshare collect agents cursor`)처럼 해당 target을 지정해 수집하세요. source에 같은 이름이 이미 있으면 `--force`를 추가하세요.

## 워크플로우

target에서 skill을 생성한 후의 일반적인 워크플로우입니다.

```bash
# 1. Create skill in Claude
# (edit ~/.claude/skills/my-new-skill/SKILL.md)

# 2. Collect to source
skillshare collect claude

# 3. Sync to all other targets
skillshare sync

# 4. Commit to git (optional)
skillshare push -m "Add my-new-skill"
```

agent의 경우, agent 전용 collect/sync 쌍을 사용하세요.

```bash
skillshare collect agents claude
skillshare sync agents
```

## 참고 항목

- [sync](/docs/reference/commands/sync) — source에서 target으로 동기화
- [diff](/docs/reference/commands/diff) — 로컬 전용 skill 확인
- [push](/docs/reference/commands/push) — git remote로 push
