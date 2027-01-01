---
sidebar_position: 1
---

# commit

push하지 않고 source skills에 대한 로컬 git commit을 생성합니다.

```bash
skillshare commit                         # 기본 메시지로 커밋
skillshare commit -m "Update skill"       # 커스텀 메시지
skillshare commit --dry-run               # 미리보기
```

## 언제 사용하나요

- skill을 실험적으로 수정하기 전에 로컬 체크포인트를 저장할 때
- remote가 설정되지 않은 머신이나 source repo에서 변경 사항을 커밋할 때
- 로컬 히스토리를 머신 간 공유 변경 사항과 분리해서 유지할 때

commit**과 함께** git remote에 push까지 하고 싶다면 [`push`](./push.md)를 사용하세요.

## 동작 과정

```mermaid
flowchart TD
    CMD["skillshare commit"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    CMD --> CHECK --> STAGE --> COMMIT
```

Git에서 추적하지 않는 `.skillignore.local`과 `.agentignore.local`은 로컬에 남습니다. 이미 추적하는 파일의 변경은 포함됩니다. 미리 보기 전에도 병합 충돌을 해결하세요.

Skillshare는 Python 캐시(`__pycache__/`, `*.pyc`)를 경고 없이 제외합니다. 다음 커밋에서 이 패턴에 해당하는 일반 파일의 추적을 중단하고 로컬 사본은 유지합니다. 다른 컴퓨터에서 pull할 때 사본이 삭제될 수 있습니다.

Git이 스킬 폴더에서 추적하지 않는 파일을 무시하면 미리 보기에서도 경고에 경로가 최대 5개까지 표시됩니다. 이 파일은 로컬에만 남습니다. 다른 컴퓨터에서도 필요하다면 스킬의 `.gitignore`와 Git 전역 무시 규칙을 확인하세요.

`commit`은 설정한 Git 저장소의 대상 변경 사항(쓰기가 중단되어 남은 폴더 제외)을 stage하고 git commit을 생성합니다. remote를 필요로 하지 않으며 절대 `git push`를 실행하지 않습니다. 병합에 해결되지 않은 충돌이 있으면 `commit`은 중단되고 해당 파일을 표시합니다. 먼저 `git add`와 `git commit`으로 병합을 완료하세요.

## 옵션

| 플래그 | 설명 |
|------|------|
| `-m, --message <msg>` | 커밋 메시지 (기본값: "Update skills") |
| `--dry-run, -n` | 변경 사항을 적용하지 않고 미리보기 |

## Git Root Scope {#git-root-scope}

`commit`은 `git_root` 설정 필드로 선택된 디렉터리(기본값: `skills` source)에서 동작합니다. 버전 관리되는 디렉터리를 변경하려면 `skillshare init --git-root <scope>`를 사용하세요. 유효한 scope는 다음과 같습니다.

| Scope | 디렉터리 |
|-------|-------|
| `skills` (기본값) | Skills source (`~/.config/skillshare/skills/`) |
| `agents` | Agents source (`~/.config/skillshare/agents/`) |
| `extras` | Extras source (`~/.config/skillshare/extras/`) |
| `root` | Config root (`~/.config/skillshare/`) — skills + agents + extras를 하나의 repo에서 버전 관리 |

`git_root`가 변경되었지만 git repo가 여전히 다른 scope의 디렉터리에 있는 경우, `commit`은 해결 방법과 함께 "Git root mismatch" 오류를 출력합니다. `git_root`를 repo가 있는 scope로 되돌리거나, 가능한 경우 설정된 scope에서 새 repo를 시작하면 됩니다. [Changing the scope after init](/docs/reference/targets/configuration#git-root)를 참고하세요.

Source(skills, agents, extras 또는 `sources.mcp`가 가리키는 `mcp.yaml`)를 이 Git repo 밖으로 옮긴 경우, 커밋하면 그 파일이 repo에서 삭제될 때 `commit`는 아무것도 stage하지 않고 중단됩니다. `--dry-run`에도 적용됩니다. [해결 방법](/docs/troubleshooting/common-errors#source-moved-out-of-git)을 참고하세요.

`git_root`가 `extras` 또는 `root`이면, 메모리 노트나 지침 파일에 자격 증명이 든 것으로 보일 때 `commit`는 `--dry-run`에서도 중단됩니다. 파일은 알려 주지만 값은 표시하지 않습니다. 값을 지우고 폐기하세요. 직접 실행하는 Git 명령은 확인하지 않습니다. [민감한 정보](./extras.md#sensitive-information)를 참고하세요.

## 사전 준비 사항

skills source 디렉터리는 git repository여야 합니다.

```bash
skillshare init
```

source가 git repository가 아닌 경우, `commit`은 설정 안내를 출력하고 파일을 변경하지 않은 채 종료합니다.

## 예시

```bash
# 기본 메시지로 커밋
skillshare commit

# 커스텀 메시지로 커밋
skillshare commit -m "Update review skill"

# 커밋하지 않고 stage된 파일과 메시지를 미리보기
skillshare commit --dry-run
```

## 참고 항목

- [push](./push.md) — git remote에 커밋 및 push
- [pull](./pull.md) — remote에서 pull하여 target에 동기화
- [status](./status.md) — git 및 동기화 상태 확인
