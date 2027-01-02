---
sidebar_position: 1
---

# doctor

skillshare 설정 환경을 확인하고 문제를 진단합니다.

```bash
skillshare doctor
skillshare doctor -p        # Project mode (.skillshare/config.yaml)
skillshare doctor -g        # global mode 강제
skillshare doctor --json    # CI용 구조화된 JSON 출력
```

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 43 skills
✓ Agents       ~/.config/skillshare/agents · 2 agents
  Skillignore  not configured
✓ Links        supported
! Git          not initialized (recommended for backup)
✓ Integrity    27/27 skills verified

Targets
✓ claude    skills  merged · merge · 43 shared
✓           agents  synced · merge · 2/2 linked
✓ cursor    skills  merged · merge · 43 shared, 1 local
✓           agents  synced · merge · 2/2 linked
✓ gemini    skills  merged · merge · 43 shared
…
! gemini will see content from: universal
  ~/.agents/skills ← universal
  suggestion: …
…
✗ claude: 1 broken symlink: frontend__css-review
…

Extras
✓ rules     2 files · 2/2 targets OK
✓ commands  1 file · 1/1 targets OK
✓ team      1 file · 4/4 targets OK

Storage
  Backups      last 2026-09-28_12-41-50 · 10m ago
  Trash        1 item, 247 B · oldest under a day

✗ 6 errors, 4 warnings · 1.2s

Next
  skillshare sync  bring the targets up to date
```

에이전트 변형이 있는 추적 저장소의 Source 줄에는 `N skills, M variants`가 표시됩니다. 이는 논리적 스킬 수와 물리적 복사본 수입니다. `variant_routing` 검사는 symlink 모드가 에이전트별 선택 없이 모든 변형을 노출할 때 경고합니다. 선택적 라우팅에는 merge 또는 copy 모드를 사용하세요.

번들 참조는 두 모드에서 audit 구조 검사를 사용합니다. 누락·미완료는 경고, 루트 이탈은 오류입니다. 전역/프로젝트 `audit-rules.yaml`의 비활성화 설정을 적용합니다. JSON의 `bundled_references`에는 규칙 ID, 파일, 줄 번호와 스니펫이 포함됩니다. [참조 검사](../../understand/audit-engine.md)를 참고하세요.

## 사용 시점

- 뭔가 작동하지 않는데 원인을 모를 때
- skillshare 또는 OS를 업그레이드한 후
- 모든 target, git, symlink가 정상인지 확인
- 버그를 신고하기 전 첫 진단 단계

## 확인 항목

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Skillignore  2 patterns, 1 skill ignored
✓ Links        supported
✓ Git          initialized with remote
✓ Integrity    12/12 skills verified

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
✓ codex     skills  merged · merge · 8 shared
✓ cursor    skills  copied · copy · 8 managed
✓           agents  synced · merge · 8/8 linked

Extras
✓ commands  3 files · 1/1 targets OK
✓ rules     4 files · 1/1 targets OK

MCP, hooks and plugins
✓ MCP          all 2 servers OK
✓ Hooks        all 1 hook in sync
  Plugins      none configured

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        empty

Version
✓ CLI          0.23.5
✓ Skill        0.23.5

✓ All checks passed · 0.4s
```

## 수행되는 검사

### Environment

| 검사 항목 | 확인 내용 |
|-------|-----------------|
| Config | 설정 파일이 존재하고 유효한지 확인합니다. 잘못된 모드나 대상 경로 누락 등 동기화를 막는 설정은 JSON의 `config_sync`에 표시됩니다. 전역 대상이 스킬 소스 폴더 자체를 가리키면 `targets`를 확인하세요. |
| Source | source 디렉터리 존재 여부 및 읽기 가능 여부 |
| Agents | agents source 디렉터리 존재 여부 (구성된 경우) 및 읽기 가능 여부 |
| Skillignore | `.skillignore` (및 `.skillignore.local`) 활성 패턴과 무시된 skill 수 |
| Source link | skills source 바로 아래의 symlink 또는 Windows junction마다 한 줄. [`follow_source_links`](../targets/configuration.md#follow_source_links)가 꺼져 있을 때(기본값): info, `not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it`. 켜져 있을 때: info `followed as a directory (follow_source_links)`, 또는 warning `not followed: <reason>`(대상 없음, source 루트 또는 그 상위, sync target 겹침) |
| Agents link | agents source 바로 아래에서 폴더나 없는 위치를 가리키는 symlink 또는 Windows junction마다 한 줄: info, `not followed by agent discovery; its contents are invisible to skillshare`. [`follow_source_links`](../targets/configuration.md#follow_source_links)는 agents에 적용되지 않습니다. 이름이 `*.md`인 링크는 agent로 계산되며 줄이 표시되지 않습니다. `--json`에서 검사 이름은 `agents_source_links`입니다 |
| Leftovers | 해당 폴더가 있을 때만 표시. install, update 또는 `collect`가 중단되어 skills source에 남은 숨김 폴더 `.skillshare-*`입니다. skill로 나열되지 않으며 `commit`, `push`, `pull`에서도 제외됩니다. Doctor는 이 폴더를 삭제하지 않고, 휴지통으로 옮기는 `skillshare uninstall <folder>`를 제안합니다. 해당 skill의 유일한 사본이면 폴더 이름을 원래대로 바꾸도록 제안합니다. `--json`에서 이 검사의 이름은 `leftover_folders`입니다 |
| Lockfile | project 모드 전용. 병합 충돌 이후처럼 `.skillshare/skills.lock.json`을 읽을 수 없을 때만 오류로 표시됩니다. `--json`에서 이 검사의 이름은 `lockfile`입니다 |
| Source logins | project 모드 전용. `config.yaml` 또는 `.skillshare/skills.lock.json`의 소스 URL에 로그인 정보가 있을 때만 표시됩니다(v0.38.10까지의 버전이 기록한 것). 해당 항목을 알려 주는 경고입니다. 각 파일의 URL에서 로그인 정보를 지우고, 이미 커밋한 비밀번호나 token은 폐기하세요. `--json`에서 이 검사의 이름은 `source_logins`입니다 |
| Agents | project 모드 전용. 문제가 있을 때만 표시: `.skillshare/agents.lock.json`을 읽을 수 없으면 오류이고, `.skillshare/agents/.gitignore`에는 이름이 있지만 `config.yaml`에는 없는 tracked agent repo가 여기에 설치되어 있지 않으면 경고입니다. `--json`에서 이 검사의 이름은 `project_agents`입니다 |
| Hermes | `.hermes/skills`를 쓰는 `hermes` target이 있는 project 모드에서 문제가 있을 때만 표시: project 폴더에 `.git`이 없거나, Hermes의 `skills.project_discovery`가 꺼져 있거나, project가 Hermes의 `skills.trusted_project_dirs`에 없으면 경고입니다. 어느 경우든 Hermes는 그 폴더에서 project의 skills를 불러오지 않습니다. `--json`에서 이 검사의 이름은 `hermes_project_skills`입니다 |
| Links | 시스템이 symlink를 생성할 수 있는지 여부 |
| Git | [`git_root`](./commit.md#git-root-scope)가 가리키는 폴더의 저장소 상태 및 remote 구성. `commit`과 `push`가 거부하는 상태를 경고합니다. `git_root` 값이 유효하지 않거나, 저장소가 다른 폴더에 있거나, ignore 대상도 submodule도 아닌 하위 폴더에 자체 `.git`이 있는 경우입니다 |

Source link 검사는 global과 project mode 모두에서 수행됩니다. source 루트는 discovery와 같은 방식으로 해석되며, 바로 아래 항목만 검사합니다. 해당 링크가 없으면 출력이 추가되지 않습니다. 각 링크는 `doctor --json`에서 `undeclared_source_links` 검사로도 나타나며, status는 `info`이고 정책에 따라 건너뛴 링크는 `warning`입니다.

### Targets

각 target은 **skills**와 **agents**(agent가 구성된 경우)에 대한 하위 항목을 보여줍니다:
- Skills: 경로, sync 모드, sync 상태, shared/local 개수
  - "N skills not synced"는 `sync`가 배치할 skill만 센다. `sync`가 의도적으로 건너뛰는 것(`standard`/`prefixed` naming에서 잘못된 이름)은 제외한다
- Agents: sync mode, linked 개수, drift 탐지. Developer Mode가 없는 Windows에서는 `merge`가 `copy`로 표시되며, 최신 상태의 관리되는 복사본은 linked로 집계됩니다. skillshare가 소유하지 않는 내용이 같은 로컬 파일은 유지됩니다. copy fallback에서 agent 개수는 이를 `local preserved`로 따로 표시합니다(예: `0/1 linked, 1 local preserved`). 불러올 수 없는 agent용 extension은 그 target의 `sync`가 실패하므로 오류입니다.
- 깨진 symlink 없음
- 깨진 target 링크: skills, agents, extras 폴더 자체나 그 상위 폴더가 존재하지 않는 위치를 가리키는 링크이면 `sync`가 사용할 수 없으므로 오류가 되며, 링크와 그 위치를 알려 줍니다. symlink 모드에서는 폴더보다 위에 있는 링크만 해당합니다
- 의도치 않은 local 충돌에 대한 중복 skill 검사:
  - `merge` 모드: 건너뜀 (local skill은 예상된 것)
  - `copy` 모드: manifest로 관리되는 복사본은 무시하며, local 충돌 복사본만 경고
- 공유된 skill 이름: `standard` 또는 `prefixed` 명명에서 target이 sync하는 두 skill의 `name:`이 같은 경우. sync는 각각 전체 경로 이름을 쓰지만, 이름으로 skill을 읽는 도구는 하나만 읽을 수 있으므로 doctor가 경고하고 목록을 보여 줍니다
- Skill과 Agent의 include/exclude filter: 잘못된 glob 패턴은 오류입니다. source의 어떤 항목에도 일치하지 않는 `include` 패턴과, `include`가 고른 항목을 모두 제거하는 `exclude`(예: `include: [tdd]`와 `exclude: ["t*"]`)는 경고이며, target이 아무것도 받지 못하므로 target 이름이 함께 표시됩니다. `--json`은 이를 `skills_filter_<target>`와 `agents_filter_<target>` 검사로 보고합니다
- `include`와 `*`로만 이루어진 `exclude` 패턴(예: `exclude: ["*"]`)을 함께 쓰면 sync가 그 target을 거부하므로 오류입니다
- Naming과 mode: copy 이외의 mode에서 `prefixed`로 결정되는 target은 sync가 건너뛰므로 오류로 표시됩니다
- 해당하는 경우 target별 호환성 힌트 (info 수준) (예시 target 우선순위: `cursor` → `antigravity` → `copilot` → `opencode`; 이 target들이 없으면 힌트 없음)

### Path Overlap

Doctor는 런타임 피커에 도달하기 전에 세 가지 종류의 중복 skill 위험을 표시합니다:

**`shared_target_paths`** — 두 개 이상의 활성화된 target이 동일한 기본 경로로 귀결될 때 발생합니다. 흔한 원인: `universal`과 `~/.agents/skills`에 쓰는 도구(예: `warp`, `witsy`)를 동시에 활성화한 경우.

```text
! Shared path ~/.agents/skills ← universal, warp
```

해결 방법: `skillshare target <name> --skills=false`로 중복된 target 중 하나의 skill을 끄거나, `config.yaml`의 해당 target에 `skills.path`를 설정해 별도의 폴더를 사용하게 하십시오.

경로를 공유하는 target들의 `include`, `exclude` 필터, `mode`, `target_naming`이 서로 다르면 (두 target 모두 `symlink` 모드이면 폴더 전체를 링크하므로 필터와 이름 규칙은 영향을 주지 않습니다), 동기화할 때마다 한 target의 설정대로 폴더를 다시 쓰고 다른 target의 결과를 되돌립니다. 그래서 폴더가 안정되지 않고 `sync`에 같은 대기 중 변경이 계속 표시됩니다. Doctor는 이 경우를 표시하고, target을 제거하는 대신 하나(`universal`이 포함되어 있으면 그것)만 남기고 나머지는 Skills 동기화를 끄도록 제안합니다:

```text
! Shared path ~/.agents/skills ← codex, universal (different settings, so they undo each other on every sync)
  suggestion: Keep universal syncing skills to ~/.agents/skills and stop the rest with `skillshare target codex --skills=false`.
```

`sync`도 같은 target과 실행할 명령을 출력하며, 대시보드의 동기화 페이지에는 뺄 target의 Skills 동기화를 중지하는 버튼(project target이면 해당 project 편집 링크)이 있습니다. 설정이 같은 target들이 경로를 공유하는 경우에는 위의 해결 방법이 그대로 적용됩니다.

등록된 프로젝트의 target(`<project>@<tool>`)에는 개별 skill 스위치가 없습니다. 프로젝트의 skills 설정이 모든 target에 적용되기 때문입니다. 이 경우 명령은 해당 도구만 프로젝트에서 빼는 `skillshare project edit <root> --target <나머지 도구>`이며, 그 target이 프로젝트의 유일한 target이면 `skillshare project edit <root> --no-skills`입니다.

skill을 선언하지 않은 프로젝트도 각 도구의 target을 가지며, sync할 때마다 다른 target이 그 폴더에 만든 링크를 prune합니다. 이런 target이 폴더를 공유하면 doctor는 "different settings" 대신 이를 알리고, 프로젝트의 target을 남긴 채 나머지를 멈추도록 제안합니다. 공유 경로가 이 종류뿐이면 메시지는 중복 skill을 경고하지 않습니다.

**`cross_target_discovery`** — 활성화된 target의 런타임이 다른 활성화된 target이 쓰는 디렉터리도 스캔하도록 문서화되어 있을 때 발생합니다. 예를 들어 이전 설정이 남아 있어 `codex`가 여전히 legacy 경로인 `~/.codex/skills`를 가리키는 반면, `universal`은 `~/.agents/skills`에 쓰고 Codex는 이 경로도 읽습니다. 둘 다 활성화하면 Codex가 자신의 콘텐츠에 더해 universal의 콘텐츠까지 보게 됩니다.

```text
! codex will see content from: universal
  ~/.agents/skills ← universal
```

해결 방법: 먼저 스캔하는 쪽 target(위 예시의 `codex`)을 제거하십시오. 해당 런타임은 이미 공유 디렉터리를 읽고 있으며, 다른 도구에는 영향을 주지 않습니다. `skillshare target remove codex --dry-run`으로 미리 확인할 수 있습니다. 대신 writer(`universal`)를 제거하면 `~/.agents/skills`를 읽는 다른 도구에서도 해당 skill이 보이지 않게 됩니다. 스캔하는 쪽 target에 writer가 필터링한 skill이 있는 경우에만 둘 다 유지하고, 런타임 피커에 중복 항목이 나타나는 것을 감수하십시오.

OpenCode는 `~/.claude/skills`, `~/.agents/skills`, 자신의 폴더 사이에서 이름이 같은 skill을 하나만 남깁니다. 따라서 source에서 양쪽에 동기화된 skill은 한 번만 로드됩니다. `opencode`의 경우, OpenCode 자신의 폴더에 없는 skill을 다른 target의 폴더에서 로드할 때만 경고하고 해당 skill을 표시합니다. 폴더에 없는 이유는 sync가 넣지 않았거나(`targets:`, include/exclude, 또는 `target_naming: standard`로 건너뛴 경우) 다른 폴더에 직접 넣어 두었기 때문입니다:

```text
! opencode loads 1 skill missing from its own folder, from: claude
  ~/.claude/skills ← claude: claude-only
```

`claude` 같은 쓰기 쪽이 symlink mode를 쓰고 `opencode`는 쓰지 않으면 그 폴더가 source 자체이므로, OpenCode가 거기서 어떤 skill을 불러오는지 판단할 수 없어 일반 경고를 표시합니다.

해결: `opencode`가 받는 skill이 모두 그것이 읽는 폴더에도 동기화된다면 Skills 동기화를 끕니다(`skillshare target opencode --skills=false` 또는 대시보드 대상 페이지의 **opencode에 Skills 동기화** 스위치). 그러면 그 폴더의 skill을 사용하며, suggestion도 그렇게 안내합니다. 그렇지 않다면 해당 skill을 `opencode`에도 동기화합니다. 어느 경우든 대신 OpenCode를 실행하는 환경에 `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1`(`.agents/skills`도 건너뛰려면 `OPENCODE_DISABLE_EXTERNAL_SKILLS=1`)을 설정합니다. skillshare는 자신의 환경만 볼 수 있습니다. skillshare를 실행하는 환경에도 이 변수를 설정하면 `doctor`, `sync`, dashboard는 해당 폴더를 건너뛴 것으로 처리하고, `doctor`는 이를 표시합니다:

```text
opencode skips ~/.claude/skills: OPENCODE_DISABLE_CLAUDE_CODE_SKILLS is set in this environment
```

OpenCode를 다른 환경(예: 데스크톱 런처)에서 실행한다면 그쪽에도 변수를 설정하세요.

OMP(`omp`)도 `~/.agents/skills`, project의 `.claude/skills`, 자신의 폴더 사이에서 이름이 같은 skill을 하나만 남기므로 같은 검사가 적용됩니다. `universal`의 폴더나 project에서는 `claude`의 폴더에서 로드하는 skill 중 자신의 폴더에 없는 것만 경고합니다. OMP는 `skills.enableClaudeUser` 설정이 켜져 있을 때만 `~/.claude/skills`를 읽고 기본값은 꺼져 있으므로, skillshare는 그 폴더를 세지 않습니다.

JCode(`jcode`)도 `~/.agents/skills`, project의 `.agents/skills`와 `.claude/skills`, 자신의 폴더 사이에서 이름이 같은 skill을 하나만 남기므로 같은 검사가 적용됩니다. `universal`의 폴더나 project에서는 `claude`의 폴더에서 로드하는 skill 중 자신의 폴더에 없는 것만 경고합니다.

`shared_target_paths`는 구성된 경로를 비교합니다. 링크도 따라가서, 설정이 다른 target들이 링크를 통해 같은 폴더를 쓰면 알려 줍니다. `cross_target_discovery`는 내장된 `also_scans` 테이블도 읽고, `opencode`, `omp`, `claw`, `jcode`의 경우 각 target이 받는 skill도 확인합니다.

전역 모드에서 `cross_target_discovery`는 [등록된 프로젝트](./project.md)의 각 target도, 그 도구가 해당 프로젝트 안에서 읽는 폴더와 대조해 확인합니다. 예를 들어 `app@goose`는 `app@claude`가 쓰는 `.claude/skills`를 읽습니다. 전역 `sync`와 대시보드도 이 겹침을 셉니다. 폴더를 공유하는 도구들은 하나의 target이 되며, 그 target은 각 도구가 읽는 것을 모두 읽습니다. 이름마다 skill 하나만 유지하는 것으로 보는 것은 모든 도구가 그럴 때뿐입니다. 프로젝트의 target은 단독으로 제거할 수 없으므로, 제안은 위에서 설명한 대로 그 도구를 프로젝트에서 빼는 방법을 안내합니다.

**`cross_scope_skill_names`** — project 폴더가 어떤 도구에 대해, 그 도구가 읽는 global 폴더의 다른 skill과 같은 이름(폴더 이름 또는 `name:`)의 skill을 제공할 때 발생합니다. 예: `~/.claude/skills`와 project의 `.claude/skills`. skillshare는 둘 다에 씁니다. 어느 쪽을 로드할지는 도구 자체의 규칙에 따르므로, 한쪽 사본을 편집해도 실행되는 것은 그 사본이 아닐 수 있습니다. global 모드에서는 [등록된 project](./project.md)를 global target과 비교합니다. `doctor -p`는 project를 global config와 비교하며, global config가 없으면 이 검사를 건너뜁니다. 두 scope에 모두 sync된 skill이나 동일한 사본은 보고하지 않습니다. symlink mode target은 건너뜁니다. [다른 계정 target](../targets/configuration.md#agent-config-dir)은 자체 이름으로 검사합니다. Agent가 읽는 폴더를 읽되 기본 계정의 skill 폴더 대신 자신의 config 디렉터리의 skill 폴더를 읽고, project 폴더는 Agent와 같습니다.

```text
! app@claude: project skill team/review and global skill review (claude) share the name review; claude reads both folders and may load only one of them
```

해결 방법: 각 쌍 중 하나의 이름(폴더 이름과 SKILL.md의 `name:`)을 바꾸거나, include/exclude 필터로 하나를 해당 폴더에서 제외하세요.

**`project_git_exclude`** — global 모드에서 [등록된 project](./project.md)의 [`git_exclude`](./project.md#git-exclude)가 켜져 있을 때 실행됩니다. Git 작업 트리 밖에 있는 project 폴더와, 저장소가 이미 추적하고 있어 `info/exclude`로 숨길 수 없는 배치 경로에 대해 경고합니다. 해당하는 project가 없으면 이 검사는 실행되지 않습니다.

```text
! Git exclude: ~/work/shop-web: the repository tracks AGENTS.md, so git status still shows changes to it
```

해결 방법: 커밋하지 않을 파일이면 추적을 중단하고(`git rm --cached`), 유지하려면 변경 사항이 `git status`에 표시되는 것을 감수하세요.

**`hermes_project_skills`** — project에 skills가 켜진 `hermes` target이 있을 때 project 모드에서 실행됩니다. [Hermes](../targets/supported-targets.md#hermes)는 `.git`이 있는 폴더에서만, 그리고 그 폴더를 신뢰한 뒤에만 project의 skills를 불러오므로, 동기화가 `linked`를 보고해도 Hermes에는 아무것도 없을 수 있습니다. 이 검사는 Hermes 홈 폴더(`HERMES_HOME` 또는 `~/.hermes`)의 `config.yaml`을 읽습니다. `.git`이 없는 project 폴더는 항상 경고합니다. 나머지 두 경고는 skillshare가 Hermes가 무엇을 읽는지 알 수 없는 경우에는 아무것도 표시하지 않습니다. 그 폴더가 없거나 파일을 읽을 수 없는 경우, `default`가 아닌 Hermes profile이 활성화되었거나 `HERMES_DATA_DIR_SUFFIX`가 설정된 경우, `HERMES_HOME`이 없는 Windows인 경우, 신뢰 목록에 상대 경로가 있는 경우가 그렇습니다. target에 자체 skills 경로가 있거나 project가 홈 폴더이면 검사 전체를 건너뜁니다.

```text
! hermes: this project is not in skills.trusted_project_dirs of ~/.hermes/config.yaml, so Hermes does not load its skills
  suggestion: Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).
```

### Version

- CLI 버전
- skillshare skill 버전 (더 새로운 skill이 공개되면 경고, `skillshare upgrade --skill`; `.skillignore`가 비활성화한 경우에도 경고, `skillshare enable skillshare`)
- 사용 가능한 업데이트 확인

### 중복 설치 {#duplicate-installs}

branch와 관계없이 같은 repository와 경로에서 하나의 skill이 두 번 이상 설치되어 있으면 경고합니다. 예를 들어 최상위에 한 번, 그룹 폴더 안에 한 번 설치된 경우입니다. 각 복사본은 자체 폴더와 이름을 가지므로 모든 복사본이 모든 target에 동기화되며, 한 복사본의 이름으로 작성한 target exclude는 다른 복사본에는 적용되지 않습니다.

```text
! Duplicates   3 skills are installed twice from the same repo and path
               skills/grill-me     matt-pocock/grill-me, grill-me
               skills/tdd          matt-pocock/tdd, tdd
               skills/write-a-prd  matt-pocock/write-a-prd, write-a-prd
               from github.com/mattpocock/skills; every copy syncs to every target
```

제안되는 `skillshare disable`은 각 skill의 첫 번째 복사본을 남기며, 폴더 안에 있는 복사본이 있으면 그것을 남깁니다. 비활성화된 복사본, tracked repository, 로컬 skill은 세지 않으므로 각 skill의 복사본이 하나만 활성화되어 있으면 경고가 사라집니다. 대시보드의 Skills 페이지에서도 skill마다 같은 선택을 할 수 있으며, 먼저 복사본의 파일을 비교할 수 있습니다.

### Skill Integrity

파일 해시 메타데이터가 있는 설치된 skill에 대해, doctor는 설치 이후 파일이 변조되지 않았는지 검증합니다:

- 현재 SHA-256 해시와 저장된 해시를 비교
- skill별로 수정, 누락, 추가된 파일을 보고
- Local skill(`.metadata.json`에 없는 것)은 조용히 건너뜀 — 정상적인 동작
- 메타데이터는 있지만 `file_hashes`가 없는 설치된 skill은 이름과 함께 표시됨

```text
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified, 1 missing
!              1 skill missing file hashes: _old-repo__legacy-skill
```

### Extras

extras가 구성된 경우 다음을 검증합니다:
- 각 extra의 설정이 유효한지(mode, `flatten`, `as`), 두 extra가 같은 파일을 차지하지 않는지
- 각 extra에 대한 source 디렉터리 존재 여부
- target 디렉터리 접근 가능 여부
- 디렉터리 target 안의 깨진 심볼릭 링크(error)
- source와 다른 파일. `skillshare diff`와 같은 방식으로 판단합니다. `flatten` 또는 `extension`을 설정한 target은 `skillshare extras list`처럼 전체 상태만 표시합니다.

```text
✗ rules     → ~/.claude/rules: broken symlink gone.md
!           → ~/.claude/rules: 1 file out of sync: a.md missing in target
```

### MCP

[`mcp check`](./mcp.md)의 정적 검사를 실행합니다. 참조된 환경 변수가 설정되어 있는지, `command`를 `PATH`에서 찾을 수 있는지, `npx`·`uvx`·`pipx run`·`docker run`·`podman run`으로 실행하는 패키지나 이미지의 버전이 고정되어 있는지, 클라이언트 규칙이 서버를 허용하는지, 모든 항목이 동기화되었는지 확인합니다. Doctor는 호스트를 확인하거나 서버를 시작하지 않습니다. 필요하면 `skillshare mcp check` 또는 `skillshare mcp check --live`를 실행하세요. 제거한 서버가 Agent 파일에 아직 남아 있으면 `skillshare sync mcp`가 지울 때까지 경고로 표시하고, 그 항목이 Agent에서 수정되어 sync가 제거를 거부하면 오류로 표시합니다. 구성된 서버도 제거할 서버도 없으면 `info`로 표시합니다.

```text
✗ MCP          docs: command no-such-mcp-binary was not found on PATH
!              docs → claude: not synced yet; run skillshare sync mcp
!              old → claude: not synced yet; the next sync removes it from this Agent
```

### Hooks

파일을 쓰지 않고 `skillshare sync hooks`를 미리 봅니다. 미리 보기 실패는 error입니다. sync가 아직 추가, 업데이트 또는 제거할 항목, 네이티브 hooks와의 충돌, 참고용 경고(예: Agent가 문서화하지 않은 이벤트 이름)는 warning입니다. 구성된 hook이 없으면 `info`로 표시합니다.

```text
! Hooks        bash-log → claude: not synced (add)
```

### Plugins

plugin sync를 미리 봅니다. 로컬 설치가 없거나 공유 ref가 바뀌면 소스 가져오기가 필요할 수 있습니다. 차단, 건너뜀(로컬 가져오기 필요 포함), 미완료 설치나 정리는 경고입니다. 레거시 읽기는 로컬 이관 증거를 저장하지만 공유 YAML은 바꾸지 않습니다. 새 릴리스 확인에는 `skillshare plugin check`를 사용하세요. 패키지가 없으면 `info`입니다.

plugin 소스를 가져올 수 없으면 doctor는 해당 plugin의 오류와 나머지 검사 결과를 함께 표시합니다.

### 기타

- `SKILL.md` 파일이 없는 skill
- Skill 수준 `targets:` 필드 검증 (알 수 없는 target 이름에 대해 경고)
- 마지막 backup 타임스탬프 (global mode)
- Trash 상태 (항목 수, 총 용량, 가장 오래된 항목의 경과 시간)
- Skill 목록 한도(global mode): state 디렉터리의 `listing/pending.json` 저널이나 `listing/state.json` 기록을 읽을 수 없으면 오류이며, 복구할 때까지 모든 global `sync`가 Agent의 [목록 키](./sync.md#skill-listing-limits)를 쓰지 못합니다. 그렇지 않으면 skillshare가 키를 썼을 때 그 개수를 표시합니다
- target 내 깨진 symlink. 대상을 사용할 수 없는 source 링크(마운트되지 않은 드라이브) 뒤의 target 링크는 prune 제안 없이 `N links behind an unavailable source link, kept until it is back`이라는 warning으로 따로 보고됩니다. `sync`는 이를 의도적으로 유지하며, `doctor --json`에서 `broken_symlinks` 검사는 `error` 대신 `warning`입니다. [빈 source 폴더](../targets/configuration.md#empty-source-folders)를 가리키는 링크도 `sync`가 유지하므로 warning입니다.

:::note Project Mode
project에 `.skillshare/config.yaml`이 있으면 `skillshare doctor`는 자동으로 project mode로 실행됩니다.

Project mode에서는:
- Config/source 검사가 `.skillshare/config.yaml`과 `.skillshare/skills`를 사용
- Trash 상태가 `.skillshare/trash`를 사용
- Backup은 `not used in project mode`로 표시
:::

## 자주 발생하는 문제

### "Needs sync"

Target 모드는 변경되었지만 아직 적용되지 않음:

```bash
skillshare sync
```

### "Not synced"

Target에 있어야 할 skill이 아직 배치되지 않음 (예: 새 skill 설치 후):

```bash
skillshare sync
```

### "Has uncommitted changes"

Tracked repo에 local 변경 사항이 있음:

```bash
cd ~/.config/skillshare/skills/_team-repo
git status
# 변경 사항을 커밋하거나 버림
```

### "Broken symlink"

Source에서 skill이 제거되었지만 symlink는 남아있음:

```bash
skillshare sync  # 고아 symlink를 정리함
```

해당 줄이 대신 `behind an unavailable source link, kept until it is back`이라고 표시되면, 그 skill은 대상이 사라진 [따라간 source 링크](../targets/configuration.md#follow_source_links) 뒤에 있는 것입니다. prune할 것은 없습니다. 드라이브를 마운트하거나 checkout을 복구한 뒤 `skillshare sync`를 실행하세요.

따라가는 source 링크를 사용할 수 없는 동안 `sync`는 아무것도 prune하지 않습니다. 그래서 원래 prune될 깨진 링크는 `broken symlink kept while a source link is unavailable`로 error 대신 warning으로 보고됩니다. 링크가 돌아오면 `sync`가 제거합니다.

해당 줄이 대신 `kept N skills from <folder>, which is empty`라고 표시되면, 그 skills의 source 폴더 안에 아무것도 없는 것입니다. 드라이브를 연결하고 `skillshare sync`를 실행하세요. skill을 의도적으로 삭제했다면 빈 폴더도 삭제하거나 `skillshare sync --force`를 실행하세요. agent나 extras 파일이라면 대신 `skillshare sync agents --force` 또는 `skillshare sync extras --force`를 실행하세요. `which cannot be read`라고 표시되면 폴더의 권한과 드라이브를 확인한 뒤 `skillshare sync`를 실행하세요. `--force`를 사용해도 이 링크는 유지됩니다.

해당 줄이 `broken link skillshare did not create, kept`라고 표시되면, 그 링크는 source 밖을 가리키고 manifest에 기록되어 있지 않으므로 다른 도구나 사용자가 만든 것입니다. `sync`는 이 링크를 그대로 두며, `doctor --json`의 `broken_symlinks` 검사는 `error`가 아니라 `warning`이 됩니다. 필요 없는 링크라면 직접 삭제하세요. manifest에 기록된 이름의 깨진 링크는 source의 어떤 skill도 그 이름을 쓰지 않게 되면 `sync`가 제거하므로 broken symlink로 보고됩니다.

### "Skills without SKILL.md"

필수 파일이 없는 skill 폴더:

```bash
# 각 skill에 SKILL.md를 추가하거나, 폴더를 제거
skillshare new my-skill  # 올바른 구조 생성
```

### "Link not supported"

`doctor`는 시스템 임시 디렉터리(Windows에서는 `%TEMP%`, 그 외에는 `$TMPDIR` 또는 `/tmp`)에 테스트 폴더 링크를 만듭니다. Windows에서 이 링크는 NTFS junction이며 관리자 권한도 Developer Mode도 필요하지 않으므로, Developer Mode를 켜도 이 오류는 해결되지 않습니다. 메시지의 `junction error:` 줄에 Windows가 거부한 이유가 표시됩니다. 임시 디렉터리가 다음 조건을 만족하는지 확인하세요:

1. FAT32, exFAT, 네트워크 공유가 아닌 로컬 NTFS 드라이브에 있을 것 (junction은 NTFS에서만 동작합니다)
2. 현재 계정에 쓰기 권한이 있고, 백신이나 보안 소프트웨어가 막고 있지 않을 것

이 검사는 파일 링크를 테스트하지 않습니다. Developer Mode가 없으면 단일 파일을 링크하는 agents와 extras는 대신 복사됩니다. 자세한 내용은 [Windows 문제 해결](../../troubleshooting/windows.md#file-links-need-windows-developer-mode-copying-instead)을 참고하세요.

## 문제가 있는 경우의 출력 예시

```
Environment
✓ Config       ~/.config/skillshare/config.yaml
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Links        supported
! Git          3 uncommitted changes
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified
! Skills without SKILL.md: test-dir, temp

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
! codex     skills  linked · merge · needs sync
✓ cursor    skills  merged · merge · 6 shared
! claude    1 skill not synced · 2/3 linked
✗ cursor: 2 broken symlinks: old-skill, removed-skill

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        2 items, 45.2 KB · oldest 3 days

Version
✓ CLI          1.2.0
✓ Skill        0.16.0
  Update       v1.2.0 → v1.3.0 available

✗ 1 error, 5 warnings · 0.6s

Next
  skillshare sync          bring the targets up to date
  brew upgrade skillshare  update to v1.3.0
```

`nix profile`로 설치했다면 Next 줄에 `nix profile upgrade skillshare`가 표시됩니다. NixOS나 Home Manager가 skillshare를 제공하는 경우에는 Update 줄에 Nix 설정을 업데이트하고 다시 빌드하라는 안내가 붙고, Next 줄은 표시되지 않습니다.

uv, pipx 또는 pip으로 설치했다면 Next 줄에 `uv tool upgrade skillshare-cli`처럼 해당 설치 도구의 명령이 표시됩니다.

## Exit Codes

| 조건 | Exit Code |
|-----------|-----------|
| 모든 검사 통과 (또는 warning만 있음) | `0` |
| `error` 상태인 검사가 있음 | `1` |

## JSON 출력

전역 모드에서는 `config.yaml`에서 인식할 수 없는 키에 대해 경고합니다. 예를 들어 `targets.claude.skills.excludes`를 `targets.claude.skills.exclude`로 수정하세요. 잘못 입력한 키는 무시되므로 제외하려던 스킬이 동기화 중에 복사되거나 연결될 수 있습니다. JSON 검사 이름은 `config_unknown_keys`입니다.

전역 모드에서 `sources` 설정이 이전 키보다 우선하면 `skillshare doctor`가 경고합니다. 중첩된 값을 수정하고 중복 키를 삭제하세요. `sources.skills` → `source`, `sources.agents` → `agents_source`, `sources.extras` → `extras_source`. (`--json` → `shadowed_source_settings`)

CI 파이프라인과 자동화를 위한 기계 판독 가능한 출력에는 `--json`을 사용하십시오:

```bash
skillshare doctor --json
```

```json
{
  "checks": [
    { "name": "source", "status": "pass", "message": "Source: ~/.config/skillshare/skills (12 skills)" },
    { "name": "skillignore", "status": "pass", "message": ".skillignore: 3 patterns, 2 skills ignored", "details": ["test-*", "vendor/", "!important", "---", "test-draft", "vendor/lib"] },
    { "name": "sync_drift", "status": "warning", "message": "claude: 1 skill(s) not synced (7/8 linked)", "details": ["new-skill"] },
    { "name": "shared_target_paths", "status": "warning", "message": "1 shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", "details": ["~/.agents/skills ← universal, warp"], "suggestions": ["Choose one authoritative target for ~/.agents/skills; preview removing duplicate targets with `skillshare target remove <name> --global --dry-run` (currently: universal, warp)."] },
    { "name": "broken_symlinks", "status": "error", "message": "cursor: 1 broken symlink(s)", "details": ["old-skill"] }
  ],
  "summary": { "total": 14, "pass": 12, "warnings": 1, "errors": 1, "info": 0 },
  "version": { "current": "0.17.4", "latest": "0.18.0", "update_available": true }
}
```

검사 상태: `pass`, `warning`, `error`, `info`. `info` 상태는 통과도 실패도 아닌 정보성 검사(예: `.skillignore`를 찾을 수 없는 경우)에 사용됩니다. Info 검사는 `total`에는 포함되지만 `pass`, `warnings`, `errors`에는 포함되지 않습니다.

일부 warning 검사(예: `shared_target_paths`, `cross_target_discovery`)에는 실행 가능한 해결 단계를 담은 선택적 `suggestions` 배열도 포함됩니다. 제안할 내용이 없으면 이 필드는 생략됩니다.

`cross_target_discovery`는 겹침을 선택적 `overlaps` 배열에도 나열합니다. 대상이 추가로 읽는 폴더마다 한 항목이며, `scanner`, 쓰는 쪽 `targets`, `path`, 거기서 불러오는 `skills`, 그것을 알 수 없을 때의 `unknown`, scanner의 Skills 동기화를 꺼도 skill이 빠지지 않을 때의 `turn_off_skills`, 환경 변수로 도구가 그 폴더를 건너뛸 때의 `skip_var`를 담습니다. `details`의 마지막 줄들은 같은 겹침을 하나씩 설명합니다.

### CI 예시

```bash
# doctor에서 오류가 발견되면 파이프라인 실패 처리
skillshare doctor --json | jq -e '.summary.errors == 0'

# 알림을 위해 warning 추출
skillshare doctor --json | jq '[.checks[] | select(.status == "warning")]'
```

:::tip Web Dashboard
web dashboard(`skillshare ui`)의 **Settings** 아래 **Health** 탭은 `doctor --json`과 같은 검사를 영역별로 나열하고 필터 토글을 제공합니다. 끊어진 링크마다 bundled reference가 하나씩 보고되는 것처럼 여러 번 보고된 검사는 한 항목으로 표시되며, 선택하면 모든 결과를 파일별로 묶어 보여 줍니다. 페이지는 결과가 아니라 검사를 세므로 합계가 `doctor` 요약보다 적을 수 있습니다.
:::

## 참고

- [status](/docs/reference/commands/status) — 빠른 상태 확인
- [sync](/docs/reference/commands/sync) — sync 문제 해결
- [upgrade](/docs/reference/commands/upgrade) — CLI 및 skill 업데이트
