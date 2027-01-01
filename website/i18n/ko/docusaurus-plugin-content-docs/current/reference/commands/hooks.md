---
sidebar_position: 4
---

# hooks

이름이 있는 hooks를 관리하고 각 Agent의 네이티브 설정에 동기화합니다. Dashboard의 **Hooks**에서 추가, 편집, 가져오기, 활성화／비활성화, 미리보기와 동기화를 할 수 있습니다. 이 페이지는 관리 여부와 상관없이 발견한 모든 hook을 선으로 그립니다. 선은 hook을 시작하는 시점에서 프로그램 또는 Skillshare hook을 거쳐 그것을 실행하는 Agent로 이어집니다.

- 실선은 지금 실행되는 것, 점선은 동기화를 기다리는 것, 끝에 ×표가 있는 선은 이 컴퓨터에 없는 스크립트 파일을 실행하는 것입니다.
- 프로그램이나 hook을 선택하면 실행되는 위치를 보고, 명령과 스크립트를 읽고, 편집하거나 제거할 수 있습니다. 시점이나 Agent를 선택하면 해당 hook만 표시합니다.
- **대화 재생**은 시점을 차례로 따라가며 각 시점에서 어떤 hooks가 실행되는지 보여 줍니다.
- **hook을 쓰는 프로그램**에는 자체 hook을 쓰는 프로그램과 Skillshare가 각각을 처음 발견한 때가 나열됩니다. 여기나 프로그램의 패널에서 페이지에서 숨기거나 [차단](#blocked)할 수 있습니다.

실행 횟수는 최근 7일 기준이며 Claude 자체의 세션 기록에서 가져옵니다. hook 실행이 남는 기록은 이것뿐이고, 일부 시점만 해당됩니다. 좁은 창에서는 대신 hooks를 시점별 목록으로 보여 줍니다. hooks는 **Targets**, **Projects**, **Sync**, **Settings → Backups**에도 표시됩니다. **Hooks** 페이지는 브라우저가 `localhost`, IP 주소 또는 trusted origin으로 대시보드를 열 때만 동작합니다. [리버스 프록시](/docs/reference/commands/ui#reverse-proxy)를 참고하세요.

**hook 추가**는 예시나 빈 양식에서 시작해 언제 실행할지, 무엇을 실행할지, 어느 Agent에서 사용할지를 묻고, 대화와 동기화가 쓸 텍스트의 미리보기를 보여 줍니다. **AI에게 작성 맡기기**는 아무 AI에나 붙여넣을 프롬프트를 제공하고 그 답변을 양식으로 읽어 들입니다. 저장하고 동기화하기 전에는 아무것도 실행되지 않습니다. **기존 설정 붙여넣기**는 다른 곳에서 복사한 hook을 설정이든 코드든 읽습니다.

**전체 편집기**에는 모든 필드가 있습니다. 오른쪽에서 대상을 선택하면 왼쪽에 그 대상이 실행할 내용이 표시됩니다. 둘 이상 선택하면 대상마다 탭이 하나씩 생깁니다. 명령형 대상이 비어 있고 선택한 다른 대상에 명령이 있으면 그 명령을 복사할 수 있습니다. `matcher` 필터를 복사할 대상에 그대로 적용할 수 없으면 대화상자에 해당 이벤트가 표시되며, 필터를 제외하고 복사할 수 있습니다. Claude Code의 `Interrupt` 필터는 도구 이름이 아니라 중단 출처(`user`, `session`, `system`)와 일치합니다. Codex의 `Interrupt`는 필터를 사용하지 않습니다.

hook 행의 메뉴에서 각 대상의 네이티브 설정이나 코드, 스크립트 파일과 출력 경로를 확인할 수 있습니다. 이 읽기 전용 미리보기는 해당 hook의 내용만 표시하며 공유 파일의 다른 설정은 유지합니다. 비활성화된 hook도 확인할 수 있지만 게시하지 않습니다.

## 명령

```bash
skillshare hooks
skillshare hooks list --json
skillshare hooks add check --file ./check.yaml
skillshare hooks edit check --file ./updated-check.yaml --sync
skillshare hooks import --from claude --json
skillshare hooks import imported --from claude --file ./settings.json --dry-run
skillshare hooks disable check --sync
skillshare hooks enable check --sync
skillshare hooks sync --dry-run --json
skillshare hooks sync
skillshare hooks sync check --replace --dry-run
skillshare hooks sync check lint --replace --dry-run
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
skillshare sync hooks --dry-run --json
skillshare sync hooks
skillshare hooks remove check --sync
skillshare hooks remove check --keep-files
skillshare hooks restore BACKUP_ID --dry-run
skillshare hooks restore BACKUP_ID
skillshare hooks external
skillshare hooks external add --command '*/moshi-hook *' --dry-run
skillshare hooks external remove --file 'moshi-hooks*'
skillshare hooks blocked
skillshare hooks blocked add --command '*/pane-status.sh *' --dry-run
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

하위 명령이 없으면 entries를 나열합니다. `add`／`edit`는 `--file`의 Entry JSON/YAML을 읽습니다. 이름 없는 가져오기는 후보(Agent event 또는 파일마다 하나)를 나열하고 이름을 지정하면 저장합니다. 가져오기를 저장하면 읽은 등록을 그 자리에서 인수합니다. 다음 동기화는 `--replace` 없이 adopt하며, 가져오지 않은 event는 관리되지 않은 채 남습니다. 타깃의 네이티브 폴더에서 직접(`--file` 없이) 가져오면 평면 코드 파일(Pi, Oh My Pi, Amp, OpenCode)과 Copilot hook 파일은 동기화 때 `skillshare-NAME`을 쓰고 백업 후 가져온 원래 파일을 정리합니다(같은 이름의 기존 `skillshare-NAME`은 그 자리에서 인수하며, 출력이 디렉터리 패키지인 OpenCode v2는 예외). 정리된 원래 파일은 `hooks restore`로 되돌릴 수 있고, `--file` 가져오기는 지정한 파일을 읽기만 하고 정리하지 않습니다. 설정과 코드만 읽고 실행하지 않습니다. `hooks list`는 Agent가 불러오지만 가져오기가 읽지 않는 소스도 보여 줍니다: Codex `config.toml`의 inline `[hooks]`, OMP의 `hooks/pre`와 `hooks/post`, Droid의 이전 `hooks/hooks.json`, 프로젝트 안 Claude의 `settings.local.json`, Muse의 `managed_hooks_path`가 가리키는 managed 파일, `worker.ts` 또는 `src/worker.ts`(`.tsx` 포함)에 hook이 있는 Pi Roam 플러그인 폴더, Git config의 hook. 이 소스는 `not managed` 대신 `left as is`로 표시되고, `--json`에서 `"importable": false`를 가지며, Dashboard에서는 「확인」 버튼 없이 표시됩니다. 추가, 편집, 가져오기, 활성화, 비활성화, 제거는 소스만 저장하며 `--sync`를 붙이면 동기화합니다. 동기화와 복원은 적용 전 다시 미리 봅니다. Dashboard의 「hook을 쓰는 프로그램」 아래에 있는 「대상에 있는 hook」 대화상자(보여 줄 hook이나 무시 규칙이 있을 때만 표시)는 아무것도 선택하지 않은 상태로 열리며, 가져올 hook을 체크합니다. 가져오지 않은 hook을 Agent 설정 파일에서 바로 편집하거나 제거할 수도 있습니다(hook이 설정인 Agent 모두 해당: 하나의 설정 파일 안 event(Claude, Codex, Gemini, Cursor, Qwen, Muse, 그리고 Droid의 `hooks.json`), Antigravity의 이름 있는 블록, Copilot의 hook 파일. Copilot hook을 제거하면 그 파일을 삭제합니다. 코드인 hook(Pi, Oh My Pi, Amp, OpenCode)은 먼저 가져와야 합니다. Pi Roam 플러그인 폴더는 표시만 됩니다). 쓰기 전에 파일 diff를 보여 주고 백업하며, hook은 관리되지 않은 상태로 남습니다.

| Option | Meaning |
|---|---|
| `--file PATH` | 추가／편집의 Entry JSON/YAML 또는 가져올 네이티브 설정／코드. `external` 또는 `blocked`와 함께: 경로가 아닌 hook 파일 또는 폴더의 이름 |
| `--command PATTERN` | `external` 또는 `blocked`와 함께: hook의 command. [아래](#external) 참고 |
| `--from AGENT` | `codex-2` 계정 target도 지원.   가져올 Agent 또는 네이티브 형식 |
| `--sync` | 저장 후 동기화 |
| `--keep-files` | `remove`와 함께 사용: hook 관리를 멈추고 네이티브 항목은 그대로 둡니다. `--sync`와 함께 쓸 수 없습니다. [아래](#stop-managing-a-hook) 참고 |
| `--replace` | 기존 소스 entry 또는 해당 entry의 충돌 출력을 명시적으로 교체. `hooks sync`는 여러 이름을 받아 한 번에 인계합니다 |
| `--trust` | `hooks sync`에서만: Skillshare가 관리하는 hooks의 Codex 신뢰도 기록. [Codex 신뢰](#codex-trust) 참고 |
| `--yes`, `-y` | `--trust`와 함께: 질문을 건너뛰고 나열된 hooks를 신뢰. [Codex 신뢰](#codex-trust) 참고 |
| `--dry-run, -n` | 저장하거나 쓰지 않고 미리보기 |
| `--json` | 구조화된 출력 |
| `--revision ID` | 지정한 미리보기 revision과 일치 요구 |
| `--global, -g` | global 설정 |
| `--project, -p` | project 설정 |

`hooks list --json`으로 백업 ID와 전체 대상 경로를 확인합니다. 공유 settings／hooks 파일에 대한 `plan.changes` 각 행은 `commands`에 이벤트별로 그 변경이 쓰는 명령(파일에서 빠지는 entry라면 제거하는 명령)을 담으므로, 그 파일에서 본 명령이 어느 entry의 것인지 찾을 수 있습니다. 설정이 바뀌면 이전 미리보기가 무효가 되므로 저장／동기화 전 새로 확인하세요. 무효한 entry가 있어도 목록은 실패하지 않습니다. `source.problems`에 그 entry와 오류(Antigravity hooks group이면 다시 쓴 이벤트를 담은 `fix`)가 들어가며, 모든 문제를 고치거나 지울 때까지 `plan`은 빠집니다.

## hook 관리 중단 {#stop-managing-a-hook}

```bash
skillshare hooks remove check --keep-files
```

소스에서 `check`를 제거하고, Skillshare가 이 hook을 위해 쓴 네이티브 등록과 파일을 더 이상 기억하지 않습니다. Agent 파일은 바뀌지 않습니다. 이후 그 항목은 사용자의 것이 되어, 동기화가 제거하거나 업데이트하지 않으며 `hooks import`에서 다시 후보로 나타납니다(Pi Roam 플러그인 폴더는 제외). `--keep-files`는 `--sync`와 함께 쓸 수 없습니다. 대시보드의 제거 대화상자는 Hooks 페이지와 프로젝트의 **Hooks** 탭에서 **관리 중단**으로 이 선택지를 제공합니다. **소스에서만 제거**는 다릅니다. 다음 동기화 때 Agent 파일에서 해당 hook 항목을 삭제합니다.

제거한 범위만 바뀝니다. global hook의 관리를 멈춰도 같은 이름의 프로젝트 hook은 계속 관리되며, 그 반대도 마찬가지입니다. 다시 관리하려면 가져오기(import)하세요.

## 다른 도구가 설치하는 hook {#external}

일부 도구는 자체 hook을 Agent 파일에 쓰고 업그레이드할 때마다 다시 씁니다. 이런 hook을 `hooks.external`에 지정하면 Skillshare가 관리를 제안하지 않습니다.

```yaml
hooks:
  external:
    - command: '*/moshi-hook *'   # hooks in a settings file, matched by command
    - file: moshi-hooks*          # hook files or folders, matched by name
```

또는 명령줄에서 규칙을 추가하고 제거합니다. 셸이 `*`를 그대로 넘기도록 패턴을 따옴표로 감싸세요.

```bash
skillshare hooks external add --command '*/moshi-hook *'   # 무시할 hook을 나열한 뒤 추가
skillshare hooks external                                  # 각 규칙과 그 규칙이 무시하는 hook을 표시
skillshare hooks external remove --command '*/moshi-hook *'
```

`add`와 `remove`는 미리보기용 `--dry-run`과 `--json`을 받습니다. `add`는 이 머신의 어떤 hook과도 일치하지 않는 규칙도 씁니다. 도구가 다른 머신에 설치되어 있을 수 있기 때문입니다. 목록에 이미 있는 규칙은 두 번 추가되지 않습니다. `remove`는 목록에 없는 규칙을 거부합니다. `-p`는 project의 설정에 씁니다.

`*`는 `/`와 공백을 포함한 모든 문자열에 일치합니다. `command` 규칙은 설정 파일 안 hook의 모든 핸들러가 규칙에 일치하는 command를 실행할 때 그 hook에 일치합니다. prompt나 HTTP 핸들러도 가진 hook은 관리되지 않은 채 남습니다. Copilot에서는 `bash`와 `powershell`이 모두 일치해야 하며, hook 파일은 통째로 가져오므로 그 안의 모든 hook이 일치할 때만 해당됩니다. `file` 규칙은 경로가 아니라 코드 파일(Pi, Oh My Pi, Amp, OpenCode), OpenCode v2 패키지 폴더, Pi Roam 플러그인 폴더, Copilot hook 파일의 이름에 일치합니다. `moshi-hooks*.ts`는 `.ts` 파일에만 일치하지만, `moshi-hooks*`는 `moshi-hooks-tui` 같은 폴더에도 일치합니다.

일치한 hook은 `hooks list`에서 `!` 없이 `external`로 표시됩니다. `--json`은 이들을 `unmanaged` 대신 `external` 아래에 나열하며, 설정 파일 항목에는 event마다 규칙이 일치한 명령이 `commands`로 함께 나옵니다. Dashboard의 Hooks 페이지는 이들을 그리지 않습니다. `hooks import`도 이들을 후보로 보여 주지 않습니다. 그래도 그런 파일을 가져오려면 이름을 지정하세요: `hooks import moshi-hooks --from omp`. 설정 파일의 경우 `claude-stop`처럼 event의 후보를 지정하세요. 그 event의 관리되지 않은 hook이 모두 규칙에 일치할 때만 가능합니다. 그렇지 않으면 그 이름은 자신의 hook 후보를 가리키며 도구의 hook은 포함되지 않습니다. 규칙은 Skillshare가 관리하지 않는 hook만 분류하며, 관리 중인 hook은 계속 관리됩니다.

목록은 설정에 저장되므로 그 설정을 쓰는 모든 머신에 적용됩니다. project 설정은 자체 목록을 가질 수 있습니다. global 목록은 `hooks.projects` 루트에도 적용됩니다.

Dashboard의 **대상에 있는 hook** 대화 상자에서 hook의 **이 hook 무시**(숨김 아이콘 버튼)를 누르면 대화 상자가 열리고, 그 hook의 Agent, 파일, 명령과 제안된 규칙이 표시됩니다. 규칙은 도구의 파일 이름이나, 어느 폴더에 있든 인수가 무엇이든 일치하는 프로그램 이름입니다. 한 event에 명령이 여러 개면 무시할 명령을 고를 수 있습니다. 추가하기 전에 규칙이 무시할 hook이 모두 표시되고, 추가하면 바로 설정에 저장됩니다. Hooks 페이지의 **여기서 숨기기**는 프로그램 전체에 대해 같은 종류의 규칙을 추가합니다. **무시한 hook**에는 규칙과 각 규칙이 무시하는 hook이 나열되며, 규칙을 삭제하기 전에 확인합니다.

## 도구의 hook 막기 {#blocked}

일부 도구는 시작하거나 업데이트할 때마다 자신의 hook을 다시 추가합니다. `hooks.blocked`에 규칙을 두면 동기화할 때마다 다시 제거합니다.

```yaml
hooks:
  blocked:
    - command: '*/pane-status.sh *'   # hooks in a settings file, matched by command
    - file: pane-status*              # hook files or folders, matched by name
```

```bash
skillshare hooks blocked add --command '*/pane-status.sh *'   # 제거될 항목을 나열한 뒤 규칙을 추가
skillshare hooks sync --dry-run                               # 전체 미리보기
skillshare hooks sync                                         # 각 파일을 백업하고 제거
skillshare hooks blocked                                      # 각 규칙과 지금 일치하는 hook을 표시
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

규칙은 [`hooks.external`](#external)과 같은 방식으로 일치하며, `add`와 `remove`는 동일하게 `--dry-run`, `--json`, `-g`, `-p`를 받습니다. 규칙을 추가하면 설정만 바뀌고, hook은 다음 동기화에서 제거됩니다. 어느 Skillshare 설정이든 관리하는 hook은 규칙으로 제거되지 않습니다. 두 목록에 모두 일치하는 hook은 제거됩니다.

여러 명령을 실행하는 그룹에서는 일치하는 명령만 제거됩니다. 동기화는 링크를 따라 쓰거나, 폴더를 삭제하거나, Codex의 `config.toml`에 작성된 hook처럼 읽기만 하는 파일을 편집하지 않습니다. 그런 곳의 일치하는 hook은 그대로 남습니다. `hooks blocked`는 이유와 함께 나열하고, 동기화 미리보기에는 `inactive`로 표시됩니다.

규칙을 삭제해도 hook은 돌아오지 않습니다. `hooks restore`로 백업에서 파일을 복원하거나 도구가 다시 쓰도록 하세요.

v0.38.10 이하 버전은 `hooks.blocked`를 알지 못합니다. 이 버전들은 hooks 설정이 잘못되었다고 보고하므로, 규칙을 추가하기 전에 이 설정을 공유하는 모든 머신에서 Skillshare를 업데이트하세요.

대시보드에서는 프로그램 패널의 **차단**이나 **hook을 쓰는 프로그램** 아래 해당 프로그램 옆의 **차단**이 변경될 파일을 보여 준 다음, 규칙을 저장하고 hook을 제거합니다. **차단 해제**나 그곳의 **허용**은 규칙을 삭제합니다. 규칙 없이 hook을 제거하려면 **제거**를 사용하세요. 각 파일을 백업하며, **실행 취소**는 그 백업을 엽니다.

## 소스 필드

선택한 Skillshare 설정의 `hooks.entries`에 선언합니다. 이름은 entry를 식별하며 `bindings`는 받을 Agent와 네이티브 정의를 지정합니다. 빈 bindings는 소스만 유지하고 게시하지 않습니다.

```yaml
hooks:
  entries:
    check:
      description: Run the project's check after Claude finishes
      enabled: true
      bindings:
        claude:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "make check"
                    timeout: 120
```

`hooks add check --file check.yaml` 파일에는 Entry의 `description`, `enabled`, `bindings`만 포함하고 바깥쪽 `hooks.entries`는 넣지 않습니다.

Skillshare는 `hooks` 섹션을 들여쓴 block 형식으로 쓰며, 저장할 때마다 이전에 한 줄로 압축된 entry도 펼칩니다. Hooks 페이지의 **config.yaml 편집** 버튼은 **Settings → Files**를 `hooks:` 섹션 위치에서 엽니다. `hooks` 키를 클릭하면 오른쪽 패널에 설명이 표시되고, **정리**는 중첩된 한 줄 섹션을 펼칩니다. `targets: [claude, codex]` 같은 짧은 목록은 한 줄로 유지됩니다.

| Option | Meaning |
|---|---|
| `description` | 선택 설명 |
| `enabled` | 기본 true. false는 소스를 유지하고 다음 동기화에서 변경되지 않은 소유 출력을 제거 |
| `bindings` | Agent ID별 네이티브 binding |
| `bindings.AGENT.events` | 설정형 Agent의 네이티브 event map |
| `bindings.AGENT.code` | Pi, Pi Roam, OMP, Amp, OpenCode의 네이티브 extension/plugin 소스 |
| `bindings.AGENT.codeFile` | `code` 대신 config 폴더 기준 상대 경로. 파일 내용을 `code`로 사용하며 config를 읽을 때마다 다시 읽습니다. 경로는 그 폴더 안이어야 합니다 |
| `bindings.AGENT.files` | 상대 파일명을 key로 하는 선택 UTF-8 스크립트. 값은 내용 또는 `codeFile`과 같은 규칙으로 읽는 `{from: path}` |

Agent ID는 `claude`, `codex`, `gemini`, `copilot`, `cursor`, `droid`, `qwen`, `antigravity`, `muse`, `pi`, `pi-roam`, `omp`, `amp`, `opencode`, `git`입니다. `factory`는 `droid`, `antigravity-cli`와 `agy`는 `antigravity`의 별칭입니다. event, matcher, handler type, command, timeout 단위와 payload는 원래 형식을 유지하고 자동 변환하지 않습니다. event 이름은 각 command Agent 문서의 event와 대조합니다. 알 수 없는 이름(예: 철자가 틀린 `Stopp`)은 미리보기와 plan의 `warnings`에 경고로 표시되지만, Agent가 event를 계속 추가하므로 동기화를 막지 않습니다. Pi, Pi Roam, OMP, Amp, OpenCode 코드는 확인하지 않습니다. Pi, Pi Roam, OMP, Amp, OpenCode의 코드와 imports는 설치된 버전에 맞춰 제공하며 전용 `skillshare-NAME.ts` 파일(OpenCode v1), OpenCode v2 디렉터리 패키지 또는 [Pi Roam 플러그인 폴더](#pi-roam)에 기록됩니다. 공통 실행 엔진을 생성하지 않습니다. command binding 스크립트는 Agent 설정 디렉터리의 `hooks/skillshare/NAME/`에 저장하며 command의 macro／명시 경로를 변경하지 않습니다. 미리보기에서 전체 경로를 확인하세요. global binding에는 `targets` 아래 선언한 계정 target 이름도 사용할 수 있습니다.

긴 코드나 스크립트는 `codeFile` 또는 `files`의 `{from: path}`로 별도 파일에서 읽을 수 있습니다. 경로는 entry를 가진 config 폴더 기준입니다(project에서는 `.skillshare/`, global의 `hooks.projects`에서는 global config 폴더). `hooks add|edit --file`도 entry 파일 위치가 아닌 선택한 config가 기준입니다. 경로는 그 폴더 안에 있어야 하며 symlink를 거칠 수 없습니다. 파일이 없으면 그 entry는 무효가 됩니다. `hooks list`와 dashboard에는 그대로 나오지만, 고치거나 지울 때까지 hooks 쓰기와 `sync --all`이 멈춥니다(다른 무효 entry와 같습니다). config를 읽을 때마다 다시 읽으며 미리보기 후 바뀌면 적용을 거부합니다.

저장할 때 참조를 유지하지만 dashboard에서 코드나 스크립트를 편집하면 inline으로 저장합니다. JSON(`hooks list --json`, Web API)은 `code`／`files` 내용과 `codeFile`／`filesFrom` 참조를 담습니다. 둘 다 보내면 내용이 현재 파일과 일치해야 합니다. Entry JSON의 `files` 값에도 `{"from": path}`를 쓸 수 있습니다.

```yaml
hooks:
  entries:
    lint:
      bindings:
        pi:
          codeFile: hooks/lint.pi.ts
        cursor:
          events:
            afterFileEdit:
              - command: .cursor/hooks/skillshare/lint/lint.sh
          files:
            lint.sh: { from: hooks/lint.sh }
```

### hook과 함께 저장하는 스크립트 {#files}

명령형 Agent의 `files`는 해당 Agent의 `hooks/skillshare/<entry>/` 폴더에 기록됩니다. 명령에서 그 폴더가 들어갈 자리에 `{files}`를 쓰면 동기화가 Agent와 머신마다 채워 넣습니다.

```yaml
hooks:
  entries:
    lint:
      bindings:
        claude:
          events:
            PostToolUse:
              - matcher: Edit|Write
                hooks:
                  - type: command
                    command: sh {files}/lint.sh
          files:
            lint.sh: |
              #!/bin/sh
              npm run lint >&2 || exit 2
```

project에서는 경로에 사용자의 머신 이름이 들어가지 않습니다. `$CLAUDE_PROJECT_DIR` 같은 Agent 고유의 project 변수, Codex의 경우 repository 루트, 또는 프로젝트 폴더에서 시작합니다. 커밋한 파일은 모든 머신에서 동작합니다. `{files}`는 `files`가 있는 binding에서만 치환되며, 폴더를 직접 지정한 명령은 계속 동작합니다. Git은 [Git hooks](#git-hooks)를 참고하세요.

v0.38.10 이하 버전은 `{files}`를 Git에서만 치환합니다. 설정을 공유하면서 서로 다른 버전을 실행하는 머신은 이런 명령을 번갈아 다시 쓰므로, 먼저 모두 업데이트하세요.

### Pi Roam code bindings {#pi-roam}

Pi Roam(1.12 이상)은 플러그인에서 hook을 실행합니다. 플러그인은 `plugin.json`과 harness extension을 추가하는 `worker.ts`가 있는 폴더입니다. `worker.ts`를 `bindings.pi-roam.code`로 지정하면 Skillshare가 폴더 전체 `~/.config/pi/plugins/skillshare-NAME/`(Linux에서 `$XDG_CONFIG_HOME`이 설정되어 있으면 `$XDG_CONFIG_HOME/pi/plugins/`)를 기록합니다:

| 파일 | 내용 |
|---|---|
| `worker.ts` | 작성한 코드 그대로 |
| `plugin.json` | 플러그인의 name, title, description |
| `plugin.ts` | 플러그인 자신의 이름인 `hookPlugin`을 export하며 `worker.ts`가 import합니다 |

```yaml
hooks:
  entries:
    no-rm-rf:
      bindings:
        pi-roam:
          code: |
            import { contribute, defineFacet } from "@earendil-works/pi-roam/v1";
            import { defineExtension, hook, ToolTask } from "@earendil-works/pi-roam/v1/worker";
            import { HarnessPlugins } from "@earendil-works/pi-roam/v1/worker/harness";
            import { hookPlugin } from "./plugin.ts";

            const id = hookPlugin.id("hooks");

            export default defineFacet((host) => {
              contribute(host, id, (self) => {
                self.contribute(HarnessPlugins, [
                  defineExtension({
                    name: id,
                    hooks: [
                      hook(ToolTask, {
                        beforeTool: (call) =>
                          call.name === "bash" && String(call.arguments.command).includes("rm -rf")
                            ? { block: "rm -rf is not allowed" }
                            : undefined,
                      }),
                    ],
                  }),
                ]);
              });
            });
```

위 예시처럼 id는 `hookPlugin`에서 가져오세요. Pi Roam은 다른 플러그인이 이미 사용하는 id를 가진 플러그인을 건너뜁니다. 다른 hook은 [harness 가이드](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md)를 참고하세요.

실행 중인 Pi Roam은 이미 로드한 플러그인을 유지합니다. 동기화한 뒤 Pi Roam에서 **Apply**를 누르거나 `pi-roam apply`를 실행하세요. Skillshare는 Pi Roam을 다시 시작하지 않으며 코드가 컴파일되는지도 확인하지 않습니다. Pi Roam은 이 플러그인을 머신 전체에 로드하고 프로젝트별 플러그인이 없으므로, 이 binding은 프로젝트 모드, `hooks.projects` 아래, 계정에서는 거부됩니다.

이 설정을 공유하는 모든 머신에는 `pi-roam`을 아는 Skillshare 릴리스가 필요합니다. 이전 릴리스는 지원하지 않는 Agent라고 보고하고 어떤 hook도 동기화하지 않습니다. 제거한 hook을 되살리려면 다시 추가하세요. 백업 하나는 플러그인 전체가 아니라 폴더의 파일 하나를 복원합니다.

Skillshare는 hook의 `worker.ts`만 기록합니다. 페이지, 저장 데이터 또는 승인 프롬프트까지 있는 플러그인은 완전한 플러그인이므로 [`plugin add`](./plugin.md#pi-roam)로 설치하세요. 직접 만든 플러그인 폴더는 worker 파일이 hook을 추가하면 `hooks list`에 표시되지만, 가져오거나 제거하지 않습니다.

### Oh My Pi code bindings {#omp}

설치된 OMP 버전의 extension API에 맞춰 `bindings.omp.code`를 사용하세요. Skillshare는 소스를 그대로 복사하며, shell event를 변환하거나 검증을 위해 extension을 실행하지 않습니다. OMP에는 project trust 확인이 없으므로, 동기화된 project extension은 다음 OMP 시작 시 실행될 수 있습니다.

OMP의 `hooks/pre`와 `hooks/post` factory는 관리되지 않는 추가 소스로 남습니다. 목록에는 표시되지만 `extensions`로 import되지 않습니다. import하면 같은 factory가 두 번 로드될 수 있기 때문입니다. 대상 디렉터리에서 직접(`--file` 없이) 기존의 독립 extension을 import하면 해당 파일을 인수하며, 다음 동기화 때 `skillshare-NAME.ts`를 쓰고 백업 후 원래 파일을 삭제합니다(같은 이름의 기존 `skillshare-NAME.ts`는 그 자리에서 인수). 원래 파일은 `hooks restore`로 복원할 수 있으며, `--file`로 import할 때는 원본 파일을 삭제하지 않습니다.

Pi와 OMP는 모두 `PI_CODING_AGENT_DIR`을 따릅니다. binding이 같은 출력 파일로 해석되면 Skillshare는 쓰기 전에 계획을 차단합니다. 둘 다 관리할 때는 서로 다른 명시적 계정 디렉터리를 사용하세요.

## 네이티브 저장 위치 {#native-destinations}

| Agent | Global | Project | Format |
|---|---|---|---|
| Git | `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig` | `<git-common-dir>/skillshare/hooks.gitconfig` | Git 2.54+ `hook.<name>` |
| [Claude Code](https://code.claude.com/docs/en/hooks) | `~/.claude/settings.json` | `.claude/settings.json` | `hooks` event map with matcher groups |
| [Codex](https://learn.chatgpt.com/docs/hooks) | `~/.codex/hooks.json` | `.codex/hooks.json` | Wrapped `hooks` event map |
| [Gemini CLI](https://geminicli.com/docs/hooks/reference/) | `~/.gemini/settings.json` | `.gemini/settings.json` | `hooks` event map |
| [Copilot CLI](https://docs.github.com/en/copilot/reference/hooks-reference) | `~/.copilot/hooks/skillshare-NAME.json` | `.github/hooks/skillshare-NAME.json` | Version 1, `hooks` event map |
| [Cursor](https://cursor.com/docs/hooks) | `~/.cursor/hooks.json` | `.cursor/hooks.json` | Version 1, native lowerCamelCase events |
| [Factory Droid](https://docs.factory.com/harness/hooks) | `~/.factory/hooks.json` | `.factory/hooks.json` | Unwrapped event map |
| [Qwen Code](https://qwenlm.github.io/qwen-code-docs/en/users/features/hooks/) | `~/.qwen/settings.json` | `.qwen/settings.json` | `hooks` event map |
| [Antigravity](https://antigravity.google/docs/hooks) | `~/.gemini/config/hooks.json` | `.agents/hooks.json` | hook마다 하나의 이름 있는 블록 |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/hooks/) | `$XDG_CONFIG_HOME/muse/settings.json`（기본값 `~/.config/muse/…`） | `.muse/hooks.json` | `hooks` event map, matcher 그룹 포함 |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md) | `~/.pi/agent/extensions/skillshare-NAME.ts` | `.pi/extensions/skillshare-NAME.ts` | Native extension code |
| [Pi Roam](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md) | `~/.config/pi/plugins/skillshare-NAME/` (Linux: `$XDG_CONFIG_HOME` 설정 시 `$XDG_CONFIG_HOME/pi/plugins/…`) | 없음 | `worker.ts`가 있는 플러그인 폴더 (위 참고) |
| [Oh My Pi](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/extensions.md) | `~/.omp/agent/extensions/skillshare-NAME.ts` | `.omp/extensions/skillshare-NAME.ts` | Native OMP extension code |
| [Amp](https://ampcode.com/docs/plugin-api) | `~/.config/amp/plugins/skillshare-NAME.ts` | `.amp/plugins/skillshare-NAME.ts` | Native plugin code |
| [OpenCode](https://opencode.ai/docs/plugins/) | `~/.config/opencode/plugins/skillshare-NAME[.ts]` | `.opencode/plugins/skillshare-NAME[.ts]` | v1 file; v2 directory package (see below) |

계정 target의 `config_dir`을 가리키는 경우를 제외하고 global scope는 네이티브 설정 디렉터리 환경 변수 override를 사용합니다. 프로젝트의 네이티브 hook 파일은 프로젝트 안에 기록됩니다. `--trust`를 확인하면 검증된 각 Codex 홈에 신뢰가 별도로 기록됩니다. Codex inline TOML 같은 다른 소스는 별도로 유지됩니다. Antigravity와 CLI(`agy`)는 같은 `hooks.json`을 읽습니다. 각 hook은 이름이 붙은 블록 하나이며 가져와도 이름이 유지됩니다. matcher group(`matcher`와 `hooks` 목록)은 `PreToolUse`와 `PostToolUse`만 사용하며, 다른 이벤트는 handler를 바로 나열합니다. 다른 이벤트 아래에 `hooks` group이 있으면 Antigravity가 파일 전체를 무시하므로 그런 entry는 오류가 됩니다. `hooks list`와 dashboard에는 수정이 필요하다는 표시와 함께 그대로 나오며, handler를 바로 나열한 형태도 함께 보여 줍니다. dashboard에서는 확인 후 그 수정을 적용할 수 있습니다. entry를 고치거나 지울 때까지 모든 hooks 쓰기와 `sync --all`이 멈추며 대상 파일은 바뀌지 않습니다. CLI의 `~/.gemini/antigravity-cli/settings.json`에 있는 hooks는 별도로 유지됩니다. Droid의 독립 hooks 파일은 로딩 소스를 바꿀 수 있으므로 기존 inline hooks를 먼저 확인하세요. Muse Code는 사용자 hooks를 MCP 서버와 Muse 자체의 `hooks.state`가 있는 `settings.json`에 보관하며, 이 둘은 그대로 유지됩니다. Muse는 `schema_version`이 없는 설정 파일을 거부하므로, 동기화는 이 값이 없는 파일에 `"schema_version": 1`을 추가합니다. Muse는 목록에 없는 필드가 있는 handler를 건너뛰고, 필드 타입이 잘못되면 그 파일의 모든 hook을 무시하므로 이런 binding은 오류입니다. handler는 `type: command`, `command` 또는 `commandWindows`(`command_windows`도 가능), 초 단위 정수 `timeout`, `statusMessage`, `async`, `onFailure`, `outputCapabilities`, `silent`, 그리고 `PreToolUse`, `PermissionRequest`, `PostToolUse`의 `if`를 사용할 수 있습니다. `UserPromptSubmit`과 `Stop`은 matcher를 받지 않습니다. Muse는 세션이 시작될 때 hooks를 불러오며, 프로젝트 hooks는 신뢰된 폴더에서만 불러옵니다. Copilot은 신뢰된 폴더에서만 `.github/hooks`의 프로젝트 hooks를 불러옵니다.


Droid inline hooks가 활성화된 경우 독립 파일 생성을 거부합니다. 가져와서 검토하고 원래 inline hooks를 제거한 뒤 동기화하세요.

## Agent의 다른 계정 {#accounts}

`agent`와 `config_dir`을 선언한 target은 자기 이름으로 hooks를 받을 수 있습니다. Claude, Codex, Pi, OMP, Muse 계정은 해당 Agent의 네이티브 binding 형식을 사용합니다. `git` 키는 항상 Git config hooks를 뜻하므로 `git`이라는 이름의 계정은 hooks를 받지 않으며, `git` binding을 사용하는 entry가 있으면 계획에 경고가 표시됩니다. 다른 이름을 사용하세요.

```yaml
targets:
  codex-2:
    agent: codex
    config_dir: ~/.codex-2
    skills: {enabled: false}
hooks:
  entries:
    check:
      bindings:
        codex-2:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "echo checked"
```

| 계정의 Agent | 네이티브 대상 |
|---|---|
| `claude` | `<config_dir>/settings.json` |
| `codex` | `<config_dir>/hooks.json` |
| `pi` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `omp` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `muse` | `<config_dir>/settings.json` |

command 스크립트는 `<config_dir>/hooks/skillshare/NAME/`에 기록됩니다. 계정은 global에서만 지원합니다. 모든 계정이 같은 프로젝트 파일을 읽으므로 project 설정과 `hooks.projects`에서는 Agent 자체를 지정합니다. `config_dir`이 없으면 경고하고 건너뛰며 계정 홈을 만들지 않습니다.

`CODEX_HOME`, `CLAUDE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`이 선언한 계정 디렉터리를 가리키면 일반 Agent binding은 내장 기본 홈을 사용하고 plan에 경고를 표시합니다. 각 계정은 자기 `config_dir`을 사용합니다. 다른 override는 기존대로 적용됩니다. Muse에는 전용 변수가 없습니다. `XDG_CONFIG_HOME` 때문에 `$XDG_CONFIG_HOME/muse`가 계정의 `config_dir`이 되면 일반 `muse` binding이 그 계정의 `settings.json`에 기록하므로, 그렇지 않은 shell에서 skillshare를 실행하세요. symlink를 포함해 같은 디렉터리로 해석되는 두 binding key를 한 번에 동기화할 수 없습니다.

target이 삭제되거나 홈이 이동하거나 계정 홈이 없으면 관리 중인 출력과 소유권 기록을 그대로 두고 경고합니다. target이나 디렉터리를 복원하면 다시 관리할 수 있습니다. 파일을 바꾸지 않고 특정 항목의 보류된 소유권을 해제하려면 `skillshare hooks sync NAME --replace -g`를 미리 보고 실행하세요. target 제거 시 binding이 여전히 그 이름을 쓰면 경고합니다. 다음 hooks 동기화 전에 binding도 제거하세요.

`skillshare hooks import --from codex-2 -g --json`으로 계정에서 가져옵니다. 대시보드는 **codex-2 (Codex)**로 표시하고 Codex event와 편집기를 사용합니다. 각 Codex 홈에서 변경된 hooks를 `/hooks`로 검토하고 신뢰해야 합니다. `--trust`를 주지 않으면 동기화는 신뢰를 바꾸거나 hooks를 실행하지 않습니다.

### Codex 신뢰 {#codex-trust}

Codex는 신뢰된 사용자 수준 hook만 실행하며, 그 신뢰를 같은 홈의 `config.toml`에 `hooks.state."<hooks.json>:<event>:<group>:<handler>".trusted_hash`로 저장합니다. 키가 hook의 위치이므로 Skillshare가 추가하거나 옮긴 hook은 신뢰되지 않은 상태로 시작하고, `codex exec`는 이를 건너뜁니다. hook을 제거하거나 순서를 바꿔 다른 hook의 위치가 바뀌면, Skillshare가 다시 신뢰해야 한다고 경고합니다.

```bash
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
```

`--trust`는 먼저 일반 동기화처럼 hook 파일을 씁니다. 그다음 Skillshare가 관리하는 모든 Codex 홈(계정 홈 포함)에서, Skillshare가 소유한 hooks 중 신뢰가 필요한 것이 무엇인지 Codex에 묻습니다. 각 hook의 hash는 `/hooks` 검토와 같은 호출로 `codex app-server`에서 받으므로 `codex`가 `PATH`에 있어야 합니다. Skillshare가 hash를 직접 계산하지는 않습니다.

이미 신뢰된 hook은 `unchanged`로 보고되며 답할 필요가 없습니다. hook이 새로 추가되었거나 신뢰한 뒤 command가 바뀌었다면, 해당 hooks를 command와 함께 나열하고 한 번만 묻습니다. 신뢰가 필요한 hook이 없으면 묻지 않습니다.

```
Codex trust
  stop  needs trust  codex  /home/me/.codex/hooks.json:stop:1:0
  /usr/local/bin/notify-done

? Trust 1 hook in Codex?  Yes  No
```

확인 후:

```
Codex trust
✓ stop  trusted  codex  /home/me/.codex/hooks.json:stop:1:0
```

`--yes`(`-y`)는 질문을 건너뜁니다. Codex의 검토는 사람이 실행 전에 command를 확인하도록 존재합니다. 터미널이 없고 `--yes`도 없으면 아무것도 신뢰하지 않고, hooks를 나열한 뒤 `--yes`를 알려 주는 오류로 종료합니다. `--json`도 질문하지 않습니다. `--yes`가 없으면 hooks를 `needed`로 출력하고, 0이 아닌 코드로 종료합니다. 프로젝트 JSON에는 이유를 담은 `codexTrustError`와 각 hook의 대상 `home`이 포함됩니다. `--yes`는 `--trust`와 함께일 때만 유효합니다. `--json` 출력에는 `codexTrust` 목록이 있습니다. 각 항목에는 `target`, `entry`, `key`, `command`, `action`(`needed`, `trusted`, `unchanged`)이 있고, 비활성이면 `disabled`도 있습니다.

`trusted_hash`만 기록하며 추가만 합니다. Codex에서 비활성화한 hook은 비활성 상태로 남고 보고됩니다. `enabled`, `config.toml`의 나머지 부분, Skillshare가 소유하지 않은 hooks는 건드리지 않습니다. hook이 옮겨지거나 제거되면 이전 항목은 `config.toml`에 남습니다. 이 항목은 그 위치에서 event, matcher, handler가 같은 hook에만 일치하므로 다른 hook을 신뢰하게 만들 수 없습니다.

`codex`가 `PATH`에 없거나 Codex가 실패해도 hook 파일은 그대로 기록되고, 명령은 "hook files were written, but Codex trust was not recorded"라는 메시지로 실패합니다. Codex home이 여러 개일 때 Codex가 나열하지 못하거나 기록에 실패한 home이 있어도 나머지는 계속 기록되며, 오류에는 기록된 home과 기록되지 않은 home이 표시됩니다. `--trust` 없는 `hooks sync`는 Codex를 시작하지 않고 신뢰도 바꾸지 않습니다. `hooks sync -p --trust`는 현재 프로젝트의 명령을 검토하고 각 사용자의 Codex 홈에 신뢰를 기록합니다. 폴더 신뢰는 변경하지 않습니다. 검증할 수 없는 계정은 건너뛰며 일부만 완료되면 오류를 반환합니다. `sync hooks`와 `hooks list`는 `--trust`를 지원하지 않습니다. `hooks.projects`가 프로젝트에 기록한 hook은 포함되지 않으므로 Codex의 `/hooks`에서 신뢰하세요. 대시보드의 Hooks 페이지(전역 및 프로젝트 모드)에도 같은 동작이 있습니다. 신뢰가 필요한 hooks를 command와 함께 나열하고, 대화상자에서 확인한 뒤에만 신뢰를 기록합니다.

## Git hooks {#git-hooks}

`bindings.git.commands`는 Git 2.54+의 이름 있는 config hook을 선언합니다.
각 이름에 `events: [pre-commit]`, 한 줄 `command`, 선택적 `parallel`
(Git 2.55+)을 지정합니다. 이름은 Git event 이름과 달라야 하며 영숫자로 시작하는
영숫자·`_`·`-`·`.` 128자 이내입니다. `..`와 끝의 `.`는 허용하지 않습니다.
같은 대상의 활성 entry 사이에서 이름이 중복되면 충돌합니다. 알 수 없는 event는 경고입니다.

Git은 event 인수를 command 뒤에 붙이고 각 hook에 전체 stdin을 제공합니다.
복합 셸 로직은 UTF-8 `files`에 넣고 `command: "{files}/check.sh"`로 참조하세요.
`{files}`는 각 머신의 따옴표 처리된 절대 helper 경로로 확장되며 파일은 LF와 실행 권한으로 출력됩니다.
`fi`, `done`, `esac`, `}`, `)`로 끝나는 command는 거부합니다.
Dashboard는 전체 Git binding을 YAML로 편집합니다. 순서는 entry 이름 다음 hook 이름입니다.

global 출력은 `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig`
(기본 `~/.config/git/…`)입니다. include 대상은 절대 경로 `GIT_CONFIG_GLOBAL`,
기존 `~/.gitconfig`, 기존 XDG `git/config`, 새 `~/.gitconfig` 순입니다.
project 출력은 `<git-common-dir>/skillshare/hooks.gitconfig`이며 common `config`에 include합니다.
linked worktree는 대상을 공유하므로 common directory마다 root 하나를 선언하세요.
root는 bare가 아닌 repository의 최상위여야 합니다.

쓰기 가능한 일반 config만 native lock으로 수정합니다. symlink를 통해 쓰지 않습니다.
include가 없으면 **inactive**와 수동으로 추가할 정확한 행을 표시합니다. 오래된 Git도 inactive이며
fallback dispatcher를 만들지 않습니다. Git이나 root가 없으면 출력을 건너뛰고 소유권 기록을 보존합니다.
수동 include와 includeIf는 사용자 소유이며 조건을 넓히지 않습니다.
conditional include가 있다는 사실만으로 활성화를 증명할 수 없습니다. `hooks list -g --json`의
`git`과 `projectGit`에서 capability, include, `core.hooksPath`를 확인하세요.

생성 파일 전체를 소유합니다. `--replace`는 백업 후 전체 파일을 다시 생성하며 외부 편집을 덮어씁니다.
이름이 충돌하는 외부 hook은 쓰기 가능한 일반 대상 config 안에서만 교체할 수 있습니다.
system/include 파일의 충돌과 다른 config의 활성 소유권은 교체할 수 없습니다.
`enabled=false`는 경고입니다. preview와 section backup에는 관련 없는 private config가 없습니다.
삭제/비활성화 동기화는 소유 출력과 include를 지우고 수동 include와 관련 없는 설정을 보존합니다.
restore는 이후의 관련 없는 편집을 유지하며 source를 변경하지 않습니다.
공유 파일 때문에 Git binding의 `--keep-files`는 거부합니다.

Git hook을 설정한 linked worktree를 제거해도 그 hook은 저장소의 다른 checkout에서 계속 실행될 수 있으므로, 그곳에서 `hooks list -p`와 `hooks sync -p`를 실행하면 생성 파일과 사라진 config를 경고로 알려 줍니다. 그 파일을 확인한 뒤 삭제해 hook을 멈추거나, hook을 계속 쓰려면 유지할 hook을 모두 entry 파일에 선언하고 `skillshare hooks add <name> -p --file <entry.yaml> --sync --replace`를 실행하세요. config가 있지만 현재 환경에서 보이지 않을 때도(예: 컨테이너에 마운트되지 않은 worktree) 같은 경고가 나옵니다. 그럴 때는 파일을 그대로 두세요. 삭제하면 모든 checkout에서 hook이 멈춥니다. worktree나 저장소를 옮겼다면 대신 새 위치에서 `skillshare hooks sync <name> -p --replace`를 실행하세요.

config hook과 hookdir script가 모두 실행될 수 있습니다. 이동 전에 중복을 직접 확인하세요.
Git import, hookdir 인식, script mode, 구조화 editor, doctor는 후속 phase입니다.
Windows 형식 경로는 생성하지만 Windows 실행은 검증하지 않았습니다.

전역과 프로젝트 명령에도 서로 다른 이름을 사용하세요. Git은 두 범위를 병합합니다. 비활성 상위 조건 아래의 중첩 include도 조건을 유지합니다. 읽을 수 없거나 지나치게 깊은 include 선언은 안전을 위해 동기화를 중단합니다.

plan은 실제 `add`, `update`, `remove`, `unchanged` 동작을 유지하고 실행할 수 없는 이유를 `inactiveReason`으로 따로 표시합니다. 동기화된 inactive 출력은 대기 중인 쓰기로 세지 않습니다.

## 프로젝트, 충돌과 복원

`hooks.projects`에 나열된 폴더가 없으면 동기화 시 경로와 함께 경고를 표시하고 폴더를 만들지 않고 건너뜁니다. 다른 프로젝트와 전역 항목은 계속 동기화됩니다. 폴더가 원래 경로에 돌아오면 해당 항목의 관리를 재개합니다.

global 설정의 `hooks.projects`는 절대 프로젝트 경로를 같은 Entry 형식의 `entries`에 연결합니다. **Projects → Hooks**에서 관리합니다. 거기서 **여기서 hook 관리 중지**를 누르면 루트가 `hooks.projects`에서 빠지고, 다음 동기화 때 Skillshare가 그 아래에 쓴 hook이 지워집니다. 자체 `.skillshare/config.yaml`이 있는 프로젝트는 project scope로 관리하고, 프로젝트 동기화는 해당 루트만 적용합니다.

관련 없는 설정과 소유하지 않은 hooks는 유지합니다. 내용이 같다고 소유권을 부여하지 않습니다. 소유 출력이 외부에서 편집되면 비활성화, 제거, 복원도 충돌로 보고합니다. 사용자가 추가한 command가 함께 든 그룹은 `--replace`를 써도 충돌로 남습니다. 교체하면 그 command가 지워지므로 별도 그룹으로 옮기세요. `--replace`는 matcher가 같거나 원래 자리에 있는 hook 중 command가 같은 것을 변경된 hook으로 봅니다. 같은 command가 없으면 hook을 다시 추가하고 나머지는 사용자의 것일 수 있으므로 그대로 둡니다. 편집된 사본은 직접 제거하세요. 명시적 교체는 지정한 entry에만 적용되며, 다른 entry에 충돌이 남아 있으면 동기화가 차단됩니다. 여러 hook이 충돌하면 모든 이름을 지정하세요: `skillshare hooks sync NAME1 NAME2 --replace`. dashboard의 동기화 미리보기에서는 충돌한 행의 **Take over native hooks**로 그 hook을, **Take over the conflicting native hooks**로 인수할 수 있는 충돌 전체를 추가할 수 있으며, 한 번의 동기화로 함께 인수합니다. 공유 파일의 plan 각 행에는 entry가 추가(`+`), 업데이트(`~`), 제거(`−`)하는 event가 표시되며 JSON plan의 `events`에도 포함됩니다. JSON plan의 `commands`는 각 event 뒤의 command로, entry가 쓰는 것이며 파일에서 빠지는 entry라면 제거하는 것입니다. `update`는 entry가 그 파일에 등록을 남긴다는 뜻이고, `remove`는 파일에서 완전히 빠진다는 뜻입니다. 편집은 파일의 형식(압축 또는 들여쓰기)을 유지하며, Skillshare가 추가한 `hooks` 키는 마지막 hook이 빠질 때 함께 제거합니다. Skillshare가 만든 파일은 다른 내용이 남지 않으면 삭제하며, 만들었다가 비게 된 폴더도 함께 삭제합니다. 미리보기에는 파일 삭제로 표시됩니다. 원래 있던 파일과 폴더, 그리고 사용자가 추가한 내용은 유지됩니다.

백업은 이후의 관련 없는 변경을 유지하며 네이티브 출력을 복원하고 소스 정의는 바꾸지 않습니다. **Settings → Backups → Hooks** 또는 `hooks restore`로 미리 보고 복원하세요.

**Synced**는 Skillshare가 설정을 기록했다는 뜻입니다. Agent 절차에 따라 다시 시작／로딩하세요. 신뢰, hooks 활성화와 코드 호환성은 Agent가 제어합니다. 관리 작업은 hook command를 실행하거나 네이티브 신뢰를 자동 변경하지 않습니다. Codex 신뢰는 요청할 때 [`--trust`](#codex-trust)만 기록합니다.


### OpenCode v2 디렉터리 패키지

Windows의 훅 버전 확인은 `opencode-ai`(후기 v1)와 `@opencode/cli`(v2)의 표준 npm `.cmd` 래퍼에서 설치된 `bin/opencode.exe`를 셸 없이 직접 실행합니다. 초기 v1의 Node 실행기나 사용자 지정 배치 래퍼는 추측하거나 실행하지 않습니다. 이 경우 OpenCode 계정의 `cli`를 설치된 네이티브 `opencode.exe`의 절대 경로(예: 해당 `opencode-windows-x64-baseline` 패키지의 `bin/opencode.exe`)로 설정하거나 해당 디렉터리를 `PATH` 맨 앞에 두세요. postinstall 스크립트를 실행하거나 누락된 바이너리를 복구하지 않습니다.

Skillshare는 `opencode --version`(또는 계정의 `cli`)만 실행합니다. [`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli)로 이 머신에서만 다른 CLI를 지정할 수 있고, `opencode`가 `PATH`에 없으면 Skillshare는 OpenCode Desktop에 포함된 CLI에 버전을 묻습니다. 바이너리가 없거나 실패하거나 주 버전이 1 또는 2가 아니어서 버전을 감지할 수 없으면 OpenCode binding만 건너뜁니다. 미리보기에 경고가 표시되고 기존 OpenCode 출력은 그대로 유지되며 다른 모든 Agent는 정상적으로 동기화됩니다. v1은 단일 `.ts` 파일을 유지합니다. v2는 `plugins/skillshare-NAME/index.ts`와 `package.json`(`@opencode/plugin: ^2.0.0` 선언)을 쓰고, 해당 디렉터리의 `file://` URL을 `opencode.json(c)`의 `plugins`에 추가합니다. 프로젝트 hook은 `.opencode/opencode.json(c)`를 사용합니다. 주석과 관련 없는 등록은 변경되지 않습니다. 충돌하는 JSON/JSONC 파일이나 `OPENCODE_CONFIG`/`OPENCODE_CONFIG_CONTENT` override는 hooks에서 거부됩니다. `code` binding은 두 버전 모두에서 지정한 그대로 기록되며, Skillshare는 이것이 v1 또는 v2 플러그인 API에 맞는지 확인하지 않습니다.

완전한 v2 패키지에는 `code`/`codeFile` 대신 `bindings.opencode.package`를 사용합니다. `package.json`을 포함해 상대 파일명을 UTF-8 내용에 대응시킨 맵입니다. manifest와 의존성 요구 사항은 그대로 보존됩니다. 중첩된 파일은 허용되지만 경로 이탈, 심볼릭 링크, 파일/디렉터리 충돌, `.git`, `node_modules`는 패키지 내용이 될 수 없습니다. 네이티브 편집기는 이 파일 맵을 JSON으로 표시합니다. server entry는 패키지 이름이 있는 문자열 root 또는 `./server` export이거나, 관례적인 루트 `server`/`index` 파일(`.ts`, `.tsx`, `.js`)이어야 합니다. 조건부 및 폴백 server export는 추측하지 않고 거부합니다. `package` binding에는 OpenCode v2가 필요하며, v1에서는 경고와 함께 건너뜁니다.

`hooks import --from opencode`는 네이티브 `plugins` 폴더 바로 아래의 패키지 디렉터리도 읽습니다. 대상 폴더의 단일 파일 코드 import(백업 후 원본 파일을 자동 제거)와 달리, 패키지 디렉터리 import는 소스 파일을 Skillshare의 이름이 지정된 출력으로 복사하고, 동기화 후 중복 로드를 피하려면 원본 디렉터리와 등록을 직접 제거하라고 경고합니다. 설치된 `node_modules`와 `.git`은 가져오지 않습니다. 읽을 수 없는 파일(예: 심볼릭 링크)이 있는 패키지는 해당 문제와 함께 표시되며, 다른 패키지와 단일 파일은 계속 가져올 수 있습니다. OpenCode v1에서는 `plugins` 아래의 디렉터리가 hook으로 나열되지 않습니다. 동기화, 편집, 제거는 다른 hook과 같은 소유권 검사와 백업을 사용하며, 외부에서 편집된 패키지 파일은 덮어쓰지 않고 충돌로 처리됩니다.

선언된 의존성은 로드하기 전에 직접 준비하세요. 패키지 파일을 쓸 때마다 미리보기에 이 안내가 표시됩니다. Skillshare는 플러그인 코드를 실행하지 않고, 의존성을 설치하지 않으며, v1 코드를 v2로 변환하지 않습니다. 등록되었다고 해서 플러그인이 로드되었다는 증거는 아닙니다. 두 API가 다르기 때문에 대시보드는 OpenCode 시작 코드를 의도적으로 제공하지 않습니다.
