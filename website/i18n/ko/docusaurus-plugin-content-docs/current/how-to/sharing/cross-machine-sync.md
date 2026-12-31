---
sidebar_position: 4
---

# Cross-Machine Sync

git을 사용해 여러 컴퓨터에서 Skill을 동기화합니다.

## 개요

```mermaid
flowchart LR
    subgraph A["Machine A (Work)"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source (git)"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub Remote"]

    subgraph B["Machine B (Home)"]
        B_SRC["Source (git)"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## 머신 간에 이동하는 것 {#what-moves}

`push`와 `pull`은 git root 디렉터리 안의 파일만 버전 관리합니다. `config.yaml`은 이 repository에 절대 포함되지 않습니다. 기본 `skills` scope에서는 repo 밖에 있고, `root` scope에서는 ignore됩니다. 각 머신은 자신만의 `config.yaml`을 유지하므로, 새 머신은 `init`이 그 머신에서 감지한 도구와 기본 경로로, Target 필터 없이 시작합니다.

| 리소스 | 저장 위치 | `push` / `pull`로 이동 여부 |
|---|---|---|
| Skills | Skills source | `git_root: skills`(기본값) 또는 `root`일 때 |
| Agents | Agents source | `git_root: agents` 또는 `root`일 때 |
| Extras | Extras source | `git_root: extras` 또는 `root`일 때 |
| `.skillignore`와 각 Skill의 `targets` 필드 | Skills source | Skill과 함께 이동 |
| Targets, 그 경로, sync mode, `include` / `exclude` 필터, `extras:` 정의 | `config.yaml` | 아니요 |
| MCP 서버 | `config.yaml`, 또는 `sources.mcp`가 지정한 파일 | 그 파일이 repository 안에 있을 때만 |
| Plugins | `config.yaml`의 `plugins:` | 아니요 |
| Hooks | `config.yaml`의 `hooks:` | 아니요 |

### 필터 {#filters}

어떤 Skill이 어떤 도구에 도달할지를 정하는 규칙은 두 곳에 있으며, 첫 번째만 이동합니다:

- **저장소 안:** `.skillignore`와 Skill의 `SKILL.md`에 있는 `targets` 필드. 저장소를 pull하는 모든 머신이 이를 따릅니다.
- **각 머신:** `config.yaml`에 있는 각 Target의 `include` / `exclude` 패턴과 `.skillignore.local`. 설정한 머신에서만 적용되므로, 필요한 머신마다 다시 설정하세요. [새 머신의 Target과 필터](#second-machine-filters)를 참고하세요.

문법과 규칙이 적용되는 순서는 [필터링 레퍼런스](/docs/reference/filtering)에 있습니다.

---

## 첫 번째 머신 설정

### 대화형 (안내 프롬프트)

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### 비대화형 (프롬프트 없음)

```bash
# 원격에 이미 Skill이 있는 경우 (또는 새 Source로 시작)
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# 기존 Claude Skill이 있는 첫 번째 머신: init 중에 가져오기
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

이 명령은:
1. Source 디렉터리를 생성합니다
2. 초기 커밋과 함께 git을 초기화합니다
3. Remote를 추가합니다
4. Target을 자동으로 감지하고 설정합니다

선택 사항 (설정 후 추가 AI CLI를 설치한 경우에만):

```bash
skillshare init --discover
```

그런 다음 Skill을 push하세요:
```bash
skillshare push
```

:::tip 이미 초기화했나요?
기존 설정에 Remote를 추가하세요:
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
초기 설정 이후에도 동작합니다. Remote를 추가하고, 이 머신에 아직 Skill이 없으면 저장소의 Skill을 pull합니다.
:::

---

## 두 번째 머신 설정 {#second-machine-setup}

`skillshare init`을 실행하고 **Connect my existing skillshare repo**를 선택한 뒤 저장소 URL을 붙여넣습니다:

<p>
  <img src="/img/init-connect-demo.png" alt="기존 저장소에 연결하는 skillshare init" width="720" />
</p>

URL을 직접 전달할 수도 있습니다:

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init은 아무것도 쓰지 않고 먼저 저장소를 확인한 뒤 pull합니다. 수동으로 `git clone`할 필요가 없습니다.

:::info 내부적으로 일어나는 일
1. 저장소를 임시 폴더에 clone해 Skill 수를 세고 구조를 판단합니다: `--git-root root`로 push한 폴더 전체인지, `skills/` 폴더 안의 Skill인지
2. 이 머신에서 저장소와 이름이 같은 Skill은 저장소 버전을 사용합니다. 이 머신에만 있는 Skill은 유지되고 다음 `skillshare push` 때 저장소에 추가됩니다
3. 확인 후: source를 만들고 git을 초기화하고 Remote를 추가한 뒤 원격 브랜치로 재설정하고 추적을 설정합니다
4. 이 머신에서 감지된 도구를 설정하고 첫 sync를 제안합니다. 터미널이 없으면 묻지 않고 그 sync를 실행합니다
:::

수동 제어를 선호한다면:

```bash
# 직접 clone한 다음, 기존 Source로 init
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

### 새 머신의 Target과 필터 {#second-machine-filters}

저장소에는 `config.yaml`이 포함되지 않으므로, `init`은 이 머신에서 감지한 도구를 `include` / `exclude` 필터 없이 설정합니다. 그러면 첫 sync는 모든 Skill을 각 도구로 보냅니다. 단, `.skillignore`나 Skill의 `targets` 필드에서 달리 지정한 경우는 제외됩니다. 아직 설정이 없는 머신에서는 `init --remote`가 pull하기 전에 이를 알려 줍니다:

```text
Remote   git@github.com:you/my-skills.git (12 skills → this machine)
         config.yaml is not pulled: targets, paths, include/exclude filters
```

위의 수동 `git clone` 방법도 이 줄이 표시되지 않을 뿐 같은 상태로 시작합니다.

다른 머신에서 도구가 받는 Skill을 제한하고 있다면, 여기에도 같은 필터를 설정하세요. 가장 간단한 방법은 첫 sync 후에 하는 것입니다. 필터를 하나씩 추가하고 `skillshare sync`를 다시 실행하세요.

```bash
skillshare target claude --add-exclude "work-*"
skillshare sync
```

merge와 copy 모드에서는 `sync`가 필터에서 제외되는 Skill에 대해 그 도구에 넣었던 것을 제거합니다. 도구 안에서 편집한 복사본은 유지되고 목록에 표시됩니다. symlink 모드는 폴더 전체를 연결하므로 target 필터가 효과가 없습니다.

처음부터 그 Skill들이 도구에 들어가지 않게 하려면, 첫 sync 전에 필터를 설정하세요:

- **프롬프트가 있는 경우:** "Sync to N tools now?"에 **No**로 답하고, 필터를 추가한 뒤 `skillshare sync`를 실행하세요.
- **터미널이 없는 경우:** 첫 sync 전에 아무것도 묻지 않습니다. Target 없이 시작한 다음, Target과 필터를 직접 추가하세요:

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-targets
skillshare init --discover --select claude,cursor
skillshare target claude --add-exclude "work-*"
skillshare sync
skillshare sync agents   # 저장소에 agent가 있는 경우
```

직접 실행하는 첫 sync는 `init`이 실행하는 것보다 하는 일이 적습니다. agent는 `skillshare sync agents`에 맡기고, 도구에 이미 있는 Skill 폴더는 저장소의 복사본과 동일하더라도 그대로 둡니다. `sync`가 그런 폴더를 목록으로 보여 주며, `skillshare sync --force`를 실행하면 도구의 폴더를 백업한 뒤 저장소 버전으로 바꿉니다.

---

## 일상 워크플로

### Machine A: 변경 후 push

```bash
# Skill 편집 (심볼릭 링크를 통해 변경 사항이 즉시 반영됩니다)
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# 선택 사항: push 없이 로컬 체크포인트 생성
skillshare commit -m "Update my-skill"

# 공유할 준비가 되면 Remote에 push
skillshare push -m "Update my-skill"
```

### Machine B: pull 후 sync

```bash
skillshare pull
```

이게 전부입니다. `pull`은 pull 이후 자동으로 `sync`를 실행합니다. [git root scope](/docs/reference/targets/configuration#git-root)에 포함된 것만 sync합니다. 기본값은 skills, agents / extras scope에서는 해당 리소스, `git_root: root`에서는 세 가지 모두입니다. Plugins, MCP 서버, hooks는 아래의 추가 단계가 필요합니다.

### 명령 하나로 양방향 처리

여러 머신에서 skill을 편집한다면 `push`와 `pull` 대신 다음을 실행하세요:

```bash
skillshare push --pull -m "Update my-skill"
```

변경 사항을 커밋하고, 다른 머신이 push한 내용을 병합한 뒤 push하고, target을 sync합니다. 충돌이 발생하면 아무것도 push되기 전에 중단됩니다. [Push와 Pull 함께 하기](/docs/reference/commands/push#push-and-pull-together)를 참고하세요.

---

## Plugins, MCP, Hooks {#plugins-mcp-hooks}

Plugins, hooks, MCP 서버는 `config.yaml`의 설정이며, `push`와 `pull`은 `config.yaml`을 옮기지 않습니다. [머신 간에 이동하는 것](#what-moves)을 참고하세요.

다른 머신에서 pull한 뒤 나머지는 직접 적용합니다:

```bash
skillshare pull
skillshare sync --all              # agents, extras, MCP, hooks 추가
skillshare sync plugins --no-tui   # plugins는 --plugins를 붙일 때만 --all에 포함됨
```

### MCP 서버 {#mcp-servers}

서버 정의를 repository 안의 별도 파일에 둡니다. `git_root: root`에서는 repository가 `config.yaml`이 있는 디렉터리(`~/.config/skillshare`, Windows에서는 `%AppData%\skillshare`)이므로, 상대 경로의 `sources.mcp`는 commit되고 `config.yaml`은 로컬에 남습니다:

```yaml title="config.yaml (각 머신에서 설정)"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets`는 `config.yaml`에 남으므로 머신마다 받을 클라이언트를 따로 고를 수 있습니다. 모든 머신에서 `sources.mcp`를 설정하세요. 기존 서버를 `config.yaml` 밖으로 옮기려면 [MCP를 별도 파일로 분리하기](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file)를, 기존 설정을 `root` scope로 전환하려면 [`git_root`](/docs/reference/targets/configuration#git-root)를 참고하세요.

Skillshare는 자격 증명을 값이 아닌 `fromEnv` 참조로 저장합니다. 각 머신에서 Agent가 읽을 수 있는 곳에 해당 환경 변수를 설정하세요.

### Plugins {#plugins}

공유 설정의 `plugins:` 섹션에 version 2 소스, ref, 대상 선택을 저장할 수 있습니다. StateDir는 기기마다 따로 유지하세요. 설정을 별도로 관리한다면 **Plugins → Share**에서 add 명령을 복사할 수 있습니다.
한 컴퓨터에서만 plugin을 빼거나 한 컴퓨터에만 설치하려면, 해당 컴퓨터에서 [`--machine-local`](/docs/reference/commands/plugin#machine-local) 또는 plugin의 **이 컴퓨터만 설정…** 메뉴로 대상을 선택하세요. 공유 선택은 그대로 유지됩니다.

새 기기에서 `skillshare plugin sync`로 소스를 검토하고 로컬 snapshot 경로에 설치하세요. 검토와 commit 고정은 기기별입니다. 브랜치 ref는 설치나 업데이트 시 해석되므로 비대화형 sync가 다른 기기에서 검토한 것보다 새 commit을 사용할 수 있습니다. 같은 버전이 필요하면 `source_ref`에 commit SHA를 지정하세요. 로컬 소스 경로는 각 기기에 존재해야 합니다.

native-only 선언에는 **이 기기에서 가져오기 필요**가 표시되며 sync는 건너뜁니다. 각 기기의 네이티브 클라이언트에서 설치한 뒤 `skillshare plugin import LOCAL-ID --from TARGET --name NAME`을 실행하세요. 기존 소스 선언으로 가져오면 로컬 기록만 저장하며, 다른 기기의 소스 설정과 설치는 유지됩니다.

Agent 자체 marketplace의 Claude 또는 Codex plugin은 네이티브 ID로 대신 공유할 수 있습니다. `--share`로 한 번 import하면 다른 모든 머신이 다음 sync에서 해당 marketplace로부터 설치합니다. Skillshare는 그 콘텐츠를 검토하지 않으므로 터미널 없이 실행하는 sync는 `skillshare plugin sync --accept-native`를 기다립니다. 자세한 내용은 [머신 간에 공유되는 네이티브 ID](/docs/reference/commands/plugin#native-ids)를 참고하세요.

**첫 v2 편집 전에 모든 writer를 업데이트하고, 공유 YAML이 레거시일 때 각 기기에서 `skillshare plugin list`를 실행하세요.** 로컬 마이그레이션 정보를 저장합니다. [플러그인 상태와 마이그레이션](/docs/reference/commands/plugin#host-state)을 참고하세요.

`sync`는 누락된 plugin 설치, 변경된 ref 반영, 로컬 정리 재시도를 수행합니다. 같은 ref의 새 릴리스는 `skillshare plugin check`와 `skillshare plugin update`로 확인하고 업데이트하세요.

### Hooks {#hooks}

Hooks에는 별도 파일이 없습니다. `config.yaml`의 `hooks:` 섹션을 다른 머신에 복사한 뒤 `skillshare sync hooks`를 실행하세요.

### 각 머신에 남는 것 {#per-machine}

- Targets, 그 경로, sync mode, `include` / `exclude` 필터는 모두 `config.yaml`에 있습니다. [새 머신의 Target과 필터](#second-machine-filters)를 참고하세요.
- plugin을 설치하는 native CLI(`claude`, `codex` 등)는 Skillshare가 실행되는 곳에 설치되어 있고 `PATH`에 있어야 합니다. 예약 작업의 `PATH`는 터미널보다 짧은 경우가 많습니다. Codex는 Codex 데스크톱 app과 Homebrew 폴더에서도 찾습니다. 다른 위치에 있는 머신에서는 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)를 설정하세요.
- 로그인, OAuth 토큰, native 신뢰 확인, 활성화/비활성화 상태는 각 Agent에 남습니다.
- MCP 서버가 참조하는 환경 변수의 값.
- 저장소에서 뺀 경우의 내장 `skillshare` skill. [각 머신에 로컬로 두기](/docs/reference/commands/upgrade#local-only)를 참고하세요.

---

## 명령어

### Commit

push 없이 로컬 체크포인트를 생성합니다:

```bash
skillshare commit                  # 기본 메시지
skillshare commit -m "Add pdf"     # 사용자 지정 메시지
skillshare commit --dry-run        # 미리보기
```

**실제로 일어나는 일:**
```
git add -A
git commit -m "Add pdf"
```

`commit`은 Remote를 필요로 하지 않으며 절대 push하지 않습니다.

### Push

로컬 변경 사항을 커밋하고 push합니다:

```bash
skillshare push                  # 자동 생성된 메시지
skillshare push -m "Add pdf"     # 사용자 지정 메시지
```

**실제로 일어나는 일:**
```
git add -A
git commit -m "Add pdf"
git push          # 첫 push 시 upstream을 자동 설정합니다
```

### Pull

Remote 변경 사항을 pull하고 sync합니다:

```bash
skillshare pull
```

**실제로 일어나는 일:**
```
git pull           # 두 머신 모두 커밋했다면 병합; 첫 pull 시 fetch 후 병합 또는 reset
skillshare sync
```

---

## 충돌 처리

### Pull 실패 (로컬에 커밋되지 않은 변경 사항)

로컬 변경 사항을 유지하고 싶지만 아직 push할 준비가 안 됐다면, 먼저 로컬에 커밋하세요:

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push 실패 (Remote가 앞서 있음)

Git이 `fetch first` 또는 `non-fast-forward`를 표시하면 원격의 새 커밋을 먼저 가져오세요. `[remote rejected]`가 표시되면 오류 위에 있는 서버의 설명을 확인하세요. 풀을 실행해도 브랜치 보호 규칙이나 파일 크기 제한은 해제되지 않습니다.

```
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

**해결 방법:**
```bash
skillshare pull
skillshare push
```

### 로컬에 커밋되지 않은 변경 사항으로 Pull이 계속 실패하는 경우

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**해결 방법:**
```bash
# 옵션 1: 먼저 로컬에 커밋
skillshare commit -m "Local changes"
skillshare pull

# 옵션 2: 먼저 변경 사항을 push
skillshare push -m "Local changes"
skillshare pull

# 옵션 3: 변경 사항을 임시로 stash
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### 병합 충돌

첫 pull에서도 `.metadata.json`을 항목별로 병합하고 두 컴퓨터에서 `.gitignore` 관리 블록에 추가한 규칙을 합칩니다. 한쪽에서 삭제한 규칙은 복원되지 않습니다. 블록 밖의 충돌은 직접 해결해야 합니다. 다른 충돌이 발생하면 pull이 중지되고 병합을 되돌린 뒤 해당 파일을 표시합니다.

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**해결 방법:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # 병합을 다시 실행하고 충돌을 남겨 둠
# 충돌한 파일 편집
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## 상태 확인

```bash
skillshare status
```

다음을 표시합니다:
- Git 상태 (clean, ahead, behind)
- Remote 설정
- Sync 상태

---

## 비공개 저장소

비공개 저장소에는 SSH URL을 사용하세요:

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

호스팅 Git을 아예 쓰지 않으려면 내 머신 중 하나에 저장소를 두고 SSH로 접근하세요. [Machines on a Private Network](/docs/how-to/sharing/private-network)를 참고하세요.

---

## 팁

### SSH 키 사용

비밀번호 프롬프트를 피하려면 SSH 키를 설정하세요:
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# 공개 키를 GitHub에 추가
```

### Dotfiles를 위한 이식 가능한 경로

dotfiles를 통해 `config.yaml`을 공유한다면, 경로를 `/home/alice/...` 대신 `~/...` 형태로 유지하도록 `preserve_tilde_on_save`를 활성화하세요:

```yaml
preserve_tilde_on_save: true
```

이렇게 하면 동일한 config가 서로 다른 사용자명이나 OS별 홈 접두사를 가진 머신에서 사용될 때 발생하는 지저분한 diff를 방지할 수 있습니다. [Configuration — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save)를 참고하세요.

### 여러 Remote

백업용 Remote를 추가하세요:
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### 셸 시작 시 Sync

`~/.bashrc` 또는 `~/.zshrc`에 추가하세요:
```bash
# 터미널이 열릴 때 skillshare를 sync (Remote가 설정된 경우)
skillshare pull 2>/dev/null
```

---

## 목록에서 Skill 다시 설치하기 {#alternative-install-from-config}

전역 설치는 Skill 소스의 `.metadata.json`을 읽습니다. 기본 경로는 `~/.config/skillshare/skills/.metadata.json`입니다. 대상, 경로, 필터는 컴퓨터마다 별도의 `config.yaml`에서 관리합니다.

기록에는 로그인 정보와 명령이 포함될 수 있습니다. 공개하거나 기존 기록을 덮어쓰지 마세요. 원본에 접근할 수 있는 누락된 Skill만 다시 설치할 수 있습니다. 로컬 파일과 변경 사항은 별도로 백업하세요.

새 컴퓨터에서 프로젝트 폴더 밖에서 `skillshare init`을 실행한 뒤 기록을 새 소스 폴더로 안전하게 전송하세요. 동기화 전에 대상과 필터를 확인하세요.

```bash
skillshare install -g
skillshare sync -g --dry-run
skillshare sync -g
```

프로젝트에서는 `skillshare install -p`와 `skillshare uninstall -p`가 `.skillshare/config.yaml`의 `skills:` 목록을 관리합니다. 이 파일을 커밋하고 새로 복제한 프로젝트에서 `skillshare install -p && skillshare sync -p`를 실행하세요.

### 어떤 방법을 사용해야 할까요

| | `push` / `pull` | `install` (인자 없음) |
|---|---|---|
| 동기화되는 것 | 실제 Skill 파일 (전체 내용) | 기록된 소스에서 다시 설치 |
| 로컬/수동 작성 Skill | 포함됨 | 포함되지 않음 (Source URL 없음) |
| 필요한 설정 | Source 디렉터리의 git remote | `skills/.metadata.json` (global) · `.skillshare/config.yaml` (-p) |
| Project mode | Global만 가능 | `-p`(`.skillshare/config.yaml`)와 함께 동작 |
| 유지 관리 | 변경 후 수동 `push` | install/uninstall 시 자동 조정 |

**권장 사항**: 개인용 Cross-Machine Sync에는 `push`/`pull`을 사용하세요. 팀 온보딩과 Project 설정에는 config에서의 `install`을 사용하세요.

---

## 참고 자료

- [push](/docs/reference/commands/push) — Remote에 push
- [pull](/docs/reference/commands/pull) — Remote에서 pull
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — Config에서 설치
- [Organization-Wide Skills](./organization-sharing.md) — 팀 공유
- [Machines on a Private Network](/docs/how-to/sharing/private-network) — 호스팅 Git 없이 사용, 원격 대시보드, MCP로 Skill 제공
- [init](/docs/reference/commands/init) — `--remote`로 init
