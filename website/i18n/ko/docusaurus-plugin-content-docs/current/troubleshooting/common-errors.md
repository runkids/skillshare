---
sidebar_position: 2
---

# Common Errors

오류 메시지와 그 해결 방법입니다.

## Config Errors

### `config not found: run 'skillshare init' first`

**Cause:** Config 파일이 존재하지 않습니다.

**Solution:**
```bash
skillshare init
```

Custom 경로를 원한다면 `--source`를 추가하세요.
```bash
skillshare init --source ~/my-skills
```

---

### `relative source folder in <config.yaml> (...)` {#relative-source-folder}

**Cause:** 전역 `config.yaml`의 source 폴더가 상대 경로입니다. 상대 경로는 `skillshare`를 실행하는 위치에 따라 다른 폴더를 가리키며, 다른 저장소의 `skills/`가 될 수도 있습니다. v0.38.9까지의 `init --source ./skills`는 agents 폴더를 포함해 이런 경로를 저장했습니다. 수정하기 전까지 `sync`, `install`처럼 source 폴더를 사용하는 명령이 중단되고 dashboard도 시작되지 않습니다.

**Solution:** 메시지에 표시된 파일을 열고, 나열된 각 경로를 절대 경로나 `~/`로 시작하는 경로로 바꾸세요. 저장된 상대 경로의 기준은 `init`을 실행했던 폴더입니다. 그런 다음 `skillshare sync`를 실행하세요.

`symlink` 모드에서는 `sync`가 `too many levels of symbolic links` 오류로 계속 실패할 수 있습니다. 메시지에 표시된 링크(예: `~/.claude/skills`)를 삭제하고 다시 동기화하세요.

```yaml
# 잘못됨: 현재 폴더에 따라 달라짐
sources:
  skills: ./skills
  agents: agents

# 올바름
sources:
  skills: ~/dotfiles/skills
  agents: ~/dotfiles/agents
```

---

### `failed to load project config: ...`

**Cause:** `.skillshare/config.yaml`이 존재하지만 파싱할 수 없습니다 (잘못된 YAML, 잘못된 타입 등). 변경을 가하는 명령어(`uninstall`, `new`, `enable`/`disable`, `check`)는 이 상태에서 진행을 거부합니다. custom `sources` 설정이 있을 때 기본 `.skillshare/skills/` 디렉터리를 실수로 건드리지 않기 위해서입니다.

**Solution:** YAML을 수정한 뒤 명령어를 다시 실행하세요. 흔한 문제:

```yaml
# WRONG — targets는 리스트여야 함
targets: {}

# RIGHT
targets: []
```

```yaml
# WRONG — skills는 리스트여야 함
skills: my-skill

# RIGHT
skills:
  - name: my-skill
    source: github.com/org/my-skill
```

아무 YAML linter로든 파일을 검증하거나, 백업이 있다면 `.skillshare/backups/`에서 임시로 복원하세요.

---

### `target "<name>": skills target path X overlaps skills source Y`

**Cause:** `sources.skills`가 어떤 Target의 skill 경로와 동일한 디렉터리로 해석되거나 (또는 한쪽이 다른 쪽을 포함) 합니다. 예를 들어, `claude` Target과 함께 `sources.skills: .claude/skills`를 설정하면 — 둘 다 `.claude/skills/`를 가리킵니다. 이 안전장치가 없다면, `sync --force`가 Source를 Target 디렉터리로 취급해 그 내용을 삭제하게 됩니다.

**Solution:** 어떤 Target과도 겹치지 않는 Source 경로를 선택하세요. 흔히 사용하는 안전한 선택지:

```yaml
# 프로젝트 문서와 함께 배치
sources:
  skills: ./docs/skills

# .skillshare/ 아래 유지 (기본값 — sources 키를 완전히 제거)
```

같은 검사가 agent Target 경로에 대해 `sources.agents`에도 적용됩니다.

---

### `target folder X is the same folder as the source Y`

**Cause:** Target 폴더와 Source가 디스크에서 같은 폴더입니다. 보통 Source가 그 폴더를 가리키는 symlink이기 때문입니다. 항목을 교체하면 하나뿐인 파일이 삭제되므로, `sync`는 해당 Target을 변경하기 전에 멈춥니다. `--force`나 `--dry-run`을 사용해도 마찬가지입니다. symlink 모드에서는 한 폴더가 다른 폴더 안에 있을 때도 멈춥니다(`target folder X overlaps the source Y`). 이 검사는 skill, agent, extras에 적용되며 전역 모드와 프로젝트 모드 모두에서 동작합니다.

**Solution:** Source에 별도의 폴더를 지정하세요. Source 링크를 실제 폴더로 바꾸고 파일을 그곳으로 옮기면 됩니다. 도구가 지금 폴더를 그대로 읽게 하려면 `skillshare target remove <name>`으로 Target을 제거하세요. extras는 `skillshare extras remove <name>`를 사용하세요.

`target entry X holds the source of that skill`과 `target file X is the same file as the source Y`는 같은 문제가 skill 하나 또는 파일 하나에서 발생했음을 나타냅니다.

---

### `source entry X links into the target folder Y`

**Cause:** symlink 모드에서 `sync`는 Target 폴더 전체를 Source를 가리키는 링크로 교체합니다. Source의 항목이 그 폴더 안의 내용을 가리키는 링크이므로, 링크가 가리키는 파일도 함께 삭제됩니다.

**Solution:** Source의 링크를 링크가 가리키는 파일로 바꾸거나, 해당 Target에 `merge` 또는 `copy` 모드를 사용하세요.

extension을 사용할 때 나타나는 `X is the source file itself, which the converted file would overwrite`도 해결 방법이 같습니다. 링크를 실제 파일로 바꾸세요. Target 폴더 자체가 링크라면 그 링크를 삭제하세요.

---

## Target Errors

### `invalid path: path does not exist`

**Cause:** skill 디렉터리가 아직 존재하지 않습니다.

**Solution:**
```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### `path doesn't end with 'skills' or 'skill'`

**Cause:** 경로가 관례를 따르지 않는다는 경고입니다.

**Solution:** 이것은 오류가 아니라 경고입니다. 경로가 의도한 것이라면 그대로 진행하거나, 수정하세요.
```bash
skillshare target add myapp ~/.myapp/skills  # 권장
```

### 대상 디렉터리에 기존 파일이 있음

**Cause:** Target에 덮어써질 수 있는 기존 파일이 있습니다.

**Solution:**
```bash
skillshare backup
skillshare sync
```

---

## Sync Errors

### `deleting a symlinked target removed source files`

**Cause:** symlink 모드에서 Target에 `rm -rf`를 실행했습니다.

**Solution:**
```bash
# git이 초기화되어 있다면
cd ~/.config/skillshare/skills
git checkout -- .
```

`skillshare restore`로는 파일을 되돌릴 수 없습니다. restore는 source가 아니라 Target 폴더에 쓰며, symlink 모드의 Target은 링크일 뿐이라 `backup`이 아무것도 저장하지 않기 때문입니다. 이런 삭제로부터 source를 지켜 주는 것은 Git뿐입니다. trash에는 skillshare가 직접 제거한 것(예: `uninstall`, `update --prune`)만 남고, 손으로 또는 링크를 통해 삭제한 것은 남지 않습니다.

**Prevention:** 수동 삭제 대신 `skillshare target remove`를 사용하세요.

### `sync` keeps showing the same changes {#sync-keeps-showing-the-same-changes}

**Cause:** 두 target이 서로 다른 `include`/`exclude` filter, `mode` 또는 `target_naming`으로 (두 target 모두 `symlink` 모드이면 폴더 전체를 링크하므로 필터와 이름 규칙은 영향을 주지 않습니다) 같은 폴더에 skill을 sync합니다. 매번 sync할 때마다 한 target의 설정대로 폴더를 다시 쓰고 다른 target의 결과를 되돌리므로(필터된 skill 추가나 제거, 이름 변경, 링크와 복사본 전환), 폴더가 안정되지 않습니다. `sync`가 해당 target을 알려줍니다:

```
! codex and universal sync skills to ~/.agents/skills with different settings, so each sync undoes the other
  keep one: skillshare target codex --skills=false
```

**Solution:** 한 target만 폴더에 쓰도록 하고 다른 target의 skills를 끄세요. 그 target의 agents, MCP 서버, 지침은 계속 관리되며, 도구는 여전히 공유 폴더의 skill을 읽습니다:

```bash
skillshare target codex --skills=false --dry-run
skillshare target codex --skills=false
```

대시보드의 **Sync** 페이지에도 같은 경고가 표시되며, 해당 target의 skill 동기화를 중지하는 버튼이 함께 제공됩니다. 두 target에 같은 filter, mode, target naming을 지정해도 해결됩니다.

그중 하나가 skill을 선언하지 않은 등록된 프로젝트의 target이면, 아무것도 쓰지 않지만 sync할 때마다 폴더를 prune하므로 `sync`는 이를 알립니다. 해결 방법은 다른 target을 멈추는 것입니다:

```
! app@claude syncs no skills to ~/work/app/.claude/skills, so each sync prunes what mine links there
  keep one: skillshare target mine --skills=false
```

등록된 프로젝트의 target(`<project>@<tool>`)에는 개별 skill 스위치가 없습니다. 프로젝트의 skills 설정이 모든 target에 적용되기 때문입니다. 이 경우 명령은 해당 도구만 프로젝트에서 빼는 `skillshare project edit <root> --target <나머지 도구>`이며, 그 target이 프로젝트의 유일한 target이면 `skillshare project edit <root> --no-skills`입니다.

### `sync seems stuck or slow`

**Cause:** skill 디렉터리에 큰 파일이 있습니다.

**Solution:** ignore 패턴을 추가하세요.
```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

### `no space left on device` / `ENOSPC` during sync

**Cause:** 무언가가 볼륨을 채우고 있습니다. 먼저 백업 디렉터리를, 그다음 Source를 확인하세요.

**Solution:**
```bash
df -h ~                                     # 볼륨이 꽉 찼는지 확인
du -sh ~/.local/share/skillshare/backups    # 백업 사용량
du -sh ~/.config/skillshare/skills          # Source 사용량
```

백업이 크다면 정리하세요 — 정리 작업은 각 `sync` 이후 자동으로 실행되지만, 그 전에 이미 커진 디렉터리는 필요할 때 수동으로 비울 수 있습니다.

```bash
skillshare backup --cleanup --dry-run   # 미리보기
skillshare backup --cleanup
```

볼륨이 100%로 꽉 차면, 약간의 공간이 확보되기 전까지 `rm`이 "Permission denied"로 실패할 수 있습니다. 먼저 큰 파일 하나를 지운 뒤 정리하세요.

**Source**가 크다면, 문제의 아티팩트는 여러분의 skill 안에 있습니다. 백업은 이를 복사하지 않지만 (symlink된 skill은 건너뜀), copy 모드의 모든 Target은 복사합니다. 런타임 캐시, 모델 가중치, 브라우저 프로필은 skill 트리 밖으로 옮기거나 `ignore:`로 제외하세요.

Backup 범위가 `.gitignore` 및 `ignore:`와 어떻게 다른지는 [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space)를 참고하세요.

---

### `the managed block of <source> in <target> was edited by hand`

보관할 변경 내용을 소스 파일에 복사한 다음 대상 파일에서 시작 및 끝 마커를 포함한 블록 전체를 삭제하고 다시 동기화하세요.

## Extras Errors {#extras-errors}

`prepend` 또는 `append` mode의 single-file extra에서 발생합니다. 이 mode는 source의 내용을 target 파일의 관리 블록에 유지합니다. [single-file extra](/docs/reference/commands/extras#single-file-extras)를 참고하세요.

### `the managed block of <source> in <target> was edited by hand`

**Cause:** 블록 마커 사이의 텍스트가 skillshare가 쓴 내용과 더 이상 일치하지 않습니다. `prepend`와 `append` mode에서 sync는 편집 내용을 덮어쓰지 않고 멈춥니다. target이 symlink이면 다른 mode로 전환한 뒤에도 sync가 멈춥니다. 백업에는 링크만 저장되기 때문입니다.

**Solution:** 편집 내용을 남기려면 source 파일에 복사하세요. 그런 다음 두 마커를 포함한 블록을 target에서 제거하고 다시 sync하세요. 이 방법은 모든 mode에서 동작합니다.

target이 `prepend` 또는 `append` mode인 공유 `AGENTS.md`의 경우 대시보드의 **AGENTS.md** 탭에서 처리할 수 있습니다. **수정 내용 반영**은 편집 내용을 공유 파일에 넣고, **수정 되돌리기**는 버립니다(프로젝트에서는 **블록을 …에 수집**과 **…으로 블록 다시 쓰기**). CLI나 config에서 이미 mode를 바꿨다면 먼저 같은 방법으로 되돌리세요.

```bash
skillshare extras <name> --mode append --target <path>   # 또는 prepend
```

### `<target> has a damaged managed block`

**Cause:** 블록 마커가 손으로 삭제되거나 변경되었습니다. 예를 들어 끝 마커 `<!-- /skillshare:extra -->`가 삭제된 경우입니다. skillshare가 블록과 사용자의 줄을 구분할 수 없으므로 해당 target의 sync, mode 변경, 복원이 모두 멈춥니다.

**Solution:** 빠진 마커를 되돌려 놓거나 시작 마커를 포함한 블록 전체를 삭제한 뒤 다시 sync하세요.

### `<target> ends inside an open code fence`

**Cause:** target 파일이 닫히지 않은 Markdown 코드 블록 안에서 끝납니다(짝이 없는 ```` ``` ```` 줄). 그 뒤에 덧붙인 블록은 코드로 읽힙니다.

**Solution:** target 파일의 코드 블록을 닫거나 해당 target에 `prepend`를 사용하세요.

### `<source> has lines that read as skillshare block markers`

**Cause:** source 파일에 코드 블록 밖의 `<!-- /skillshare:extra -->`처럼 블록 마커로 읽히는 줄이 있습니다. 블록 안에 쓰면 블록이 일찍 끝납니다.

**Solution:** 예시를 fenced 코드 블록 안에 넣거나 해당 줄을 바꾸세요.

---

## Git Errors

### `Could not read from remote repository`

**Cause:** SSH 키가 설정되지 않았거나, remote URL이 잘못되었습니다.

**Solution:**
```bash
# SSH 접근 확인
ssh -T git@github.com

# SSH가 설정되지 않았다면 대신 HTTPS 사용
git -C ~/.config/skillshare/skills remote set-url origin https://github.com/you/my-skills.git

# 또는 SSH 키 설정
ssh-keygen -t ed25519 -C "you@example.com"
# 그런 다음 공개 키를 GitHub → Settings → SSH keys에 추가
```

### `Remote may have newer changes`

**Cause:** Remote repository가 로컬보다 앞서 있습니다.

**Solution:**
```bash
skillshare pull   # 먼저 remote 변경 사항 받기
skillshare push   # 이제 push가 동작함
```

### `local changes must be pushed or stashed before pulling`

소스 저장소에 커밋하지 않은 변경 사항이 있습니다. 변경 사항을 검토하고 `skillshare push` 후 `skillshare pull`을 다시 실행하세요. 로컬에만 보관하려면 CLI에 표시된 저장소에서 `git stash -u`를 실행하고 pull 후 같은 위치에서 `git stash pop`을 실행하세요.

### `pull stopped: this machine and the remote both changed ...`

**Cause:** 동일한 파일이 두 머신에서 수정되었습니다. `pull`이 병합을 되돌렸으므로 저장소는 변경되지 않았습니다. `.metadata.json`만의 충돌은 자동으로 해결되므로 이 오류의 원인이 되지 않습니다.

**Solution:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # 병합을 다시 실행하고 충돌을 남겨 둠
# 충돌한 파일 수정
git add .
git commit --no-edit
skillshare push
skillshare sync
```

### `Git had no identity`

**Cause:** `skillshare init`이 source repo를 만들 때 git에 `user.name` / `user.email`이 없었습니다. skillshare는 commit이 가능하도록 해당 repo 자체 설정에 폴백(`skillshare@local`)을 기록합니다. repo 설정이 `git config --global`보다 우선하므로, 나중에 global identity를 설정해도 대체되지 않습니다.

직접 만든 repo는 변경하지 않습니다. skillshare는 최초 commit 한 번에만 폴백을 사용합니다.

**Solution:** 해당 repo에서 identity를 설정하세요(경로는 메시지에 표시된 것을 사용하세요. 아래는 기본값):
```bash
git -C ~/.config/skillshare/skills config user.name "Your Name"
git -C ~/.config/skillshare/skills config user.email "you@example.com"
```

또는 repo 설정을 제거하고 global identity를 사용하세요: `git -C ~/.config/skillshare/skills config --unset user.name`(`user.email`도 동일).

### `Git root mismatch`

**Cause:** `config.yaml`의 `git_root`가 git repo가 없는 scope 디렉터리를 가리키는데, 다른 scope 디렉터리에는 repo가 있습니다. 이는 `config.yaml`에서 `git_root`를 직접 편집하거나, 기존 repo가 `root`에 있을 때의 `skills`처럼 이미 다른 repo 안에 있는 디렉터리에 대해 `skillshare init --git-root <scope>`를 실행할 때 발생합니다. 후자의 경우 이 명령은 그곳에 새 repo를 만들지 않습니다. scope 전환은 "다른 디렉터리를 버전 관리하기 시작한다"는 의미이지, "기존 히스토리를 옮긴다"는 의미가 아닙니다. [`git_root`](/docs/reference/targets/configuration#git-root)를 참고하세요.

**Solution:** `git_root`를 되돌려 히스토리를 유지하거나, 새 repo를 시작하세요.
```bash
# 기존 repo를 히스토리와 함께 계속 사용: config.yaml에서 git_root를 되돌리기
#   git_root: <scope-that-has-the-repo>

# 또는 설정된 scope에 새 repo 시작 (히스토리 없음)
skillshare init --git-root <scope>
```

scope 디렉터리가 다른 repo 안에 있으면 오류에 `skillshare init` 옵션이 표시되지 않습니다. 그곳에서 새로 시작하려면 init 명령 전에 `git init "<scope-dir>"`를 실행하세요. 필요한 Git identity를 포함한 자세한 내용은 [Changing the scope after init](/docs/reference/targets/configuration#git-root)를 참고하세요.

### `tracked repository clone is missing`

**Cause:** tracked repo가 `.metadata.json`에 선언되어 있지만, 클론 디렉터리(예: `skills/_team-skills/`)가 로컬에 없습니다. 이는 tracked repo 디렉터리가 관리형 `.gitignore` 블록에 의도적으로 포함되어 있기 때문에, 새 머신에서 skillshare source repo를 클론한 뒤 자주 발생합니다.

**Solution:** 메타데이터로부터 누락된 tracked repo 클론을 다시 만드세요.
```bash
skillshare install
skillshare sync
```

Project mode의 경우:
```bash
skillshare install -p
skillshare sync -p
```

`status --json`, `check`, `update`, `doctor --json`은 이 상태를 보고하고 `skillshare install`을 제안합니다.

Global checkout을 수동으로 삭제해도 선언과 감사 승인 기록은 남습니다. 다시 사용하고 싶을 때만, 소스에 접근할 수 있고 대상 경로가 비어 있거나 [`.git` 없는 repo 파일](#tracked-files-without-git)이 있는 상태에서 복원하세요. 소스에 접근할 수 없어도 선언을 제거할 수 있습니다.

```bash
skillshare uninstall _team-skills -g
```

일반 폴더나 비 checkout 링크가 경로를 차지한다면 `devops/_team-skills`처럼 `_`가 포함된 기록된 전체 정식 이름을 쓰세요. tracked 선언인 동안에는 메타데이터만 제거하며 해당 항목과 `.gitignore`는 유지되고 복원할 휴지통 항목도 생기지 않습니다. `install` 등 reconcile이 따라가는 비 checkout 링크를 탐색한 후에는 일반 기록이 되어 일반 uninstall이 해당 항목을 휴지통으로 옮깁니다. [uninstall](../reference/commands/uninstall.md)을 참고하세요.

### `files are here, Git data (.git) is missing` {#tracked-files-without-git}

**Cause:** tracked repo의 파일은 이 머신에 있지만 `.git`이 없습니다. 보통 Syncthing 같은 파일 동기화 도구가 파일만 복사했을 때 발생합니다.

**Solution:** `skillshare install -g`를, 프로젝트에서는 `skillshare install -p`를 실행하세요. 파일이 upstream과 일치하면 파일을 다시 쓰지 않고 `.git`을 추가합니다.

`files differ from upstream: ...`로 중단되면 아무것도 바뀌지 않은 상태입니다. 표시된 파일을 upstream과 일치시킨 뒤 다시 실행하세요. 하위 디렉터리에서 설치한 repo라면 파일을 repo 전체와 일치시키지 말고 `skillshare install <url>//<subdir> --track --name <name> --force`로 다시 설치하세요. [`.git` 없이 동기화된 파일](../understand/tracked-repositories.md#files-without-git)을 참고하세요.

### `nested git repositories must be disabled first`

**Cause:** `git_root`가 가리키는 폴더에서, Git이 무시하지 않는 하위 디렉터리(예: 직접 clone한 skill)가 자체 `.git`을 가지고 있습니다. Git은 이를 **빈 submodule**로 업로드해 조용히 파일을 누락시키므로, 각 중첩 repo가 비활성화될 때까지 `commit`/`push`가 중단됩니다. `--track`으로 설치한 tracked repo는 관리되는 `.gitignore` 블록에 등록되므로, 이미 커밋된 경우가 아니라면 건너뜁니다. `.gitmodules`에 선언된 submodule도 건너뜁니다.

**Solution:**
```bash
# 보고된 각 중첩 repo 비활성화 (되돌릴 수 있음 — 이름을 다시 바꾸면 재활성화됨)
mv <git root>/<dir>/.git <git root>/<dir>/.git.disabled
```
또는 웹 UI의 Git Sync 페이지에서 원클릭으로 비활성화하세요. skillshare는 또한 머신별 경로를 담고 있는 `config.yaml`을 root-scope repo에서 자동으로 제외합니다.

### `refusing to commit: this would delete N file(s)` {#source-moved-out-of-git}

**Cause:** Source(skills, agents, extras 또는 `sources.mcp`가 가리키는 `mcp.yaml`)를 Git repo 밖으로 옮겼습니다. Git은 이전 파일이 삭제된 것으로 보기 때문에, 커밋하면 repo에서 파일이 제거되고 다른 머신에서도 다음 `pull` 때 사라집니다. `commit`과 `push`는 아무것도 stage하지 않고 중단되며, 기존 설정에서 실행한 `init --remote`는 커밋을 건너뜁니다.

**Solution:** 여기에 계속 백업하려면 원래 위치로 되돌리고(링크가 남아 있으면 교체), `config.yaml`의 경로를 변경했다면 되돌리세요. 더 이상 여기에 백업하지 않으려면 오류 마지막에 표시된 두 명령을 실행하세요. 원래 위치에 링크가 남아 있으면 `push`가 그 링크를 업로드하므로, 먼저 오류에 나온 경로를 끝에 슬래시 없이 `.gitignore`에 추가하고 표시된 `git rm -r --cached` 명령을 실행하세요. `git commit -a`는 추적 중인 파일의 다른 변경 사항도 모두 커밋합니다. 옮긴 파일은 그대로 유지되지만, 다른 머신에서는 다음 `pull` 때 이전 파일이 사라집니다. 이후 `push`는 성공하며 해당 Source를 백업하지 않는다고 경고합니다(옮긴 `mcp.yaml`에는 경고하지 않습니다).

### `Invalid git_root`

**Cause:** `config.yaml`의 `git_root`가 인식되지 않는 값(예: 오타)으로 설정되어 있습니다.

**Solution:** `skills`, `agents`, `extras`, `root` 중 하나를 사용하거나, 비워 두세요 (기본값은 `skills`).

---

## Install Errors

### `already exists. To overwrite, run the same install again with --force`

**Cause:** 동일한 이름의 skill이 이미 설치되어 있습니다.

**Solution:**
```bash
# 기존 skill 업데이트
skillshare install <source> --update

# 또는 강제로 덮어쓰기
skillshare install <source> --force
```

`--update`는 설치된 skill이 같은 source에서 온 경우에만 동작합니다. 직접 만든 skill을 유지하려면 `--name`으로 다른 이름을 지정해 설치하세요.

### `git failed (exit 128): repository not found or authentication required`

**Cause:** repository URL이 잘못되었거나, repo가 존재하지 않거나, 인증이 누락되었습니다.

이제 skillshare는 원시 종료 코드 대신 흔한 git 실패에 대한 실행 가능한 오류 메시지를 제공합니다. 오류 메시지에는 제안이 포함됩니다.

```
Error: git failed (exit 128): repository not found or authentication required
```

토큰을 사용했지만 거부된 경우:

```
Error: git failed (exit 128): authentication token was rejected — check permissions and expiry
```

**Solution:** 아래의 인증 옵션을 참고하세요.

### `Authentication failed` / `Access denied`

**Cause:** HTTPS 자격 증명이 없거나, 만료되었거나, 잘못된 토큰 유형입니다.

**Solution — Option 1: 토큰 환경 변수 설정:**

```bash
# GitHub
export GITHUB_TOKEN=ghp_xxxx

# GitLab (반드시 Personal Access Token, 접두사 glpat-)
export GITLAB_TOKEN=glpat-xxxx

# Bitbucket
export BITBUCKET_TOKEN=your_app_password
```

**Windows (PowerShell):**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxx"

# 영구 설정 (재시작 후에도 유지)
[Environment]::SetEnvironmentVariable("GITLAB_TOKEN", "glpat-xxxx", "User")
```

**Solution — Option 2: SSH URL 사용:**
```bash
skillshare install git@github.com:team/private-skills.git
skillshare install git@gitlab.com:team/skills.git
skillshare install git@bitbucket.org:team/skills.git
```

**Solution — Option 3: Git credential helper:**
```bash
gh auth login          # GitHub CLI
git credential approve # 또는 플랫폼별 credential manager
```

**Required token permissions:**

| Platform | Token type | Scopes / Permissions |
|----------|-----------|---------------------|
| GitHub | Personal Access Token (`ghp_`) | `repo` (private repo), 없음 (public) |
| GitLab | Personal Access Token (`glpat-`) | `read_repository` + `write_repository` |
| Bitbucket | Repository Access Token | Read + Write |
| Bitbucket | App Password + `BITBUCKET_USERNAME` | Repositories: Read + Write |

:::warning GitLab token types
**Personal Access Token** (`glpat-`)만 git 작업에 사용할 수 있습니다. Feed Token(`glft-`)은 git 접근 권한이 **없습니다**.
:::

[Environment Variables](/docs/reference/appendix/environment-variables#git-authentication)와 [Private Repositories](/docs/reference/commands/install#private-repositories)를 참고하세요.

### `SSL certificate problem` / `certificate verification failed`

**Cause:** Git 서버가 자체 서명 인증서 또는 시스템이 신뢰하지 않는 내부 CA를 사용합니다. self-hosted GitLab, Gitea, Gogs 인스턴스에서 흔합니다.

**Solution — Option 1: Custom CA bundle (권장):**
```bash
export GIT_SSL_CAINFO=/path/to/company-ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**Solution — Option 2: 대신 SSH 사용 (SSL을 완전히 회피):**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

**Solution — Option 3: SSL 검증 비활성화 (권장하지 않음):**
```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

:::warning
SSL 검증 비활성화는 보안 위험입니다. Option 1 또는 2를 사용하세요.
:::

[Environment Variables — Git SSL / TLS](/docs/reference/appendix/environment-variables#git-ssl--tls)를 참고하세요.

### `this repository keeps large files in Git LFS, which is not installed on this computer`

**Cause:** 이 저장소는 동영상 같은 큰 파일을 [Git LFS](https://git-lfs.com)로 저장합니다. Git 설정이 이 파일들을 Git LFS로 내려받도록 요구하지만 `git-lfs`가 설치되어 있지 않아 다운로드가 멈춥니다.

**Solution:** Git LFS를 설치한 뒤 다시 설치하세요.

```bash
brew install git-lfs        # macOS
sudo apt install git-lfs    # Debian / Ubuntu
```

Git for Windows에는 Git LFS가 포함되어 있습니다.

메시지가 *could not be downloaded*라면 Git LFS는 설치되어 있지만 저장소의 스토리지가 다운로드를 거부한 것입니다. 예를 들어 소유자의 Git LFS 용량이 소진된 경우입니다. 나중에 다시 시도하거나 저장소 소유자에게 문의하세요.

### `no skill found in <path>, so nothing was installed`

**Cause:** Source에 유효한 SKILL.md 파일이 없습니다.

**Solution:** Source 경로가 올바르며 skill 디렉터리를 가리키는지 확인하세요.

---

## Update Errors

### `your commits conflict with upstream in ...` (tracked 저장소)

**Cause:** tracked 저장소에 직접 만든 커밋이 있고, upstream이 같은 줄을 변경했습니다. `update`는 아무것도 변경하지 않고 오류로 종료합니다. `--force`는 커밋을 유지하므로 같은 충돌에서 멈춥니다.

**Solution:** 메시지에 나온 폴더에서 git으로 병합하세요:
```bash
cd ~/.config/skillshare/skills/_repo-name
git pull --no-rebase
# 충돌한 파일을 수정한 뒤
git add . && git commit --no-edit
```

### `the installed commit is not on the upstream branch ...` (tracked 저장소)

**Cause:** Upstream이 히스토리를 다시 썼거나 `skills.lock.json`이 다른 브랜치의 커밋을 고정하고 있어, 두 버전이 충돌합니다. 저장소에 직접 만든 커밋은 없습니다. 병합은 되돌려졌습니다.

**Solution:** 저장소를 새 upstream 버전으로 옮기세요. 커밋하지 않은 변경 사항도 버려지며, 감사에서 발견된 문제가 있어도 설치됩니다:
```bash
skillshare update _repo-name --force
```

### `checked out <branch>, tracking <branch>` (tracked 저장소)

**Cause:** tracked 저장소의 체크아웃이 기록된 브랜치가 아닌 다른 브랜치이거나 detached HEAD 상태입니다. pull하면 upstream이 현재 체크아웃한 브랜치에 병합되므로, `update`는 해당 저장소를 건너뛰고 `--force`를 써도 오류로 종료합니다. `check`도 같은 이유를 보고합니다.

**Solution:**
```bash
cd ~/.config/skillshare/skills/_repo-name
git switch main   # "tracking" 뒤에 나온 브랜치
skillshare update _repo-name
```

:::tip
`skillshare update`와 `skillshare install`은 이제 원시 종료 코드 대신 git 실패(인증, SSL, 갈라진 브랜치)에 대한 실행 가능한 오류 메시지를 보여줍니다.
:::

---

## Audit Errors

### `blocked by security audit (use --force to override)`

탐지 결과가 차단 기준(기본값 `CRITICAL`)에 도달했습니다. 다시 시도하기 전에 소스에서 표시된 파일과 줄을 확인하세요. 로컬 폴더라면 `skillshare audit /path/to/skill`을 실행하세요.

### `HIGH: Hidden zero-width Unicode characters detected`

**Cause:** skill에 보이지 않는 유니코드 문자가 포함되어 있으며, 이는 복사-붙여넣기 흔적이거나 의도적인 난독화일 수 있습니다. 두 이모지 사이의 zero-width joiner(가족 같은 이모지를 조합할 때 쓰임)는 보고하지 않습니다([Audit Engine](/docs/understand/audit-engine) 참고).

**Solution:** 숨겨진 문자를 표시하는 에디터에서 파일을 열어 제거하거나, Source를 신뢰한다면 강제 설치하세요.

### `audit scan failed`

**Cause:** audit를 실행할 수 없었습니다. 예를 들어 `audit-rules.yaml`을 파싱할 수 없거나 패턴 중 하나를 컴파일할 수 없는 경우입니다. 오류 메시지에 해당 파일이 표시됩니다. `install`은 skill, agent, tracked repository 설치를 거부하고 설치한 내용을 제거합니다. `update`와 `upgrade --skill`은 설치된 복사본을 유지합니다. `--force`로는 해결되지 않습니다. `--force`는 findings를 수락하는 옵션인데, 실행되지 않은 스캔에는 수락할 findings가 없습니다.

**Solution:** 오류에 표시된 파일을 수정하세요([audit rules](/docs/reference/commands/audit-rules) 참고). Source를 신뢰한다면 스캔 없이 설치할 수 있습니다.

```bash
skillshare install <source> --skip-audit
```

---

## Upgrade Errors

### `couldn't check for a newer version`

**Cause:** skillshare가 github.com(PyPI로 설치한 경우 PyPI)에서 최신 버전을 읽지 못했습니다. `CLI` 행에 표시되면 CLI 버전은 그대로이고 명령은 실패로 끝납니다. `Skill` 행에만 표시되면 내장 스킬은 그대로이고 명령은 성공합니다.

**Solution:** 네트워크 연결을 확인한 뒤 `skillshare upgrade`를 다시 실행하세요.

v0.39.0까지의 버전은 `(rate limited)`도 표시하고 오류 없이 종료합니다. 이 버전들은 GitHub API를 사용하는데, 토큰이 없으면 네트워크당 한 시간에 60번만 조회할 수 있습니다. 이번 업그레이드에 토큰을 사용하거나, 이 제한이 없는 설치 스크립트를 다시 실행하세요.

```bash
# 옵션 1: GitHub 토큰 사용 (scope 필요 없음)
GITHUB_TOKEN=ghp_your_token_here skillshare upgrade

# 옵션 2: 설치 스크립트 실행 (기본 위치는 ~/.local/bin, INSTALL_DIR로 다른 폴더 지정 가능)
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

```powershell
# Windows에서의 옵션 2 (PowerShell)
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

---

## Skill Errors

### `skill not appearing in AI CLI`

**Causes:**
1. skill이 동기화되지 않음
2. 잘못된 SKILL.md 형식
3. AI CLI 캐싱

**Solutions:**
```bash
# 1. 동기화
skillshare sync

# 2. 형식 확인
skillshare doctor

# 3. AI CLI 재시작
```

### Antigravity does not load synced skills {#antigravity-does-not-load-synced-skills}

**Cause:** Antigravity 앱의 skill scanner는 **실제 디렉터리**만 탐색합니다 — symlink는 건너뜁니다. skillshare의 기본 `merge` 모드는 skill마다 하나의 symlink를 생성하므로(Windows에서는 NTFS junction), 어느 것도 인식되지 않습니다. Windows에서는 `Incorrect function` 오류로 나타나며, macOS와 Linux에서는 skill이 조용히 사라진 것처럼 보입니다.

이는 skillshare의 버그가 아니라 Antigravity 측의 제약입니다. `antigravity` target(앱, `~/.gemini/config/skills`)에만 해당하며, 독립 실행형 `agy` CLI는 `~/.gemini/antigravity-cli/skills`를 읽는 별도의 `antigravity-cli` target입니다. 두 가지 우회 방법이 있습니다.

**Option 1 — Target을 `copy` 모드로 전환**

```bash
skillshare target antigravity --mode copy
skillshare sync --force
```

symlink 대신 실제 디렉터리가 작성됩니다. Trade-off: Source skill을 편집한 뒤 `skillshare sync`를 다시 실행해야 합니다.

**Option 2 — Antigravity가 Source 디렉터리를 가리키게 하기**

Antigravity에서: **Settings → Customizations → Skill Custom Paths → "+ Add"**로 이동한 뒤, skillshare Source의 **절대** 경로(예: `/Users/you/.config/skillshare/skills`)를 입력하세요. `~` 축약형은 확장되지 않으므로 전체 경로가 필요합니다.

어느 방법을 쓰든, skill을 다시 불러오려면 Antigravity를 재시작하세요.

### Sync 후 Forge의 설정, provider, skill이 사라짐 {#forge-lost-settings}

**Cause:** 이전 버전의 skillshare가 `~/forge`를 만들었습니다. Forge는 `~/forge`가 있으면 `~/.forge` 대신 그 폴더를 사용합니다. 삭제된 것은 없으며, 파일은 `~/.forge`에 그대로 있습니다.

skillshare가 `~/forge`를 만든 경우에만 해당합니다. Forge에서 원래부터 `~/forge`를 사용해 왔다면 그대로 두세요. 나중에 `forge config migrate`로 `~/.forge`로 옮겼다면 다음 sync 전에 2~4단계를 진행하세요. 그러지 않으면 그 sync 때 `~/forge`가 다시 만들어질 수 있습니다.

**Solution:**

1. `~/forge`의 이름을 바꾸세요. Forge가 더 최근의 대화나 로그인 정보를 저장했을 수 있으므로 삭제하지 마세요.
2. `~/.config/skillshare/config.yaml`에서 forgecode의 skills 경로를 `~/forge/skills`에서 `~/.forge/skills`로 바꾸세요. 홈 디렉터리의 전체 경로로 적혀 있을 수도 있습니다. 바꾸지 않으면 다음 sync 때 `~/forge`가 다시 만들어집니다.
3. Forge와 `AGENTS.md`를 공유한다면 `extras`에 있는 해당 `path`도 `~/forge`에서 `~/.forge`로 바꾸세요.
4. 다시 sync하세요.

```bash
skillshare sync -g
```

`extras`의 경로를 바꿨다면 `skillshare sync extras -g`도 실행하세요.

### `duplicate skill names`

한 대상에서 두 skill이 같은 이름으로 해석됩니다. `prefixed` 모드에서는 원래 이름이 달라도 충돌할 수 있습니다. 로컬 skill의 이름을 바꾸거나 `include`와 `exclude` 필터를 사용하세요. 추적 중인 skill은 필터를 사용하세요. `prefixed` 모드에서만 `--name`으로 저장소를 다시 추적하여 접두사를 바꾸세요.

```yaml
# 옵션 1: 폴더와 SKILL.md의 이름을 함께 변경
name: team-a-skill-name

# 옵션 2: 필터로 라우팅 (global config)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]

# 옵션 2: 필터로 라우팅 (project config)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

:::tip
필터가 이미 중복 항목을 분리하고 있다면, sync는 이에 대해 아무것도 출력하지 않습니다 — 별도 조치가 필요 없습니다.
전체 문법은 [Target Filters](/docs/reference/targets/configuration#include--exclude-target-filters)를 참고하세요.
:::

---

## Agent Errors

### Warning: `No agents folder: <targets>`

**Cause:** `skillshare sync --all`, `skillshare sync agents` 또는 `skillshare project add`, `edit`, `sync`를 실행했는데, 하나 이상의 Target이 agents 디렉터리를 정의하지 않았습니다. 내장 agent 경로를 가진 것은 [Agents — Supported Targets](/docs/understand/agents#supported-targets)에 나열된 Target뿐이며, 다른 Target은 건너뜁니다.

**Solutions:**

1. 해당 Target에 agent가 필요 없다면 경고를 무시하세요.
2. `config.yaml`의 Target에 `agents:` 하위 키를 추가해 agent sync를 활성화하세요.

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

그런 다음 `skillshare sync agents`를 다시 실행하세요.

3. [`skillshare project`](/docs/reference/commands/project)로 등록한 프로젝트에서는 경고는 어떤 도구에도 project agents 폴더가 없어 agents가 갈 곳이 없다는 뜻입니다. 이 도구들의 폴더는 내장되어 있어 `config.yaml`로 추가할 수 없습니다. 경고를 그대로 두거나, `skillshare project edit <name> --target ...`로 해당 도구를 제외하거나, `--no-agents`로 agents를 끄세요.

### `backup is not supported in project mode (except for agents)`

**Cause:** `agents` 필터 없이 `skillshare backup -p` (또는 `skillshare backup -p <target>`)를 실행했습니다. Project mode에서는 agent 백업만 지원됩니다 — skill 백업은 global 전용입니다.

**Solution:** `agents` 위치 인자를 추가하거나 `--all`을 사용하세요.

```bash
skillshare backup -p agents          # Project agent target
skillshare backup -p agents claude   # 특정 Target
skillshare backup -p --all           # 위와 동일 (agent로 좁혀짐)
```

`restore`에도 동일한 규칙이 적용됩니다: `restore is not supported in project mode (except for agents)`.

### `invalid agent name`

프로젝트의 `config.yaml`에서 에이전트 항목을 확인하세요. 개별 에이전트 이름은 비워 두거나 점으로 시작할 수 없고 슬래시나 역슬래시를 포함할 수 없습니다. 폴더는 `group`에 지정하세요.

### `source was lost by an earlier update; reinstall this agent` {#agent-source-lost}

**원인:** 이전 버전의 `update agents`는 agent에 기록된 source를 `/agents/<name>.md`로 바꾸고 repository URL을 잃었습니다([#777](https://github.com/runkids/skillshare/issues/777)). repository가 없으므로 이 agent는 확인하거나 업데이트할 수 없습니다.

**해결:** repository에서 agent를 다시 설치하면 source가 올바르게 기록됩니다:

```bash
skillshare install <repo> --kind agent --all --force
```

### `.agentignore` patterns not taking effect

**Causes:**

1. 파일이 잘못된 위치에 있습니다. agents source root에 있어야 합니다: `~/.config/skillshare/agents/.agentignore` (global) 또는 `.skillshare/agents/.agentignore` (project).
2. 패턴이 예상과 다른 세그먼트와 일치합니다 — 이 파일은 [gitignore 문법](https://git-scm.com/docs/gitignore)을 사용합니다.

**Solution:** `skillshare doctor`로 파일 경로를 확인하고 패턴을 다시 점검하세요. 패턴은 `.md`를 포함한 agent 파일 경로와 매칭됩니다. `draft-*`는 `draft-experiment.md`와 일치하지만, 직접 쓴 `draft-experiment` 줄은 아무것과도 일치하지 않습니다. CLI가 항목을 대신 작성하게 하려면 `skillshare disable <agent> --kind agent`를 사용하세요. `.md`는 CLI가 붙여 줍니다.

---

## Plugin Errors {#plugin-errors}

### `<agent> CLI is not installed or not on PATH` {#plugin-cli-not-on-path}

**Cause:** Plugin 명령은 Skillshare가 실행되는 머신에서 Agent의 네이티브 CLI(`claude`, `codex` 등)를 실행하는데, 그 CLI를 찾지 못했습니다. 예약 작업이나 서비스에서 시작한 dashboard는 터미널보다 `PATH`가 짧은 경우가 많습니다.

**Solutions:**

1. 해당 머신에 Agent의 CLI를 설치하세요.
2. 이미 설치되어 있다면, Skillshare를 시작하는 쪽(예: 예약 작업의 환경)의 `PATH`에 그 디렉터리를 추가하세요.
3. [account target](/docs/reference/commands/plugin#accounts)이라면 대신 `cli`에 실행 파일의 절대 경로를 설정할 수 있습니다.

### `Codex CLI not found on the machine running Skillshare` {#plugin-codex-not-found}

**Cause:** Skillshare가 `PATH`, Homebrew 폴더, Codex 데스크톱 app 안에서 Codex CLI를 찾았지만 찾지 못했습니다. 메시지에 찾아본 모든 위치가 표시됩니다.

**Solutions:**

1. 해당 머신에 Codex app 또는 Codex CLI를 설치하세요.
2. Codex가 다른 곳에 있다면 Skillshare를 시작하는 환경(예: 예약 작업)에서 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)를 그 경로로 설정하세요. 이 설정은 해당 머신에만 남으므로 다른 OS와 공유하는 config에는 영향을 주지 않습니다.

### `<agent> timed out or was cancelled` {#plugin-agent-timeout}

**Cause:** Skillshare는 Agent CLI 호출이 3분을 넘으면 중단합니다. Codex라면 플러그인 카탈로그 다운로드가 원인일 수 있습니다. 캐시가 3시간보다 오래되면 `codex plugin list`가 카탈로그 전체를 다시 다운로드하며, 중간에 멈춘 다운로드는 아무것도 저장하지 않습니다.

플러그인 추가, sync, check, update, 제거는 이 카탈로그를 읽지 않습니다. 단, 대상 플러그인 중에 Codex 자체의 `openai-curated-remote` marketplace에서 온 것이 있거나 Codex가 marketplace를 하나씩 나열하지 못하는 경우는 예외입니다. `plugin list`, `plugin inspect`, 플러그인 TUI의 목록과 가져오기 화면, dashboard의 Plugins 페이지는 Skillshare 밖에서 설치된 항목도 표시하므로 계속 카탈로그를 읽습니다.

**Solutions:**

1. Codex라면 터미널에서 `codex plugin list --json`을 실행하고 끝날 때까지 기다리세요. 터미널에서는 시간 제한이 없습니다. Codex 계정이라면 카탈로그 캐시가 계정마다 따로 있으므로 먼저 `CODEX_HOME`을 해당 폴더로 설정하세요. 그런 다음 3시간 안에 다시 시도하세요. 터미널에 `codex` 명령이 없으면 Codex 데스크톱 앱에 포함된 CLI를 전체 경로로 실행하세요. 위치는 [Skillshare가 검색하는 위치](/docs/reference/appendix/environment-variables#skillshare_codex_cli)에 있습니다.
2. 다른 Agent라면 터미널에서 해당 CLI를 실행해 무엇을 기다리는지 확인하세요.

### `The native marketplace X is gone` {#plugin-marketplace-gone}

이 머신에는 로컬 가져오기 기록이 있지만 원래 marketplace가 등록되어 있지 않습니다. Skillshare는 작업을 건너뜁니다. 기록만으로는 검토된 재설치 소스가 되지 않습니다. 네이티브 클라이언트에서 marketplace를 복원하고 플러그인을 설치하거나 업데이트하세요. 다시 연결해야 하면 선언된 패키지 이름으로 로컬 ID를 가져옵니다. 또는 해당 Agent 연결을 제거하고 소스에서 다시 추가하세요. 다른 머신에 로컬 기록이 없으면 가져오기가 필요하다고 표시하고 sync가 건너뜁니다. 그 머신에서 네이티브로 설치한 뒤 선언된 패키지 이름으로 로컬 ID를 가져오세요. Claude 또는 Codex plugin은 대신 [네이티브 ID를 공유](/docs/reference/commands/plugin#native-ids)하면 sync가 각 머신에 설치합니다.

---

## Command Errors

### `unknown option: ...` / `unexpected argument: ...` {#unknown-option}

**Cause:** 명령에 그 옵션이나 인수가 없습니다. 0.38.9 이전에는 일부 명령이 이를 무시하고 그대로 실행했으므로, 전에 동작하던 스크립트가 여기서 멈출 수 있습니다. 예를 들어 `skillshare sync --dryrun`은 실제로 sync했고, `skillshare sync claude`는 모든 target을 sync했습니다.

**Solution:** 제거하거나 올바르게 고치세요. 사용할 수 있는 옵션은 명령에 `--help`를 붙여 확인할 수 있습니다.

---

## Binary Errors

### `integration tests cannot find the binary`

**Cause:** 바이너리가 빌드되지 않았거나 경로가 잘못되었습니다.

**Solution:**
```bash
go build -o bin/skillshare ./cmd/skillshare
# 또는 설정
export SKILLSHARE_TEST_BINARY=/path/to/skillshare
```

---

## Still Having Issues?

체계적인 디버깅 접근법은 [Troubleshooting Workflow](./troubleshooting-workflow.md)를 참고하세요.
