---
sidebar_position: 21
---

# project

각 폴더에 `.skillshare/`를 만들지 않고, global 설정이 스킬, agent, extras를 동기화하는 프로젝트 폴더를 관리합니다. 프로젝트는 이 기기에만 보관하도록 선택하지 않는 한 `config.yaml`에 저장됩니다.

`project`는 프로젝트 안에서 실행하더라도 항상 global 설정을 사용합니다. 이는 저장소 자체의 설정을 선택하는 `-p` / `--project`와 다르며, 이 명령어에서 `-p` / `--project`는 거부됩니다. 팀원이 저장소와 함께 설정을 받아야 한다면 [project mode](/docs/understand/project-skills)를 사용하세요.

## 사용법 {#usage}

```bash
skillshare project                          # Same as project list
skillshare project list --json
skillshare project show <project> --json
skillshare project add <root> --target T [options]
skillshare project add <root> --scan DIR --target T [options]
skillshare project edit <project> [options]
skillshare project sync <project> [--dry-run] [--json]
skillshare project localize <project> [--dry-run] [--json]
skillshare project share <project> [--yes] [--dry-run] [--json]
skillshare project remove <project> [--shared] [--force] [--yes] [--dry-run] [--json]
```

`add`에는 존재하는 폴더와 하나 이상의 target이 필요합니다. 나머지 명령어는 유효한 프로젝트 이름(사용자 지정 이름 또는 폴더 basename)이나 루트 경로를 받습니다. 루트를 명시적으로 선택하려면 상대 경로 앞에 `./` 또는 `../`를 붙이세요. 접두사 없는 토큰이 한 프로젝트의 이름과 다른 프로젝트의 루트에 모두 일치하면, 명령어는 하나를 고르지 않고 두 후보를 모두 보고합니다. 심볼릭 링크 별칭은 별도의 등록으로 유지됩니다.

## 플래그 {#flags}

| 플래그 | 적용 대상 | 설명 |
|------|------------|-------------|
| `--target T` | add, edit | Target tool. 반복하거나 쉼표 목록을 사용합니다. add에서는 필수이며, edit에서는 목록 전체를 교체합니다 |
| `--name N` | add, edit | 사용자 지정 이름. `--name=`은 폴더 basename으로 되돌립니다 |
| `--skills`, `--no-skills` | add, edit | skill을 켜거나 끕니다. add에서는 기본적으로 켜져 있습니다 |
| `--agents`, `--no-agents` | add, edit | agent를 켜거나 끕니다. add에서는 기본적으로 꺼져 있습니다 |
| `--skills-mode MODE`, `--agents-mode MODE` | add, edit | `merge`, `symlink`, `copy` 중 하나. 빈 값은 override를 지웁니다 |
| `--skills-naming NAMING` | add, edit | `flat`, `standard`, `prefixed` 중 하나. 빈 값은 상속으로 돌아갑니다 |
| `--skills-include P`, `--skills-exclude P` | add, edit | 여러 glob 패턴은 반복해서 지정합니다. 해당 목록을 교체하며, 빈 값은 목록을 지웁니다 |
| `--agents-include P`, `--agents-exclude P` | add, edit | agent에 대해 같은 교체 규칙을 적용합니다. 필터에는 merge 또는 copy mode가 필요합니다 |
| `--add-include P`, `--add-exclude P`, `--remove-include P`, `--remove-exclude P` | edit | 스킬 패턴 하나를 추가하거나 제거하고 나머지는 그대로 둡니다. 여러 개는 반복해서 지정합니다. 이미 있는 패턴을 추가하면 아무것도 바뀌지 않고, 없는 패턴을 제거하면 경고만 표시합니다. 마지막 include 패턴을 제거하면 다시 모든 스킬이 동기화됩니다. 스킬이 켜져 있고 merge 또는 copy mode여야 합니다 |
| `--add-agent-include P`, `--add-agent-exclude P`, `--remove-agent-include P`, `--remove-agent-exclude P` | edit | agent에 대해 같은 규칙을 적용합니다 |
| `--git-exclude`, `--no-git-exclude` | add, edit | sync가 폴더에 배치한 항목을 Git의 `info/exclude`에 나열하거나, 나열을 중단합니다. 둘 다 지정하지 않으면 [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude)가 결정합니다. [sync한 파일을 git status에서 제외하기](#git-exclude) 참고 |
| `--scan DIR` | add | 루트 안의 이 폴더 아래에 있는 각 Git checkout도 같은 설정으로 추가합니다. 여러 폴더는 반복해서 지정합니다. [워크스페이스의 checkout](#scan) 참고 |
| `--machine-local` | add | `config.yaml`이 아니라 이 기기에만 저장합니다 |
| `--shared` | add, remove | add: [`projects_storage`](#local-registrations)가 `machine-local`이어도 `config.yaml`에 저장합니다. remove: 이 기기가 재정의한 프로젝트의 `config.yaml` 사본도 함께 제거합니다 |
| `--sync` | add, edit | 저장한 뒤 이 프로젝트의 skill, agent, extras를 동기화합니다. force는 꺼져 있습니다 |
| `--dry-run`, `-n` | add, edit, sync, remove, localize, share | 쓰기나 확인 없이 미리 봅니다 |
| `--force`, `-f` | edit, remove | source 폴더를 사용할 수 없거나 비어 있어도 merge mode의 skill 링크를 제거합니다. 해당 skill은 다시 복사되지 않습니다 |
| `--yes` | remove, share | 확인을 건너뜁니다. 미리보기가 아닌 상태에서 JSON으로 제거할 때 필수입니다. share는 `config.yaml`에 같은 프로젝트의 다른 설정이 있을 때만 묻습니다 |
| `--json` | all | 구조화된 출력. 프로세스 종료 코드도 함께 확인하세요 |
| `--global`, `-g` | all | global 범위를 명시합니다(이 명령어의 기본값이기도 합니다) |
| `--help`, `-h` | all | 도움말을 표시합니다 |

이름 변경으로 프로젝트가 받는 스킬이나 에이전트가 달라지면 CLI와 API에 변경 사항이 표시되고 저장이 중단됩니다. `app`을 `shop`으로 바꿀 때 `app@claude` 전용 스킬을 유지하려면 먼저 해당 스킬의 `targets`에 `shop@claude`를 추가하고 이름 변경 후 기존 이름을 삭제하세요.

리소스 설정을 지정하면 해당 리소스가 켜지며, 기존의 `enabled: false`도 해제됩니다. 설정을 생략하면 꺼진 상태가 유지됩니다. edit은 지정한 설정만 변경하며, 기존 리소스를 켜도 그 설정은 유지됩니다. 서로 반대되는 토글이나 `--no-skills --skills-mode copy`처럼 끄기와 설정을 함께 쓰는 조합은 거부됩니다. agent 이름 지정 방식 플래그는 없습니다. `--skills-include`, `--skills-exclude`와 agent용 플래그는 목록 전체를 교체합니다. 개별 패턴을 바꾸려면 [`target`](/docs/reference/commands/target)과 이름이 같은 추가·제거 플래그를 사용하세요. 같은 목록에 두 종류를 함께 쓸 수는 없습니다. 추가·제거 플래그는 리소스를 켜지 않으므로, 여러 프로젝트에 같은 명령을 실행해도 스킬이나 agent가 꺼진 프로젝트에서 sync가 시작되지 않습니다.

## 예시 {#examples}

### 등록, 미리보기, 동기화 {#register-and-sync}

```bash
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --dry-run
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --sync
skillshare project show shop-web --json
```

프로젝트는 `config.yaml`의 [`projects`](/docs/reference/targets/configuration#projects) 아래에 저장되므로 그 파일을 쓰는 모든 기기에 적용됩니다. 이 기기에만 있는 폴더에는 `--machine-local`을 붙이세요. [프로젝트 저장 위치](#local-registrations)를 참고하세요. 공유된 도구 폴더는 하나의 sync target으로 묶입니다. 일반 `skillshare sync`도 모든 프로젝트를 동기화합니다.

skill이 꺼진 프로젝트는 global symlink mode를 포함해 skill 동기화 단계를 전혀 실행하지 않습니다. 요청되었거나 켜진 리소스 선택이 비어 있으면 탐색, 백업, target 쓰기 없이 성공합니다.

### 워크스페이스의 모든 checkout 등록하기 {#scan}

Codex 같은 일부 도구는 연 폴더의 Git 루트까지만 프로젝트 skills를 찾습니다. 워크스페이스 폴더 하나에 checkout이 여러 개 있으면, 워크스페이스에 sync한 skills가 그 checkout 안에서는 보이지 않습니다. `--scan`은 각 checkout을 같은 설정의 개별 프로젝트로 등록합니다:

```bash
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --dry-run
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --sync
```

`--scan`에는 루트 안의 폴더를 지정합니다(`.`은 루트 자체). 그 폴더에서 checkout, 즉 `.git` 폴더나 연결된 worktree의 `.git` 파일이 있는 폴더를 찾습니다. checkout 안은 더 찾지 않습니다. 스캔 폴더 아래의 숨김 폴더, `node_modules`, submodule, 링크는 건너뛰므로 `.worktrees` 같은 숨김 폴더는 직접 지정하세요. 아직 없는 스캔 폴더나 읽을 수 없는 폴더는 경고와 함께 건너뜁니다.

각 checkout은 일반 프로젝트 항목이 됩니다. 스캔 설정은 저장되지 않으며 `project edit`, `project remove`, `--machine-local`은 평소처럼 동작합니다. 스캔은 명령을 실행할 때만 하므로, 새 clone이나 worktree를 만든 뒤에는 다시 실행하세요. 추가만 합니다:

- 같은 설정으로 등록된 폴더는 그대로 유지됩니다.
- 다른 설정으로 등록된 폴더(루트 포함)는 건너뛰고 그대로 둡니다. 바꾸려면 `project edit`을 쓰세요.
- 자체 `.skillshare/` 프로젝트 설정이 있는 checkout은 건너뜁니다. 이미 등록된 checkout도 유지로 처리하지 않고 건너뛰지만 등록은 남아 있으며, `skillshare sync`가 계속 그곳에 씁니다.
- 새 checkout은 같은 실행에서 한 번의 쓰기로 등록되므로, 스크립트에서 안전하게 다시 실행할 수 있습니다.

checkout의 이름은 폴더 이름입니다. 다른 프로젝트나 같은 실행에서 찾은 다른 checkout이 그 이름을 쓰고 있으면, 루트 아래 경로로 이름을 짓습니다: `.worktrees/app-a`는 `worktrees-app-a`가 되고 `name`으로 저장되므로 이후 스캔에서도 유지됩니다. `config.yaml`에 저장하는 스캔은 이 기기에서 이름을 바꾼 프로젝트가 `config.yaml`에서 쓰는 이름도 피합니다. 루트 바로 아래의 checkout은 폴더 이름을 유지합니다. 만든 이름도 이미 쓰이고 있으면 그 checkout은 이유와 함께 건너뜁니다. `--name`으로 따로 추가하세요. `--sync`는 루트와 추가되거나 유지된 모든 checkout을 sync합니다.

### 필터 교체 또는 override 초기화 {#edit-settings}

```bash
skillshare project edit shop-web --skills-include 'frontend-*' --skills-include 'core-*'
skillshare project edit shop-web --skills-exclude= --skills-mode= --name=
skillshare project sync shop-web --dry-run --json
skillshare project sync shop-web --json
```

다른 필터는 그대로 두고 스킬 하나를 여러 프로젝트에서 제외합니다.

```bash
for project in shop-web shop-api; do
  skillshare project edit "$project" --add-exclude legacy-review
done
skillshare project edit shop-web --remove-exclude legacy-review
```

add와 edit은 쓰기 전에 유효한 전체 설정을 검증합니다. `config.yaml`에 쓰는 프로젝트 변경은 이 기기에만 저장된 프로젝트를 제외한 내용도 검증합니다. 다른 기기는 그 내용을 읽기 때문입니다. 이 검증에 실패하면 아무것도 저장되지 않습니다. 저장하려는 프로젝트를 바꾸거나, `config.yaml`에서 다른 쪽 프로젝트를 직접 바꾸세요. 이 기기에 저장된 프로젝트의 경우 `project edit`은 로컬 사본만 바꿉니다. 편집은 프로젝트가 저장된 곳, 즉 `config.yaml` 또는 이 기기에 저장됩니다. `config.yaml`에서 YAML 앵커로 선언된 프로젝트를 편집하면 그 앵커의 별칭도 함께 바뀝니다. 변경 결과에는 영향을 받은 루트가 나열됩니다. 아무것도 바뀌지 않는 add나 edit은 `applied: false`와 `unchanged: true`를 반환하며, `--sync`는 그대로 수행합니다. 다른 설정으로 add를 반복하면 실패하고 `project edit`을 안내합니다. `--scan`을 쓰면 그 폴더를 건너뜁니다. 사용자 지정 이름은 루트처럼 보이면 안 됩니다(예: `~name`, `./name`, `C:name`).

### 프로젝트 제거 {#remove}

```bash
skillshare project remove shop-web --dry-run --json
skillshare project remove shop-web --yes --json
```

제거는 프로젝트가 저장된 곳에서 삭제합니다. `config.yaml`에서 프로젝트를 제거하면 그 파일을 쓰는 모든 기기에서 제거되며, 확인 메시지에도 그렇게 표시됩니다. 이 기기가 `config.yaml` 프로젝트를 재정의한 경우에는 이 기기의 사본만 삭제합니다. `config.yaml` 버전이 다시 적용되며 JSON 결과는 `remaining`에 이를 보고합니다. `--shared`를 붙이면 둘 다 제거합니다.

제거는 프로젝트를 지우기 전에 skill을 분리합니다. 폴더 전체 링크는 제거되고, merge mode 링크는 source 내용이 존재하는 동안 로컬 사본이 되며, copy mode 파일은 남기고 manifest만 제거합니다. 남아 있는 활성 target이 여전히 소유한 경로는 유지됩니다.

merge mode에서 드라이브가 연결되지 않은 경우처럼 source 폴더, 또는 [`link`](/docs/reference/commands/link)로 추가한 폴더처럼 그 안에 있는 폴더를 사용할 수 없거나 비어 있으면 그 안의 skill을 다시 복사할 수 없습니다. 이때 제거는 아무것도 바꾸지 않고 오류로 종료됩니다. source를 다시 사용할 수 있게 하거나, `--force`를 추가해 해당 skill을 복사하지 않고 링크와 프로젝트를 제거하세요.

제거는 프로젝트의 [extras](/docs/reference/targets/configuration#projects)도 폴더에서 꺼냅니다. `extras <project>@<extra> --remove-target <path> --prune`과 같은 동작으로, 단일 파일 extra의 target은 Skillshare가 교체하기 전 상태로 돌아가고, 디렉터리 extra는 sync가 배치한 파일을 잃습니다. `config.yaml`에 남아 있는 선언이 여전히 가진 extras는 유지됩니다. dry run은 이 항목을 `removed`에 나열하고 그대로 둡니다.

extras의 `removed`에는 분리할 target만 표시됩니다. 예를 들어 공유 설정에서 `rules`를 `.claude/rules`에 배치하고 로컬 설정에서 `.cursor/rules`를 추가한 경우, 로컬 설정을 제거하면 `.cursor/rules`만 정리됩니다. 공유 target은 유지되며 `removed`에 표시되지 않습니다. dry run은 아무것도 변경하지 않고 분리할 target 중 존재하는 항목을 Skillshare가 배치한 파일이 없어도 표시합니다.

제거해도 그 폴더의 `mcp.projects`와 `hooks.projects` 항목은 남으며, 각 항목에 대해 경고가 표시됩니다. 대시보드의 **Projects** 페이지에는 폴더가 계속 표시됩니다. 거기서 한 번 더 제거하면 이 항목들도 삭제되며, `config.yaml`을 직접 편집해도 됩니다.

CLI edit은 빠진 skill 경로를 같은 규칙으로 분리합니다. 프로젝트의 skill이 꺼진 상태라면 이름 변경이나 agent 설정만 바꾸는 편집을 포함한 모든 CLI edit이 남은 skill 경로도 분리합니다. 앞서 대시보드에서 skill을 껐더라도 동일하며, 복사 복원과 남아 있는 활성 target의 경로 소유권 규칙은 그대로 적용됩니다. 대시보드 저장은 skill을 분리하지 않습니다. Agent 파일은 그대로 남습니다. 미리보기와 결과에는 제거, 복사 복원, 유지된 경로가 나열됩니다. 남은 target의 도구도 읽는 폴더에 복사본이 남으면(예: `goose`를 남기고 `claude`를 뺀 뒤의 `.claude/skills`), edit과 그 미리보기는 그 폴더를 읽는 target을 경고로 알려 줍니다. 그 도구들은 더 이상 source를 따라가지 않는 복사본을 계속 불러옵니다.

## JSON과 실패 처리 {#json-and-failures}

| 명령어 | 주요 필드 |
|---------|-------------|
| list | `projects` 배열(등록된 프로젝트가 없으면 비어 있음) |
| show | `project` 객체 |
| add, edit, remove, localize, share | `action`, `project`, `applied`, `affected`, `warnings`; 선택적으로 `sync`, `detach`, 또는 `remaining`(remove) |
| sync | `action`, `project`, `sync`; 미리보기에는 `applied: false`도 포함 |

`--scan`을 쓰면 `project`는 루트이고, add는 폴더마다 한 항목씩 담긴 `scan` 배열도 반환합니다: `root`, `path`(루트 기준 상대 경로, 루트 자체는 `.`), `name`, `result`(`added`, `kept`, `skipped`), 그리고 건너뛴 폴더에는 `skip`(`different`, `storage`, `removed`, `own-config`, `still-registered`, `name-taken`, `bad-name`)과 `reason`. `--sync`를 쓰면 각 항목에 그 프로젝트의 `sync`와, 있다면 `error`도 포함됩니다.

프로젝트 객체에는 `root`(저장된 표기), `path`(확장된 경로), `name`, `targets`, `skills`, `agents`, `groups`, `missing`, `hasOwnConfig`, `origin`(`shared` 또는 `local`), `originPath`(소유 파일), `sharedCopy`(`config.yaml`에도 선언된 로컬 프로젝트), `gitExclude`(프로젝트 자체의 [`git_exclude`](#git-exclude), `projects_git_exclude`를 따르면 `null`), `gitExcludeOn`(실제로 적용되는 값), `extras`(프로젝트의 [extras](/docs/reference/targets/configuration#projects)이며, 각각 절대 경로인 `name`, `file`, `source`, `targets`를 가짐)가 포함됩니다. 생략되었거나 꺼진 리소스는 `null`입니다. 켜진 리소스는 해당 설정을 노출합니다. 텍스트 형식의 `project list`와 `project show`는 켜짐/꺼짐 상태와 origin을 보고하며, `project show`는 Git exclude 설정도 보고합니다. 프로젝트가 기본값을 따르면 `(projects_git_exclude)`로 표시됩니다. 또한 프로젝트 extra마다 기록 위치를 보여 주는 `Extra` 행을 하나씩 보고합니다. sync 결과에는 `results`, `failed`, `warnings`, `extras`(프로젝트 extra마다 한 항목이며 [`sync extras --json`](/docs/reference/commands/sync#sync-extras)와 같은 형식), 그리고 탐색/필터 진단 정보가 포함됩니다. source 폴더가 없는 프로젝트 extra는 warning을 추가합니다. agent를 켠 프로젝트에서 어떤 tool에도 [프로젝트 agents 폴더](/docs/understand/agents#supported-targets)가 없으면 agent가 갈 곳이 없으므로 `add`, `edit`, `sync`가 `No agents folder: <tools>`라고 경고합니다. 일부 tool에만 없는 경우에는 텍스트 형식의 sync 출력이 대신 note로 해당 tool을 알려 줍니다.

target 하나가 실패하면 sync는 완료된 target을 보고하면서 종료 코드 1로 끝납니다. sync 미리보기는 충돌을 `failed`에 보고하고 종료 코드 0으로 끝나지만, 잘못된 입력은 여전히 실패합니다. add/edit 저장은 성공했지만 sync가 실패하면 등록은 저장된 상태로 남습니다. target을 수정한 뒤 `project sync`로 다시 시도하세요. 없는 프로젝트 폴더도 edit은 할 수 있지만 sync는 할 수 없습니다.

edit과 제거는 트랜잭션이 아닙니다. 이후의 분리나 저장이 실패하면 그 이전의 파일 시스템 변경이 남을 수 있습니다. JSON 결과는 완료된 `detach`, `registration`(`kept`, `updated`, `removed`), `error`를 보고합니다. edit 저장이 실패하면 `applied: false`이며 영속화된 프로젝트를 설명합니다. 저장이 성공한 뒤 sync가 실패하면 `applied: true`가 유지됩니다. 다시 시도하기 전에 이 필드들을 확인하세요. 변경이 일어나기 전의 실패는 오류 payload를 사용합니다. 모든 project 명령은 시작 시 마이그레이션, 정리 및 버전 확인을 건너뜁니다.

이 명령어는 프로젝트의 skill, agent, [extras](/docs/reference/targets/configuration#projects)를 선언 단위로 관리합니다. extra 하나를 편집하려면 [`skillshare extras <project>@<extra>`](./extras.md#project-extras)를 사용하세요. MCP 프로젝트 설정과 hook은 각각 전용 명령어를 사용하며, target을 변환하거나 프로젝트 자체 설정을 편집하지 않습니다.

## 프로젝트 저장 위치 {#local-registrations}

프로젝트는 두 곳 중 한 곳에 저장됩니다.

- **`config.yaml`**(`origin: shared`, 기본값). dotfiles 등으로 같은 설정 파일을 공유하는 기기에 프로젝트가 적용됩니다. `skillshare push`는 `config.yaml`을 제외합니다.
- **이 기기에만**(`origin: local`). 설정 디렉터리 밖의 레지스트리이며, 한 기기에만 있는 폴더를 위한 것입니다.

`project add`는 `--machine-local`을 붙이지 않으면 `config.yaml`에 저장합니다. 기기 전용을 기본값으로 바꾸려면 `config.yaml`에 [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage)을 설정하세요. 이 경우 `--shared`로 프로젝트 하나만 `config.yaml`에 저장할 수 있습니다. 대시보드의 **프로젝트 추가** 대화상자도 같은 선택지를 제공하며 이 설정을 초기값으로 사용합니다. 편집과 제거는 프로젝트가 저장된 곳에서 이루어집니다.

저장된 프로젝트를 두 곳 사이에서 옮깁니다.

```bash
skillshare project localize shop-web --dry-run --json   # keep a copy on this machine only
skillshare project share shop-web --dry-run --json      # move it into config.yaml
```

`localize`는 `config.yaml` 프로젝트를 `config.yaml` 변경, 연결 해제, 동기화 없이 이 기기로 복사합니다. 다른 기기는 `config.yaml` 버전을 계속 쓰고, 이 기기는 자신의 사본을 씁니다. `share`는 기기 전용 프로젝트를 `config.yaml`에 쓰고 로컬 사본을 삭제합니다. `config.yaml`에 같은 프로젝트가 다른 설정으로 이미 있으면 `share`는 교체하기 전에 묻습니다. `--yes`를 쓰면 묻지 않고 교체합니다. 둘 다 프로젝트가 이미 해당 위치에 있으면 아무것도 하지 않으며, 어느 쪽도 동기화하지 않습니다.

로컬 프로젝트는 정규화된 루트(`~` 확장, 경로 정리, 프로젝트 심볼릭 링크 루트는 별도)가 같은 `config.yaml` 항목 전체를 대체합니다. v0.29.0에서 저장된 제거는 해당 기기에서 `config.yaml` 프로젝트를 숨겼으며, 프로젝트를 다시 추가할 때까지 숨겨진 상태로 남습니다. 서로 다른 루트의 이름 중복과 같은 계층의 정규화된 루트 중복은 거부됩니다. 프로젝트의 MCP 서버와 hooks는 프로젝트 자체가 어디에 저장되든 항상 `config.yaml`의 `mcp.projects`와 `hooks.projects` 아래에 있습니다.

저장 위치는 `$XDG_STATE_HOME/skillshare/projects/<identity>.yaml`입니다. 지정하지 않으면 Unix는 `~/.local/state/skillshare/projects`, Windows는 `%LOCALAPPDATA%\skillshare\state\projects`를 사용합니다. 상태 디렉터리는 로컬에 두세요. 식별자는 해석된 설정 파일 대상에 따르므로 설정 심볼릭 링크 별칭은 상태를 공유합니다. 대상을 이동하면 새 등록 영역을 사용합니다. 읽기는 파일을 만들지 않으며 잘못된 내용이나 버전은 거부합니다.

대시보드 Convert는 일반 target을 `config.yaml`의 `projects` 선언으로 한 번의 쓰기에서 교체합니다. 이미 선언되었거나, 로컬에서 재정의되었거나, 이 기기에서 숨겨진 루트는 변환할 수 없습니다. 새 이름 `<project>@<tool>` 등으로 인해 다음 sync에서 폴더에 들어갈 skill이나 agent가 달라지는 경우에도 변환할 수 없으며, 메시지에 해당 항목이 표시됩니다. 원시 설정 편집기는 저장 전에 제출한 YAML을 이 기기의 프로젝트와 합친 결과와 제외한 내용 모두로 검증합니다.

## sync한 파일을 git status에서 제외하기 {#git-exclude}

sync가 프로젝트 checkout에 쓰는 skill, agent, extras는 `git status`에 새 파일로 나타납니다. 이 기기에서만 숨기려면 해당 프로젝트의 `git_exclude`를 켜세요. 모든 프로젝트에 적용하려면 [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude)를 켭니다:

```bash
skillshare project edit shop-web --git-exclude --sync
```

이후 sync할 때마다 폴더에 배치한 경로가 checkout의 `.git/info/exclude`에 나열됩니다. 이 파일은 Git이 `.gitignore`처럼 읽지만 커밋되지는 않습니다. 저장소의 내용은 바뀌지 않으므로 팀원에게는 영향이 없습니다.

- **sync가 배치한 것만.** 목록에는 sync가 프로젝트의 도구 폴더에 둔 skill과 agent 항목, copy manifest, 프로젝트 자체 또는 최상위 extras가 폴더 안에 쓴 파일(transform extension이 생성하는 파일 포함. 생성 파일 이름에 있는 파일이면 이후 편집했더라도 포함됩니다)이 들어갑니다. 각 줄은 하나의 경로에 고정되므로, 같은 폴더에 직접 만든 skill은 계속 `git status`에 나타납니다.
- **프로젝트당 블록 하나.** 줄은 `# BEGIN SKILLSHARE PROJECT <folder>`와 `# END SKILLSHARE PROJECT <folder>` 사이에 들어갑니다. sync할 때마다 블록을 다시 쓰므로, 제외한 target이나 skill의 줄은 남지 않습니다. 블록 밖의 줄은 사용자의 것이며 그대로 유지됩니다.
- **변경은 저장할 때 적용됩니다.** `project add`, `project edit`, 대시보드의 저장은 블록을 즉시 다시 쓰므로, 설정을 끄면 블록이 제거됩니다. 폴더에 쓰고 설정을 저장하는 대시보드 변경도 마찬가지입니다(예: 그곳에 추가한 instructions location). `project remove`는 블록을 삭제합니다.
- **추적 중인 파일은 제외합니다.** 저장소가 이미 추적하는 배치 경로는 `info/exclude`로 숨길 수 없으므로 나열하지 않습니다. `skillshare doctor`는 그런 경로마다, 그리고 Git 작업 트리 밖에 있는 프로젝트 폴더에 대해 경고합니다.
- **worktree와 하위 폴더.** 연결된 worktree는 메인 checkout의 `info/exclude`를 공유하며, 저장소의 하위 폴더에 있는 프로젝트는 저장소 최상위를 기준으로 고정된 줄을 갖습니다.
- **건드리지 않는 것:** extra가 제자리에서 편집하는 파일(`import`, `prepend`, `append` mode), 폴더 안에 쓴 MCP와 hook 파일, 등록된 프로젝트가 아닌 폴더에 배치한 extras, dry run 중의 모든 작업.

## 동시 프로젝트 쓰기 {#concurrency}

CLI와 대시보드는 로컬 상태 잠금을 공유하고 최대 10초 기다린 후 다시 로드합니다. 연결 해제 및 쓰기 전에 공유 및 로컬 스냅샷을 확인합니다. 다른 공유 설정 작성자는 이 보호 밖에 있습니다. 대시보드 Convert는 명시적으로 공유 설정을 변경하며 이미 선언되었거나 숨겨졌거나 로컬에서 재정의된 루트를 거부합니다. 원시 설정 편집기는 저장 전에 제출 내용과 로컬 항목의 병합 결과를 검증합니다. `share`처럼 두 곳을 모두 바꾸는 작업은 `config.yaml`을 먼저, 로컬 레지스트리를 나중에 쓰므로 중단되어도 프로젝트가 사라지지 않습니다.

## 관련 문서 {#related}

- [Many Projects, One Config](/docs/how-to/recipes/many-projects-one-config)
- [프로젝트 설정 필드](/docs/reference/targets/configuration#projects)
- [MCP 프로젝트 설정](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)
