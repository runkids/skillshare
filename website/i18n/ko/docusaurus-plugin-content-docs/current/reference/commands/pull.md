---
sidebar_position: 2
---

# pull

git remote에서 pull하고 이 머신에 없는 tracked repo를 설치한 뒤 모든 target에 동기화합니다.

```bash
skillshare pull              # pull, 누락된 tracked repo 설치, 동기화
skillshare pull --dry-run    # 미리보기
skillshare pull --force      # 첫 pull 시 local을 remote로 교체
skillshare pull --no-install # 누락된 tracked repo를 설치하지 않고 pull 후 동기화
```

## 언제 사용하나요

- 변경 사항을 push한 다른 머신에서 skill을 동기화할 때
- 다른 사람이 업데이트를 push한 후 최신 skill을 받아올 때
- `init --remote` 이후 새 머신에서 작업을 시작할 때

## 동작 과정

```mermaid
flowchart TD
    CMD["skillshare pull"]
    CHECK["1. Check repository status"]
    PULL["2. Pull from remote"]
    INSTALL["3. Install missing<br/>tracked repos"]
    SYNC["4. Sync to all targets"]
    CMD --> CHECK --> PULL --> INSTALL --> SYNC
```

## 누락된 Tracked Repo 설치 {#installing-tracked-repos}

일반 skill은 skills 저장소에 커밋되어 있으므로 pull만으로 도착합니다. [tracked repo](/docs/understand/tracked-repositories)는 skills 저장소가 무시하는 중첩된 Git checkout이라 `.metadata.json`의 기록만 도착합니다. 병합 후 `pull`은 이 머신에 checkout이 없는 tracked repo를 인수 없는 [`skillshare install`](/docs/reference/commands/install)과 같은 방식으로 clone한 다음 동기화합니다. 새 머신에서는 `pull`만으로 다른 머신이 설치한 tracked repo를 받을 수 있습니다.

결과는 pull한 커밋 다음에 `Install` 행 하나로 표시됩니다:

```bash
✓ Install   Installed 1 tracked repo (3 skills)
```

- 누락된 tracked repo가 없으면 `Install` 행이 출력되지 않습니다.
- 폴더가 없는 일반 skill은 그대로 둡니다. 직접 삭제한 skill을 `pull`이 다시 설치하지 않습니다.
- [감사 임계값](/docs/reference/commands/audit)은 인수 없는 `install`과 똑같이 적용됩니다. 감사에서 차단된 tracked repo는 `blocked by security audit`로 실패하며 설치되지 않습니다. `pull`은 감사를 무시할 수 없고, `pull`의 `--force`는 강제 pull입니다. `Next` 블록에 그래도 설치하는 명령 `skillshare install <source> --track --kind skill --name <name> [--into <group>] [--branch <branch>] --force -g`가 `install <name> despite the audit, then push` 힌트와 함께 출력됩니다.
- 일부 tracked repo가 실패하면(소스에 접근할 수 없는 경우 등) 각각 표시되고, 나머지는 설치되며, target도 sync되고, `pull`은 0으로 종료합니다. 다시 시도하려면 `Next` 블록의 안내대로 `skillshare pull`을 다시 실행하세요. 누락된 tracked repo만 설치하며 아무것도 제거하지 않습니다. 누락된 tracked repo가 모두 실패하면 `pull`은 0이 아닌 코드로 종료합니다.
- 설치할 수 없는 tracked repo(소스가 삭제된 경우 등)는 pull할 때마다 다시 시도되고 표시됩니다. `--no-install`은 이 단계를 건너뜁니다.
- `--dry-run`은 이 머신의 `.metadata.json`에 이미 있는 누락된 tracked repo를 나열하며(`would install 2 missing tracked repos: _a, _b`) 아무것도 쓰지 않습니다. pull로 새로 들어올 tracked repo는 실행하기 전까지 나열되지 않습니다.
- 설치 후에도 skills 저장소의 `git status`는 깨끗하므로 다음 `pull`이 평소처럼 실행됩니다. tracked repo가 기록된 뒤 upstream에서 바뀌었다면 복원된 사본은 기록과 다르며, `skillshare update <repo> -g`를 실행하고 push할 때까지 [`skillshare audit`](/docs/reference/commands/audit)이 이를 변경된 것으로 보고합니다. `pull`은 이런 repo를 안내로 알려 줍니다: `_team changed upstream since it was recorded; audit reports the difference until skillshare update _team -g records it and you push`.
- `pull`은 레거시 `registry.yaml`을 마이그레이션하지 않습니다. skills 저장소에 `registry.yaml`이 있고 `.metadata.json`이 없는 동안 `pull`과 `push --pull`(그리고 그 `--dry-run`)은 아무것도 설치하지 않고 `registry.yaml is legacy: run skillshare install -g to migrate it and restore tracked repos, then push`를 출력합니다. `skillshare install -g`가 `.metadata.json`으로 마이그레이션하고 누락된 tracked repo를 설치하므로, 그다음 `skillshare push`로 마이그레이션을 공유하세요.
- 이 단계는 `git_root`가 `skills` 또는 `root`일 때 실행됩니다. `agents`나 `extras`에서는 `pull`이 skills 저장소를 읽지 않으며, tracked agent 저장소와 extras는 설치되지 않습니다.

[`skillshare log`](/docs/reference/commands/log)는 `pull` 또는 `push` 항목에 설치된 이름과 실패한 이름을 표시합니다(`installed=_team, failed=_broken`). 일부가 실패하면 항목이 `partial`로 표시됩니다.

## 옵션

| 플래그 | 설명 |
|------|------|
| `--dry-run, -n` | 변경 사항을 적용하지 않고 미리보기. 이 머신에 이미 기록된 누락된 tracked repo만 나열 |
| `--force, -f` | 첫 pull 충돌 시 local skill을 remote로 교체 |
| `--no-install` | 이 머신에 없는 tracked repo를 설치하지 않음. 설치할 수 없는 repo를 건너뛸 때도 사용 ([누락된 Tracked Repo 설치](#installing-tracked-repos) 참고) |

## Git Root Scope

`pull`은 `git_root` 설정 필드로 선택된 디렉터리(기본값: `skills` source)에서 동작합니다. scope 표는 [commit — Git Root Scope](./commit.md#git-root-scope)를 참고하세요. `git_root`가 변경되었지만 git repo가 여전히 다른 scope의 디렉터리에 있는 경우, `pull`은 이를 해결하기 위한 정확한 `git init` / `mv` 명령과 함께 "Git root mismatch" 오류를 출력합니다. [Changing the scope after init](/docs/reference/targets/configuration#git-root)를 참고하세요.

pull 이후(`skills`와 `root`에서는 누락된 tracked repo를 설치한 뒤), `pull`은 해당 scope가 담고 있는 대상을 동기화합니다. `skills`는 `sync`를, `agents`는 `sync agents`를, `extras`는 `sync extras`를, `root`는 세 가지 모두를 실행합니다.

Plugins, MCP 서버, hooks는 `config.yaml`의 설정이며 어떤 scope도 이를 추적하지 않으므로, `pull`은 이들을 가져오지도 적용하지도 않습니다. [Cross-Machine Sync — Plugins, MCP, Hooks](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks)를 참고하세요.

## 사전 준비 사항

source 디렉터리는 remote가 설정된 git repository여야 합니다.

```bash
# 준비 상태 확인:
skillshare status
# 표시: Git: initialized with remote
```

## 로컬 변경 사항 경고

커밋되지 않은 변경 사항이 있으면 `pull`은 실패합니다.

```bash
$ skillshare pull
✗ Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash -u
```

해결 방법:
```bash
# 옵션 1: push하지 않고 먼저 로컬에 커밋
skillshare commit -m "Local changes"
skillshare pull

# 옵션 2: 먼저 변경 사항 push
skillshare push
skillshare pull

# 옵션 3: 변경 사항을 stash
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

## 두 머신 모두 커밋한 경우 {#when-both-machines-committed}

이 머신에 remote에 없는 커밋이 있고 remote에도 이 머신에 없는 커밋이 있으면, `pull`은 두 히스토리를 병합 커밋으로 합친 뒤 sync합니다. 병합 결과를 공유하려면 이후에 push하세요.

두 머신 모두 Skill을 설치하거나 업데이트할 때마다 `.metadata.json`을 다시 쓰기 때문에 이 파일에서 충돌이 자주 발생합니다. `pull`은 이런 충돌을 스스로 해결합니다. 각 Skill의 항목을 따로 병합하며, 두 머신이 같은 항목을 변경한 경우 `installed_at`이 더 늦은 쪽이 적용됩니다.

그 외의 파일에서 충돌이 발생하면 pull이 중단되고, 병합이 되돌려지며, 해당 파일이 표시됩니다:

```bash
$ skillshare pull
✗ git pull failed
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

저장소는 pull 이전 상태 그대로 남습니다. 충돌을 직접 해결하려면:

```bash
cd ~/.config/skillshare/skills
git pull --no-rebase             # 병합을 다시 실행하고 충돌을 남겨 둠
# 충돌한 파일을 편집한 뒤
git add . && git commit --no-edit
skillshare push
skillshare sync
```

## 기존 Skill이 있는 상태에서의 첫 Pull

첫 pull 시(아직 upstream이 없는 경우), local repository에 이미 내용(모든 디렉터리, 또는 `.gitignore` 외에 추적 중이거나 무시되지 않은 파일)이 있다면
`pull`은 양쪽을 결합하기 위해 **merge**를 시도합니다. merge가 성공하면 local과 remote의 내용이 모두 보존됩니다. 그 외에 아무것도 없는 repository만 remote branch로 reset됩니다.

`git_root: root`에서 `config.yaml`은 머신별 고유 설정 파일입니다. remote repository가 `config.yaml`을 추적하고 있는 경우, 로컬 설정이 덮어쓰여지지 않도록 첫 `pull`은 에러와 함께 거부합니다. pull하기 전에 해당 파일을 추적하고 있는 머신에서 `skillshare push`를 통해 remote에서 추적을 해제하세요. 그 이후의 pull에서는 이 머신의 `config.yaml`을 유지하고 경고를 표시합니다. `skillshare push`를 실행하면 remote에서 제거됩니다.

**merge 충돌**이 발생하면, `pull`은 0이 아닌 종료 코드와 함께 실패합니다.

```bash
$ skillshare pull
✗ Pull failed
  Resolve manually: cd ~/.config/skillshare/skills && git merge --allow-unrelated-histories <remote branch>
  Or force-pull: skillshare pull --force  (replaces local with remote)
```

해결 옵션:

```bash
# 충돌을 수동으로 해결한 후 push
cd ~/.config/skillshare/skills
git add . && git commit
skillshare push

# 또는 local을 버리고 remote를 적용
skillshare pull --force
```

## 예시

```bash
# 표준 pull (가장 일반적)
skillshare pull

# 어떤 일이 일어날지 미리보기
skillshare pull --dry-run

# 첫 pull 충돌 시 local을 remote로 교체
skillshare pull --force
```

## 워크플로우

보조 머신에서의 일반적인 워크플로우:

```bash
# 하루 시작: 최신 skill 가져오기
skillshare pull

# ... AI 도구로 작업 ...

# 하루 마무리: 새 skill이 있다면 공유
skillshare collect claude    # 새 skill을 만들었다면
skillshare push -m "Add new skill"
```

## 참고 항목

- [commit](/docs/reference/commands/commit) — push 없이 로컬 커밋
- [push](/docs/reference/commands/push) — remote에 push
- [sync](/docs/reference/commands/sync) — pull 없이 수동 동기화
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 전체 설정 가이드
