---
sidebar_position: 4
---

# plugin

지원되는 도구 전반에서 완전한 native plugin을 관리합니다. Capability 검사는 설치 지원과 형식 검색(discovery)을 구분합니다. [Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins)부터 시작하세요.

```bash
skillshare plugin                         # 대화형 관리자
skillshare plugin add                     # Source → plugin → target → 검토
skillshare plugin discover ./my-plugin --json
skillshare plugin add ./my-plugin --target claude --target codex --no-tui
skillshare plugin add ./my-plugin --no-tui   # Skillshare에서 관리만 하고 target은 나중에 선택
skillshare plugin import review@team --from claude --no-tui
skillshare plugin list --json
skillshare plugin inspect review --json
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run --json
skillshare sync plugins --no-tui
skillshare plugin enable review --target codex --no-tui
skillshare plugin check review --json
skillshare plugin update review --target claude --no-tui
skillshare plugin update --all --no-tui
skillshare plugin remove review --no-tui
skillshare plugin prune --dry-run
skillshare plugin prune --target omp --dry-run
skillshare plugin unpack owner/repo --skills review,lint --mcp docs   # 일부 skill과 서버만
```

`enable`과 `disable`은 Agent의 네이티브 활성화 상태가 아니라 **Skillshare의 sync 선택**을 변경합니다. target 선택을 해제하면 그 선택이 저장됩니다. 다음 `sync plugins`는 정의는 유지한 채 관리되는 설치를 제거합니다. 다시 선택하면 다음 sync에서 재설치할 수 있습니다. 관리되지 않는 plugin은 영향을 받지 않습니다. target을 추가하지는 않으며, 패키지에 바인딩이 없는 target을 지정하면 그것을 추가하는 `plugin add` 명령을 알려 주고 실패합니다.

`--target` 없이 `add`하면(또는 대화형 선택에서 아무것도 고르지 않으면) plugin을 어디에도 설치하지 않고 Skillshare에서 관리합니다. 나중에 같은 source와 `--name`으로 target을 추가하거나 dashboard에서 해당 plugin의 행에서 선택할 수 있으며, 그때의 source가 설치됩니다. 이런 plugin은 마지막 target을 제거해도 관리 대상으로 남습니다. `--target` 없는 `remove NAME`은 Skillshare에서 제거합니다.

### 이 컴퓨터만 {#machine-local}

```bash
skillshare plugin disable review --target codex --machine-local --no-tui
```

`--machine-local`은 선택을 공유 config 대신 이 머신의 plugin 상태에 저장하므로 다른 머신은 공유 선택을 그대로 유지합니다. 이 머신에서는 `sync plugins`, `update --all`, `check`가 이 선택을 따르고, `list`와 `inspect`는 target에 `enabled on this machine only` 또는 `disabled on this machine only`로 표시합니다. 공유 config가 이미 선택한 값을 고르면(예: 이미 활성화된 target에 `enable --machine-local`) 이 재정의가 해제되며, 공유 config도 함께 바꾸는 일반 `enable`이나 `disable`도 마찬가지입니다. target이나 패키지를 제거해도 해제됩니다. 다른 머신이 공유 config에서 제거한 경우에는 이 머신의 다음 sync나 다른 변경 때 해제됩니다.

## Pi Roam {#pi-roam}

전역 모드에서 **플러그인 → 플러그인 추가**에 Git 저장소나 로컬 폴더를 입력하세요. Pi Roam 매니페스트 스키마 또는 `@earendil-works/pi-roam` 피어 의존성을 감지하고 Pi Roam 전용이면 설치 미리보기를 자동으로 표시합니다. `npm:` 패키지는 대상 목록에서 Pi Roam을 선택하거나 `pi-roam plugin install npm:@scope/package`를 붙여넣으세요.

실행 중인 로컬 Pi Roam 1.12.x 기본 인스턴스 소유자만 소스를 관리합니다. macOS와 Linux에서는 경고를 확인하고 활성화할 플러그인을 선택한 후 설치하세요. Pi Roam은 소스 전체를 설치하므로 기본 활성 플러그인은 선택하지 않아도 꺼지기 전에 실행될 수 있습니다. Pi Roam 전용 섹션에 설치된 소스가 표시됩니다. 대시보드에서 설치하면 자동으로 관리됩니다. 다른 소스는 ‘Skillshare로 관리’를 선택하고 확인하세요. 재설치하거나 활성화 상태를 바꾸지 않습니다. 원격 소스도 업데이트 확인에 포함됩니다. 업데이트 전 버전 또는 커밋과 영향을 받는 모든 플러그인을 확인하세요. Windows에서는 CLI로 설치하세요. 기존 Pi 계정명이 `pi-roam`이면 먼저 이름과 참조를 변경하세요.

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

`enable`과 `disable`에는 플러그인 이름을 사용합니다. `inspect`, `update`, `retry`(실패 시), `unimport`(연결 해제), `remove`에는 소스 키를 사용합니다. 제거하면 비활성 플러그인도 모두 영향을 받습니다. 종속성과 잠금은 Roam에서 확인합니다. `check`는 네트워크로 업데이트를 확인합니다.

## 명령

| Command | 동작 |
|---|---|
| `list` | 구성된 바인딩과 네이티브 설치 상태. 터미널에서는 대화형 관리자 |
| `discover SOURCE` | 로컬 폴더, `owner/repo`, HTTPS Git 저장소, GitHub 패키지 폴더 또는 Herdr 모드 링크를 검사 |
| `add [SOURCE]` | target adapter와 함께 전체 plugin을 선택하여 설치하거나, Pi나 Oh My Pi를 통해 `npm:` 패키지를 설치 |
| `import [NATIVE-ID]` | 재설치하거나 활성화하지 않고 기존 설치를 채택 |
| `unimport NAME` | 명시한 대상에서 이 기기의 가져온 설치를 제거하고 공유 소스 선언은 유지 |
| `inspect NAME` | 관리되는 패키지 하나를 검사 |
| `sync [NAME]` | 선택된 target을 재조정하고 미완료된 네이티브 작업을 재시도 |
| `check [NAME]` | source 내용을 기록된 digest와, 또는 npm 패키지 버전을 npm 최신 버전과 비교. 업데이트는 절대 하지 않음 |
| `update [NAME \| --all]` | source 변경 사항을 검토하고 지원되는 네이티브 업데이트 작업을 사용 |
| `enable / disable [NAME]` | 다음 sync에 target을 포함/제외 |
| `remove [NAME]` | 관리되는 바인딩을 제거하고 정의를 삭제 |
| `unpack SOURCE` | [Agent Plugin을 unpack](#unpack)하여 plugin으로 설치하는 대신, 고른 skill과 MCP 서버를 독립 리소스로 가져옴 |
| `prune` | 업데이트와 제거 후 남았고 아무도 쓰지 않는 [plugin 이전 사본](#prune-copies)을 휴지통으로 이동 |
| `prune --target omp` | 이전 업데이트가 남기고 아무도 쓰지 않는 [OMP marketplace와 cache](#omp-prune)를 제거 (OMP 계정의 store는 계정 이름을 지정) |

인수 없는 명령은 터미널에서 누락된 입력을 프롬프트로 요청합니다. 비대화형 변경 명령은 명시적인 입력이 필요합니다. `sync`와 `check`는 모든 패키지에 대해 동작할 수 있으며, `update`는 `--all`(`-a`)을 지정하면 관리되는 모든 패키지를 업데이트합니다. 패키지 하나를 여러 Agent에 대해 업데이트할 때(`--target` 없이, 또는 둘 이상 지정)도 Agent별로 같은 방식으로 동작합니다. 실패한 Agent는 이유와 함께 보고되고, 다른 Agent는 업데이트되며, 명령은 0이 아닌 코드로 종료됩니다. 업데이트할 다른 Agent가 없거나 `--target`을 하나만 지정하면 업데이트는 차단됩니다. `sync --all`은 plugin을 포함하지 **않습니다**. `sync plugins`를 명시적으로 사용하거나, `--plugins`를 추가해(`sync --all --plugins`) plugin sync를 마지막 단계로 실행하세요.

플러그인 소스에 접근할 수 없으면 패키지 이름 없이 실행한 `plugin check`와 `plugin sync`는 실패한 플러그인을 표시하고 나머지를 처리한 뒤 0이 아닌 종료 코드를 반환합니다. 교체할 소스를 가져올 수 없으면 기존 설치를 유지합니다.

`check`와 업데이트 미리보기는 각 plugin에 포함된 항목을 나열합니다. 설치된 버전에 없던 항목(예: hooks)이 새 버전에 추가되면 완료된 업데이트 결과에서도 `new since the installed version` 뒤에 표시합니다(`check`와 `update --dry-run`의 `--json`에서는 `addedComponents`).

`sync`는 이 컴퓨터에 CLI가 설치되어 있지 않은 Agent를 건너뜁니다. 따라서 공유 config가 일부 컴퓨터에만 있는 Agent에 패키지를 바인딩해도 동작합니다. 건너뛴 Agent마다 `skipped: omp (not installed here)` 같은 줄을 한 줄 출력하고 나머지를 적용하며 종료 코드는 0입니다. `--json`에서는 `skippedTargets`에 나열됩니다. 건너뛴 binding은 선언, 영수증, 대기 중인 제거를 유지하므로 CLI를 설치한 뒤 다음 sync에서 마무리됩니다. 그 source는 가져오지 않으므로 이 컴퓨터에 없어도 됩니다. 이런 컴퓨터에서 `sync --target omp`를 지정한 경우, 설치되어 있지만 실패하는 CLI, 그 밖의 모든 동작은 계속 차단됩니다.

Claude marketplace의 `git-subdir`는 같은 GitHub 저장소의 폴더를 지정할 수 있습니다. `discover`는 저장소, 폴더, ref를 표시합니다. `add`는 해당 위치에서 매니페스트를 읽고 `check`와 `update`에 사용할 폴더와 ref를 저장합니다. 브랜치가 사라져도 설치된 사본은 유지됩니다. Claude ID가 바뀌면 미리보기에 두 ID를 표시하고 중복 설치를 막습니다. 설정은 자동으로 이전되지 않습니다.

훅을 선언하는 Codex 플러그인을 설치하거나 업데이트하면 성공 후 `/hooks`에서 검토하라는 안내가 표시됩니다. 열려 있는 세션에 이전 오류가 계속 표시되면 세션을 재개하세요.

## 옵션

| Option | 의미 |
|---|---|
| `--target TARGET` | 반복 가능한 선택: `claude`, `codex`, `cursor`, `antigravity`(`agy` alias), `antigravity-cli`, `copilot`, `grok`, `muse`, `pi`, `omp`, `opencode`, `herdr-app`, 또는 [Agent의 다른 계정](#accounts) 이름. 아래 capability 표 참고 |
| `--plugin NAME` | source marketplace에서 plugin 하나를 선택 |
| `--name NAME` | 추가하거나 import할 때의 논리적 패키지 이름 |
| `--from TARGET` | Claude, Codex, Antigravity CLI, Copilot, Grok, Muse, Pi, OMP marketplace, OpenCode, 또는 [Agent의 다른 계정](#accounts)에서 import |
| `--share` | import한 plugin의 [네이티브 ID와 marketplace](#native-ids)를 공유 config에 기록하여 다른 머신이 Agent의 marketplace에서 설치하도록 합니다(Claude 또는 Codex에서 `import`) |
| `--accept-native` | 공유 config가 선언한 [네이티브 ID](#native-ids)를 `sync` 또는 `update`가 Agent 자체 marketplace에서 설치하도록 허용합니다. 터미널이나 대시보드에서 승인할 수 없을 때 필요합니다 |
| `--machine-local` | `enable` 또는 `disable`을 공유 config 대신 [이 컴퓨터만](#machine-local)을 위해 plugin 상태에 저장 |
| `--all`, `-a` | 관리되는 모든 plugin 업데이트(`update` 전용, 패키지 이름이나 `--source-ref`와 함께 사용할 수 없음) |
| `--dry-run`, `-n` | Skillshare나 Agent 설정을 변경하지 않고 미리보기 |
| `--source-ref REF` | `discover`, `add`, `update`를 위한 Git 브랜치, 태그, 또는 커밋. 원격 source에만 해당 |
| `--entry PATH` | 패키지 루트 기준의 명시적으로 빌드된 OpenCode JS/TS entry 또는 [Herdr launcher](#herdr-app) 실행 파일(`discover`와 `add`) |
| `--place` | 모드의 패널을 사용 중인 Herdr 레이아웃에 반드시 추가하고, 추가할 수 없으면 실패 처리(`--target herdr-app`으로 모드 하나를 `add`할 때. [Herdr app](#herdr-app) 참고) |
| `--no-place` | Herdr 모드의 파일만 추가하고 패널은 레이아웃에 추가하지 않음(`add` 전용) |
| `--revision ID` | 미리보기 이후 source, 설정, 또는 네이티브 inventory가 변경되었으면 적용을 거부 |
| `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` | `unpack`이 유지할 skill을 선택(`--include-skills`는 `--skills`의 별칭). [unpack할 항목 선택](#unpack-selection) 참고 |
| `--mcp`, `--exclude-mcp`, `--all-mcp`, `--no-mcp` | MCP 서버에 대해 동일(`--include-mcp`는 `--mcp`의 별칭) |
| `--into DIR` | unpack한 skill을 받는 skills source의 하위 디렉터리(`unpack`) |
| `--force`, `-f` | `unpack`: plugin이 소유하지 않은 skill과 서버를 교체하고 로컬 편집을 덮어씀. unpack한 plugin의 `update`와 `remove`: 로컬 편집도 덮어쓰거나 제거. 교체되거나 제거된 skill은 trash로 이동. [소유권](#unpack-ownership) 참고 |
| `--accept-audit`, `--skip-audit`, `--audit-threshold LEVEL`(`--threshold`, `-T`) | unpack한 skill의 audit 옵션(`unpack`, unpack한 plugin의 `update`). [audit](#unpack-audit) 참고 |
| `--yes`, `-y` | MCP 서버를 묻지 않고 추가하거나 변경(`unpack`, unpack한 plugin의 `update`) |
| `--json` | 기계가 읽을 수 있는 출력. TUI를 비활성화. 실패하면 0이 아닌 코드로 종료합니다. 이미 출력한 계획이나 결과가 실패를 알려 주며, 잘못된 설정 같은 그 밖의 실패는 `{"error": "..."}`를 출력합니다 |
| `--no-tui` | 대화형 메뉴를 비활성화. `tui: false`도 준수 |
| `--global`, `-g` | global Skillshare config와 네이티브 사용자 scope |
| `--project`, `-p` | project config. Claude, Antigravity, Pi, OMP, 또는 OpenCode(global로 폴백하지 않음) |

JSON 출력에는 source 경로와 네이티브 식별자가 포함됩니다. source URL에 자격 증명을 넣지 마세요. 실패한 변경 작업도 target별로는 성공한 결과를 반환할 수 있습니다. 어떤 target이든 실패하면 CLI는 0이 아닌 코드로 종료됩니다. 재시도하기 전에 결과를 확인하세요.

## Agent Plugin unpack {#unpack}

`unpack`은 [Agent Plugin](https://agent-plugins.org/specification)(루트에 `plugin.json`이 있는 source)에서 skill과 이식 가능한 MCP 서버를 꺼내 독립 리소스로 보관합니다. skill은 skills source에, MCP 서버는 `mcp.servers`에 놓이므로 일반 `skillshare sync`가 구성된 모든 Agent에 기록합니다. 네이티브 plugin으로는 설치되지 않으며, hook, command, agent, 이식할 수 없는 서버는 unpack되지 않습니다. 결과에는 건너뛴 항목으로 나열됩니다.

```bash
skillshare plugin unpack owner/repo --dry-run --json              # plugin에 든 항목 나열
skillshare plugin unpack owner/repo --skills review,lint --mcp docs
skillshare plugin unpack owner/repo --exclude-skills draft --all-mcp --target claude --target cursor
skillshare plugin unpack ./my-plugin --no-mcp --into my-plugin --name my-plugin -p
skillshare sync --all                                            # Agent에 전달
```

`SOURCE`는 기존 디렉터리, `owner/repo`, HTTPS Git URL 또는 GitHub `tree` 링크입니다. `--source-ref REF`로 브랜치, 태그, 커밋을 고정합니다. source에 plugin이 여러 개 있으면 `--plugin NAME`으로 하나를 고릅니다. `--name NAME`은 Skillshare가 기록할 이름을 정합니다(기본값: plugin의 이름). 같은 plugin을 같은 이름으로 다시 unpack하면 선택이 바뀌지만, 그 이름으로 다른 plugin을 unpack하는 것은 거부됩니다.

선택 플래그가 없으면 `unpack`은 터미널에서 묻습니다. `--no-tui`, `--json`이 있거나 터미널이 없으면 실패하고 plugin의 skill과 서버를 출력합니다. `--dry-run`은 그 목록을 출력하고 종료합니다. 선택과 함께 `--dry-run`을 쓰면 config, skill, 서버를 쓰지 않고 항목을 미리 봅니다. `--json`은 결과(`bundle`, `items`, `skipped`, `warnings`)를 출력합니다.

### unpack할 항목 선택 {#unpack-selection}

skill과 MCP 서버는 따로 고릅니다. 각각 다음 중 최대 하나를 지정합니다.

| 플래그 | 의미 | plugin이 나중에 추가하는 항목 |
|---|---|---|
| `--skills a,b` / `--mcp a,b` | 지정한 항목만(include 목록) | `new upstream ... (not selected)`로 보고되며 추가되지 않음 |
| `--exclude-skills a,b` / `--exclude-mcp a,b` | 지정한 항목을 뺀 모든 항목 | 다음 `update`에서 추가됨. 서버는 [확인](#unpack-ownership)이 필요함 |
| `--all-skills` / `--all-mcp` | 모든 항목(비어 있는 exclude 목록) | 다음 `update`에서 추가됨. 서버는 [확인](#unpack-ownership)이 필요함 |
| `--no-skills` / `--no-mcp` | 이 종류는 아무것도 선택하지 않음 | 추가되지 않음 |

두 종류 중 적어도 하나는 선택해야 하며, include에 지정한 이름이 plugin에 없으면 오류입니다. 다른 선택으로 `unpack`을 다시 실행하면 새 항목이 추가되고 더 이상 선택되지 않은 항목은 제거됩니다.

`--target AGENT`(반복 지정 또는 쉼표로 구분)는 unpack한 MCP 서버를 기록할 Agent를 정합니다. `--target none`은 어느 Agent에도 기록하지 않습니다. 지정하지 않으면 서버는 MCP 기본값을 따릅니다. skill은 source에 있는 다른 skill처럼 항상 모든 target으로 전달됩니다. `--into DIR`은 skill을 skills source의 `DIR/<skill>`에 놓으므로 이미 있는 skill과 충돌하지 않습니다. `DIR`이 skill이나 tracked repo 자체이거나 그 안에 있으면 `--force`나 `--dry-run`을 써도 거부됩니다.

### 소유권과 로컬 편집 {#unpack-ownership}

unpack한 plugin은 자신이 기록한 skill과 서버를 소유합니다. skill은 skill 메타데이터에, 서버는 이 컴퓨터의 plugin 상태에 표시됩니다(plugin의 것과 동일한 project 서버는 새로 clone한 곳에서도 소유한 것으로 인식됩니다).

- plugin이 소유하지 않은 같은 이름의 skill 또는 서버가 있으면 `unpack`이 중단됩니다. `--force`로 교체할 수 있으며, 교체되는 skill은 먼저 trash로 이동하므로 복원할 수 있습니다.
- plugin이 기록한 뒤에 편집된 skill 또는 서버는 `update`에서 건너뛰고 `modified`로 보고합니다. `update --force`는 이를 덮어쓰며, 편집된 skill은 먼저 trash로 이동합니다.
- 서버를 추가하거나, 서버가 실행하거나 받는 내용(command, args, URL, `env`, headers, bearer token)이 바뀌는 업데이트는 확인할 때까지 중단됩니다. `unpack`은 선택한 서버를 묻지 않고 추가합니다. 단, 마지막으로 unpack한 뒤 plugin이 추가한 서버는 `--mcp`로 이름을 지정하지 않으면 묻습니다. 터미널에서는 Skillshare가 묻고, 그 외에는 `--yes`를 붙여 다시 실행합니다. 확인은 표시된 커밋에 적용되므로 source가 앞서 나갔다면 거부됩니다.
- CI나 예약 스크립트처럼 터미널이 없거나 `--json`을 사용하면 Skillshare가 물을 수 없습니다. 이때 확인이 필요한 `update`나 `unpack`은 0이 아닌 코드로 종료되고 해당 plugin에는 아무것도 쓰지 않습니다. `update --all`은 다른 plugin을 계속 업데이트합니다. `skillshare plugin update --all --yes`는 아무도 보지 않은 채 변경을 받아들이므로, 먼저 `skillshare plugin update --all --dry-run`으로 목록을 확인하세요.
- `skillshare uninstall`, `move`, skill 단위 `update`, dashboard의 SKILL.md 편집기는 unpack된 skill을 거부하고 이곳을 안내합니다. 하나를 없애려면 `unpack`으로 선택을 바꾸세요.
- `skillshare mcp remove`와 dashboard의 MCP 제거 대화상자는 bundle이 소유한 서버를 거부하고 이곳을 안내합니다. 하나를 없애려면 `unpack`으로 선택을 바꾸세요. `plugin remove`는 bundle의 skill과 서버를 함께 제거합니다.

### Audit {#unpack-audit}

모든 skill은 기록하기 전에 audit됩니다. 차단 threshold 이상의 finding이 있으면 아무것도 기록되기 전에 unpack(또는 update) 전체가 중단됩니다. threshold는 `--audit-threshold`(`critical`, `high`, `medium`, `low`, `info`, 또는 `c|h|m|l|i`), 없으면 `install`과 같은 값입니다. 즉 `audit.block_threshold`, 없으면 `audit.profile`의 수준, 그것도 없으면 기본값입니다. 프로젝트에서 설정하지 않은 항목은 전역 config의 값을 사용합니다. `--accept-audit`은 계속 진행하고 검토한 커밋에 대해 finding을 승인한 것으로 기록하므로, 이후 update에서 다시 멈추지 않습니다. `--skip-audit`은 스캔을 건너뜁니다. 둘은 별개의 플래그입니다. 승인은 기록을 남기고, 건너뛰기는 남기지 않습니다.

### 범위와 `bundles` 기록 {#unpack-bundles}

`unpack`은 `-g`와 `-p`를 따릅니다. 둘 다 없으면 현재 디렉터리에 project config가 있을 때 project 모드를, 없으면 global을 사용합니다. unpack한 plugin은 해당 범위의 `config.yaml`에서 `bundles:` 아래에 기록되며([`bundles`](../targets/configuration.md#bundles) 참고), 기록한 내용은 이 컴퓨터의 state 디렉터리에서 추적됩니다.

skill 저장 경로가 프로젝트 안에 있으면 unpack한 skill과 `.metadata.json`이 `.gitignore`에 추가되므로 Git에 나타나지 않습니다. 프로젝트 안의 로컬 plugin 경로는 프로젝트 루트를 기준으로 저장됩니다. `--config local`을 사용하거나 로컬 plugin이 프로젝트 밖에 있으면 메타데이터만 무시되므로 skill을 커밋할 수 있습니다. 이미 커밋한 unpack된 skill도 Git에 계속 나타납니다. 새로 clone한 뒤에는 `skillshare plugin update --all -p`로 skill을 복원합니다. 이때 plugin의 source에 접근할 수 있어야 합니다. `plugin remove`나 선택 변경 후에도 유지된 편집된 skill은 로컬 skill이 되며 Git에 나타납니다.

### 일상 명령 {#unpack-commands}

| 명령 | unpack한 plugin에 대한 동작 |
|---|---|
| `plugin list`, `plugin inspect NAME` | 추가한 skill 및 서버와 함께 **Unpacked plugins (bundles)** 아래에 나열됨. `--json`에는 `bundles` 키가 있음. `plugins:` 아래에 네이티브로도 설치된 plugin은 Agent가 중복 로드할 수 있으므로 표시됨 |
| `plugin check [NAME]` | `up_to_date`, `update_available`, `conflict`, `modified`와 새 upstream 항목을 보고함. 아무것도 변경하지 않음. 같은 이름의 네이티브 plugin이 있으면 `NAME --target`은 그쪽을 확인함 |
| `plugin update NAME` 또는 `--all` | source를 다시 읽고 audit한 뒤 변경 사항을 기록함. `--dry-run`, `--source-ref`, `--force`, `--accept-audit`, `--skip-audit`, `--yes`, `--audit-threshold`를 받음. `--all`은 네이티브 plugin과 함께 unpack한 plugin도 업데이트함. 같은 이름의 네이티브 plugin이 있으면 `NAME --target`은 그쪽을 업데이트함 |
| `plugin remove NAME` | plugin의 skill을 trash로 옮기고 서버와 `bundles:` 항목을 제거함. 편집한 skill 또는 서버는 유지됨(내 것이 됨. 전역 모드에서는 git 또는 아카이브 source에서 온 skill은 계속 그곳에서 업데이트할 수 있음). `--force`는 이것도 제거함. `--dry-run`으로 미리 봄. `--target`을 지정하면 네이티브 plugin 연결만 제거하고 이름이 같은 압축 해제된 plugin은 유지합니다. |
| `sync`, `sync plugins` | `sync plugins`는 네이티브 plugin만 처리함. unpack한 skill과 서버를 전달하려면 `skillshare sync`(또는 `sync --all`)를 실행함 |

`skillshare update`와 `skillshare check`는 unpack한 skill을 건드리지 않으며, 여기서 plugin 이름을 지정하면 `plugin update` 또는 `plugin check`를 쓰라는 힌트와 함께 실패합니다. dashboard에서는 [Plugins 페이지](./ui.md)에서 관리합니다.

## Target 지원

| Target | Format | Global | Project | Update |
|---|---|:---:|:---:|---|
| Claude Code | `.claude-plugin/plugin.json` | 예 | 예 | 네이티브 업데이트. 관리 대상의 내용이 바뀌고 버전이 같거나 비어 있으면 `--keep-data`로 다시 설치합니다. 비활성화된 플러그인은 건너뛰며 CLI가 이 옵션을 지원하지 않으면 중단합니다. |
| Codex | `.codex-plugin/plugin.json`, Agent Plugins 루트 매니페스트, 또는 Claude 매니페스트 | 예 | 아니요 | 검토된 Source를 갱신한 뒤 다시 add, Codex에서 활성화된 경우에만 |
| Cursor | `.cursor-plugin/plugin.json` 또는 Agent Plugins 루트 매니페스트 | 예 | 아니요 | 검토된 로컬 사본 교체 |
| Antigravity Desktop | `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json` 또는 루트의 `plugin.json` (이름 명시 필수) | 예 | 예 | 검토된 로컬 사본 교체 |
| Pi | `pi` 리소스가 있는 `package.json`, 또는 `pi-package` 키워드와 관례적인 리소스 폴더 | 예 | 예, 네이티브 project trust 사용 시 | 관리되는 source 스냅샷 새로고침 |
| Oh My Pi | 네이티브 호환 메타데이터를 가진 marketplace 기반 로컬/Git plugin, 그리고 `npm:` 패키지 | 새 cache 설치/재설치, import, scope 단위 제거 | OMP의 project anchor에서 | 업데이트는 새 cache에 재설치, 제거 시 공유 cache 유지, 쓰이지 않는 것은 [`prune`](#omp-prune)으로 제거 |
| OpenCode | SDK dependency가 있는 `package.json`, `.opencode/plugins/` entry, 또는 명시적 `--entry` | 예 | 예 | 관리되는 source 스냅샷 새로고침 |
| Herdr app | plugin 매니페스트가 없는 source 루트의 `mods/<id>/main.js`, 또는 `--entry`로 지정한 launcher | 예 | 아니요 | Skillshare가 설치한 파일 교체 |

| Antigravity CLI | `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, 루트의 `plugin.json` 또는 `agy`가 허용하는 Claude 매니페스트 | 예 | 아니요 | 네이티브 활성화 상태가 확인되고 활성화된 경우에만 검토된 source를 새로고침 |
| GitHub Copilot CLI | `.plugin/plugin.json`, `.github/plugin/plugin.json`, Claude 매니페스트, 또는 Agent Plugins 루트 매니페스트 | 예 | 아니요 | 네이티브 활성화 상태가 확인되고 활성화된 경우에만 검토된 source를 새로고침 |
| Grok Build | `.grok-plugin/plugin.json` 또는 Claude 매니페스트 | import/remove만 가능. 설치에는 네이티브 trust 필요 | 아니요 | 네이티브로 업데이트 |
| Muse Code | `.muse-plugin/plugin.json`, Claude 또는 Codex 매니페스트, 또는 Agent Plugins 루트 매니페스트 | 예 | 아니요 | 새로고침된 스냅샷을 다시 설치. Muse에서 비활성화한 plugin은 비활성화 유지 |
| Kimi Code | `kimi.plugin.json` 또는 `.kimi-plugin/plugin.json` | discovery만 가능 | 아니요 | 자동화되지 않음 |
| Hermes | `.hermes-plugin/plugin.yaml` | discovery만 가능 | 아니요 | 자동화되지 않음 |
| Devin | `.devin-plugin/plugin.json` | discovery만 가능 | 아니요 | 자동화되지 않음 |

Kimi의 비대화형 lifecycle, Hermes의 profile inventory/consent, Devin의 로컬 inventory/trust/cloud 구분은 아직 이러한 adapter들에 의해 검증되지 않았습니다. 이들의 형식은 discovery 중에 표시되지만, 설치는 사유와 함께 비활성화됩니다. source가 target을 선언한다고 해서 Skillshare가 이를 관리할 수 있다는 의미는 아닙니다. `list --json`과 `discover --json`은 허용된 작업과 함께 `targetDefinitions`를 포함합니다. discovery는 또한 각 형식의 버전, 구성 요소, entry, 검증 문제에 대한 `targetInfo`를 노출합니다. 손상된 매니페스트는 해당 target에만 격리되며, 잘못된 카탈로그는 유효한 형식을 숨기지 않고 경고로 보고됩니다.

Claude Code의 [mod](https://code.claude.com/docs/en/plugins/mods/overview)는 Claude Code 안에서만 실행됩니다. Claude package의 `hooks/hooks.json`에 `modules`만 있고 hook 이벤트가 없으면, Claude 매니페스트를 읽는 다른 Agent에는 hooks를 뺀 나머지만 제시되고, mod만 있는 package는 제시되지 않습니다.

### Another account of an Agent {#accounts}

[Agent의 다른 계정](/docs/reference/targets/configuration#agent-config-dir)으로 선언된 target은 `claude`, `codex`, `opencode`, `pi`, `data_dir`가 있는 `muse`(아래 참고), 그리고 `config_dir`이 이름 있는 profile의 agent 디렉터리 `~/.omp/profiles/<name>/agent`인 OMP 계정(아래 참고)에 대해 plugin target이기도 합니다. Skillshare는 `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`(OMP profile 계정은 `OMP_PROFILE=<name>`)을 통해 해당 Agent 자체의 CLI를 그 계정의 config 디렉터리에 대해 실행합니다:

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

```bash
skillshare plugin add owner/repo --target claude-work
skillshare plugin import demo@market --from claude-work
```

[`cli`](/docs/reference/targets/configuration#agent-config-dir)가 설정된 계정은 대신 그 호환 CLI(예: Pi 계정의 `omo`)를 같은 config 디렉터리에 대해 실행합니다. Pi 계정은 `SENPI_CODING_AGENT_DIR`와 `OMO_CODING_AGENT_DIR`도 설정합니다. Pi의 fork는 `PI_CODING_AGENT_DIR`보다 이 두 변수를 먼저 읽기 때문입니다. CLI를 찾을 수 없으면 작업이 실패하며, Skillshare가 Agent 자체 CLI로 대신 실행하지는 않습니다.

Muse 계정은 [`data_dir`](/docs/reference/targets/configuration#agent-config-dir)가 있으면 plugin target이 됩니다. Muse는 설치된 plugin을 `$XDG_DATA_HOME/muse` 아래에 보관하는데 `config_dir`은 이 위치를 포함하지 않으므로, Skillshare는 `config_dir`과 `data_dir`의 상위 폴더를 각각 `XDG_CONFIG_HOME`과 `XDG_DATA_HOME`으로 설정해 `muse`를 실행합니다. `data_dir`이 없는 Muse 계정에는 plugin이 없습니다. 그 계정의 Muse가 사용자 자신의 plugin 저장소를 함께 쓰게 되기 때문입니다.

```yaml
targets:
  muse-work:
    agent: muse
    config_dir: ~/.muse-work/muse
    data_dir: ~/.local/share/muse-work/muse
```

그 Muse를 `XDG_CONFIG_HOME=~/muse-config`와 `XDG_DATA_HOME=~/muse-data`로 실행한다면 `config_dir: ~/muse-config/muse`와 `data_dir: ~/muse-data/muse`로 설정하세요.

Skillshare를 실행하는 셸의 `XDG_DATA_HOME`이 계정의 저장소를 가리키면 `muse` target은 차단됩니다. 계정의 plugin을 사용자 자신의 것으로 관리하게 되기 때문입니다. 사용자 자신의 Muse plugin을 관리하려면 이 변수가 없는 셸에서 Skillshare를 실행하세요.

OMP 계정의 `config_dir`이 이름 있는 profile의 agent 디렉터리 `~/.omp/profiles/<name>/agent`이면 그 계정도 plugin target이 됩니다. Skillshare는 `OMP_PROFILE=<name>`(또는 계정의 `cli`)으로 `omp`를 실행하고 해당 profile의 plugin store, marketplace registry, cache만 관리합니다. 다른 OMP `config_dir`은 OMP의 plugin store를 바꾸지 않으며 plugin target이 되지 않습니다. 셸의 `OMP_PROFILE` 또는 `PI_PROFILE`이 같은 profile을 선택하면 일반 `omp` target은 그 profile에서 차단됩니다.

계정은 자신이 속한 Agent의 작업을 그대로 수행하면서 바인딩은 자기 이름으로 따로 관리하므로, 한 계정에는 plugin을 설치하고 다른 계정에는 설치하지 않을 수 있습니다. 계정은 global scope에만 존재합니다. 프로젝트의 plugin은 특정 계정이 아니라 프로젝트에 속합니다. `--target`과 `--from`은 계정 이름을 받으며, 터미널 선택기와 대시보드의 Plugins 페이지는 이를 Agent 옆에 나열합니다.

### Cursor와 Antigravity

이 adapter들은 전체 plugin을 문서화된 로컬 discovery 디렉터리로 복사합니다. CLI 실행 파일이 필요하지 않으며 marketplace 레지스트리를 수정하지도 않습니다:

- Cursor: `~/.cursor/plugins/local/<name>`. local import가 허용되어 있어야 합니다. Cursor를 다시 로드하고 Customize를 확인하세요. 동일한 이름의 설치된 marketplace plugin은 local 사본보다 우선합니다.
- Antigravity desktop: global로는 `~/.gemini/config/plugins/<name>`, workspace에서는 `.agents/plugins/<name>`(또는 기존의 `_agents/plugins/` 디렉터리). 두 workspace 디렉터리가 모두 존재하면 먼저 통합하세요.
  네이티브 매니페스트는 `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, 루트의 `plugin.json` 순서로 찾습니다. 여러 플러그인을 제공하는 저장소에 `.antigravity-plugin/marketplace.json` 파일이 있으면 `antigravity` 및 `antigravity-cli`는 이 카탈로그만 사용하며 `.claude-plugin/marketplace.json` 파일로 폴백하지 않습니다.
- 독립형 **agy CLI**는 별도의 plugin store를 가지고 있습니다. `antigravity` target은 해당 CLI store가 아니라 desktop/workspace discovery 경로를 관리합니다. `agy`는 단지 Skillshare target alias일 뿐입니다. 독립형 CLI에는 `--target antigravity-cli`를 사용하세요. `--target agy`는 기존의 desktop 의미를 그대로 유지합니다.

이러한 local 패키지에는 `plugin add`를 사용하세요. 기존의 local 폴더나 marketplace 설치를 import하는 것은 지원되지 않습니다. Skillshare는 소유하지 않은 폴더, symlink, 또는 로컬에서 편집된 관리 콘텐츠를 덮어쓰기를 거부합니다. plugin의 hook이 실행되며 남기는 Python `__pycache__` 폴더는 편집으로 보지 않습니다. 명시적인 Antigravity 매니페스트 이름은 Git checkout과 스냅샷 전반에서 identity를 안정적으로 유지합니다.

### Herdr app {#herdr-app}

`herdr-app` target은 파일을 복사해 Herdr mod와 launcher 앱을 설치합니다. global 전용이며 Skillshare는 패키지 코드를 직접 실행하지 않습니다. Herdr의 홈은 `$HERDR_APP_HOME`이고, 설정되지 않았으면 `~/.config/herdr-app`입니다.

플러그인 매니페스트와 marketplace 카탈로그가 없는 source에서는 루트의 `mods/<id>/main.js`를 모드로 찾아 `<herdr home>/mods/<id>`에 설치합니다. 큰 저장소 안에 있는 패키지는 `mods/`를 포함한 GitHub 폴더 링크를 붙여넣으세요. 특정 모드만 고르려면 `mods/<id>/main.js` 링크를 붙여넣으세요. 업데이트는 링크의 ref를 사용하며 `--source-ref`로 바꿀 수 있습니다.

대시보드에서는 **저장소 또는 폴더**에 링크를 붙여넣고 검색하세요. 런처라면 **Herdr 런처 실행 파일**에 경로도 입력하고, 모드라면 비워 두세요. 런처는 일반 `package.json`도 사용할 수 있습니다.

Herdr 모드가 여러 개 표시되면 함께 선택하고 변경 사항을 한 번에 검토할 수 있습니다. 각 모드는 개별 관리하며 레이아웃과 테마는 가져오지 않습니다. Herdr가 `place` 설정에 따라 추가한 레이아웃 항목은 모드를 제거해도 남습니다.

`mod.json`에서 `left`, `right`, `top`, `bottom` 위치를 명시한 모드 하나를 추가하면 **Herdr에서 모드 패널 표시**가 기본으로 켜지며, CLI는 플래그 없이 배치합니다. Herdr가 열려 있으면 미리보기에 파일 설치와 함께 사용 중인 레이아웃에 패널을 추가하는 내용이 포함되며, 다시 설치할 때도 마찬가지입니다. 창은 그 레이아웃에 그대로 머뭅니다. 공식 Skillshare 모드도 Mod 패키지와 Layout 패키지 어느 쪽에서든 같은 방식으로 버튼과 패널을 추가합니다. 이미 있는 배치는 중복되지 않습니다. Herdr가 닫혀 있으면 Dashboard와 CLI는 파일만 설치하고, Herdr를 연 뒤 모드를 다시 추가하라고 안내합니다. `--place`를 지정하면 이 경우가 오류가 됩니다. Dashboard에서는 이후 해당 모드의 메뉴에 **Herdr에 패널 표시**가 나타나며, 설치된 파일은 그대로 두고 패널만 추가합니다. 파일만 설치하려면 미리보기 전에 옵션을 해제하세요(CLI에서는 `--no-place` 지정).

Herdr는 자체 레이아웃(`main`, `terminals`, `win98`)을 시작할 때마다 교체하므로, 이 중 하나를 사용 중이면 Skillshare가 먼저 `<name>-skillshare`라는 이름으로 한 번 복사하고 그 복사본으로 전환합니다. 이후에 배치하는 모드는 그 복사본에 들어가며, 창이 원래 레이아웃으로 돌아가 있었다면 다시 그 복사본으로 전환합니다. 각 모드의 노드에는 고유한 ID(`skillshare-dock-<mod>`, 공식 Skillshare 모드는 `skillshare-toggle`과 `skillshare-panel`)가 있어 여러 모드가 서로를 덮어쓰지 않고 하나의 레이아웃을 공유합니다.

Herdr 선택을 해제하고 동기화하면 모드가 제거되고 그 노드가 레이아웃에서 빠지며, 선언은 유지되고 창은 이동하지 않습니다. 다시 선택하고 동기화하면 모드를 다시 설치하고 노드를 되돌립니다. 레이아웃이 바뀌어 노드가 더 이상 들어맞지 않으면 모드는 설치되고 결과에 그 사실이 표시됩니다. **제거**는 그 모드 자신의 노드만 빼고 사용자의 수정과 다른 모드는 그대로 둡니다. Skillshare가 Herdr 레이아웃으로 만든 복사본은 다른 모드가 배치되어 있지 않고 레이아웃도 크기와 테마도 바뀌지 않았다면, 창을 원래 레이아웃으로 되돌린 뒤 삭제합니다. 그렇지 않으면 유지합니다. 이전 버전이 기록한 레이아웃 복사본은 수정되지 않았다면 이전처럼 전환을 되돌리고 삭제하고, 수정된 것은 제거한 모드의 노드를 뺀 채 유지합니다. 필요한 레이아웃 전환을 위해 Herdr를 열어 두세요.

mod 폴더 밖을 가리키는 링크는 복사되지 않습니다.

```bash
skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
skillshare plugin add owner/lantern --entry bin/lantern-app --target herdr-app --no-tui -g
```

Lantern 같은 launcher 앱에는 source 안의 실행 파일 경로인 `--entry`가 필요합니다. 명령 이름은 entry 파일 이름을 따르므로 `bin/lantern-app`은 `lantern-app`이 됩니다. Skillshare는 source를 state 디렉터리에 복사하고 관리되는 entry 경로를 출력합니다. 명령이 이 경로를 가리키게 하세요. 경로는 update 후에도 바뀌지 않습니다. launcher는 macOS와 Linux에서만 동작합니다.

Skillshare는 설치된 폴더 전체를 관리하고 업데이트할 때 교체합니다. 로컬 수정은 보존할 때까지 업데이트와 제거를 차단합니다. 설치된 폴더의 숨김 파일, `node_modules`, `__pycache__`는 수정 검사에서 제외하며, mod 루트의 `jsconfig.json`과 `.d.ts` 파일도 제외하고 업데이트할 때 유지하지 않습니다. source에 있으면 복사합니다. 제거는 생성 파일을 포함한 폴더 전체를 삭제합니다. 교체가 중단되면 다시 시도하기 전에 표시된 백업을 확인하세요.

Skillshare는 자신이 설치하지 않은 mod나 launcher를 인계하지 않으며 `import`도 지원하지 않습니다. 같은 이름의 mod나 launcher가 이미 있으면 `add`가 거부됩니다. 먼저 옮겨 둔 뒤 다시 add하세요.

```bash
mv ~/.config/herdr-app/mods/my-mod ~/my-mod.bak
```

`update`는 설치 경로를 표시하며 mod가 실행 중이라는 뜻은 아닙니다. Herdr는 파일이 바뀌면 mod를 다시 불러옵니다. `herdr-app status`로 확인하세요. `place: none`인 mod는 자동으로 배치되지 않으므로 레이아웃에 직접 추가하세요. launcher를 update하기 전에 앱의 채팅과 readout을 닫고, update 후 다시 여세요.

Herdr app이 없는 머신(홈이 없음)에서는 `sync`, `check`, `update`가 `herdr-app` 바인딩을(launcher 포함) 아무것도 가져오지 않고 건너뛰며, plugin의 다른 target은 그대로 실행됩니다. 바인딩 선언은 유지됩니다. 그런 머신에서 `herdr-app`으로의 `add`는 거부됩니다. `remove`는 홈을 만들지 않고 바인딩을 제거하며 나머지 작업은 건너뜁니다. 홈이 있지만 폴더가 아니면 이 target은 차단됩니다.

### Oh My Pi (OMP) {#omp}

OMP는 Pi의 패키지 명령이 아니라 자체 marketplace lifecycle을 사용합니다. Skillshare는 검토한 로컬/Git plugin source를 관리하고, `name@marketplace`로 식별되는 네이티브 marketplace 항목을 import합니다:

```bash
skillshare plugin add ./my-omp-plugin --target omp --dry-run --json -g
skillshare plugin add ./my-omp-plugin --target omp --no-tui -g
skillshare plugin import demo@my-market --from omp --dry-run --json -g
```

설치하려면 OMP **18.6.1+**, 검토한 로컬/Git source, 검증되었고 이전에 사용되지 않은 cache 대상 경로, 그리고 아직 존재하지 않는 scope-local 런타임 대상 경로가 필요합니다. 런타임 패키지 이름은 marketplace 이름만이 아니라 검토한 source에서 가져옵니다. 기존 모듈 디렉터리나 링크가 있으면 교체하지 않고 설치를 차단합니다. 대상 경로는 미리보기에 묶이며 설치 전에 다시 확인됩니다. adapter는 plugin 트리를 한데 유지하고, 네이티브 marketplace 설치를 사용하며, 결과 등록을 검증합니다. 카탈로그는 `.omp-plugin/marketplace.json`을 우선하며, OMP 카탈로그가 없을 때만 `.claude-plugin/marketplace.json`으로 돌아갑니다. OMP entry는 `package.json`에 `omp.extensions` 또는 `pi.extensions`를 선언한 package를 가리킬 수 있으며, npm 이름이 다르거나 없어도 marketplace의 plugin 이름을 사용합니다. 각 카탈로그가 같은 이름의 plugin을 서로 다른 폴더에 두면 OMP는 자체 경로, 버전, components를 유지합니다. 텍스트 discovery는 build별로 행을 나누고, JSON은 하나의 논리 candidate를 유지하며 `targetInfo`에 target별 경로와 metadata를 제공합니다. target 버전이 다르거나 하나라도 알 수 없으면 공통 `version`은 비어 있으며, Agent 없이 추가해도 임의의 build 버전을 기록하지 않습니다. OMP 카탈로그가 있으면 OMP entry가 없거나 잘못되어도 Claude build로 돌아가지 않습니다. 미리보기는 파일을 쓸 수 있는 OMP의 네이티브 `--dry-run`을 호출하지 않습니다. 적용하기 전에 source를 검토하세요. OMP는 다음 시작 시 project trust 확인 없이 plugin extension과 tool을 프로세스 안에서 실행할 수 있습니다. 설치되었다고 해서 해당 리소스가 성공적으로 로드되었다는 증거는 아닙니다.

**npm 의존성:** `omp plugin install`은 plugin을 복사할 뿐, plugin이 import하는 패키지는 설치하지 않습니다. plugin의 `package.json`에 `dependencies` 또는 `optionalDependencies`가 있으면 Skillshare는 이어서 OMP가 설치한 cache 폴더에서 `bun install --production --omit=peer --ignore-scripts`를 실행하므로, source에 `node_modules`를 함께 넣을 필요가 없습니다. bun은 plugin 자체 폴더에 있는 lockfile을 사용하며, 더 큰 저장소의 루트에 있는 lockfile은 복사되지 않습니다. plugin 자체의 `postinstall`을 포함해 어떤 설치 스크립트도 실행하지 않으므로, 네이티브 코드가 있는 의존성은 prebuild를 함께 제공해야 합니다. OMP가 Pi 런타임을 직접 제공하므로 peer 의존성은 건너뜁니다. 의존성은 검토한 스냅샷에 포함되지 않습니다. Skillshare를 실행하는 컴퓨터의 `PATH`에 bun이 있어야 하며, 없으면 설치가 차단됩니다. bun이 실패하면 Skillshare는 아래에서 설명하는 scope 단위 adapter로 plugin을 그 scope에서 다시 제거하고 cache는 유지합니다. 메시지에 표시된 `bun install` 명령을 그 폴더에서 실행해 원인을 확인한 뒤 다시 sync하세요. 업데이트는 새 버전을 설치하기 전에 이전 버전을 제거하므로, 업데이트가 실패하면 그 sync 전까지 scope에 어느 버전도 남지 않습니다. 업데이트는 새 cache에 다시 설치하므로 의존성도 다시 설치됩니다. `package.json`에 있는 의존성이 cache 폴더에 빠져 있는 plugin(이전 Skillshare 버전으로 설치했거나 bun 설치가 중단된 경우 등)을 `sync`나 `update`가 찾으면 계획에 그렇게 표시되고, 적용하면 그곳에서 같은 `bun install`을 실행합니다. 실패해도 plugin은 그대로 설치되어 있습니다. bun이 없으면 계획은 무엇이 빠졌는지만 알리고 나머지 sync는 계속 진행됩니다. `doctor`도 이런 plugin을 보고합니다.

**OMP 18.6.1+의 공유 cache 제한:** 네이티브 uninstall과 upgrade는 다른 프로젝트가 아직 참조하는 plugin cache 파일을 삭제하거나 교체할 수 있습니다. 18.13.0 이전에는 사용자 레지스트리와 현재 프로젝트의 레지스트리만 확인합니다. 18.13.0부터는 OMP의 `project_registries.json` 인덱스에 있는 프로젝트도 확인하지만, 이 인덱스에는 해당 릴리스 이후 설치가 이루어진 프로젝트만 나열됩니다. 어느 쪽도 모든 프로젝트에 대해 이 작업이 안전한지 확인할 수는 없습니다. Skillshare는 이런 파괴적인 명령을 호출하지 않습니다. **Remove**와 disable 후 sync는 대신 scope 단위 adapter를 사용해 해당 설치의 레지스트리 항목, 런타임 선택, 검증된 `node_modules` 링크를 삭제합니다. plugin은 단순히 비활성화되는 것이 아니라 그 scope에서 제거됩니다. 공유 cache, marketplace, plugin 설정은 유지되며, 아무도 쓰지 않는 것은 [`plugin prune`](#omp-prune)이 제거합니다. 이전 cache가 아직 남아 있으면 재설치 시 다른 프로젝트가 사용할 수 있는 파일을 교체하지 않고 새로운 marketplace/cache identity를 자동으로 선택합니다. 읽을 수 없거나, 링크이거나, 디렉터리가 아닌 cache 대상 경로는 계속 차단됩니다.

제거하려면 검증된 18.6.1+ 메타데이터 계약, 모호하지 않은 JSON, 증명된 런타임 링크 소유권이 필요합니다. 네이티브 등록이 있으면 binding 버전이 다르더라도 scope가 일치하고 검증된 버전과 cache 경로를 가져야 합니다. 실제 모듈 폴더, 외부 링크, npm dependency 충돌, 모호한 런타임 소유자는 거부됩니다. 이미 등록된 소유 marketplace에 설치하기 전에 카탈로그를 갱신합니다. cache manifest가 없으면 adapter는 scope-local 링크가 해당 설치의 cache를 가리키는 고유한 runtime-lock 키를 요구합니다. marketplace 이름을 추측하지 않으며, 실제 런타임 링크가 여전히 설치된 상태에서 성공을 보고하지도 않습니다. 검증할 수 없는 활성 설치는 계속 차단됩니다. 네이티브 uninstall이 이미 cache, 등록, 런타임 링크/선택을 제거했다면 Forget은 오래된 Skillshare binding만 삭제합니다. 다른 plugin의 `node_modules` 디렉터리는 이를 막지 않습니다. 네이티브 파일이 바뀌면 미리보기는 무효가 됩니다. 일부만 완료된 제거는 전체 네이티브 설정 백업을 저장하지 않고 유지된 cache와 binding identity에서 다시 시도할 수 있습니다. Windows에서 쓰려면 추가로 검증 가능한 비공개 ACL이 필요합니다. Skillshare는 통과시키기 위해 권한을 변경하지 않습니다. extension 코드는 실행되지 않습니다.

adapter는 Skillshare의 제거 작업을 직렬화하고 네이티브 파일 revision을 확인하지만, OMP의 plugin 명령은 그 lock에 참여하지 않습니다. 네이티브 plugin 변경을 동시에 실행하지 마세요. 이것은 여러 파일에 걸친 atomic 네이티브 트랜잭션이 아닙니다. 업데이트는 OMP의 네이티브 upgrade를 실행하지 않습니다. 같은 adapter로 이 scope의 등록을 제거한 뒤 검토한 commit을 새 cache identity에 설치하므로, 유지된 cache는 다른 프로젝트를 위해 남습니다. 제거하기 전에 그 commit을 다운로드하고 확인합니다. source를 읽을 수 없으면 기존 설치는 그대로 남고 업데이트는 실패로 보고됩니다. 제거 후 설치가 실패하면 바인딩은 `pending: install`로 남고 다음 `update`가 이를 마무리합니다. 제거를 검증할 수 없으면 업데이트는 차단되고, `update --all`은 이유와 함께 실패를 보고하고 다른 대상을 계속 처리합니다. import된 코드는 검토한 source 없이 업그레이드되지 않습니다.

project 작업은 선택한 루트가 OMP의 네이티브 project anchor와 일치해야 합니다. 조용히 global이나 상위 프로젝트에 설치하지 않습니다. 이름 있는 profile은 `OMP_PROFILE` 또는 `PI_PROFILE`로 선택합니다(`OMP_PROFILE`이 정의되어 있으면 항상 우선하며, `default` 또는 빈 값은 기본 profile을 선택합니다). 각 이름 있는 profile은 `~/.omp/profiles/<name>/` 아래에 자체 plugin store, marketplace registry, cache를 가지며(해당 profile 디렉터리가 XDG 데이터 루트에 있으면 그곳에 위치), Skillshare는 선택한 profile만 다룹니다. `agent: omp`와 `config_dir: ~/.omp/profiles/<name>/agent`로 선언한 OMP 계정은 해당 profile에 고정된 plugin target으로 제공됩니다. 다른 config 디렉터리는 OMP의 plugin store를 바꾸지 않으며 plugin target이 되지 않습니다. 선택한 profile을 OMP 계정 target이 이미 관리하고 있으면 일반 `omp` target은 그 profile에서 차단되어 같은 store를 중복 관리하지 않습니다. 계정 target을 사용하거나 다른 profile을 선택하세요. 계정을 선언하기 전에 일반 target이 그곳에 설치한 plugin은 계속 일반 target의 것입니다. 그 profile을 선택한 상태에서 `--target omp`로 제거한 뒤 계정에 추가하세요. 계정은 global에만 있으므로 project 모드는 항상 선택한 profile을 따릅니다. 일반 `omp` target은 plugin마다 로컬 receipt를
하나만 보관하므로 `OMP_PROFILE`/`PI_PROFILE`을 다른 profile로 바꾸면 그 plugin의 sync, import,
remove가 `Native account or scope changed`로 차단됩니다. 같은 plugin을 여러 profile에서 관리하려면
profile마다 OMP 계정 target을 하나씩 선언하세요. plugin 관리는 선택한 profile을 따르지만, 일반
`omp` target의 skills와 MCP는 `PI_CODING_AGENT_DIR`을 설정하지 않는 한 기본 `~/.omp/agent`를
사용합니다. `PI_CONFIG_DIR`와 기본 profile의 `PI_CODING_AGENT_DIR`은 계속 plugin 관리를 차단합니다. 네이티브 cache 위치가 바뀌면 기존 미리보기는 무효가 됩니다.

네이티브 npm/Git/link 패키지는 inventory에 표시되지만 marketplace plugin으로 import되지 않습니다. 이런 패키지는 OMP에서 관리하거나, 아래 설명처럼 Skillshare로 npm 패키지를 추가하세요. plugin의 extension, hooks, skills, MCP 항목을 Skillshare의 다른 리소스로 따로 복사하지 마세요.

#### 오래된 OMP marketplace 정리 {#omp-prune}

OMP는 업데이트할 때마다 새로운 marketplace와 cache identity에 설치하고 이전 것은 그대로 둡니다. 다른 프로젝트가 아직 사용 중일 수 있기 때문입니다. `plugin prune`은 아무도 쓰지 않는 것을 제거합니다.

```bash
skillshare plugin prune --target omp --dry-run -g   # 제거될 항목 나열
skillshare plugin prune --target omp -g             # 제거
```

한 번 실행할 때 plugin 저장소 하나만 처리합니다. [OMP 계정](#accounts)은 `--target omp-work`처럼 계정 이름을 지정하세요.

이 구성이 만든 marketplace만 후보가 됩니다. 이 구성의 스냅샷 폴더에서 등록된 `skillshare-*` marketplace이거나, 스냅샷이 아직 남아 있는 cache 폴더입니다. 이 구성의 plugin 상태가 아직 해당 marketplace를 가리키거나, OMP가 설치된 것으로 나열하거나, 다음 중 하나가 레지스트리 항목 또는 `node_modules` 링크로 해당 cache를 참조하면 남겨 둡니다.

- 사용자 plugin 레지스트리
- project 모드에서는 현재 프로젝트의 레지스트리
- OMP의 `project_registries.json` 인덱스에 있는 각 프로젝트
- 이 컴퓨터의 Skillshare 구성이 OMP plugin을 설치한 각 프로젝트

제거할 각 항목에 대해 Skillshare는 `omp plugin marketplace remove`를 실행합니다. 이 명령은 등록과 OMP의 카탈로그 사본만 지웁니다. 그런 다음 plugin cache 폴더와 스냅샷을 삭제합니다. 이 레지스트리, 인덱스, plugin 상태 중 하나라도 읽을 수 없으면 아무것도 제거하지 않습니다. 두 출처 어느 쪽도 모르는 프로젝트는 확인하지 않습니다. 예를 들어 18.13.0 이전 OMP 릴리스에서 Skillshare marketplace의 plugin을 직접 `omp plugin install`한 프로젝트입니다. 프로젝트 자체 구성처럼 다른 구성이 만든 marketplace는 그 구성의 `prune`에 맡깁니다.

터미널에서는 prune이 제거할 항목을 나열하고 먼저 확인을 받습니다. `--no-tui` 또는 `--json`을 쓰면 묻지 않고 제거합니다. `--json`은 cache 폴더, 스냅샷, 크기와 함께 `removed`와 `kept` 항목을 보고합니다. `update`는 prune하지 않습니다.

#### Oh My Pi용 npm 패키지

`plugin add npm:<package>`는 npm에 게시된 패키지를 user 또는 project scope의 OMP에도 설치합니다.

```bash
skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
```

OMP 자체의 `omp plugin install --scope project`는 npm 소스를 받지 않으며, Skillshare도 npm 소스로 그 명령을 실행하지 않습니다. 대신 Skillshare가 공개 npm registry(`registry.npmjs.org`)에 패키지를 요청해 tarball을 내려받고, registry가 게시한 sha512 integrity와 대조한 뒤 압축을 풉니다. 미리보기에는 그 복사본이 표시되고, OMP는 위의 marketplace 경로로 이를 설치한 다음 npm 의존성을 위해 bun 단계를 실행합니다. install script는 실행되지 않습니다. 패키지의 `package.json`에는 `omp.extensions` 또는 `pi.extensions`가 선언되어 있어야 합니다. 그렇지 않으면 OMP 행은 차단되고, 같은 추가 작업의 Pi target은 그대로 설치됩니다. 패키지에 plugin이 여러 개 있으면 `--plugin`으로 하나를 고르세요. tarball 안의 링크와 그 밖의 특수 항목은 건너뛰며, 경로가 패키지 밖으로 벗어나는 항목이 있으면 패키지 전체를 거부합니다.

OMP는 패키지 이름만 쓰면 npm의 최신 버전을, `npm:<package>@1.2.0`처럼 정확한 버전을 쓰면 그 버전을 받습니다. 범위나 태그는 검토 후에 바뀔 수 있으므로 거부됩니다. 미리보기와 적용 사이에 npm이 새 버전을 게시하면 적용 시 미리보기를 다시 하라고 안내합니다. `check`는 패키지를 내려받지 않고 기록된 버전을 npm의 최신 버전과 비교하며, `update`는 다른 OMP 소스와 같은 갱신 과정으로 새 버전을 설치합니다. 정확한 버전으로 추가한 패키지는 그 버전에 머뭅니다. Skillshare는 `.npmrc`가 패키지에 다른 registry를 지정하더라도 항상 공개 registry에 요청하므로, 비공개 registry에만 게시된 패키지는 OMP에 추가할 수 없습니다.

Pi와 OMP target을 함께 지정해 추가하면 패키지 하나만 기록됩니다. Pi는 자체 복사본을 내려받아 install script를 실행하며, 이는 pi.dev의 npm 패키지에서 설명한 대로입니다. OMP는 Skillshare가 내려받은 복사본을 설치합니다. `import --from omp`는 OMP가 bun으로 설치한 npm 패키지를 여전히 가져오지 않습니다.

#### 독립형 OMP extension 선택

OMP target의 **Extensions** 탭을 열어 파일 기반 선택을 검토하세요. 카드는 파일을 source와 scope별로 묶으며, plugin은 검사한 패키지 루트별로, 나머지 파일은 디렉터리별로 묶습니다. 파일 목록은 계속 표시됩니다. plugin 카드는 extension 폴더 이름이 아니라 네이티브 패키지 identity에서 가져온 패키지 아이콘과 `Plugins · <name>` 제목을 사용합니다. 알려진 manifest 버전과 scope는 계속 표시되며, 반복되는 출처 태그 대신 **Open Plugins** 탐색 아이콘이 있습니다. 공유 폴더는 plugin 기준 상대 경로이고, 전체 파일 경로는 tooltip에 남습니다. **Details**는 Pi와 같은 레이블이 붙은 2열 레이아웃으로 전체 source, 네이티브 이름, 선택 식별자, 메모를 보여 줍니다. identity 메타데이터가 없으면 검사한 폴더로 대체하며, 패키지 identity나 버전을 추측하지 않습니다. 읽기 전용 사유와 Hooks 또는 Plugins로 가는 링크는 해당 항목과 함께 계속 표시됩니다. 지원되는 독립형 모듈에는 스위치가 있습니다. **Preview**는 변경 사항을 보여 주고, **Apply**는 선택한 네이티브 YAML 설정 파일의 `disabledExtensions`만 씁니다. global, project, 명시적으로 구성한 계정 디렉터리는 서로 분리됩니다. 편집기는 관련 없는 YAML과 주석을 유지하고, OMP의 네이티브 lock 아래에서 검토한 revision을 다시 확인하며, 오래되었거나 사용 중인 쓰기는 거부합니다.

선택 편집에는 선택한 launcher 뒤에 검증 가능한 OMP **18.6.1+** 패키지가 필요합니다. 식별되지 않은 버전, 독립형 바이너리, wrapper launcher는 읽기 전용으로 남습니다. 이 확인은 OMP를 실행하지 않고 패키지 메타데이터를 읽습니다. 같은 이름의 모듈 그룹, disabled-name 필터를 우회하는 명시적 파일, 주변의 `hooks/pre|post` factory, 불확실한 선택, 링크된 경로는 읽기 전용입니다. Hooks 소유 항목과 plugin 소유 항목은 각각의 관리자에게 맡겨집니다.

백업은 변경 전후의 선택과 설정 해시를 Skillshare state 디렉터리의 `omp-extensions/backups` 아래에 기록하며, 관련 없는 YAML 값이나 자격 증명은 기록하지 않습니다. 이것은 선택 복구 기록이며 설정 전체를 복원하는 것이 아닙니다. 적용에 성공했다는 것은 디스크의 설정을 의미할 뿐 실행 중인 extension을 뜻하지 않습니다. 재시작/다시 로드는 OMP에서 수행해야 합니다.

### Pi와 OpenCode

Pi는 같은 패키지의 첫 번째 전역 등록과 마지막 프로젝트 등록을 우선합니다. 앞선 전역 소스나 뒤의 프로젝트 소스의 identity를 확인할 수 없으면 Skillshare는 어느 등록이 우선하는지 증명할 수 없으므로, 덮어써질 수 있는 항목(상속하는 프로젝트 delta 포함)을 Unknown／읽기 전용으로 유지합니다. URL의 query를 제거해 identity를 추측하지 않습니다. 이 불확실성의 영향을 받지 않는, 확인된 항목은 계속 편집할 수 있습니다.

Pi는 `pi install` / `pi remove`를 사용합니다. inventory는 extension 코드를 로드하지 않고 문서화된 패키지 설정을 읽습니다. `PI_CODING_AGENT_DIR`을 준수합니다. Pi project trust는 Pi에서 직접 설정해야 합니다. Skillshare는 대신 `--approve`를 전달하지 않습니다.

#### pi.dev의 npm 패키지

`plugin add npm:<package>`는 [pi.dev](https://pi.dev/packages)에 나열된 것처럼 npm에 게시된 패키지를 Pi를 통해 설치합니다.

```bash
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target pi --no-tui -g
```

Pi가 패키지를 내려받고 install script를 실행하므로 Skillshare는 내용을 미리 검토할 수 없습니다. 추가하기 전에 pi.dev나 npm에서 패키지를 확인하세요. `discover`는 npm 소스를 받지 않으며, npm 소스에는 `--source-ref`나 `--entry`를 쓸 수 없으며, OMP target을 선택하지 않으면 `--plugin`도 쓸 수 없습니다. npm 소스는 Pi target(`pi`를 실행하는 Pi 계정 포함)과 Oh My Pi만 받으며, Oh My Pi는 Oh My Pi용 npm 패키지에서 설명한 대로 다르게 설치합니다. 다른 실행 파일을 쓰는 Pi 계정은 그 실행 파일로 설치한 뒤 가져오세요. `--project`를 쓰면 Pi가 패키지를 프로젝트 설정에 설치합니다. 프로젝트에 `.pi` 폴더가 있으면 Pi에서 프로젝트를 신뢰해야 Pi가 패키지를 변경합니다.

Pi는 패키지 이름마다 항목을 하나만 유지합니다. Pi에 같은 소스가 이미 있으면 `add`는 그것을 가져옵니다. 같은 패키지의 다른 버전은 설치되며, Pi가 그 항목의 소스를 바꿉니다. `update`는 `pi update`를 실행하지만, 정확한 버전에 고정된 패키지는 Pi가 그대로 유지하므로 새 버전으로 다시 추가하세요. 버전 없이 추가한 패키지라면 `check`는 설치된 패키지의 `package.json` 버전을 공개 registry에서 npm의 `latest` 태그가 가리키는 버전과 비교하고, `update`는 이미 그 버전인 패키지는 그대로 둡니다. 버전 범위나 태그를 붙여 추가한 패키지, 환경 변수나 `.npmrc`가 다른 registry로 보내는 패키지, 버전이 단순한 `X.Y.Z`가 아닌 패키지는 Pi에서 확인할 항목으로 표시됩니다. dashboard는 Plugins 페이지와 Pi Target의 Extensions 탭에서 모든 Pi 패키지의 설치된 버전을 보여 줍니다. 패키지의 일부 extension을 꺼 두었다면 Pi가 그 규칙을 새 버전에도 유지하고, Skillshare도 다시 기록하므로 나중에 다시 설치해도 복원됩니다. 다른 Skillshare 패키지가 이미 관리하는 Pi 패키지는 거부됩니다. 그 패키지를 업데이트하거나 제거하세요.

대시보드의 추가 대화 상자에는 `pi install npm:<package>` 명령이나 패키지의 pi.dev 주소를 그대로 붙여 넣을 수 있습니다. 둘 다 해당하는 `npm:` 소스로 바뀝니다.

#### 패키지의 extension 선택

대시보드에서 `pi`와 Pi 계정의 target 페이지에는 **Extensions** 탭이 있습니다. 해당 target의 `settings.json`에 있는 각 패키지 항목과 그 필터가 선택하는 extension을 보여 줍니다. Skillshare가 관리하는 패키지는 OMP plugin 카드와 같이 패키지 아이콘과 `Plugins · <name>` 제목을 사용합니다. 설치된 버전, scope, 관련 project override 형태는 그대로 유지되며, 탐색 아이콘은 Plugins를 엽니다. 관리되지 않는 Pi 패키지는 네이티브 identity와 Pi 아이콘을 유지합니다. 이 표시 방식은 소유권이나 extension 선택 규칙을 바꾸지 않습니다. extension 행은 계속 표시되며, **Details**는 source와 filter 규칙을 별도로 보여 줍니다. 스위치는 해당 항목의 `extensions` 목록에 정확한 `+path` 또는 `-path` 규칙 하나를 씁니다. 다만 그 파일 자체의 정확한 규칙을 삭제하는 것만으로 스위치가 원하는 상태가 되면 그 규칙을 삭제합니다. 따라서 파일을 남은 규칙이 선택하는 상태로 되돌려도 규칙이 남지 않습니다. **Remove rule**은 스위치가 규칙을 삭제하지 않는 경우에 표시되며, 해당 파일의 정확한 규칙(상대 경로든 절대 경로든)을 삭제하며, 이후 그 파일은 남은 규칙에 따라 결정됩니다. 결과는 미리보기에 표시됩니다. 적용 시에는 항상 먼저 미리보기를 보여 주고 이 목록만 수정합니다. 항목의 다른 키, `skills`, `prompts`, `themes` 필터, glob과 `!` 규칙, 파일의 나머지 부분은 그대로 유지됩니다. 문자열 항목은 규칙을 담을 수 있도록 `{"source": ...}`로 바뀝니다. 문자열 항목에서 Pi는 패키지의 skills, prompts, themes를 `pi` manifest에서만 불러오지만, 객체 항목은 manifest에 없는 것을 패키지의 `skills`, `prompts`, `themes` 폴더에서도 불러옵니다. 그런 폴더가 있는 패키지의 문자열 항목은 변환 후에도 해당 리소스가 그대로인지 Skillshare가 확인할 수 없으므로 읽기 전용입니다. 파일 하나를 가리키는 소스도 Pi가 그대로 불러오고 필터를 무시하므로 읽기 전용입니다. 미리보기 이후 파일이 변경되었거나 Pi가 설정 잠금을 보유하고 있으면 아무것도 쓰지 않습니다. 쓰는 동안 Skillshare는 Pi와 같은 방식으로 그 잠금을 보유하며, 잠금을 잃으면 쓰지 않습니다. 적용 전에 변경되는 extension 목록과 변경 전후 파일 해시의 기록을 저장합니다. 성공적으로 적용된 기록은 자동으로 삭제하지 않고 보존하며, 적용에 실패하면 해당 시도에서 새로 만든 기록만 삭제합니다. 이 기록은 `settings.json`의 사본이 아니며 설정 파일 전체를 복원할 수 없습니다. 이 탭에는 Pi로 직접 설치한 패키지([pi.dev](https://pi.dev/packages)의 `npm:` 패키지 등)를 포함해 설정에 있는 모든 패키지가 표시됩니다. Skillshare는 `plugin`을 통해서만 패키지를 설치하고 제거합니다. `plugin add`는 로컬 디렉터리, Git 소스 또는 [npm 패키지](#pidev의-npm-패키지)를 받고, `plugin import --from pi`는 Pi로 설치한 패키지를 관리 대상으로 가져옵니다.

Skillshare는 패키지를 실행하지 않고 읽기 때문에, 이 탭은 설정이 어떤 파일을 선택하는지(스위치와 선택 메모)를 보여 줄 뿐 Pi가 실제로 로드했는지는 보여 주지 않습니다. 적용 후에는 Pi를 다시 로드하세요. 설정에서 지정했지만 패키지에 없는 파일은 없음으로 표시됩니다. Skillshare가 판단할 수 없는 선택은 **판단할 수 없음**으로 표시되고 이유와 변경 방법이 함께 나오며, 켜짐이나 꺼짐을 추측하지 않습니다. 편집하려면 해당 target의 Pi가 0.99.2 이상(Pi 자체로 확인한 가장 오래된 버전)이어야 하고 설정이 엄격한 JSON이어야 합니다. 그보다 오래된 버전은 읽기 전용이며 탭에 감지한 버전이 표시됩니다. 다른 실행 파일을 쓰는 Pi 계정은 읽기 전용이며 Skillshare는 그것을 실행하지 않습니다. 목록이 `[]`(아무것도 로드하지 않음)인 항목은 읽기 전용이며, Skillshare가 평가할 수 없는 패턴(예: emoji에 대한 `?`)으로 결정되는 extension도 읽기 전용입니다. 소스가 비어 있거나, 소스 또는 규칙에 짝이 없는 UTF-16 서로게이트 이스케이프나 잘못된 UTF-8이 있는 항목은 Skillshare가 Pi와 똑같이 읽을 수 없으므로 작성된 그대로 읽기 전용입니다. Pi는 패키지의 첫 번째 전역 항목만 사용하므로, Skillshare가 그 항목을 읽을 수 없으면 같은 패키지의 이후 항목도 읽기 전용입니다.

Pi로 동기화하는 프로젝트도 프로젝트 페이지에 같은 탭이 있습니다. 프로젝트 설정을 전역 설정 위에 적용했을 때 각 패키지가 무엇을 선택하는지 보여 주며, `pi (global)`에서 상속한 것인지 프로젝트 재정의인지 표시합니다. 스위치는 규칙을 프로젝트의 `.pi/settings.json`에만 저장하며, `pi config`와 같은 방식으로 씁니다. 전역 패키지에는 지정한 파일만 바꾸는 프로젝트 항목 `{"source": ..., "autoload": false, "extensions": [...]}`이 추가되고 전역 항목은 그대로 유지됩니다. 로컬 소스는 `.pi` 기준 상대 경로로, npm 또는 git 소스는 전역 설정에 적힌 그대로 씁니다. 이런 항목의 마지막 프로젝트 규칙을 제거하면 이전 등록의 filters가 활성화되지 않을 때만 항목을 제거하고, 그렇지 않으면 빈 winning override를 유지합니다. 명시적인 JSON `false`만 delta이며 `autoload: null`은 `false`가 아닙니다. 대응하는 전역 항목이 없고 `autoload: false`인 프로젝트 항목은 `+`로 지정한 파일만 로드합니다. 파일과 그 `.pi` 폴더는 적용할 때만 만들어집니다. 전역 설정과 Pi의 `trust.json`은 절대 쓰지 않으며, Skillshare가 대신 프로젝트를 신뢰하지도 않습니다. Pi는 프로젝트를 신뢰할 때만 프로젝트 설정을 사용합니다. 자격 증명이나 쿼리가 있는 전역 소스는 프로젝트에 복사하지 않으므로 그 패키지는 프로젝트에서 읽기 전용이며, 프로젝트 설정에 Skillshare가 읽을 수 없는 항목이 있으면 모든 패키지가 읽기 전용입니다. 적용 중에는 프로젝트 파일에 대한 Pi의 잠금을 유지하고, 쓰기 직전에 두 설정 파일과 패키지를 다시 확인합니다. Pi 자체의 `extensions` 폴더에 있는 extension([extras](./extras.md)가 그곳에 연결한 파일 포함)은 변경할 위치와 함께 읽기 전용으로 표시됩니다. 프로젝트는 자체 폴더(Pi는 프로젝트를 신뢰할 때만 읽음)와 전역 폴더를 표시합니다.

OpenCode v1은 관리되는 entry 파일을, v2는 패키지 디렉터리를 `opencode.json` 또는 기존의 `opencode.jsonc`에 file URL로 등록하며, 주석과 관련 없는 항목은 유지합니다. Version 1은 `plugin`을 사용하고, version 2는 `plugins`를 사용합니다. `XDG_CONFIG_HOME`과 절대 경로의 global `OPENCODE_CONFIG`를 준수합니다. 모호하거나 지원되지 않는 override는 거부됩니다. Skillshare는 OpenCode CLI에 버전을 물어 스키마를 선택합니다. 대상은 [`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli)가 지정한 CLI, 없으면 PATH의 `opencode`, 그것도 없으면 OpenCode Desktop에 포함된 CLI입니다. [`hooks`](./hooks.md)가 같은 `plugins` 배열에 등록하는 v2 디렉터리 패키지(`plugins/skillshare-NAME`)는 hooks에 속하며, `plugin list`와 `plugin import`에는 표시되지 않습니다.

로컬 OpenCode v1 source에는 빌드된 entry(`main`, 문자열 root export, 또는 `index.js`)가 필요합니다. v2는 디렉터리 로더를 사용하며, `name`과 문자열 root 또는 `./server` export, 또는 루트의 `server`/`index` 파일(`.ts`, `.tsx`, `.js`)이 필요합니다. `--entry`는 v2 디렉터리 로딩을 변경하지 않습니다. 조건부·폴백 server export는 거부합니다. `@opencode-ai/plugin`과 `@opencode/plugin` 모두 OpenCode 패키지를 식별합니다. manifest와 의존성 요구사항은 변경하지 않습니다. Skillshare는 빌드 스크립트를 실행하거나 source에 의존성을 설치하지 않습니다. 등록되었다고 해서 모듈이 성공적으로 로드되었다는 증거는 아닙니다. 다시 로드한 후 OpenCode를 확인하세요.

사용자 범위 npm 등록에 managed cache가 없으면 Unknown／읽기 전용으로 표시합니다. 미설치라는 뜻은 아닙니다. Pi가 Skillshare에서 조회하지 않는 legacy global npm/pnpm 경로를 사용할 수 있습니다.

Import는 일반 Pi source와 Pi 0.99.2 이상에서 지원되는 source 및 옵션 형식의 filtered object를 받아들입니다. 미리보기에는 보존할 키 이름만 표시하며 opaque 값은 표시하지 않습니다. 네이티브 설정과 설치 파일은 변경하지 않고, 원본 entry는 Skillshare의 비공개 state에 저장하며 로컬 receipt에 digest만 기록합니다. sync/update는 현재 entry를 유지합니다. 제거 전에 최신 옵션을 저장하고 재설치 시 네이티브 install 전에 object를 복원하여 다른 리소스가 일시적으로 기본 활성화되는 것을 방지합니다. 같은 Apply에서 여러 항목을 복원할 때는 해당 작업이 직접 쓴 정확한 내용만 허용합니다. 다른 설정 변경이 있으면 이후 복원을 중단합니다. 비공개 state를 보관하세요. 기록이 없거나 변경되었거나 다른 target 소유이면 복원을 거부합니다. Windows의 새 등록 디렉터리는 owner/SYSTEM용 보호 ACL로 생성합니다. 기존 디렉터리와 기록이 현재 사용자와 특권 SYSTEM/Administrators 이외에 접근을 허용하거나 ACL을 검증할 수 없으면 가져오기·복원을 거부합니다. 기존 ACL은 변경하지 않습니다. 기록을 보관하고 소유자가 접근 보호를 복구한 뒤 다시 시도하세요. 불확실한 source·우선순위, 미지원 인코딩, Pi가 정규화할 로컬 참조는 읽기 전용입니다. 일반 OpenCode entry는 가져올 수 있지만 filtered OpenCode는 계속 거부됩니다. 10초 stale 기준을 넘긴 빈 lock 디렉터리는 inode와 mtime이 바뀌지 않은 경우에만 회수합니다. 새 lock, 갱신·교체된 lock, 비어 있지 않은 디렉터리, 파일, symlink는 유지합니다. 오래되었다고 소유자가 종료된 것은 아니며 마지막 확인과 제거는 atomic CAS가 아닙니다. import된 Pi 패키지는 global 모드에서 `pi update SOURCE`로 업데이트되며 설정 entry는 유지됩니다. project의 패키지는 Pi에서 업데이트하세요. `pi update`는 global 패키지에도 영향을 주기 때문입니다. import된 OpenCode v1 패키지는 해당 네이티브 도구에서 업데이트됩니다. OpenCode v2의 global 패키지 import는 네이티브 업데이트 명령을 사용할 수 있습니다. import된 로컬 디렉터리는 의존성 설치 프로그램을 실행하지 않고 사용자가 원본에서 업데이트해야 합니다. v2 업데이트 명령이 global이기 때문에 project import는 네이티브로 업데이트해야 합니다. OpenCode는 아직 플러그인을 불러오지 않은 폴더에서 실행한 업데이트에 `Plugin is not configured`로 답할 수 있으므로([anomalyco/opencode#54654](https://github.com/anomalyco/opencode/issues/54654)), Skillshare는 그 오류를 보고하기 전에 3초 간격으로 최대 3번 업데이트를 다시 실행합니다. OpenCode 설정에 더 이상 없는 패키지는 건너뜁니다.

```bash
skillshare plugin add ./cursor-plugin --target cursor --no-tui
skillshare plugin add ./agy-plugin --target agy --no-tui -p
skillshare plugin add ./pi-package --target pi --no-tui
skillshare plugin add ./opencode-package --target opencode --no-tui
skillshare plugin import npm:my-pi-package --from pi --name my-package --no-tui
```

## Ref와 명시적 Entry

**Add plugin**은 소스 옆에서 선택적인 Git ref를, OpenCode entry를 감지하지 못하면 OpenCode 행에서 entry를 받습니다. 일반적인 가이드 흐름을 사용하려면 비워 두세요. 터미널 마법사도 동일한 플래그를 받아들이며, 자동화에는 다음을 사용할 수 있습니다:

```bash
skillshare plugin discover obra/superpowers --source-ref v6.3.0 --json
skillshare plugin add owner/repo --source-ref v1.0.0 --target copilot --no-tui
skillshare plugin add ./package --entry dist/plugin.js --target opencode --no-tui
skillshare plugin add ./lantern --entry bin/lantern-app --target herdr-app --no-tui -g
skillshare plugin update review --source-ref v1.1.0 --target claude --dry-run --json
```

공유 바인딩은 `source_ref`를 기록하고 해석된 `commit`은 로컬 기록에 저장합니다. 설치는 검토된 commit을 사용합니다. `check`와 `update`는 구성된 ref를 다시 해석하므로, commit이 고정된 상태에서도 브랜치는 진행될 수 있습니다. ref를 설정하지 않았다면 `check`는 먼저 원격의 기본 브랜치가 가리키는 commit을 확인하고, 설치된 commit과 다를 때만 소스를 다운로드합니다. `--revision`은 Git ref가 아니라 미리보기 토큰입니다. `--entry`는 각 후보의 패키지 루트를 기준으로 하며 이미 존재해야 합니다. 이는 빌드나 패키지 매니저 설치를 트리거하지 않습니다.

Copilot과 Antigravity CLI 설치는 검토된 로컬 스냅샷을 사용합니다. import된 항목은 재설치를 위한 검토된 source가 없습니다: 제거 후에는 네이티브 클라이언트에서 설치하고 다시 sync하세요. Grok도 설치/재설치 전에 네이티브 trust가 필요합니다. Skillshare는 네이티브 trust 승인 플래그를 절대 제공하지 않습니다.

Muse Code는 검토된 스냅샷을 `muse plugins install`로 설치하고 `muse plugins remove`로 제거하며, 이때 plugin의 데이터 폴더는 남습니다. Muse는 manifest를 하나만 읽으며 순서는 Agent Plugins 루트 `plugin.json`, `.muse-plugin/plugin.json`, `.claude-plugin/plugin.json`, `.codex-plugin/plugin.json`입니다. Claude 또는 Codex 패키지에서는 skills, commands, hooks, MCP 서버를 실행하므로, 이 중 어느 것도 없는 패키지는 Muse에 제공되지 않습니다. skills와 commands는 plugin을 설치하면 바로 동작합니다. hooks, MCP 서버, agent 정의는 `muse plugins approve`를 실행하기 전까지 꺼져 있으며, Skillshare는 이 명령을 절대 실행하지 않습니다. 패키지가 바뀌면 승인된 항목도 다시 검토 상태로 돌아갑니다. Muse는 MCP 서버가 stdio가 아니거나 `env`를 설정한 plugin을 거부하며, 오류에는 이유를 보여 주는 `muse plugins validate` 명령이 표시됩니다.Muse plugin 이름은 소문자이므로, 다른 이름의 패키지는 차단됩니다. Muse에 사용자 자신의 폴더에서 설치한 같은 이름의 plugin이 이미 있으면 Skillshare는 그 위에 설치하거나 제거하지 않고 그대로 둡니다. Muse에서 비활성화한 plugin은 업데이트 후, 또는 `manage`나 소스 변경으로 교체된 후에도 비활성화된 상태로 유지됩니다. Muse의 project scope는 여전히 사용자 자신의 plugin 저장소에 설치하므로, Muse plugin은 global 전용입니다.

## 호환성과 경계

- Claude는 자체 네이티브 `.claude-plugin/plugin.json` 패키지를 요구합니다.
- Codex는 `.codex-plugin/plugin.json`과 인식된 portable root `plugin.json` 패키지를 받아들입니다. 둘 다 있는 패키지는 Codex가 portable root `plugin.json`에서 설치하므로, Skillshare는 그 manifest의 버전을, 없으면 `1.0.0`을 예상합니다. 둘 다 없고 `.claude-plugin/plugin.json`이 있는 패키지도 Codex에 제공됩니다. Codex가 그 manifest를 직접 읽고 skills와 MCP 서버처럼 지원하는 부분만 사용하므로, Claude agent는 Codex에 제공되지 않습니다. agent만 있는 패키지처럼 지원하는 부분이 없는 패키지는 Codex에 제공되지 않습니다. Skillshare는 패키지를 변환하거나 다시 쓰지 않습니다. Codex와 마찬가지로 잘못된 JSON 또는 관련 없는 루트 `plugin.json`은 무시됩니다. 명시적인 `.codex-plugin/plugin.json` 또는 인식된 Agent Plugins 루트 manifest는 잘못되었거나 지원되지 않거나 링크이더라도 Claude manifest로 대체되지 않습니다.
- Source에는 local plugin entry가 있는 marketplace가 포함될 수 있습니다. 네이티브 카탈로그는 plugin 이름으로 병합되며 target별 package 경로를 유지합니다. 외부 entry는 저장소를 직접 추가하거나 네이티브로 설치한 후 import하라는 안내와 함께 보고됩니다. command 기반 source는 자동으로 승인되지 않습니다.
- 완전한 source 스냅샷은 plugin 스크립트, asset, 그리고 안전한 상대 symlink(`AGENTS.md → CLAUDE.md` 포함)를 유지합니다. 절대 경로, 범위를 벗어나는(escaping), 끊어진(dangling), 순환(cyclic), `.git`을 참조하는 링크와 특수 파일은 거부됩니다. source는 20,000개 파일과 100MiB로 제한됩니다. 더 큰 마켓플레이스에서는 카탈로그, 선택한 플러그인 폴더와 링크에 필요한 파일만 복사합니다. 한도는 개별 패키지와 전체 선택 항목에 모두 적용됩니다.
- 네이티브 설치가 런타임 활성화의 증거는 아닙니다. Agent를 재시작/다시 로드하고 해당 Agent에서 인증 또는 hook trust를 완료하세요.
- Codex는 `PATH`의 `codex`를 실행합니다. `PATH`에 없으면 Skillshare는 Homebrew의
  `/opt/homebrew/bin`과 `/usr/local/bin`, 그다음 Codex 데스크톱 app에 포함된 CLI
  (macOS의 `ChatGPT.app` 또는 `Codex.app`, Windows의 `%LOCALAPPDATA%\OpenAI\Codex\bin`)를 차례로 시도합니다. Codex가 다른 위치에 있는 머신에서는
  [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)를 설정하세요. 자체 `cli`를 가진 account는 검색하지 않습니다.
- Codex의 네이티브 project 설치는 이 adapter에서 제공되지 않습니다. global Codex 설치에 대해서는 sync 선택이 여전히 동작합니다.
- Codex에는 update 명령이 없으므로, 업데이트는 갱신된 스냅샷에서 플러그인을 다시 add합니다. add는 항상 플러그인을 활성화하므로 Codex에서 비활성화된 플러그인은 건너뜁니다. Import한 Codex 플러그인은 `codex plugin marketplace upgrade NAME`으로 업데이트되며, 이는 Codex가 해당 마켓플레이스에서 설치한 모든 플러그인을 다시 설치합니다. Codex도 시작할 때 같은 작업을 합니다.
- 업데이트는 실패한 Target과 이유를 보고하고 정상 Target은 계속 처리합니다. 의도적으로 건너뛴 항목은 이후 sync까지 보류됩니다. 드라이런은 전체 계획을 출력하며 실패 시 0이 아닌 코드로 종료합니다. 분리된 실패에는 JSON으로 `failed: true`가 표시됩니다.
- 가져온 Claude plugin을 업데이트할 때 먼저 marketplace를 새로 고칩니다. 설치된 버전이 그대로면 결과는 `unchanged`입니다.
- import된 plugin은 원래의 marketplace identity를 유지합니다. `check`는 source가 없는 import된 plugin에 대해 release 가능 여부를 추론할 수 없습니다. 단, Pi의 npm 패키지는 npm에서 확인합니다. import한 Claude 또는 Codex plugin의 네이티브 marketplace가 사라지면 sync와 update는 해당 Target을 건너뛰고 이유를 알려 줍니다. 새 머신은 같은 이름의 marketplace가 있어도 명시적인 로컬 가져오기가 필요합니다. 단, binding이 [native ID](#native-ids)를 선언한 경우는 예외입니다. Agent에서 marketplace를 복원하거나, 해당 Target을 제거한 뒤 source에서 plugin을 다시 추가하세요. Skillshare는 import된 plugin을 임의로 다른 source로 옮기지 않습니다.
- Skillshare는 관리하는 Claude/Codex plugin마다 marketplace를 하나 등록하고 `skillshare-<plugin>-<hash>`로 이름을 붙입니다(이전 설치는 `skillshare-<hash>`를 유지). plugin을 제거하거나 제외하면 plugin이 이미 없더라도 그 marketplace도 제거하며, 실패한 정리는 다음 sync에서 다시 시도합니다. marketplace가 사라졌다면 update가 다시 등록합니다. 다른 경로에 있는 같은 이름의 등록과 import된 plugin의 marketplace는 건드리지 않습니다. 스냅샷과 네이티브 캐시는 유지됩니다.
- 이 등록은 user 설정이든 project 설정이든 이 머신의 Skillshare 상태 디렉터리를 가리킵니다. Git이나 dotfile 관리 도구로 Agent 설정을 공유하면 다른 머신에는 없는 경로가 함께 옮겨집니다. 각 머신에서 source로부터 plugin을 추가하세요.
- Claude는 skills 디렉터리에서 plugin manifest가 있는 skill 폴더도 `<name>@skills-dir`라는 plugin으로 읽으며, 같은 이름의 plugin은 하나만 불러옵니다. 같은 이름의 Claude plugin을 추가하면 미리보기에서 이를 알려 줍니다. 둘 중 하나의 이름을 바꾸거나 제거할 때까지 Claude는 plugin을 불러오고 skill 폴더는 건너뜁니다.

네이티브 lifecycle은 Claude Code `2.1.276`, Codex CLI `0.154.0`, Pi `0.85.1`, Copilot CLI `1.0.86`으로 검증되었습니다. Antigravity CLI `1.2.6`은 격리된 네이티브 install/list/remove 작업으로 확인되었습니다. OpenCode `1.18.31`은 버전을 인식하는 등록을 검증하는 데 사용되며, v2 스키마는 fixture 테스트로 커버됩니다. Cursor, Antigravity, Herdr app의 파일시스템 lifecycle은 격리된 디렉터리에서 테스트되며, GUI 런타임 활성화까지 보장하지는 않습니다. 설치된 command capability와 inventory 스키마는 런타임에 확인되며, 지원되지 않는 작업은 설명과 함께 차단됩니다.

## 공식 형식 참고 자료

- [Cursor local plugins](https://prod.cursor.com/docs/plugins)
- [Antigravity desktop plugins](https://www.antigravity.google/docs/plugins)
- [Antigravity standalone CLI plugins](https://www.antigravity.google/docs/cli/plugins)
- [Pi packages](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)
- [OpenCode v1 plugins](https://opencode.ai/docs/plugins/)
- [OpenCode v2 plugins](https://opencode.ai/v2/docs/plugins)

## plugin 이전 사본 정리 {#prune-copies}

Skillshare는 설치한 각 plugin의 사본을 `<StateDir>/plugins/<config-path-hash>/`에 보관하고, Agent는 그곳에서 plugin을 불러옵니다. plugin을 업데이트하거나 제거하면 이전 사본이 남을 수 있습니다. target 없이 실행한 `plugin prune`은 아무도 쓰지 않는 사본을 [휴지통](./trash.md)으로 옮깁니다.

```bash
skillshare plugin prune --dry-run -g   # 옮겨질 사본 나열
skillshare plugin prune -g             # 휴지통으로 이동
```

대시보드에서는 **설정 → 저장 공간**을 열고 **확인**을 선택합니다.

다음 경우에는 사본을 그대로 두고 이유를 표시합니다.

- 이 구성의 plugin 상태가 그 사본을 가리킬 때
- Claude Code, Codex, Pi, OpenCode 또는 OMP의 설정에 적혀 있을 때(홈 폴더에 있는 각 도구의 모든 설정 폴더, 설정된 [계정](#accounts), 프로젝트 설정 포함. project 모드에서는 현재 프로젝트, global 모드에서는 [`projects`](../targets/configuration.md#projects)에 있는 프로젝트, Pi의 `trust.json`에 있는 프로젝트, dashboard에서 Pi 확장을 변경한 프로젝트)
- Copilot, Grok, Muse 또는 Antigravity CLI가 그 plugin을 설치된 것으로 표시할 때
- 이 파일 중 하나를 읽을 수 없거나 도구가 응답하지 않을 때
- 업데이트가 완료되지 않았거나 파일이 변경되었을 때

OMP는 이전 사본을 따로 기록합니다. [`plugin prune --target omp`](#omp-prune)는 OMP에서 더 이상 쓰이지 않는 것을 사본과 함께 제거합니다. `omp` CLI가 필요합니다.

이 구성의 사본만 확인합니다. global 모드에서는 그 밖의 프로젝트나 폴더가 지금 없는 프로젝트는 확인하지 않습니다. 그 프로젝트에 필요하면 사본을 복원하세요.

터미널에서는 prune이 사본을 나열하고 먼저 확인을 받습니다. `--no-tui` 또는 `--json`을 쓰면 묻지 않고 옮깁니다. 사본은 휴지통에 최소 7일 동안 보관되며, 그 뒤 터미널에서 처음 실행한 `sync`가 삭제하고 공간을 확보합니다. dashboard에서 동기화하거나 `--json`을 쓰면 삭제하지 않습니다. 바로 공간을 확보하려면 [`trash empty`](./trash.md)를 실행하세요. [`trash restore`](./trash.md#restore)는 사본을 원래 위치로 되돌립니다. prune은 자동으로 실행되지 않습니다.

## 공유 선언과 머신별 설치 {#host-state}

`plugins.version: 2`는 전역/프로젝트 설정에 source, ref, plugin, entry, 대상별 소스와 `sync` 선택 또는 `imported: true`를 저장합니다. 대상 소스가 명시적으로 기록되므로 패키지 기본값을 바꿔도 다른 배포본으로 바뀌지 않습니다.

```yaml
plugins:
  version: 2
  packages:
    router:
      source: https://github.com/acme/router.git
      plugin: router
      bindings:
        pi: {source: https://github.com/acme/router.git, plugin: router}
        omp: {imported: true}
```

네이티브 ID, 검토한 commit/digest/version, Pi 등록 참조, 대기 작업, [이 컴퓨터만의 선택](#machine-local)은 `<StateDir>/plugins/<config-path-hash>/state.json`(로컬 형식 version 1)에 저장합니다. StateDir는 기기마다 따로 유지하세요. 상태는 설정 파일의 **절대 경로**로 구분됩니다. 프로젝트나 설정을 이동하거나 이름을 바꾸면 새 상태 영역이 생기며 이전 설치는 추적하거나 정리하지 않습니다. 이동 전에 이전 설정으로 제거하거나 새 위치에서 명시적으로 관리·가져오세요.

sync, 일반 update, 검증, 실패와 재시도는 공유 선언을 바꾸지 않습니다. `update --source-ref`는 ref가 달라질 때만 선언을 변경합니다. 읽기는 로컬 작업 잠금 아래 레거시 증거를 저장하며 공유 YAML은 바꾸지 않습니다. 다른 작업이 잠금을 보유하면 해당 작업이나 다음 읽기에 저장을 맡깁니다. add, import, 선택, remove는 필요한 선언 변경을 저장하고 외부 변경을 감지합니다. 동시 Syncthing 편집을 병합하지는 않습니다.

소스 검토와 commit 고정은 **기기별**입니다. 브랜치 ref는 해당 기기의 설치·업데이트 시점에 해석되므로 비대화형 sync가 다른 기기에서 검토한 것보다 새로운 commit을 설치할 수 있습니다. ref 변경도 기기별로 해석합니다. 모든 기기에서 같은 버전을 쓰려면 `source_ref`에 commit SHA를 지정하세요. 로컬 소스 경로도 각 기기에 있어야 합니다.

native-only 대상은 이 기기에서 가져오기가 필요하다고 표시되며 sync가 건너뜁니다. 네이티브 클라이언트에서 설치한 뒤 `plugin import LOCAL-ID --from TARGET --name NAME`을 실행하거나, [native ID](#native-ids)를 선언해 sync가 설치하게 하세요. 기존 소스 선언으로 가져오면 로컬 기록만 만들고 다른 기기의 소스나 설치를 바꾸지 않습니다. 검토한 소스의 동일 ID를 다시 가져와도 소스를 유지합니다. 명시적인 Pi `add npm:PACKAGE`는 설치 방법을 공유하고 Pi가 스크립트를 실행합니다. npm import는 native-only 선언을 만듭니다.

가져오기는 원격 소스를 다운로드하지 않습니다. 직접 작성한 원격 소스 설정에 `plugin:`이 없다면 가져오기 전에 네이티브 패키지 이름을 `plugin:`에 지정하세요. 그러면 오프라인으로 패키지의 일치 여부를 확인할 수 있습니다. `plugin add`로 만든 설정에는 이 이름이 이미 기록되어 있습니다. 로컬 디렉터리 설정은 로컬에서 탐색할 수 있습니다.

레거시 읽기와 sync는 YAML을 바꾸지 않으며 다음 선언 편집에서 version 2로 전환합니다. **첫 v2 편집 전에 모든 writer를 업그레이드하고, 공유 YAML이 레거시 형식일 때 각 기기에서 `skillshare plugin list`를 실행하세요.** 네이티브 클라이언트가 일시적으로 없어도 이전 증거를 저장합니다. 채택에는 원래 네이티브 환경의 inventory와, 소스 설치의 경우 소유한 snapshot 증거가 필요합니다. 다른 호스트의 대기 작업은 실행하지 않습니다. 미확인 힌트와 제거 증거는 소유권 확인과 정리가 끝날 때까지 유지합니다. 레거시 npm은 add/import를 구별할 수 없으므로 공유 설치 방법이 필요하면 명시적으로 다시 add하세요.

계정이 바뀌면 이전 네이티브 환경을 먼저 해결한 뒤 정리하세요. 인증, 네이티브 설정, trust는 각 도구에 남습니다.

가져오기를 반복해도 공유 의도를 다시 쓰지 않습니다. 정리가 실패하면 다음 sync에서 재시도할 로컬 기록을 유지합니다. 이전 바이너리는 버전이 지정된 선언 필드를 알지 못하므로 v2를 쓸 수 없습니다.

공유된 소스 관리 대상의 소스가 바뀌면 `plugin sync NAME`(또는 `plugin update NAME`)이 이전 설치 정리와 교체를 함께 검토합니다. OMP runtime link는 같은 계획에서 이전 설치가 정확히 그 링크를 소유함을 검증한 경우에만 해제 예정으로 취급합니다. 정리를 마친 뒤 교체본을 설치합니다. OMP는 새 소스를 먼저 다운로드하고 확인하므로, 소스를 읽을 수 없으면 이전 설치는 그대로 남습니다. 공유 cache와 플러그인 설정은 유지합니다. 다른 소유자의 링크, 실제 디렉터리, 소유권 충돌은 계속 교체를 차단합니다. 정리나 설치가 실패하면 sync를 다시 실행해 남은 로컬 작업을 재시도하세요.

### 머신 간에 공유하는 네이티브 ID {#native-ids}

Agent 자체 marketplace에서 설치한 Claude 또는 Codex plugin은 모든 머신에서
같은 ID(예: `name@claude-plugins-official`)를 가집니다. binding에 소스 대신 이 ID를 선언하면
새 머신이 네이티브로 설치합니다.

```yaml
plugins:
  version: 2
  packages:
    review:
      bindings:
        claude:
          native: review@claude-plugins-official
          marketplace: anthropics/claude-plugins-official
```

`native`는 Agent의 plugin ID이며 `NAME@MARKETPLACE` 형식입니다. `marketplace`는 선택 사항으로,
GitHub `owner/repo` 또는 Git URL입니다. 이 머신에 marketplace가 아직 없으면 sync가 여기서
marketplace를 추가합니다. 생략하면 marketplace가 없는 머신은 해당 이름을 알려 주는 메시지와 함께
차단됩니다. `native` binding에는 소스 필드가 없습니다. Claude binding은 global과 project config
모두에서 동작하고, Codex에는 프로젝트 설치가 없으므로 Codex binding은 global 전용입니다.

Skillshare는 Agent의 marketplace에서 설치한 plugin을 검토하지 않습니다. 그래서 sync는
승인된 경우에만 선언된 네이티브 ID를 설치합니다. 터미널 wizard와 대시보드의 Plugins 페이지는
보여 준 계획을 적용할 때 이를 승인한 것으로 봅니다. `--no-tui`, `--json`, `sync --all --plugins`는
안내를 남기고 건너뛰며, `skillshare plugin sync --accept-native`를 실행할 때까지 설치하지 않습니다.
plugin이 이미 설치된 머신은 아무것도 실행하지 않고 기록만 합니다.

이 선언을 작성하려면 Agent에 plugin을 설치한 다음 `--share`로 import하세요.

```bash
skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
```

import는 Agent 자체 목록에서 marketplace를 추가한 위치를 읽어 binding의 소스를
`native`와 `marketplace`로 바꿉니다. 로컬 폴더에서 추가했거나 ref에 고정된 marketplace는
다른 머신이 같은 방식으로 추가할 수 없으므로 거부됩니다. 이전 소스에서 plugin을 설치한 머신은
다음 승인된 sync에서 네이티브 설치로 전환됩니다. 소스 설치를 제거한 뒤 네이티브 ID를 설치합니다.
그때까지는 소스 설치를 유지합니다. 같은 패키지 이름으로 다른 ID를 import한 머신도 같은 방식으로 전환되며, 계획에는 네이티브 설치보다 먼저 그 로컬 설치의 제거가 표시됩니다. marketplace를 먼저 추가해야 하면 계획에 추가할 소스가 표시됩니다. 대시보드의 import 대화상자에도 같은 선택이
체크박스로 있습니다.

공유 소스 설정이 바뀌어도 로컬 가져오기는 유지합니다. 이 기기를 공유 소스로 전환하려면 다음을 실행하세요.

```bash
skillshare plugin unimport NAME --target TARGET --no-tui
skillshare plugin sync NAME --no-tui
```

`unimport`에는 하나 이상의 명시적인 `--target`이 필요하며, 선택한 각 대상에 기존 로컬 가져오기 기록과 공유 소스 설정이 있어야 합니다. 대상의 제거 어댑터를 사용해 이 기기에서 가져온 설치를 제거한 다음 로컬 기록을 삭제합니다. 공유 선언과 다른 기기의 설치는 그대로 유지됩니다. 다음 sync는 공유 소스에서 설치합니다.

제거하면 해당 설치와 연결된 네이티브 클라이언트 설정이나 로그인 정보도 삭제됩니다.

이전 Skillshare OpenCode v2 어댑터가 남긴 단일 파일 등록은 add/import/sync/update에서 거부됩니다. 이전의 관리되는 binding을 제거하고 해당 디렉터리 패키지를 다시 추가하세요. 제거는 계속 가능하며 관련 없는 네이티브 등록은 건드리지 않습니다. 미리보기 후 런타임 버전이 바뀌면 새 미리보기가 필요합니다.
