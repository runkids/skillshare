---
sidebar_position: 2
---

# diff

Source와 target 간의 차이점을 표시합니다.

```bash
skillshare diff              # 모든 target(interactive TUI)
skillshare diff claude       # 특정 target
skillshare diff agents       # agent target만
skillshare diff --stat       # file 단위 변경 사항
skillshare diff --patch      # 전체 unified diff
```

```text
skillshare diff --no-tui

claude, claude-work, gemini, opencode, universal
  New       remotion-captions

cursor
  Local only  cursor-shortcuts
  New         remotion-captions

Extras
✓ commands  ~/.claude/commands · in sync
✓ rules     ~/.claude/rules · in sync
✓ rules     ~/shared/rules · in sync
✓ team      ~/.codex · in sync
✓ team      ~/.claude · in sync
✓ team      ~/.gemini · in sync
✓ team      ~/notes · in sync

! 6 targets: 6 to sync

Next
  skillshare sync     apply the changes
  skillshare collect  copy local-only skills into source
```

에이전트 변형이 모호하면 진단과 함께 `(skill selection)` 건너뛰기 행이 표시됩니다. `include`/`exclude` 또는 소스의 대상 재정의로 원하는 변형을 선택하세요. 이 행은 선택을 건너뛴 이유를 설명하며 sync로 적용할 변경 사항이 아닙니다.

`(empty source folder)` 건너뛰기 행은 안에 아무것도 없는 source 폴더와, 그 폴더의 skill, agent 또는 extras 파일 중 `sync`가 target에 유지하는 개수를 알려 줍니다. 예를 들어 그 폴더의 드라이브가 연결되지 않은 경우입니다. [빈 source 폴더](../targets/configuration.md#empty-source-folders)를 참고하세요. `(unreadable source folder)` 행은 권한 등의 이유로 읽을 수 없는 폴더에 대해 같은 내용을 알려 줍니다. `(missing source folder)` 행은 프로젝트를 옮긴 경우처럼 extras 복사본이 온 폴더가 더 이상 없을 때 그 폴더를 알려 줍니다. `sync extras --force`가 그 복사본을 제거합니다.

`(agent extension)` 건너뛰기 행은 폴더가 삭제된 경우처럼 target의 agent용 [extension](./extras.md#extension-transforms)을 불러올 수 없다는 뜻입니다. 불러올 수 있을 때까지 이 agent들의 `sync`는 실패하므로 변경 사항이 표시되지 않습니다. extension이 변환하는 agent는 변환된 파일 이름으로 표시됩니다. `--json`에서는 `source`에 변환된 agent의 원본 파일 이름이나, target 이름과 다른 중첩 skill의 source 기준 상대 경로가 들어갑니다.

## 인터랙티브 TUI

TTY에서 `diff`는 대화형 화면을 엽니다. 왼쪽에는 target, 오른쪽에는 선택한 target의 차이가 표시되며 파일 단위 diff까지 볼 수 있습니다. 키는 화면 아래쪽에 표시됩니다. 일반 텍스트로 보려면 `--no-tui`를 사용하거나 출력을 파이프하세요.

## 사용 시점

- sync 전에 source와 target 사이에 정확히 무엇이 다른지 확인
- target에만 존재하는 skill(local-only, 아직 수집되지 않음) 찾기
- symlink로 대체할 수 있는 local 사본 식별
- `--stat`으로 file 단위 변경 사항을, `--patch`로 전체 text diff를 확인

## 출력 예시

```
claude
  Local override  local-copy
  Local only      my-local-skill
  New             another-skill, missing-skill

✓ cursor    in sync

! 2 targets: 1 to sync, 1 in sync

Next
  skillshare sync          apply the changes
  skillshare sync --force  also replace local copies
  skillshare collect       copy local-only skills into source
```

제안된 명령에는 명시한 `-g` 또는 `-p`가 유지됩니다. 프로젝트에서 `skillshare diff -g`를 실행한 후 전역 대상의 로컬 복사본을 덮어쓰려는 경우에만 `skillshare sync --force -g`를 실행하세요. `-g`를 생략하면 프로젝트가 동기화됩니다.

### 그룹화된 다중 Target 출력

여러 target의 diff 결과가 동일할 경우, noise를 줄이기 위해 하나의 블록으로 그룹화됩니다.

```
agents, claude
  New       skill-1, skill-2

cursor
  New       skill-1

✓ codex, copilot  in sync
```

결과가 다른 target(예: `include`/`exclude` filter로 인해)은 여전히 별도로 표시됩니다.

## 라벨

| 라벨 | 의미 | 조치 |
|-------|---------|--------|
| New | source에 있지만 target에 없음 | `sync`가 추가함 |
| Restore | target에 있었으나 삭제됨 | `sync`가 복원함 |
| Modified | 콘텐츠 또는 target naming이 변경됨(copy mode), 또는 merge sync가 링크로 교체하는, 편집되지 않은 copy mode 복사본 | `sync`가 업데이트함 |
| Executable bit changed | 콘텐츠는 같지만 source의 파일에 실행 권한이 생기거나 없어짐(copy mode). symlink가 있는 skill과 manifest를 Git으로 추적하는 target에서는 표시하지 않음 | `sync`가 업데이트함 |
| Renamed | 관리 항목이 이전 `target_naming`이 준 이름을 아직 사용함 | `sync`가 이름을 변경함 |
| Local only, skill kept under old name | 현재 `target_naming`이 skill에 주는 이름을 로컬 폴더가 사용 중이라 skill이 이전 관리 항목에 남음(`name (stays at old-name)`으로 표시) | 폴더 이름을 바꾸거나 삭제한 뒤 `sync` |
| Local override | symlink 대신 local 사본(편집된 copy mode 복사본 포함) | `sync --force`로 교체 |
| Orphan | manifest에는 있지만 source에는 없음. 항목을 직접 만든 링크로 바꾼 경우는 포함하지 않음. 따라가는 source 링크를 사용할 수 없는 동안에는 sync가 아무것도 제거하지 않으므로 표시하지 않음 | `sync`가 제거함. copy mode에서는 따라갈 수 없는 링크 때문에 제외된 skill이 모두 고쳐질 때까지 기다림 |
| Local only | target에만 존재하고 source에는 없는 skill 폴더(`SKILL.md` 포함) | `collect`로 가져오기 |
| From another tool | skillshare가 만들지 않은, source 밖 skill로 향하는 링크(예: 다른 도구가 설치한 것) | 없음: sync와 `collect`는 건드리지 않음 |

copy 모드에서 대상 스크립트의 실행 권한을 제거한 경우 타임스탬프 변경이나 업그레이드만으로 권한이 복원되지 않습니다. 권한 변경이 충돌하면 먼저 해결한 후 동기화하세요. 소스 링크가 끊어지면 미리보기에 해당 스킬과 삭제를 보류한 복사본이 건너뛴 항목으로 표시됩니다.

## File 단위 세부 정보

### `--stat`

각 skill 내에서 어떤 file이 다른지 표시합니다.

```bash
skillshare diff --stat
```

```
claude
  Modified  my-skill
            + new-file.md (120 bytes)
            ~ SKILL.md (840 → 912 bytes)
            - old-file.md (64 bytes)
```

### `--patch`

수정된 file에 대한 전체 unified text diff를 표시합니다.

```bash
skillshare diff --patch
```

```
claude
  Modified  my-skill
            ~ SKILL.md (840 → 912 bytes)
            --- SKILL.md
            - old line
            + new line
```

`--stat`과 `--patch` 모두 `--no-tui`(plain text 출력)를 암시합니다.

copy 모드 target에서는 파일 단위 세부 정보에 sync가 복사하지 않는 파일([`ignore`](/docs/reference/targets/configuration#ignore) 또는 그 기본 패턴에 일치하는 파일)이 포함되지 않습니다.

## Diff가 보여주는 내용

### Merge Mode Target

merge mode(기본값)를 사용하는 target의 경우:
- source에는 있지만 아직 target에 symlink되지 않은 skill을 나열
- symlink 대신 local 사본으로 존재하는 skill을 표시
- target에서 local-only인 skill을 식별(source에는 없음 — sync에 의해 보존됨)
- 다른 도구의 skill로 향하는 링크를 나열(sync와 `collect`는 건드리지 않음)
- source에 더 이상 없는 skill을 가리키는 링크를 표시(sync 시 제거됨)

### Copy Mode Target

copy mode를 사용하는 target의 경우:
- source에는 있지만 아직 관리되지 않은 skill을 나열(manifest에 없음)
- checksum 비교를 통해 콘텐츠 변경 사항을 표시
- source에 더 이상 없는 orphan managed 사본을 표시(sync 시 제거됨)
- local-only skill을 식별(source에도 없고 관리되지도 않음)
- 다른 도구의 skill로 향하는 링크를 나열(sync와 `collect`는 건드리지 않음)

### Symlink Mode Target

symlink mode를 사용하는 target의 경우:
- symlink가 올바른 source를 가리키는지 단순히 확인
- "in sync"를 표시하거나 잘못된 symlink에 대해 경고
- target이 아직 실제 폴더라면 대기 중인 변경으로 보고합니다. 다음 sync는 그 안에 직접 만든 파일을 source로 옮긴 뒤 폴더를 링크로 교체합니다. 잃게 될 파일이 있으면 sync가 멈추며, `diff`도 이를 알려 줍니다

merge 또는 copy mode target의 폴더가 여전히 source로 향하는 링크라면 선택된 모든 skill을 새 항목으로 나열합니다. 다음 sync가 그 링크를 실제 폴더로 교체하고 내용을 채우기 때문입니다. 폴더가 다른 도구의 링크(dotfiles manager)인 경우에는 그 링크가 가리키는 디렉터리로 비교합니다. 링크가 아무 곳도 가리키지 않으면 `diff`는 모든 skill을 나열하는 대신 그 상태를 보고합니다.

## 사용 사례

### Sync 전에

무엇이 변경될지 확인합니다.

```bash
skillshare diff
# sync가 무엇을 할지 확인한 뒤:
skillshare sync
```

### Local Skill 찾기

target에서 직접 만든 skill을 찾아냅니다.

```bash
skillshare diff claude
# 표시: Local only  my-local-skill

skillshare collect claude  # source로 가져오기
```

### 변경 사항 검사

sync 전에 skill에서 정확히 무엇이 변경되었는지 확인합니다.

```bash
skillshare diff --patch claude   # 전체 text diff
skillshare diff --stat claude    # file 단위 요약
```

### 문제 해결

sync status가 문제를 표시할 때:

```bash
skillshare status          # "needs sync"를 표시
skillshare diff claude     # 정확히 무엇이 다른지 확인
skillshare sync            # 해결
```

## Agent Diff {#agent-diff}

`agents` 키워드를 사용하면 agent target만 diff합니다.

```bash
skillshare diff agents             # agent를 지원하는 모든 target
skillshare diff agents claude      # 특정 target
skillshare diff agents --json      # JSON 출력
```

Agent diff는 누락된 agent(sync 필요), sync가 제거할 orphan 링크와 agent 사본, local-only agent file을 표시합니다. `agents` path가 구성된 target만 포함됩니다. 전체 목록은 [Agents — Supported Targets](/docs/understand/agents#supported-targets)를 참고하세요.

---

## 옵션

| Flag | 설명 |
|------|-------------|
| `--project, -p` | project mode 사용 |
| `--global, -g` | global mode 사용 |
| `--stat` | file 단위 변경 사항 표시(`--no-tui`를 암시) |
| `--patch` | 전체 unified diff 표시(`--no-tui`를 암시) |
| `--no-tui` | plain text 출력(interactive TUI 생략) |
| `--json` | JSON으로 출력(`--no-tui`를 암시) |

## JSON 출력

```bash
skillshare diff --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "mode": "merge",
      "synced": false,
      "items": [
        {"action": "add", "name": "missing-skill", "kind": "skill", "reason": "source only", "is_sync": true},
        {"action": "modify", "name": "local-copy", "kind": "skill", "reason": "local copy (sync --force to replace)", "is_sync": true},
        {"action": "remove", "name": "my-own-skill", "kind": "skill", "reason": "local only", "is_sync": false},
        {"action": "kept", "name": "prototype", "kind": "skill", "reason": "local folder; the skill stays at _emil-design__skills__prototype", "is_sync": false}
      ],
      "include": [],
      "exclude": []
    }
  ],
  "duration": "0.045s"
}
```

`sync`가 해당 target에서 할 일이 없으면 `synced`는 `true`입니다. `"is_sync": false` 항목(target에만 있는 폴더 등)은 계속 목록에 표시되지만 `false`로 만들지 않습니다. 텍스트 출력에서도 local-only 폴더만 있는 target은 동기화된 것으로 취급합니다.

`action`은 `add`, `modify`, `remove`, `kept` 중 하나입니다. `kept`는 현재 `target_naming`이 skill에 주는 이름을 로컬 폴더가 사용 중이라 skill이 이전 이름으로 남고 sync가 그 폴더를 건드리지 않는다는 뜻입니다.

## 참고

- [sync](/docs/reference/commands/sync) — target으로 sync
- [collect](/docs/reference/commands/collect) — local skill 가져오기
- [status](/docs/reference/commands/status) — 간단한 개요
