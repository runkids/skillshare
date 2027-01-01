---
sidebar_position: 3
---

# uninstall

source 디렉터리에서 하나 이상의 skill 또는 tracked repository를 제거합니다. skill은 trash로 이동되어 자동 정리 전까지 7일간 보관됩니다.

이 컴퓨터에 폴더가 없는 skill이나 tracked repo는 메타데이터만 제거됩니다. [폴더가 없는 skill](#skills-without-a-folder)과 아래 Tracked Repositories를 참고하세요.

```bash
skillshare uninstall my-skill              # Remove a single skill
skillshare uninstall ./my-skill            # Remove only the one at the top of the source
skillshare uninstall a b c --force         # Remove multiple skills at once
skillshare uninstall --all                 # Remove all enabled skills
skillshare uninstall --group frontend      # Remove all skills in a group
skillshare uninstall team-repo             # Remove tracked repository (_ prefix optional)
```

`./name`을 쓰면 소스 최상위의 `name` 폴더가 tracked 저장소 `_name`보다 우선합니다.

## 언제 사용하나요

- 더 이상 필요 없는 skill을 제거할 때(7일간 trash로 이동)
- 더 이상 사용하지 않는 tracked repository를 정리할 때
- skill 그룹 전체를 한 번에 일괄 제거할 때
- `--all`로 **모든** 활성화된 skill을 한 번에 제거할 때

```text
$ skillshare uninstall css-review
  frontend/css-review  ~/.config/skillshare/skills/frontend/css-review · 1 file
✓ Uninstall frontend/css-review → trash, kept 7 days

Next
  skillshare sync --global                      remove it from claude, cursor
  skillshare trash restore frontend/css-review  undo
```

## 동작 방식

```mermaid
flowchart TD
    TITLE["skillshare uninstall"]
    S1["1. Resolve targets"]
    S2["2. Pre-flight checks"]
    S3["3. Confirm and move to trash"]
    TITLE --> S1 --> S2 --> S3
```

이 작업으로 비게 된 source 안의 폴더도 제거됩니다. source 폴더 자체는 항상 유지됩니다.

[CLI의 설치 명령](./install.md#cli-skills)을 쓰는 마지막 skill을 제거하면 이 컴퓨터에서 그 명령에 대한 승인도 취소됩니다. skill을 복원하면 `update`가 명령을 다시 실행하기 전에 묻습니다.

## 옵션

| Flag | Description |
|------|-------------|
| `--all` | source에서 **모든** 활성화된 skill 제거(확인 필요) |
| `--group, -G <name>` | 그룹 내 모든 skill 제거(접두사 매칭, 반복 가능) |
| `--force, -f` | 확인을 건너뛰고 커밋되지 않은 변경 사항을 무시 |
| `--dry-run, -n` | 변경 없이 미리보기 |
| `--project, -p` | 현재 디렉터리의 project 레벨 config 사용 |
| `--global, -g` | global config 사용(`~/.config/skillshare`) |
| `--json` | JSON을 출력하고 확인을 건너뜀; dirty한 tracked repository는 여전히 `--force`가 필요함 |
| `--help, -h` | 도움말 표시 |

## JSON Output

```bash
skillshare uninstall my-skill another-skill --json
```

```json
{
  "removed": ["my-skill", "another-skill"],
  "failed": [],
  "skipped": 0,
  "dry_run": false,
  "duration": "0.089s"
}
```

선택적 `record_only` 배열은 checkout, skill 폴더, agent 파일 없이 기록만 제거된 이름으로, `removed`의 부분집합입니다. 이 이름에는 trash 항목이나 trash 복원이 없으며 나머지 성공한 제거 항목은 trash로 이동합니다. `dry_run: true`이면 두 배열은 예정된 작업이며 아직 제거되지 않았습니다. 해당 항목이 없으면 `record_only`는 생략됩니다. CLI uninstall 로그에도 선택적 `record_only` 부분집합이 기록되며 JSON 미리보기 로그에는 `dry_run: true`가 추가됩니다.

`--dry-run`과 조합하여 미리보기할 수 있습니다.

```bash
skillshare uninstall --all --json --dry-run
```

확인할 수 없는 입력과 그 이유도 `failed`에 포함됩니다. dry run이나 입력을 하나도 확인할 수 없는 경우도 같습니다.

모든 skill의 제거가 실패하면 명령은 0이 아닌 코드로 종료되고 `error` 필드에 각 skill 이름과 이유가 담깁니다. 일부만 실패하면 `failed`에 이름과 이유가 기록되고 명령은 0으로 종료됩니다. `uninstall agents --json`은 agent가 하나라도 실패하면 0이 아닌 코드로 종료되고, 실패한 이름을 `failed`에, 각각의 이유를 `error`에 담습니다. JSON 출력은 project mode(`-p`)에서도 사용할 수 있습니다.

## 여러 Skill 제거

한 번의 명령으로 여러 skill을 제거합니다.

```bash
skillshare uninstall alpha beta gamma --force
```

일부 skill을 찾을 수 없는 경우, 명령은 경고와 함께 **해당 skill을 건너뛰고** 나머지 제거를 계속합니다. 지정된 skill이 **모두** 유효하지 않은 경우에만 실패합니다.

### Glob 패턴

skill 이름은 일괄 제거를 위한 glob 패턴(`*`, `?`, `[...]`)을 지원합니다.

```bash
skillshare uninstall "core-*"              # Remove all skills matching core-*
skillshare uninstall "test-?" --force      # Single-character wildcard
skillshare uninstall "core-*" "util-*"     # Multiple patterns
```

Glob 매칭은 대소문자를 구분하지 않습니다: `"Core-*"`는 `core-auth`, `CORE-DB` 등과 매칭됩니다.

정확히 일치하는 이름이 패턴보다 우선합니다. `b[2]`와 `b2`라는 skill이 있으면 `uninstall "b[2]"`는 `b[2]`만 제거합니다.

:::note 최상위 레벨 매칭만 지원
Glob 패턴은 source 폴더 내의 **최상위 디렉터리 이름**에만 매칭됩니다. 중첩된 skill(예: `frontend/react-hooks`)은 `"react-*"`로 매칭되지 않습니다 — 하위 디렉터리 내의 skill을 대상으로 하려면 `--group frontend`를 사용하세요.
:::

`--group`은 `_dev-skills` 같은 [따라간 source 링크](../targets/configuration.md#follow_source_links)를 거부합니다. 실제 checkout에서 모든 skill을 옮겨 버리기 때문입니다. 링크 항목을 제거하려면 `skillshare unlink _dev-skills`를 사용하고, checkout에서 휴지통으로 보내려면 skill 이름을 지정하세요(`skillshare uninstall _dev-skills/foo`).

링크된 폴더 바로 아래에 `SKILL.md`가 있으면 해당 루트 skill의 uninstall을 거부합니다. 이동하면 링크가 제거되어 중첩된 skill도 모두 보이지 않게 되기 때문입니다. [`unlink`](./unlink.md)로 링크만 제거하세요. checkout은 변경되지 않습니다. 여러 이름, glob, `--group`, `--all`로 다른 skill도 함께 선택하면 이 루트 skill은 경고와 함께 건너뛰고(`--json`에서는 `failed`에 담깁니다) 나머지를 uninstall합니다.

## Remove All

`--all`을 사용하면 source 디렉터리의 모든 활성화된 skill을 한 번에 제거합니다.

```bash
skillshare uninstall --all                 # Interactive confirmation
skillshare uninstall --all --force         # Skip confirmation
skillshare uninstall --all -n              # Preview what would be removed
```

`--all`은 source 자체의 `.skillignore` 또는 `.skillignore.local`에서 비활성화된 skill과 그런 skill이 안에 중첩된 skill을 남겨 두며, 그런 skill을 포함하는 tracked repository나 따라간 source 링크는 통째로 남겨 둡니다. tracked repository 자체의 `.skillignore`로만 숨겨진 skill은 그 repository에 활성화된 다른 skill이 있으면 repository와 함께 제거됩니다. 남은 tracked repository를 제거하려면 안에 있는 skill이 아니라 repository의 이름을 지정하세요.

`--all`은 skill 이름이나 `--group`과 함께 사용할 수 없습니다.

:::tip Shell glob 보호
따옴표 없이 `skillshare uninstall *`를 실행하면 shell이 `*`를 현재 디렉터리의 파일 이름으로 확장합니다. skillshare는 이를 감지하고 대신 `--all` 사용을 제안합니다. 항상 와일드카드에 따옴표(`"*"`)를 사용하거나 `--all`을 사용하세요.
:::

## Group Removal

하위 skill이 포함된 디렉터리를 제거하면 skillshare는 자동으로 이를 **그룹**으로 감지하고 확인을 요청하기 전에 경로와 포함된 skill 수를 표시합니다.

```
  feature-radar  ~/.config/skillshare/skills/feature-radar · group, 5 skills
? Uninstall group feature-radar? moved to trash for 7 days   Yes   No
```

`--group` 플래그는 **접두사 매칭**을 사용해 디렉터리 아래의 모든 skill을 제거합니다.

```bash
# Remove all skills under frontend/
skillshare uninstall --group frontend

# Also removes nested skills: frontend/react/hooks, frontend/vue/composables
skillshare uninstall --group frontend --force

# Preview what would be removed
skillshare uninstall --group frontend --dry-run
```

여러 skill이 든 로컬 폴더(`skillshare install ./pack --into team`)처럼 하나의 단위로 설치한 폴더는 tracked repo가 들어 있지 않으면 항목 하나로 취급합니다. `--group team`은 `team/pack`을 하나로 표시하고 그 안의 모든 내용과 함께 제거하며, `skillshare trash restore team/pack`으로 전부 복원할 수 있습니다.

그룹 제거가 적용되면(자동 감지된 디렉터리 그룹 포함) 제거된 각 구성원의 설치 기록도 `.metadata.json`에서 제거되며, project mode에서는 `.skillshare/config.yaml`의 `skills:` 목록에서도 해당 항목이 제거됩니다.

위치 인수(이름)와 `--group`을 조합할 수 있으며, `-G`를 여러 번 사용할 수도 있습니다.

```bash
# Mix names and groups
skillshare uninstall standalone-skill -G frontend -G backend --force

# Duplicates are automatically deduplicated
skillshare uninstall frontend/hooks -G frontend --force  # hooks removed once
skillshare uninstall frontend frontend/hooks --force  # hooks를 포함한 frontend를 한 번만 삭제
```

## 플러그인 번들 skill

unpack한 플러그인 번들이 소유한 skill은 그 번들이 `bundles:`에 남아 있는 동안 uninstall할 수 없습니다. 다음 `skillshare plugin update`가 다시 설치하기 때문입니다. `--force`로도 우회할 수 없으며, 명령은 다음과 같이 실패합니다.

```text
skill "alpha" comes from unpacked plugin bundle "own-probe" and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name own-probe --skills <the skills to keep>
```

대시보드에서는 이런 skill의 Uninstall이 숨겨집니다. 대신 Plugins 페이지의 플러그인 메뉴에서 "Choose skills and MCP servers…"를 고르세요. API는 `bundle_skill` 코드로 거부합니다.

여러 이름, glob, `--group`, `--all`을 지정하면 번들의 skill은 경고와 함께 건너뛰고(`--json`에서는 `failed`에 담깁니다) 나머지를 uninstall합니다. `plugin remove`로 번들을 제거한 skill은 일반 skill이므로 uninstall할 수 있습니다.

## 폴더가 없는 skill {#skills-without-a-folder}

`skillshare install`이 소스에 연결하지 못한 경우처럼 기록은 있지만 폴더가 없는 skill이 있을 수 있습니다. `frontend/hooks`처럼 기록된 전체 경로로 `skillshare uninstall <name>`을 실행하면 기록과 감사 승인만 제거됩니다. skill 파일은 삭제되지 않고 trash로 이동하는 항목도 없으므로 `trash restore`로 되돌릴 수 없습니다. `frontend/hooks/extra`처럼 그 경로 아래에 기록된 skill은 유지됩니다. Glob, `--all`, `--group`은 이러한 기록을 선택하지 않습니다.

project mode에서는 같은 명령이 `.skillshare/config.yaml`의 항목과 `.skillshare/skills.lock.json`의 고정을 제거합니다. 해당 skill이나 tracked repo를 이 컴퓨터에 설치한 적이 없어도 마찬가지입니다. 두 파일은 공유되므로 팀원에게도 더 이상 설치되지 않습니다.

skill을 직접 다른 폴더로 옮기고 내용을 수정하지 않았다면, `uninstall`은 이전 이름으로 옮겨진 폴더를 찾아 기록과 함께 trash로 이동합니다. 내용을 수정했다면 기록만 제거되고 폴더는 남습니다.

## Tracked Repositories

기존 checkout(Git checkout을 가리키는 링크 포함)의 경우:

- 커밋되지 않은 변경 사항을 확인합니다(재정의하려면 `--force` 사용). repo를 담은 폴더를 선택하거나 `--all`을 사용할 때도 확인하며, 변경 사항이 있으면 그 폴더 전체를 남겨 둡니다
- skillshare가 repo의 git status를 읽을 수 없으면 `failed to check git status`로 실패합니다. 배치의 다른 항목은 계속 제거되며, `--force`를 사용하면 이 확인을 건너뜁니다
- `.gitignore`에서 항목을 자동으로 제거합니다
- uninstall 시 `_` 접두사는 선택 사항입니다
- `--into`로 설치한 repo는 `devops/_team-skills`처럼 경로로 지정합니다
- `--into` repo도 마지막 `_`를 생략할 수 있습니다. `devops/team-skills`는 `devops/_team-skills`로 해석됩니다. 입력한 경로에 skill이나 폴더가 있으면 그것을 우선하므로 repo를 제거하려면 `_`가 포함된 경로를 사용하세요. 짧은 이름이 여러 항목과 일치하면 실패하며 전체 경로가 필요합니다.
- tracked repo 안의 skill이나 폴더는 `--force`를 붙여도 따로 제거할 수 없으며, `inside a tracked repo; uninstall the repo instead`로 실패합니다. followed source link 아래의 skill은 하나씩 제거할 수 있습니다

```bash
skillshare uninstall _team-skills        # With prefix
skillshare uninstall team-skills         # Without prefix (auto-detected)
skillshare uninstall _team-skills --force # Force remove with uncommitted changes
skillshare uninstall devops/_team-skills # --into devops로 설치한 repo
skillshare uninstall devops/team-skills  # 같은 repo (이 경로가 이미 있으면 제외)
```

- Global mode에서는 checkout이 없는 tracked 선언(없는 경로, 일반 폴더, 비 checkout 링크)을 이름으로 명시하여 제거할 수 있습니다. 소스에 연결하지 않으므로 소스에 접근할 수 없어도 됩니다. 기록과 감사 승인 기록만 제거하고 해당 항목과 `.gitignore`는 유지합니다. Git 확인이나 휴지통 이동이 없으며 `trash restore`로 되돌릴 수 없습니다. `skillshare uninstall devops/_team-skills -g`처럼 `_`가 포함된 정식 이름이나 기록된 전체 경로를 쓰세요. 축약 이름은 기존 skill이나 폴더를 선택할 수 있습니다. glob, `--all`, `--group`은 checkout이 없는 선언을 선택하지 않습니다. project mode는 [폴더가 없는 skill](#skills-without-a-folder)을 참고하세요.

checkout을 수동으로 삭제해도 global 선언은 남습니다. 선언을 제거하는 대신 복원하려면 소스에 접근할 수 있고 대상 경로가 비어 있거나 [`.git` 없는 repo 파일](/docs/understand/tracked-repositories#files-without-git)이 있을 때 `skillshare install -g`를 실행하세요. 이후 `install`이나 reconcile이 선언된 경로에서 따라가는 비 checkout 링크를 탐색하면 일반 기록(`Tracked=false`)으로 정규화되며, 일반 uninstall이 해당 항목을 휴지통으로 옮깁니다. 일반 폴더, 없는 경로, 따라가지 않거나 사용할 수 없는 링크에는 이 정규화가 적용되지 않습니다.

파일을 직접 삭제한 agent나 tracked agent repo의 기록도 남아 있어 `install -g`가 다시 설치합니다. `skillshare uninstall agents <name>`, `--group`, `--all`은 이 기록도 제거하며 trash로 옮기는 것은 없습니다. 이름만 같은 다른 agent는 그대로 둡니다. `--all`은 `.agentignore`로 비활성화된 agent의 기록을 남겨 둡니다.

## 예시

```bash
# Remove a single skill
skillshare uninstall my-skill

# Remove multiple skills
skillshare uninstall skill-a skill-b skill-c --force

# Remove all enabled skills
skillshare uninstall --all
skillshare uninstall --all --force
skillshare uninstall --all -n              # Preview

# Remove by group
skillshare uninstall --group frontend --force

# Preview removal
skillshare uninstall my-skill --dry-run
skillshare uninstall --group frontend -n

# Remove tracked repository
skillshare uninstall team-repo

# Mix names and groups
skillshare uninstall my-skill -G frontend --force
```

## 안전성

제거된 skill은 영구 삭제되지 않고 **trash로 이동**됩니다.

- **위치:** `~/.local/share/skillshare/trash/`(global) 또는 `.skillshare/trash/`(project)
- **보관 기간:** 7일 후 자동으로 정리됨
- **재설치 힌트:** skill이 remote source에서 설치된 경우, 재설치 명령이 표시됨
- **복원:** trash에서 복구하려면 `skillshare trash restore <name>` 사용

단일 skill(verbose):

```
  my-skill  ~/.config/skillshare/skills/my-skill · 2 files
✓ Uninstall my-skill → trash, kept 7 days

Next
  skillshare sync --global                          remove it from claude, cursor
  skillshare trash restore my-skill                 undo
  skillshare install github.com/user/repo/my-skill  reinstall it later
```

여러 skill(batch):

```
Failed
✗ bad-skill  failed to move to trash: ...

Removed
✓ pdf       skill
✓ tdd       skill
✓ security  group, 2 skills

! Uninstalled 3, 1 failed · 0.1s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

대량 배치는 축약된 형식을 사용합니다.

```
Failed
✗ bad-a     failed to move to trash: permission denied
✗ bad-b     failed to move to trash: permission denied

Removed
✓ 920 uninstalled

! Uninstalled 920, 2 failed · 1.2s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

실수로 제거한 skill을 복원하려면:

```bash
skillshare trash list                  # See what's in trash
skillshare trash restore my-skill      # Restore to source
skillshare sync                        # Sync back to targets
```

## Uninstall 이후

`skillshare sync`를 실행해 모든 target에서 skill을 제거하세요.

```bash
skillshare uninstall old-skill
skillshare sync  # Remove from Claude, Pi, etc.
```

## Project Mode

project의 `.skillshare/skills/`에서 skill 또는 tracked repo를 제거합니다.

```bash
skillshare uninstall my-skill -p                  # Remove a skill
skillshare uninstall a b c -p -f                  # Remove multiple skills
skillshare uninstall --all -p -f                   # Remove all enabled project skills
skillshare uninstall --group frontend -p -f        # Remove a group
skillshare uninstall team-skills -p                # Tracked repo (_ prefix optional)
```

Project mode에서 uninstall은 다음을 수행합니다.
- skill 디렉터리를 `.skillshare/trash/`로 이동합니다(7일간 보관)
- `.skillshare/config.yaml`의 `skills:` 목록에서 skill 항목을 제거합니다(remote skill의 경우)
- `.skillshare/.gitignore`에서 항목을 제거합니다(remote/tracked skill의 경우)
- `.skillshare/skills.lock.json`에서 skill의 고정을 제거합니다(group의 경우 그 아래의 모든 고정)
- tracked repo의 경우: 커밋되지 않은 변경 사항을 확인하고, git status를 읽을 수 없으면 실패합니다(둘 다 재정의하려면 `--force` 사용)
- `_` 접두사는 선택 사항입니다 — 자동 감지됨
- `--into`로 설치한 repo도 global mode와 같습니다. `devops/team-skills -p`는 `devops/_team-skills`로 해석되며, tracked repo 안의 skill이나 폴더는 따로 제거할 수 없습니다

```bash
skillshare uninstall pdf -p
skillshare sync
git add .skillshare/ && git commit -m "Remove pdf skill"
```

## Agent Support

skill 대신 agent를 제거하려면 `uninstall agents`를 사용하세요.

```bash
skillshare uninstall agents tutor              # Remove an agent
skillshare uninstall agents tutor reviewer -f  # Remove multiple agents
skillshare uninstall agents _team-agents       # Remove a tracked agent repo
skillshare uninstall agents --all              # Remove all agents
```

Agent uninstall은 skill과 동일한 trash-and-retain 동작을 따릅니다(trash로 이동, 7일간 보관). `--all`은 `.agentignore`로 비활성화된 agent를 그대로 둡니다. 제거하려면 이름을 지정하거나 `--group`을 사용하세요. agent의 경로(`archive/reviewer`)나 flat name을 지정하면 비활성화된 agent라도 해당 agent가 선택되며, 둘 다 일치하면 경로가 우선합니다. 여러 agent가 같은 agent 이름을 쓰는 경우 이름만 지정하면 활성화된 agent가 먼저 선택됩니다. 배경 지식은 [Agents](/docs/understand/agents)를 참조하세요.

project에서는 agent 파일이 내 머신에 없어도 `config.yaml`의 `agents:`와 `agents.lock.json`에서도 해당 agent를 제거합니다. 두 파일을 커밋하면 팀원이 더 이상 받지 않습니다.

tracked agent repo는 전체가 함께 제거되므로 repo 이름을 지정하세요(`_team-agents`, `_`는 생략 가능). repo 안의 agent 하나만 제거할 수 없으며, `--group`으로 repo 안의 하위 폴더를 지정할 수도 없습니다. skill과 마찬가지로 커밋되지 않은 변경이 있는 repo에는 `--force`가 필요하며, `--json`만으로는 이 확인을 건너뛰지 않습니다. `--all`은 활성화된 agent가 하나라도 있는 tracked repo를 그 안의 비활성화된 agent까지 함께 제거합니다. 활성화된 agent가 없는 repo는 남겨 둡니다.

## 참고

- [install](/docs/reference/commands/install) — skill 설치
- [list](/docs/reference/commands/list) — 설치된 skill 나열
- [trash](/docs/reference/commands/trash) — 제거된 skill 관리
- [Project Skills](/docs/understand/project-skills) — project mode 개념
- [Agents](/docs/understand/agents) — Agent 개념
