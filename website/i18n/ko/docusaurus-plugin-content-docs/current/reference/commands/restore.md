---
sidebar_position: 3
---

# restore

백업으로부터 target을 복원합니다.

```bash
skillshare restore                                            # Interactive TUI (browse + restore)
skillshare restore claude --force                             # Latest backup
skillshare restore claude --from 2026-01-19_10-00-00 --force  # Specific backup
skillshare restore claude --dry-run                           # Preview
```

target 폴더에 이미 파일이 있으면 `--force`를 붙이지 않는 한 `restore`가 중단됩니다. `--force`는 폴더 전체를 교체하므로 백업 이후에 추가한 파일은 삭제됩니다. 먼저 `--dry-run`으로 실행해 어떤 백업이 사용되는지 확인하세요. `symlink` 모드의 target에는 `--force`가 필요 없습니다.

## 언제 사용하나요

- sync가 잘못되어 target을 이전 상태로 되돌려야 할 때
- target에서 skill을 실수로 제거했을 때
- 백업 버전을 대화형으로 탐색하며 현재 상태와 비교할 때

## 대화형 TUI

TTY에서 인수 없이 `skillshare restore`를 실행하면 먼저 백업과 휴지통 중 어디에서 복원할지 묻습니다. 백업을 고르면 target을 선택한 뒤 백업 버전을 둘러볼 수 있습니다. 각 버전에는 날짜, 크기, 현재 target과 비교해 추가되거나 제거될 항목이 표시되며, 여기서 오래된 버전을 삭제할 수도 있습니다. 휴지통을 고르면 trash TUI가 열립니다. 키는 화면 아래쪽에 표시됩니다.

TUI를 건너뛰고 일반 백업 목록을 보려면 `--no-tui`를 사용하세요.

## 동작 방식

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

교체에 실패하면 원본을 다시 옮깁니다. 이 작업도 실패하면 오류에 원본 위치가 표시됩니다.

## 옵션

| Flag | Description |
|------|-------------|
| `--all` | skill과 agent 모두 복원 |
| `--project, -p` | project mode 사용(`.skillshare/backups/`); **agent 전용** |
| `--global, -g` | global mode 사용(skill의 기본값) |
| `--from, -f <timestamp>` | 특정 백업에서 복원 |
| `--force` | target 폴더의 내용을 교체합니다. 폴더가 비어 있지 않으면 필요합니다 |
| `--yes, -y` | 다른 폴더에서 만든 백업을 확인 없이 복원([다른 폴더의 백업](#other-folder) 참고) |
| `--dry-run, -n` | 변경 없이 미리보기(`--force` 불필요) |
| `--no-tui` | 대화형 TUI 건너뛰고 백업 목록 표시 |

`restore`는 위치 인자로 kind도 받습니다: `skillshare restore agents claude`는 `claude` target의 agent 백업을 복원합니다.

## 백업 찾기

사용 가능한 백업 목록을 확인합니다.

```bash
skillshare backup --list
```

```
Backups  ~/.local/share/skillshare/backups
  2026-01-20_15-30-00  claude, cursor · 4.2 MB
  2026-01-19_10-00-00  claude · 2.1 MB
  2026-01-18_09-00-00  claude, cursor · 4.0 MB

3 backups, 10.3 MB

Next
  skillshare restore <target> --from <timestamp>  roll a target back
```

## 예시

```bash
# Restore from latest backup
skillshare restore claude --force

# Restore from specific backup
skillshare restore claude --from 2026-01-19_10-00-00 --force

# Preview restore
skillshare restore claude --dry-run
```

## 복원 후

`restore`는 target 디렉터리를 스냅샷의 내용으로 교체합니다. 백업에는 동기화된 skill로 연결되는 링크가 포함되지 않으므로([What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up) 참고), 이를 다시 가져오려면 이후에 `sync`를 실행하세요.

```bash
skillshare restore claude --force  # Restore local content from backup
skillshare sync                    # Recreate symlinks for synced skills
```

복원된 로컬 파일은 일반 파일이며, 직접 만든 링크는 링크로 복원됩니다. target이 로컬 skill만 보유했던 경우 restore만으로 충분합니다.

## 다른 폴더의 백업 {#other-folder}

각 백업에는 원본 폴더가 기록됩니다. target의 경로가 바뀌었거나 같은 이름을 다른 프로젝트에 다시 쓰는 등의 이유로 target이 이제 다른 폴더를 가리키면, `restore`는 두 폴더를 모두 보여 주고 교체하기 전에 확인합니다. `--force`는 이 질문에 대한 답이 아니며, `--yes`가 답입니다. 터미널이 없는 스크립트에서는 `--yes`가 필요합니다.

```bash
skillshare restore claude --dry-run # 묻지 않고 두 폴더를 표시
skillshare restore claude --force --yes     # 새 폴더에 복원
```

`.skillshare/` 폴더와 함께 이동하거나 이름을 바꾼 프로젝트는 같은 폴더로 취급합니다. 이 기록이 도입되기 전의 백업은 질문 없이 복원됩니다.

## 사용 사례

### 실수로 삭제한 경우

Target 폴더에만 있던 skill을 실수로 삭제한 경우:

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

`merge` 모드에서 sync된 skill은 링크일 뿐이라 백업에 없습니다. Git으로 복구하거나, `skillshare uninstall`을 실행했다면 [trash](/docs/reference/commands/trash)에서 복원하세요. `copy` 모드에서는 백업에 사본이 있지만, `restore`는 source가 아니라 Target에 되돌려 놓습니다.

### 변경 사항 되돌리기

sync가 잘못된 경우:

```bash
skillshare restore claude --force  # Go back to pre-sync state
```

### 테스트

이전 skill 버전을 테스트하기 위해 복원합니다. 먼저 현재 상태를 백업하세요. `--force`는 이전 백업 이후에 추가한 파일을 삭제하며, `sync`만으로는 되돌릴 수 없습니다. `backup`이 저장할 내용을 찾지 못했다면 두 번째 복원은 건너뛰세요.

```bash
skillshare backup claude  # 출력된 타임스탬프를 기록
skillshare restore claude --from 2026-01-15_10-00-00 --force
# Test old skills...
skillshare restore claude --from <new-timestamp> --force
skillshare sync  # Return to current state
```

### Agent 복원

Agent 복원은 skill 복원과 유사하게 동작하며, `backup agents`(및 `sync agents` 실행 전에 자동으로 실행되는 자동 백업)로 생성된 병렬 `<target>-agents` 백업 항목에 대해 작동합니다.

```bash
skillshare restore agents claude --force               # Latest agent backup for claude
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
skillshare restore agents claude -p --force            # Project agents
skillshare restore --all claude -p --force             # Project agents only
skillshare restore --all claude --force                # Skills + agents in one shot
```

`--all -g`에서 skill과 agent 중 한쪽에 백업이 없으면 그쪽은 복원할 항목이 없다고 표시되고, 다른 쪽 복원은 그대로 실행됩니다. 예를 들어 동기화된 skill로 연결되는 링크만 있는 target에는 skill 백업이 없습니다. 둘 다 백업이 없을 때만 명령이 실패합니다.

`claude`의 agent와 이름이 `claude-agents`인 target의 skill은 같은 이름으로 저장됩니다. 각 백업에는 둘 중 무엇이 들어 있는지 기록되며, `restore`는 하나를 다른 하나로 사용하지 않습니다. 이 기록이 도입되기 전의 백업은 두 target이 모두 설정되어 있는 동안 거부되며, 오류에 파일을 복사해 올 폴더가 표시됩니다.

project mode에서는 restore가 — backup과 마찬가지로 — agent에 대해서만 동작합니다. `agents` 또는 `--all`을 사용하세요. 둘 다 생략하면 다음 오류가 발생합니다.

```
restore is not supported in project mode (except for agents)
```

`skillshare backup --list`로 백업을 나열할 때, agent 백업은 `-agents` 접미사가 붙은 별도 항목으로 표시됩니다(예: `claude-agents`). 그런 이름을 가진 target의 skill은 `claude-agents (skills)`로 표시됩니다.

## 참고 항목

- [backup](/docs/reference/commands/backup) — 백업 생성 및 관리
- [sync](/docs/reference/commands/sync) — 복원 후 재동기화
- [Agents](/docs/understand/agents) — agent 리소스 모델
