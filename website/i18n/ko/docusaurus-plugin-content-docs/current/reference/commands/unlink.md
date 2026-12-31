---
sidebar_position: 3
---

# unlink

[`skillshare link`](./link.md)로 만든 링크나 skills source의 첫 번째 수준 링크를 제거합니다. 휴지통으로 옮겨지는 것은 링크뿐이며, 링크가 가리키는 폴더는 그대로 남습니다.

```bash
skillshare unlink _dev-skills              # 링크 제거
skillshare unlink dev-skills               # 같은 링크(앞의 _ 생략 가능)
skillshare unlink _team -p                 # project source의 링크 제거
skillshare unlink -- -local                # -로 시작하는 이름 앞에서 옵션 해석 종료
```

## 언제 사용하나요

- 링크한 checkout의 파일은 건드리지 않고 사용만 중단할 때
- 다른 이름으로 다시 링크하기 전에 링크를 제거할 때

```text
$ skillshare unlink _dev-skills
✓ Unlinked _dev-skills → trash, kept 7 days; its target is untouched

Next
  skillshare sync                                remove its skills from your targets
  skillshare trash restore _dev-skills --global  undo
```

## 동작 방식

`unlink`는 링크 항목만 휴지통으로 옮깁니다. 링크된 폴더 바로 아래에 `SKILL.md`가 있는 경우도 같습니다. `<name>`이 `_`로 시작하지 않고 source에 정확히 일치하는 항목이 없으면 `_<name>` 이름의 첫 번째 수준 링크를 대신 일치시킵니다(입력한 이름의 기존 항목이 우선합니다). 이 약칭은 CLI에서만 지원합니다. 대시보드는 선택한 링크만 제거합니다. 복원할 때는 저장된 이름을 사용하세요(예: `skillshare trash restore _dev`). 휴지통에는 `link → <target>`으로 나열되고, `skillshare trash restore <name>`은 링크(또는 junction)를 다시 만들 뿐 대상의 복사본을 만들지 않습니다. 이후 `skillshare sync`를 실행하면 해당 skill이 target에서 제거됩니다. `unlink`는 해당 링크 이름과 그 하위의 설치 기록, 감사 승인 기록, target 재정의도 제거합니다. 링크 대상은 그대로 유지됩니다. Project mode에서는 `config.yaml` 항목과 `skills.lock.json`의 고정이 남으므로, 선언된 skill의 폴더가 없으면 이후 `install -p`가 다시 설치할 수 있습니다. 같은 이름으로 링크한 다른 폴더에도 설치될 수 있습니다. 이런 항목과 고정을 제거하려면 그 이름으로 다른 폴더를 링크하기 전에 `skillshare uninstall <name>/<skill> -p`를 실행하고 확인하세요. 스크립트에서는 `--force`를 붙여야 제거됩니다. 같은 폴더를 기록과 함께 다시 링크하려면 `link` 대신 `skillshare trash restore <name>`을 사용하세요.

링크가 휴지통으로 이동한 뒤 메타데이터 정리에 실패하면 CLI와 대시보드에 기록이 남아 있을 수 있다는 경고가 표시됩니다. 링크 제거는 이미 완료되었습니다. 없는 링크를 다시 제거하려 하지 말고 재설치 전에 메타데이터 오류를 해결하세요.

첫 번째 수준 링크가 아닌 이름은 거부하므로 일반 skill이나 폴더를 제거하는 일은 없습니다:

```text
$ skillshare unlink my-skill
✗ cannot unlink my-skill: my-skill is not a link
```

| 이유 | 원인 |
|--------|-------|
| `<name> not found in source` | source 바로 아래에 그 이름의 항목이 없습니다 |
| `<name> is not a link` | 항목이 일반 디렉터리나 파일입니다. [`uninstall`](./uninstall.md)을 사용하세요 |
| `"<name>" is not a first-level name` | 이름에 경로 구분자가 있거나 `.` / `..`입니다 |

프로젝트 모드에서는 같은 이름의 스킬이나 추적 저장소가 설정에 남아 있지 않으면 링크를 해제할 때 관리되는 `.gitignore` 규칙도 삭제합니다. 링크를 복원하면 규칙도 다시 추가됩니다.

## 옵션

| Flag | Description |
|------|-------------|
| `--project, -p` | 현재 디렉터리의 project 레벨 config 사용 |
| `--global, -g` | global config 사용(`~/.config/skillshare`) |
| `--` | 옵션 끝. `-`로 시작하는 이름 허용 |
| `--help, -h` | 도움말 표시 |

## 참고

- [link](./link.md) — 링크 만들기
- [trash](./trash.md) — 제거한 링크 복원
- [Configuration — `follow_source_links`](../targets/configuration.md#follow_source_links) — discovery 동작과 링크를 통한 쓰기
