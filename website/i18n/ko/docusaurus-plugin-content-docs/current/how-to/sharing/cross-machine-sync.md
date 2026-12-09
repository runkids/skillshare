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
초기 설정 이후에도 동작합니다 — 단순히 Remote를 추가할 뿐입니다.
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
4. 감지된 로컬 Target을 설정하고 첫 sync를 제안합니다
:::

수동 제어를 선호한다면:

```bash
# 직접 clone한 다음, 기존 Source로 init
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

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

## Extras 정의 공유하기 {#shared-extras}

[extra](/docs/reference/commands/extras)의 파일은 `git_root: extras` 또는 `root`에서 함께 이동하지만, 어떤 extra가 있고 어디로 가는지는 각 머신의 `config.yaml`에 적혀 있습니다. 모든 머신에서 한 번만 선언하려면 저장소 안의 공유 설정 파일에 두세요. 첫 머신에서 [`shared init`](/docs/reference/commands/shared#init)으로 만들고 push합니다.

```bash
skillshare shared init --move extras --dry-run   # 미리 보기
skillshare shared init --move extras
skillshare push
```

`init`은 Git root에 `config.shared.yaml`을 만들고, `config.yaml`의 모든 extra를 그 파일로 옮긴 뒤 `config.yaml`이 그 파일을 가리키게 합니다. extra를 하나씩 공개하려면 `--move` 없이 `skillshare shared init`을 실행한 다음 각각 [`skillshare shared add extras <name>`](/docs/reference/commands/shared#add)을 실행하세요. 상대 `source`는 표기가 그대로 남고 그 파일이 공유 파일 옆으로 복사됩니다. 다른 경로는 공유 파일의 폴더에 맞게 다시 쓰이며 아무것도 복사되지 않습니다. 상대 경로는 `sync`와 마찬가지로 현재 폴더에서 읽으므로, sync를 실행하는 폴더에서 실행하세요. [경로와 복사](/docs/reference/commands/shared#paths-and-copies)를 참고하세요. 결과는 다음과 같습니다.

```yaml title="config.shared.yaml"
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/shared.schema.json
version: 1
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
```

```yaml title="config.yaml"
git_root: root
shared:
  path: ./config.shared.yaml
```

`git_root: root`에서는 저장소가 `config.yaml`이 있는 폴더이므로, 공유 파일은 커밋되고 `config.yaml`은 로컬에 남습니다. 다른 머신마다 `pull`한 뒤 `skillshare shared init`을 한 번 실행하세요. `pull`이 가져온 파일을 그대로 채택하고 같은 `shared.path`를 씁니다(첫 머신에서 `--path`를 썼다면 같은 `--path`를 넘기세요). 그 뒤로는 `skillshare pull`만으로 공유 extra가 배치되고, 파일의 이후 변경도 같은 방식으로 도착합니다.

**담을 수 있는 것.** `version: 1`과 `extras`뿐입니다. extra는 `name`, `source`, `file`, `targets`를, target은 `path`, `mode`, `flatten`, `extension`, `as`, `include`, `exclude`를 받으며 의미는 [`extras`](/docs/reference/targets/configuration#extras)와 같습니다.

**경로.** `shared.path`는 `config.yaml`이 있는 폴더 기준 상대 경로, `~`로 시작하는 경로, 또는 절대 경로입니다. 공유 파일 안의 상대 `source`, `targets[].path`, 경로 형태의 `extension`(`/`를 포함하거나 `.`으로 시작)은 공유 파일의 폴더를 기준으로 해석됩니다. 홈 경로는 `~/...`로 쓰세요. 홈 밖의 절대 경로도 적용되지만 `status`와 `doctor`가 `not portable`로 보고합니다. `source`가 없는 extra는 각 머신의 extras 폴더를 사용합니다.

**머신별 차이.** 둘 다 그 머신의 `config.yaml`에 씁니다.

- `config.yaml`에 같은 이름의 extra가 있으면 그 머신에서는 공유 extra를 통째로 대체합니다. [`skillshare shared localize extras <name>`](/docs/reference/commands/shared#localize)가 그 사본을 대신 써 줍니다.
- `shared.skip.extras`에는 여기서 적용하지 않을 공유 extra를 glob 패턴(`*`, `?`, `[...]`)으로 나열합니다. `"*"`는 모두 건너뜁니다. [`skillshare shared skip extras <name>`](/docs/reference/commands/shared#skip)과 `unskip`으로 목록을 편집합니다.

```yaml title="config.yaml"
shared:
  path: ./config.shared.yaml
  skip:
    extras: [rules]
```

[`skillshare shared status`](/docs/reference/commands/shared#status)는 모든 extra를 `shared`, `local`, `overrides-shared`, `skipped` 중 하나로 표시합니다.

**분리.** extras sync는 공유 extra에서 배치한 것(target, mode, 만들었거나 이미 있던 각 링크, 복사한 각 파일과 그 해시)을 이 머신에만 기록합니다. 그 extra를 나중에 건너뛰거나, 공유 파일에서 제거하거나, 다른 target으로 옮기거나, 다른 곳에 전달하는 `config.yaml`의 extra로 대체하면 다음 전체 extras sync가 이전 배치를 분리합니다. 기록한 항목만 확인하며, 아직 source를 가리키는(또는 끊어진) 링크와 해시가 일치하는 복사본은 제거되고, 앞이나 뒤에 추가했거나 복사한 단일 파일은 원래 상태로 돌아갑니다. 같은 `pull`이 extra의 source 폴더를 삭제했더라도 동작합니다. 전체 extras sync는 `sync extras`, `sync --all`, `pull`(Git root에 extras가 포함된 경우, CLI와 대시보드 모두), 대시보드의 **Sync**입니다. `sync --all`은 agents를 동기화하기 전에 분리합니다. 대시보드나 `extras list` TUI에서 extra 하나를 동기화하면 그 extra 자신의 이전 배치(이전 target 등)만 분리하고, 다른 extra는 다음 전체 sync를 기다립니다. 대시보드에서 프로젝트 하나만 동기화하면 배치한 것은 기록하지만 분리하지 않습니다. 그 밖의 기록한 항목(수정한 복사본, 복사본 자리에 있는 링크나 폴더, 링크 자리에 있는 파일, 바꾼 폴더 안의 항목 등)은 그 자리에 남고 `Kept`로 표시됩니다. 수정한 단일 파일은 drift 백업에 저장되며 `Kept`에는 그 백업이 표시됩니다. sync가 배치하지 않은 파일(예: `--force` 없이 건너뛴, 내용이 다른 파일)은 건드리지 않으며, extra를 처음 동기화하기 전부터 source와 동일했던 파일도 건드리지 않습니다. 같은 target에 계속 전달하는 extra의 `include`나 `exclude`를 좁히는 것은 분리 대상이 아닙니다. 분리는 중단되거나 옮겨진 전달 전체에 적용되며, 필터에서 빠진 개별 파일에는 적용되지 않습니다. `--dry-run`으로 모두 미리 볼 수 있습니다. [`sync extras`](/docs/reference/commands/sync#sync-extras)를 참고하세요.

**편집.** 공유 extra는 다른 extra처럼 sync되고 목록과 `status`에 나타납니다. 공유 파일에 쓰거나 공유 extra를 `config.yaml`에 복사하는 것은 [`shared`](/docs/reference/commands/shared)뿐입니다. 이 머신에 적용 중인 공유 extra를 바꾸는 작업은 `shared_owned`로 중단되고 아무것도 바꾸지 않습니다. `extras init`, `remove`, `add-target`, `remove-target`, `mode`, `extras list` TUI, 그리고 대시보드에서 항목을 편집하는 작업이 해당합니다. 공유 AGENTS.md라면 target 연결과 복원, 다른 위치 추가와 제거, 모드 변경, 그 파일로의 **Convert…**가 여기에 속합니다. 공유 AGENTS.md의 내용 저장과 `modified` 상태인 target이나 위치의 해결(반영 또는 덮어쓰기, 블록 버전 포함)은 항목을 바꾸지 않으므로 대시보드에서 계속할 수 있습니다. 공유 파일을 편집해 push하거나, `shared localize`로 한 머신에서만 덮어쓰세요.

### 공유 파일을 쓸 수 없을 때 {#shared-file-unusable}

파일이 없거나 읽을 수 없음, 올바른 YAML이 아님(앵커, 별칭, 중복 키 포함), `version`이 `1`이 아님, 더 새로운 skillshare만 읽는 섹션이 있음, `config.yaml`에만 있어야 하는 키(`targets`, `sources`, `projects`, `shared`, `git_root` 등)가 있음, 알 수 없는 키나 잘못된 extra가 있음, 비밀 값처럼 보이는 내용이 있음 중 하나라면 파일은 전혀 적용되지 않습니다. 이때:

- 공유 extra는 병합되지 않고 어떤 extra도 sync되지 않습니다. `sync extras`는 아무것도 배치하기 전에 원인과 함께 중단합니다(`config.yaml`의 extra 포함). `sync --all`은 나머지를 sync하고 원인을 보고한 뒤 0이 아닌 코드로 끝납니다. dashboard에서 `config.yaml`에 있는 extra의 대상이나 소스를 편집하면 계속 저장되고 그 extra는 sync됩니다.
- `status`, `doctor`, 대시보드의 **Git Sync**와 **Config** 페이지는 원인과 위치(줄, 키, extra, audit 규칙)를 보여 주며 값은 절대 보여 주지 않습니다.
- `pull`이 `sync extras`를 실행하는 `git_root: root` 또는 `extras`에서는 `pull`이 fetch와 병합을 마친 뒤 0이 아닌 코드로 끝납니다. 파일을 게시한 머신에서 고쳐 push하면 다음 `pull`에서 적용됩니다.

**비밀 값.** 공유 파일은 저장소와 함께 게시됩니다. 적용 전에 skillshare는 주석을 포함한 바이트를 [`audit`](/docs/reference/commands/audit)의 내장 `hardcoded-secret` 규칙으로 검사하고(사용자 audit 규칙은 이 검사를 바꾸지 않습니다), 각 `key: value` 쌍을 대입문으로 다시 검사하며, `user:password@`가 들어간 URL을 거부합니다. 이는 패턴 매칭이므로 통과했다고 비밀 값이 없다는 보장은 아닙니다. 자격 증명은 넣지 마세요.

**게시하기 전에.** `commit`과 `push`는 CLI와 대시보드 모두에서 파일에 같은 검사를 하고, 파일을 쓸 수 없거나 비밀 값이 들어 있는 것처럼 보이면 아무것도 스테이징하지 않습니다. `push`는 스테이징과 `--pull` 전에, 그리고 업로드 직전에 다시 파일과 보내려는 커밋에 들어 있는 이 파일의 모든 버전을 검사합니다. 나중 커밋에서 지운 비밀 값도 기록에는 남기 때문입니다. 이전 이름의 버전과 심볼릭 링크로 저장된 버전에는 비밀 값 검사만 합니다. 거부 메시지는 커밋과 이유(비밀 값이면 규칙과 줄)를 알려 주고 값은 보여 주지 않으며, 그 커밋을 다시 쓰는 `git rebase -i` 명령을 제시합니다. [`push`](/docs/reference/commands/push)를 참고하세요. 이 검사에는 한계가 있습니다.

- `config.yaml`에 `shared.path`가 있는 머신에서만 실행됩니다. 없는 머신은 파일을 검사 없이 push합니다.
- 기록에서는 `config.shared.yaml`과, 이 머신에서 skillshare가 `config.yaml`을 읽을 때마다 `shared.path`나 그 링크 대상이 가리킨, Git 루트 안의 모든 이름을 찾습니다. 이 머신의 포인터가 한 번도 쓰지 않은 이름으로 커밋된 파일은 찾지 못합니다.
- 이전 이름은 skillshare의 상태 디렉터리에 절대 경로로 저장되므로, 저장소를 옮기면 `push`는 더 이상 그 이름을 찾지 않습니다. 이름은 skillshare가 `config.yaml`을 읽을 때 그 상태 디렉터리에 쓸 수 있었던 경우에만 저장됩니다.
- Git 루트 밖의 공유 파일은 skillshare가 게시하지 않으므로 `push`가 검사하지 않습니다. 무엇이 머신 밖으로 나갈지는 그 파일을 옮기는 수단이 정합니다.
- `push --dry-run`은 파일과 이미 만든 커밋을 검사하지만, 앞으로 커밋할 변경 사항은 검사하지 않습니다.
- `push`가 직접 만든 커밋과 `--pull` 병합은 업로드 직전에만 검사되므로, 그 검사에서 거부되면 그 커밋은 보내지지 않은 채 로컬 기록에 남습니다.

**신뢰.** 이 검사는 비밀 값만 찾으며, 공유 extra가 하는 일을 제한하지 않습니다. 대상 경로는 `~/.ssh`를 포함한 어떤 폴더든 가리킬 수 있고, `extension` 경로는 다음 `sync`에서 실행되는 스크립트를 가리킵니다. 공유 파일은 실행하는 코드처럼 다루세요. 직접 관리하는 저장소에서 온 것만 받아들이고, 들어오는 변경을 검토하세요.

**다른 전송 수단.** skillshare가 실행하는 전송은 Git뿐이지만, `shared.path`는 어떤 파일이든 가리킬 수 있어 Syncthing, dotfiles 관리자, 공유 폴더로도 옮길 수 있습니다. skillshare는 파일을 옮기지 않으며, `shared`는 실행한 머신에서만 파일을 씁니다. 다른 도구를 통해 두 머신에서 한 편집의 순서는 보장할 수 없으며, 충돌 사본 해결은 그 도구의 몫입니다.

:::caution 먼저 모든 머신을 업그레이드하세요
공유 설정을 지원하기 전의 skillshare는 `shared:`를 무시하고 다음 저장 때 `config.yaml`에서 지웁니다. 포인터를 추가하기 전에 모든 머신을 업그레이드하세요.
:::

---

## Plugins, MCP, Hooks {#plugins-mcp-hooks}

`push`와 `pull`은 git root 디렉터리 안의 파일만 버전 관리합니다. Plugins, hooks, MCP 서버는 `config.yaml`의 설정이며, `config.yaml`은 이 repository에 절대 포함되지 않습니다. 기본 `skills` scope에서는 repo 밖에 있고, `root` scope에서는 ignore됩니다. 각 머신은 자신만의 `config.yaml`과 targets, 경로를 유지합니다.

| 리소스 | 저장 위치 | `push` / `pull`로 이동 여부 |
|---|---|---|
| Skills | Skills source | 예 |
| Agents | Agents source | `git_root: agents` 또는 `root`일 때 |
| Extras | Extras source | `git_root: extras` 또는 `root`일 때 |
| Extras 정의 | `config.yaml`의 `extras:` 또는 [공유 파일](#shared-extras) | 공유 파일이 저장소 안에 있을 때만 |
| MCP 서버 | `config.yaml`, 또는 `sources.mcp`가 지정한 파일 | 그 파일이 repository 안에 있을 때만 |
| Plugins | `config.yaml`의 `plugins:` | 아니요 |
| Hooks | `config.yaml`의 `hooks:` | 아니요 |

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

```
$ skillshare push
Push failed
  Remote may have newer changes
  Run: skillshare pull
  Then: skillshare push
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

두 머신 모두 커밋한 경우 `pull`이 이를 병합합니다. `.metadata.json`의 충돌은 자동으로 해결됩니다. 그 외의 파일에서 충돌이 발생하면 pull이 중단되고, 병합이 되돌려지며, 해당 파일이 표시됩니다:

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

## 대안: Config에서 설치하기 {#alternative-install-from-config}

git remote를 설정하고 싶지 않다면, `config.yaml`이 이식 가능한 Skill 매니페스트 역할을 합니다. `install` / `uninstall`을 실행할 때마다 `skills:` 섹션이 자동으로 갱신되며, `skillshare install` (인자 없음)을 실행하면 나열된 모든 항목을 다시 설치합니다:

```bash
# Machine A — config.yaml이 설치한 항목을 기록합니다
skillshare install anthropics/skills -s pdf
# config.yaml에 이제 다음이 포함됩니다: skills: [{name: pdf, source: "..."}]

# Machine B — config.yaml을 복사한 다음:
skillshare install      # 나열된 모든 Skill을 설치합니다
skillshare sync
```

### 어떤 방법을 사용해야 할까요

| | `push` / `pull` | `install` (인자 없음) |
|---|---|---|
| 동기화되는 것 | 실제 Skill 파일 (전체 내용) | Source URL만 — 설치 시 다시 다운로드 |
| 로컬/수동 작성 Skill | 포함됨 | 포함되지 않음 (Source URL 없음) |
| 필요한 설정 | Source 디렉터리의 git remote | `config.yaml`만 있으면 됨 |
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
