---
sidebar_position: 2
---

# sync

Source에서 모든 Target으로 skill을 push합니다.

MCP + hooks 연결 설정은 `skillshare sync mcp`를 사용하고, skill, agent, extras, MCP + hooks를
모두 포함하려면 `skillshare sync --all`을 사용하세요. MCP synchronization은
skill symlink 대신 entry ownership과 conflict check를 사용합니다. [mcp](/docs/reference/commands/mcp)를
참고하세요.

:::info sync가 별도 command인 이유는 무엇인가요?
`install`, `uninstall` 같은 작업은 source만 수정하며 — sync가 target으로 전파합니다. 덕분에 변경 사항을 모아서 처리하고, `--dry-run`으로 미리 보고, target이 업데이트되는 시점을 제어할 수 있습니다. [Why Sync is a Separate Step](/docs/understand/source-and-targets#why-sync-is-a-separate-step)를 참고하세요.
:::

## 에이전트별 스킬 변형

Tracked repository의 `skills/<known-agent>/<skill-path>/SKILL.md`는 같은 `skills/` 상위 폴더 아래 서로 다른 정식 에이전트 두 개 이상에 동일한 전체 스킬 경로가 있을 때만 에이전트별 변형으로 인식합니다. 한 에이전트의 별칭들만으로는 해당하지 않습니다. 단독 `skills/agents/planner` 분류는 일반 스킬로 유지됩니다.

Merge/copy mode에서는 별칭과 계정 target을 포함해 일치하는 에이전트로 라우팅합니다. 같은 skills 폴더를 공유하는 호환 가능한 targets는 에이전트 ID의 합집합을 선택합니다. Codex와 `universal`이 `~/.agents/skills`를 공유하면 Codex 변형이 유지됩니다. 각 읽기 도구는 이 합집합을 보며, 호환되지 않는 설정에는 기존 중복·충돌 진단이 계속 표시됩니다. 명시적인 소스 로컬 target 재정의와 frontmatter 라우팅이 우선하며, 무시 규칙과 include/exclude 필터도 적용됩니다.

Source 및 repository 요약은 논리 스킬을 한 번만 세고 `2 skills, 4 variants`처럼 물리 변형을 따로 표시합니다. Target별 동기화 작업은 물리적 수를 유지합니다. 폴더 전체의 symlink mode는 모든 변형을 노출합니다. `status`와 `doctor`가 이 제한을 설명하고 자동 라우팅에는 merge 또는 copy를 권장합니다.

## 사용 시점

- skill을 설치, 제거, 편집한 후 — 변경 사항을 모든 target에 전파
- target의 sync mode를 변경한 후 — 새 mode를 적용
- 모든 target이 sync 상태를 유지하도록 주기적으로

## Command 개요

| 종류 | Command | 방향 |
|------|---------|-----------|
| **Local sync** | `sync` / `collect` | Source ↔ Targets |
| **Remote sync** | `push` / `pull` | Source ↔ Git Remote |

- `sync` = Source에서 Target으로 배포
- `collect` = Target에서 Source로 수집
- `push` = git remote로 push
- `pull` = git remote에서 pull하고 sync

## 개요

```mermaid
flowchart TD
    REMOTE["`Remote
(git)`"]
    SOURCE["`SOURCE
~/.config/skillshare/skills/`"]
    CLAUDE["Claude"]
    CURSOR["Cursor"]
    CODEX["Codex"]

    SOURCE -- push --> REMOTE
    REMOTE -- pull --> SOURCE
    SOURCE -- sync --> CLAUDE
    SOURCE -- sync --> CURSOR
    SOURCE -- sync --> CODEX
    CLAUDE -- collect --> SOURCE
    CURSOR -- collect --> SOURCE
    CODEX -- collect --> SOURCE
```

| Command | 방향 | 설명 |
|---------|-----------|-------------|
| `sync` | Source → Targets | 모든 target에 skill을 push |
| `collect <target>` | Target → Source | target에서 source로 skill을 수집 |
| `push` | Source → Remote | git에 commit하고 push |
| `pull` | Remote → Source → Targets | git에서 pull한 뒤 sync |

---

## Project Mode

현재 디렉터리에 `.skillshare/config.yaml`이 존재하면 sync는 project mode를 자동으로 감지합니다.

```bash
cd my-project/
skillshare sync          # 자동 감지된 project mode
skillshare sync -p       # 명시적 project mode
```

**Project sync**는 기본적으로 merge mode(skill별 symlink)를 사용하지만, 각 target은 `skillshare target <name> --mode copy -p`를 통해 copy 또는 symlink mode로 설정할 수 있습니다. Project의 skill target은 source로부터 재현할 수 있으므로 backup하지 않습니다. Agent target은 `.skillshare/backups/`에 backup합니다.

sync가 수동으로 이동한 선언된 skill을 인계받으면 해당 skill의 project 설정, ignore rule 및 기존 lock pin만 업데이트합니다. 오래된 설치 기록만 있고 이동이 없으면 `config.yaml`, `.gitignore`, `skills.lock.json`은 변경되지 않습니다. source의 다른 remote installs도 project의 `skills:` 목록에 추가되지 않습니다.

```
.skillshare/skills/                 .claude/skills/
├── my-skill/          ────────►    ├── my-skill/ → (symlink)
├── pdf/               ────────►    ├── pdf/      → (symlink)
└── ...                             └── local/    (preserved)
```

### 기본 경로가 이동한 후의 정리 {#project-path-cleanup}

Project config는 경로가 아니라 target 이름을 저장하므로, 각 target은 자신의 built-in 기본 경로를 따라갑니다. 어떤 도구가 그 기본값을 변경하면 — goose와 openhands가 `.agents/skills`를 채택했을 때처럼 — skillshare가 이전 디렉터리에 썼던 skill이 그대로 남고, 그 도구는 두 위치를 모두 읽어 모든 skill을 두 번씩 나열합니다.

Project sync는 이를 제거합니다. 명시적인 `path:`가 없는 각 target에 대해 해당 target의 runtime이 함께 scan하는 디렉터리를 살펴보고, 그중 구성된 어떤 target도 쓰지 않는 디렉터리에서 skillshare가 만든 항목을 제거합니다. 사용자가 직접 만든 폴더와 project 바깥을 가리키는 symlink는 절대 건드리지 않습니다. 다른 target이 읽는 폴더를 가진 target을 `.skillshare/config.yaml`에서 삭제할 때도 같은 정리가 실행됩니다. 예를 들어 `claude`를 제거하고 `goose`를 남기면, goose의 sync가 skillshare가 `.claude/skills`에 남긴 링크를 제거합니다. `target remove`는 그 링크를 복사본으로 바꾸므로 이 정리의 대상이 아니며, 대신 아직 그 복사본을 읽는 target을 경고로 알려 줍니다.

```
  Cleaned 1 leftover skill from .goose/skills: 'goose' also reads that folder; its skills are in .agents/skills
```

target에 명시적인 `path:`를 설정하면 해당 target은 이 정리에서 제외되며, `--dry-run`은 아무것도 변경하지 않고 제거될 항목만 미리 보여줍니다.

---

## Sync

Source에서 모든 target으로 skill을 push합니다.

```bash
skillshare sync              # 모든 target에 skill을 sync
skillshare sync agents       # agent만 sync
skillshare sync --all        # skill + agent + extras + MCP + hooks를 sync
skillshare sync --dry-run    # 변경 사항 미리보기
skillshare sync -n           # 축약형
skillshare sync --force      # 관리 중인 모든 skill을 덮어쓰기
skillshare sync -f           # 축약형
```

| Flag | 축약형 | 설명 |
|------|-------|-------------|
| `--all` | | skill 이후 agent, extras, MCP + hooks도 함께 sync(plugin은 `--plugins`를 붙일 때만) |
| `--dry-run` | `-n` | 실제로 쓰지 않고 변경 사항 미리보기 |
| `--force` | `-f` | checksum과 무관하게 관리 중인 모든 항목을 덮어쓰기(copy mode) 또는 기존 디렉터리를 symlink로 교체(merge mode). [빈 source 폴더](../targets/configuration.md#empty-source-folders)가 target에 남긴 항목도 제거. agent와 extras에는 `sync agents --force`, `sync extras --force` 또는 `--all`이 필요 |
| `--json` | | JSON으로 출력 |
| `--quiet` | `-q` | 토큰 요약, 예산 경고 및 동기화가 필요한 agent 안내 숨기기 |

### JSON 출력

전역 모드에서는 `config.yaml`에서 인식할 수 없는 키에 대해 경고합니다. 예를 들어 `targets.claude.skills.excludes`를 `targets.claude.skills.exclude`로 수정하세요. 잘못 입력한 키는 무시되므로 제외하려던 스킬이 동기화 중에 복사되거나 연결될 수 있습니다. `--dry-run`에서도 최상위 `warnings` 배열에 해당 키가 표시됩니다.

등록된 프로젝트 폴더를 찾을 수 없으면 전역 모드의 `sync`와 `sync --all`은 `--dry-run` 실행 시에도 건너뛴 프로젝트 수를 최상위 `warnings` 배열에 표시합니다.

```bash
skillshare sync --json
```

```json
{
  "targets": 3,
  "linked": 12,
  "local": 2,
  "updated": 0,
  "pruned": 1,
  "ignored_count": 2,
  "ignored_skills": ["_team/vendor/lib", "test-draft"],
  "dry_run": false,
  "duration": "0.234s",
  "warnings": ["source link _dev-skills not followed: target is missing; kept existing target entries, nothing pruned this run"],
  "details": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 8,
      "local": 2,
      "updated": 0,
      "pruned": 1
    },
    {
      "name": "cursor",
      "mode": "merge",
      "linked": 4,
      "local": 0,
      "updated": 0,
      "pruned": 0
    }
  ],
  "context_cost": {
    "groups": [
      {
        "targets": ["claude", "cursor"],
        "always_loaded_tokens": 12400,
        "on_demand_tokens": 58200
      }
    ]
  }
}
```

`ignored_count`와 `ignored_skills` 필드는 `.skillignore`(및 존재하는 경우 `.skillignore.local`)에 의해 제외된 skill을 보여줍니다. 이 항목들은 discovery 시점에 필터링되어 symlink mode target에만 도달하며, 해당 target의 `context_cost`에는 계속 포함됩니다. `.skillignore.local`이 적용 중일 때는 text 출력에 `.local` source 힌트가 포함됩니다. 패턴 문법은 [.skillignore](/docs/reference/appendix/file-structure#skillignore-optional)를 참고하세요.

`warnings`는 첫 번째 수준의 source 링크를 따라가지 않은 경우([`follow_source_links`](../targets/configuration.md#follow_source_links) 참고)와 `standard` 또는 `prefixed` target이 sync하는 두 skill의 이름이 같은 경우에 나타납니다. 이름이 같은 skill은 전체 경로 이름으로 sync되며, 경고에 모두 표시됩니다. 링크의 대상을 사용할 수 없어 target 항목을 유지한 실행은 거기에 그 사실을 표시하며, 이 경우 `pruned`는 의도적으로 `0`입니다. sync 전에 backup하지 못한 target도 `backup failed for <target>`로, 오래된 backup을 정리하지 못한 경우도 `backup cleanup failed`로 여기에 표시됩니다. 일반 sync는 계속 진행되지만, `--force`를 사용하면 backup하지 못한 target은 변경되지 않고 실패로 보고됩니다. `sync agents --json`도 이를 최상위 `warnings`에 표시합니다.

skills source 폴더가 없는 경우처럼 어떤 target에도 skills를 sync하기 전에 멈춘 실행은 최상위 `error`에 이유를 표시합니다. 프로젝트에서는 그 폴더가 없어도 `sync --all --json`이 agents를 sync하고 `agents`에 표시합니다.

각 `details` 항목에는 해당 target의 `warnings`가 있을 수 있습니다. 텍스트 출력이 그 target 아래에 표시하는 줄로, 어떤 skill과도 일치하지 않는 include 필터, include 필터가 선택한 skill을 모두 제외하는 exclude 필터, prune하지 못한 항목, 안의 링크를 따라갈 수 없어 copy mode가 제외한 skill, 그런 skill이 제외되어 남겨 둔 이전 복사본, [source 폴더가 비어 있거나 읽을 수 없어](../targets/configuration.md#empty-source-folders) 유지된 skill 등입니다.

`sync agents --json`은 에이전트 target마다 한 행을 출력합니다. 형태는 `details` 항목과 같으며, 그 target이 실패하면 `error`가 채워집니다. agents source를 읽을 수 없는 경우처럼 어떤 target도 sync하기 전에 멈춘 실행은 최상위 `error`를 채웁니다. `sync --all --json`은 같은 행을 `agents`로 추가합니다.

```json
{
  "agents": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 0,
      "local": 0,
      "updated": 0,
      "pruned": 0,
      "warnings": ["claude: agents include filter \"tutr\" matches no agent in the source, so it adds nothing to this target"]
    }
  ],
  "duration": "1ms"
}
```

### 동작 방식

```mermaid
flowchart TD
    TITLE["skillshare sync"]
    S1["1. Backup targets (in a project, agents only)"]
    S2["2. For each target"]
    MERGE["merge mode"]
    SYMLINK["symlink mode"]
    S3["3. Report results"]
    TITLE --> S1 --> S2
    COPY["copy mode"]
    S2 --> MERGE --> S3
    S2 --> COPY --> S3
    S2 --> SYMLINK --> S3
```

[`git_exclude`](./project.md#git-exclude)가 켜진 [project](./project.md)는 sync가 그 폴더에 배치한 항목도 해당 checkout의 `.git/info/exclude`에 나열됩니다. dry run은 이 파일을 건드리지 않습니다.

### target이 실패하는 경우 {#when-a-target-fails}

sync는 모든 target을 실행하며, target 하나가 실패해도 나머지 target은 멈추지 않습니다. target은 sync 중 오류가 발생하거나, 해당 target 자체의 설정이 잘못된 경우(예: skills path가 폴더가 아닌 파일이거나 `mode`를 알 수 없는 경우) 실패합니다. 설정이 잘못된 target은 해당 실행에서 skills와 agents 모두 건너뜁니다. 실패한 target은 각각 보고되며(텍스트 출력에서는 `✗ <target>  invalid config: …`, `--json`에서는 해당 `details` 항목의 `error`), 나머지 target의 sync가 끝난 뒤 명령은 0이 아닌 코드로 종료됩니다.

config 전체에 관한 문제는 여전히 어떤 target도 실행하기 전에 sync를 중단합니다: source 폴더가 없거나 잘못됨, 전역 `mode` 또는 `target_naming`이 잘못됨, `git_root`가 잘못됨, extras가 잘못됨.

### 출력 예시

```text
$ skillshare sync
✓ Backup       claude, claude-work, cursor, gemini, opencode, universal → ~/.local/share/skillshare/backups/2026-09-28_12-52-50
✓ claude       43 linked · 1 pruned
✓ claude-work  43 linked · 1 pruned
✓ cursor       43 linked · 1 local · 1 pruned
✓ gemini       43 linked · 1 pruned
✓ opencode     43 linked · 1 pruned
✓ universal    43 linked · 1 pruned

✓ Synced 43 skills to 6 targets · 0.0s
  Context  ~1.2K tokens always loaded · ~18.5K on demand
```

직접 만든 폴더가 skill의 sync 대상 이름을 이미 차지하고 있으면, sync는 그 폴더를 그대로 두고 skill을 설치하지 않습니다. 다른 도구가 둔 링크(source 밖을 가리키고 manifest에 기록되지 않은 것)도 똑같이 처리됩니다. 이런 폴더가 있는 target마다 처음 몇 개의 이름을 알려 주는 한 줄(`kept local: a, b (sync --force replaces them)`)이 출력되며, `up to date`가 아닌 `local`로 집계됩니다. `skillshare diff`는 이들을 `Local override`로 보여 줍니다.

---

## Collect

Target에서 skill을 source로 다시 수집합니다.

```bash
skillshare collect claude           # Claude로부터 수집
skillshare collect claude --dry-run # 미리보기
skillshare collect --all            # 모든 target에서 수집
```

**사용 시점**: target(예: `~/.claude/skills/`)에서 직접 skill을 만들거나 편집했고, 이를 source로 가져오고 싶을 때.

```mermaid
flowchart TD
    TITLE["skillshare collect claude"]
    S1["1. Find local skills in target"]
    S2["2. Copy to source"]
    S3["3. Replace with symlink"]
    TITLE --> S1 --> S2 --> S3
```

**수집 후:**
```bash
skillshare collect claude
skillshare sync  # ← 다른 target으로 배포
```

---

## Pull

git remote에서 pull하고 모든 target으로 sync합니다.

```bash
skillshare pull              # git remote에서 pull
skillshare pull --dry-run    # 미리보기
```

**사용 시점**: 다른 머신에서 변경 사항을 push했고 이를 여기서 sync하고 싶을 때.

```mermaid
flowchart TD
    TITLE["skillshare pull"]
    S1["1. git pull"]
    S2["2. skillshare sync"]
    TITLE --> S1 --> S2
```

---

## Push

Source를 commit하고 git remote로 push합니다.

```bash
skillshare push                  # 자동 생성된 message
skillshare push -m "Add pdf"     # 사용자 지정 message
```

```mermaid
flowchart TD
    TITLE["skillshare push -m 'Add pdf skill'"]
    S1["`cd source
git add → commit → push`"]
    TITLE --> S1
```

**Conflict 처리:**
- remote가 앞서 있으면 `push`는 실패합니다 → 먼저 `pull`을 실행하세요

---

## Dotfiles Manager 호환성 {#dotfiles-manager-compatibility}

source나 target 디렉터리를 symlink로 연결하는 dotfiles manager(GNU Stow, chezmoi, yadm, bare-git)를 사용한다면, skillshare는 이를 투명하게 처리합니다.

```
# Dotfiles manager가 생성:
~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/     # symlink된 source
~/.claude/skills/            → ~/dotfiles/claude-skills/  # symlink된 target
```

- **Symlink된 source** — 모든 command(`sync`, `update`, `uninstall`, `list`, `diff`, `install`)는 순회하기 전에 symlink를 resolve하므로 skill이 올바르게 발견됩니다. 연쇄된 symlink(link → link → real dir)도 작동합니다.
- **Symlink된 target** — `sync`는 target symlink가 skillshare에 의해 생성되지 **않았음**을 감지하고 이를 보존합니다. skill은 resolve된 디렉터리로 sync됩니다.
- **Status/diff/collect** — `status`, `diff`, `collect`는 conflict를 보고하는 대신 외부 target symlink를 따라갑니다.
- **Backup/restore** — `backup`와 `restore`는 외부 target symlink가 가리키는 디렉터리를 사용하고 링크는 그대로 유지합니다. `target remove`는 링크를 유지하고 그 링크가 가리키는 디렉터리를 정리합니다.

:::info sync의 판단 방식
target 디렉터리가 symlink인 경우, sync는 그것이 skillshare source 디렉터리를 가리키는지 확인합니다. skillshare 자체의 symlink mode로 생성된 symlink만 mode 변환 중에 제거됩니다 — dotfiles manager로부터의 외부 symlink는 항상 보존됩니다.
:::

---

## Sync Mode

| Mode | 동작 | 사용 사례 |
|------|----------|----------|
| `merge` | 각 skill이 개별적으로 symlink됨 | **기본값.** local skill을 보존합니다. |
| `copy` | 각 skill이 실제 파일로 복사됨 | 호환성 우선 환경, project repo에 skill을 vendoring하는 경우, 또는 symlink 동작이 불안정한 환경. |
| `symlink` | 전체 디렉터리가 하나의 symlink | 모든 곳에서 정확히 동일한 사본. |

Target별 override는 여전히 주요 조정 수단입니다.

```bash
skillshare target <name> --mode copy
skillshare sync
```

호환성 힌트는 `sync`가 아니라 [`doctor`](./doctor.md)가 출력합니다. 예시 target은 다음 우선순위로 선택됩니다.
`cursor` → `antigravity` → `copilot` → `opencode`.
이 target들이 하나도 존재하지 않거나(또는 이미 `copy`로 동작 중이면) 호환성 힌트는 표시되지 않습니다.

중립적인 결정 매트릭스는 [Sync Modes](/docs/understand/sync-modes)를 참고하세요.

### Target별 include/exclude filter {#per-target-includeexclude-filters}

merge 및 copy mode에서는 각 target이 config에서 `include` / `exclude` 패턴을 정의할 수 있습니다.

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

- 매칭은 flat target 이름(예: `team__frontend__ui`)을 기준으로 합니다
- 어떤 skill에도 일치하지 않는 `include` 패턴은 보고됩니다. 그런 target은 아무것도 동기화하지 못하고 이전 패턴이 링크한 항목을 제거하기 때문입니다. `target_naming: standard`나 `prefixed`로 target 폴더 이름이 SKILL.md 이름을 따라도 filter는 flat 이름을 기준으로 합니다
- `include`가 고른 skill을 모두 제거하는 `exclude`(예: `include: [tdd]`와 `exclude: ["t*"]`)도 보고됩니다. 그런 target은 skill을 하나도 받지 못하기 때문입니다. Agent filter에는 두 경고가 모두 적용됩니다
- `include`와 `*`로만 이루어진 `exclude` 패턴(예: `exclude: ["*"]`)을 함께 쓰면 아무것도 sync되지 않으므로 잘못된 설정입니다. `sync`는 그 target을 건너뛰고 오류를 보고하며, `status`와 `doctor`도 이를 표시합니다. `target`과 `project` 명령, target list TUI, 대시보드는 이 설정을 저장하지 않습니다. `include` 없는 `exclude: ["*"]`는 계속 사용할 수 있습니다
- `include`가 먼저 적용되고, 그다음 `exclude`가 적용됩니다
- `diff`, `status`, `doctor`, 그리고 UI drift는 모두 필터링된 expected set을 사용합니다
- symlink mode에서는 filter가 무시됩니다
- copy mode에서 filter는 merge mode와 동일하게 동작합니다
- `sync`는 이제 제외된 기존 source-linked 또는 managed entry를 제거합니다
- 하나의 폴더를 공유하는 target들은 같은 filter, mode, target naming을 사용해야 합니다 (둘 다 `symlink` 모드이면 필터와 이름 규칙은 영향을 주지 않습니다). 그렇지 않으면 매번 sync가 서로의 결과를 되돌리며, `sync`가 경고를 표시합니다([`sync` keeps showing the same changes](/docs/troubleshooting/common-errors#sync-keeps-showing-the-same-changes) 참고)

자세한 내용은 [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters)을 참고하세요.

:::tip
이는 세 가지 필터링 계층 중 하나일 뿐입니다. `.skillignore`, SKILL.md의 `targets`, target filter를 모두 다루는 전체 가이드는 [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills)를 참고하세요.
:::

### Filter 동작 예시 {#filter-behavior-examples}

source에 다음이 있다고 가정합니다.
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`
- `team__frontend__ui`

#### `include`만 있는 경우

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, core-*]
```

`sync` 후, codex는 다음을 받습니다.
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`

target이 엄선된 subset만 받아야 할 때 사용합니다.

#### `exclude`만 있는 경우

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: ["codex-*", "*-experimental"]
```

`sync` 후, claude는 다음을 받습니다.
- `core-auth`
- `core-docs`
- `team__frontend__ui`

target이 특정 그룹을 제외한 "거의 전부"를 받아야 할 때 사용합니다.

#### `include` + `exclude`

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, codex-*]
    exclude: ["*-experimental"]
```

`sync` 후, cursor는 다음을 받습니다.
- `core-auth`
- `core-docs`
- `codex-agent`

`codex-experimental`은 먼저 include되었다가 `exclude`에 의해 제거됩니다.

#### filter 변경 시 제거되는 것

filter가 업데이트되고 `sync`가 실행되면:
- 이제 필터링되어 제외된 source-linked entry(symlink/junction)는 pruning됩니다
- target에 이미 존재하는 local non-symlink 폴더는 보존됩니다

### Merge Mode(기본값)

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Copy Mode

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

merge와 copy mode 모두 관리 중인 skill을 추적하기 위해 `.skillshare-manifest.json`을 씁니다. copy mode에서는 checksum이 incremental sync를 가능하게 합니다(변경되지 않은 skill은 건너뜀). `--force`는 모두 덮어씁니다.

원본에서 스킬이 사라져도 copy 및 merge 모드에서는 `--force`를 지정하지 않는 한 수정되었거나 확인할 수 없는 스킬 복사본을 유지합니다.

### Symlink Mode

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

### Mode 변경

```bash
skillshare target claude --mode merge
skillshare target claude --mode copy
skillshare target claude --mode symlink
skillshare sync  # 변경 사항 적용
```

### 안전 경고

> **symlink mode에서는 target을 통해 삭제하면 source도 삭제됩니다!**
> ```bash
> rm -rf ~/.claude/skills/my-skill  # ❌ SOURCE에서 삭제됨
> skillshare target remove claude   # ✅ 안전하게 연결 해제하는 방법
> ```

---

## Backup

`sync`와 `target remove` 전에 backup이 **자동으로** 생성됩니다.

위치: `~/.local/share/skillshare/backups/<timestamp>/`

스냅샷은 **local** target 콘텐츠만 캡처합니다. merge-mode symlink는 건너뛰는데 — source를 가리키고 있고 `sync`가 이를 다시 생성하기 때문입니다 — 그래서 skill이 아무리 커도 스냅샷은 작게 유지됩니다. 각 sync 후 retention이 자동으로 적용됩니다. [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up)과 [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space)를 참고하세요.

백업에 실패하면 일반 `sync`는 로컬 파일을 그대로 두므로 경고만 하고 계속합니다. `sync --force`는 로컬 파일을 교체하므로, 백업하지 못한 target은 아무것도 바꾸지 않고 실패로 보고하며 나머지 target은 동기화합니다.

### 수동 Backup

```bash
skillshare backup              # 모든 target을 backup
skillshare backup claude       # 특정 target을 backup
skillshare backup --list       # 모든 backup을 나열
skillshare backup --cleanup    # 오래된 스냅샷과 방치된 미완성 디렉터리 제거
skillshare backup --dry-run    # 미리보기
```

### 출력 예시

```
$ skillshare backup --list

Backups
─────────────────────────────────────────
  2026-01-20_15-30-00/
    claude/    5 skills, 2.1 MB
    cursor/    5 skills, 2.1 MB
  2026-01-19_10-00-00/
    claude/    4 skills, 1.8 MB
```

---

## Restore

Backup으로부터 target을 복원합니다.

```bash
skillshare restore claude --force                             # 최신 backup
skillshare restore claude --from 2026-01-19_10-00-00 --force  # 특정 backup
skillshare restore claude --dry-run                           # 미리보기
```

`--force`는 폴더 전체를 교체하므로 백업 이후에 추가한 파일은 삭제됩니다. 먼저 `--dry-run`으로 실행해 확인하세요.

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

---

## Agent Sync {#agent-sync}

Agent는 skill과 별도로 sync됩니다. agent만 sync하려면 `sync agents`를 사용하고, skill·agent·extras·MCP + hooks를 모두 포함하려면 `sync --all`을 사용하세요.

```bash
skillshare sync              # skill만 sync(기본값)
skillshare sync agents       # agent만 sync
skillshare sync --all        # skill + agent + extras + MCP + hooks를 sync
```

`skillshare sync`가 성공한 후 추가하거나 업데이트할 agent가 있으면 `skillshare sync agents` 실행을 안내합니다. 여러 대상에 같은 agent가 없어도 한 번만 집계합니다. `--quiet`, `--json`, `--dry-run` 또는 명시적으로 `sync skills`를 사용하면 안내가 표시되지 않습니다.

agent sync는 세 가지 mode(merge, copy, symlink) 모두를 지원하며, target에 설정된 mode와 일치합니다. Developer Mode가 없는 Windows에서는 merge mode가 agent 파일을 링크하는 대신 복사하고 `! <target>: agents file links need Windows Developer Mode; copying instead`를 출력합니다. [Windows 문제 해결](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)을 참고하세요. `agents` path 정의가 있는 target만 agent sync를 받습니다. 전체 목록은 [Agents — Supported Targets](/docs/understand/agents#supported-targets)를 참고하세요.

Orphan cleanup, `.agentignore` 필터링, target별 include/exclude filter는 모두 skill과 동일하게 동작합니다.

사용자의 파일이나 다른 위치의 파일을 가리키는 유효한 링크가 이미 agent와 같은 이름을 쓰고 있으면, sync는 merge와 copy mode에서 그것을 유지하고 `! <target>: kept local agents: reviewer.md (sync agents --force replaces them)`를 출력합니다. `diff agents`에는 `Local override`로 표시됩니다. 같은 이름의 폴더에 내용이 있으면 `--force`를 써도 유지되므로 먼저 옮기세요. [extension](/docs/understand/agents#extensions)이 설정된 target에서는 출력과 이름이 같은 항목을 덮어씁니다.

---

## Sync Plugins

`sync plugins [name]`은 [`plugin sync`](./plugin.md)의 alias입니다. Plugin은
`sync --all`에서 **제외**되며(`--plugins`를 추가하면 포함) skill sync mode 대신 native installation
작업을 사용합니다.

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

`plugin enable`과 `plugin disable`은 target 선택만 저장합니다. 다음 plugin
sync는 선택된 binding을 설치하고 선택 해제된 binding을 제거하되 그 정의는
유지합니다. 관리되지 않는 plugin은 영향을 받지 않습니다. Plugin sync는
`--target`, `--dry-run`, `--json`, `--no-tui`, `--revision`, mode flag를
받습니다. `--force`와 `--quiet`는 적용되지 않으며, `sync plugins` 자체는 `--all`을
받지 않습니다(`sync --all --plugins`를 사용하세요). native client 요구 사항, project scope, 부분 실패 복구에
대해서는 [plugin](./plugin.md)을 참고하세요.

`plugin sync`는 이 컴퓨터에 CLI가 설치되어 있지 않은 Agent를 건너뛰고 Agent마다 `skipped: <agent> (not installed here)` 한 줄을 출력하며, `--json`에서는 `skippedTargets`에 나열합니다. `--target`으로 지정하면 계속 실패합니다. 설치되어 있지만 실패하는 CLI는 계속 sync를 차단합니다.

Plugin을 `--all`에 포함하려면 `--plugins`를 추가합니다(`skillshare sync --all --plugins`). Skills, agents, extras, MCP, hooks는 파일만 쓰지만 plugin sync는 각 Agent의 native installer를 실행하므로 네트워크를 사용하고, source 스냅샷 준비로 더 오래 걸리며, 실패할 수 있는 경로도 많습니다. 그래서 opt-in입니다. plugin sync는 다른 모든 단계 뒤에 마지막으로 실행되며 `--target` 없는 `sync plugins`와 같게 동작하고 plugin TUI를 열지 않습니다. `--force`와 `--quiet`는 이 단계에 적용되지 않습니다. plugin이 실패하면 명령은 0이 아닌 코드로 종료하고, extras를 포함해 앞 단계 중 하나라도 실패하면 plugin 단계는 실행되지 않으며, `--json`에서는 결과가 `plugins`에 추가됩니다. `--all` 없이 `--plugins`만 쓰면 오류입니다.

## Sync Extras {#sync-extras}

non-skill 리소스(rule, command, prompt 등)를 임의의 디렉터리로 sync합니다. Extras는 skill과 별도로 구성되며 자체 source 디렉터리를 가집니다.

```bash
skillshare sync extras            # 구성된 모든 extras를 sync
skillshare sync extras --dry-run  # 변경 사항 미리보기
skillshare sync extras --force    # 충돌하는 파일을 덮어쓰기
skillshare sync --all             # skill + agent + extras + MCP + hooks를 sync
```

| Flag | 축약형 | 설명 |
|------|-------|-------------|
| `--dry-run` | `-n` | 실제로 쓰지 않고 변경 사항 미리보기 |
| `--force` | `-f` | target에서 충돌하는 파일을 덮어쓰기. 교체된 파일은 [파일 이력](/docs/reference/commands/backup#file-history)에 보관됩니다 |

extras sync에 오류가 있으면 `--json`은 0이 아닌 종료 코드를 반환합니다. `sync --all`도 `--json` 여부와 관계없이 extras target이 실패하면 0이 아닌 코드로 종료합니다. source 디렉터리가 없는 extra는 생성되지 않고 힌트와 함께 건너뜁니다. single-file extra에서는 `--dry-run`이 교체 전에 백업할 편집 내용도 알려 줍니다.

:::info 두 mode 모두 지원
`sync extras`는 global mode와 project mode 양쪽에서 작동합니다. skill·agent·extras·MCP + hooks를 함께 sync하려면 `sync --all`을, extras만 sync하려면 `sync extras`를 사용하세요. project mode에서 extras source는 `.skillshare/extras/<name>/`입니다. global mode에서는 [`projects:`](/docs/reference/targets/configuration#projects) 항목 안에 선언된 extras도 `<project>@<extra>`라는 이름으로 sync됩니다.
:::

### 설정

config(`~/.config/skillshare/config.yaml`은 global용, `.skillshare/config.yaml`은 project용)에 `extras` 섹션을 추가합니다.

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: commands
    targets:
      - path: ~/.claude/commands
```

각 extra는 다음을 가집니다.
- **`name`** — config 디렉터리의 `extras/` 아래 디렉터리 이름
- **`targets`** — 선택적 `mode`를 포함한 target 경로 목록

Source 파일은 `extras/` 하위 디렉터리에 있습니다.

```
~/.config/skillshare/
├── config.yaml
├── skills/              ← skill source
└── extras/              ← extras source root
    ├── rules/           ← extras: rules
    │   ├── coding.md
    │   └── testing.md
    └── commands/        ← extras: commands
        └── deploy.md
```

### Sync mode

| Mode | 동작 |
|------|------|
| `merge` | target에서 source로 파일별 symlink **(기본값)** |
| `copy` | 파일별 복사 |
| `symlink` | 전체 source 디렉터리를 target 경로로 symlink |

merge mode에서는 깨진 symlink와 extra의 source를 가리키는 symlink만 pruning되며 — 사용자가 만든 local 파일과 다른 곳을 가리키는 유효한 링크는 보존됩니다. sync가 제거하기 전에 `--dry-run`은 이러한 링크의 개수를, `skillshare diff`와 대시보드의 Sync 페이지는 그 이름을 보여줍니다.

폴더 extra의 경우, merge mode와 copy mode에서는 동기화할 이름에 있는 사용자의 파일이나 다른 곳을 가리키는 링크도 보존됩니다. sync는 이를 건너뛴 것으로 집계하며, `--force`를 사용하면 대체합니다. 깨진 링크와 extra의 source를 가리키는 링크는 `--force` 없이 대체됩니다. source 파일 자체가 링크이고 사용자의 링크가 같은 파일을 가리키면, merge mode는 그 링크를 그대로 두고 copy mode는 복사본으로 대체합니다. 한 폴더를 쓰는 두 extra에 같은 이름의 파일이 있으면 이미 있는 쪽이 유지되고 다른 쪽은 건너뜁니다. 둘 다 동기화하려면 한쪽을 다른 폴더로 지정하세요.

Developer Mode가 없는 Windows에서는 merge mode(그리고 symlink mode의 [single-file extra](./extras.md#single-file-extras))가 대신 파일을 복사하고, target을 `(copy)`로 표시하며, 그 아래에 `file links need Windows Developer Mode; copying instead`를 출력합니다. 이 복사본은 링크처럼 업데이트되고 pruning되며, 파일 링크를 쓸 수 있게 되면 링크로 교체됩니다.

내용이 같은 로컬 파일은 `local preserved`로 표시되며, `sync extras`는 해당 파일에 `--force`를 권하지 않습니다. 관리되는 링크가 아닌 로컬 파일로 유지됩니다.

### 동작 방식

```mermaid
flowchart TD
    CMD["skillshare sync extras"]
    WALK["1. Discover files in source"]
    EACH["2. For each target"]
    SYNC["Sync files (symlink/copy)"]
    PRUNE["3. Prune orphans"]
    CMD --> WALK --> EACH --> SYNC --> PRUNE
```

1. source 디렉터리(`~/.config/skillshare/extras/<name>/`)를 순회합니다
2. 각 target에 대해 구성된 mode에 따라 symlink를 만들거나 복사합니다
3. source에 더 이상 존재하지 않는 target 내 orphan 파일을 제거합니다([source 폴더가 비어 있는](../targets/configuration.md#empty-source-folders) 경우 제외)

### 출력 예시

```
$ skillshare sync extras

Extras
✓ rules     ~/.claude/rules  2 files linked
✓ rules     ~/shared/rules  2 files copied
✓ commands  ~/.claude/commands  1 files linked

✓ Synced 2 extras to 3 folders · 0.0s
```

---

## 컨텍스트 비용 {#context-cost}

sync 후 skillshare는 token cost summary를 표시합니다.

```
✓ Synced 47 skills to 4 targets · 0.3s
  Context  ~12.4K tokens always loaded · ~58.2K on demand
```

- **Always-loaded**: frontmatter의 name + description(모든 요청마다 로드됨)
- **On-demand**: skill 본문(트리거될 때 로드됨)

token 수가 동일한 target은 한 줄로 그룹화됩니다.

### Budget 경고

config에서 경고 임계값을 설정할 수 있습니다.

```yaml
context_budget:
  warn_always_loaded_tokens: 10000   # 기본값; 0 = 비활성화
  warn_on_demand_tokens: 100000      # 기본값; 0 = 비활성화
  warn_mcp_tool_tokens: 30000        # 기본값; 0 = 비활성화
```

임계값이 초과되면 예산마다 경고가 하나 표시됩니다. 초과한 target을 나열하되 토큰 수가 같은 target은 한 줄로 묶고, 그 target들에서 가장 큰 skill 3개를 보여 줍니다.

```
! Always-loaded context is over budget (10,000 tokens) on 3 targets
   claude                              ~50,123 tokens
   cursor, windsurf                    ~12,400 tokens
   Largest: my-big-skill ~8,200, another-verbose-skill ~6,400, chatgpt-system-prompt ~5,100
   Not used in 30 days: 96 skills, ~6,104 tokens
   Run `skillshare analyze` for details.
```

`Not used in 30 days` 줄은 [`skillshare analyze`](/docs/reference/commands/analyze#skill-usage)가 각 skill이 얼마나 자주 로드되었는지 집계한 뒤에 Claude Code, Codex, Pi, OMP target과 이들이 읽는 `universal` 같은 target에 표시됩니다. `sync`는 그 집계를 재사용하고 세션 로그를 직접 읽지 않으므로, 이 줄은 마지막 `analyze` 실행 또는 Context 페이지 방문 시점만큼 최신이며, 그것이 7일보다 오래되었으면 표시되지 않습니다.

### Skill 목록 한도 {#skill-listing-limits}

Claude Code, Codex, Copilot, Qwen Code, Antigravity는 skill의 이름과 설명을 각자의 한도까지만 모델에 보여 주고, 나머지는 알리지 않고 숨깁니다. `sync`는 이러한 target 각각을 해당 Agent가 적용하는 한도와 Agent 자체의 단위로 비교합니다. 단위는 Claude Code, Copilot, Qwen Code는 문자 수이고 나머지는 추정 token 수입니다. 컨텍스트 윈도우에 대한 비율로 주어진 한도는 해당 Agent의 현재 모델이 가진 윈도우를 기준으로 비교합니다. Claude Code는 1M이며, 그 1%는 30,000자입니다. 200K 세션(이전 모델 또는 `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`)은 6,000자뿐이므로, `sync`의 경고 없이 Claude Code가 설명을 숨길 수 있습니다. Codex의 2%는 5,440 token으로 비교합니다. 현재 모델 중 가장 작은 272K 윈도우에 대한 비율입니다. Claude Code 자체 skill이 그 문자 수 중 약 7,000자를 쓰고 skillshare는 자신이 동기화하는 skill만 세므로, 한도보다 다소 적어도 Claude Code가 설명을 줄일 수 있습니다. copilot target의 한도는 같은 폴더를 읽는 VS Code가 적용하는 한도이며, 경고는 이 사실과 Copilot CLI에는 문서화된 한도가 없다는 점을 알려 줍니다. universal target은 Codex가 자신의 폴더로 읽는 `~/.agents/skills`에 쓰므로 Codex의 한도와 비교됩니다. codex target이 같은 폴더에 쓰면 한 번만 비교합니다. Antigravity는 한도를 MCP 도구, 서브에이전트, 워크플로와 공유하므로, 비교에는 마지막 [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens)가 그 target에 대해 센 MCP 도구 정의를 더하고, 아직 라이브 검사로 세지 않은 서버를 알려 줍니다. 서브에이전트와 워크플로는 세지 않습니다. Claude Code와 VS Code는 `disable-model-invocation: true`인 skill을 목록에 넣지 않으므로 그런 skill은 claude와 copilot target에서 세지 않습니다. Claude Code의 skill별 상한 1,536자는 `description`과 `when_to_use`를 합한 것이며 `skillListingMaxDescChars`로 바꿀 수 있습니다. skillshare는 `description`만 기본 상한으로 셉니다. Agent의 skill별 상한보다 긴 설명은 그 상한까지만 셉니다:

```
! Skill listing is over the Agent's limit on 1 target
   claude       40,000 characters, limit 30,000 characters (1% of a 1M window)
                lists every skill by name, but shortens or drops descriptions to fit
   Skills from other sources, such as plugins, count toward the same limit.
   Raise it with skills.listing_budget on the global target claude; a global sync writes it to the Agent.
```

이 경고는 `warn_always_loaded_tokens` 경고에 더해 표시되며, `warn_always_loaded_tokens`는 모든 Agent에서 동일하게 유지됩니다. 한도는 target의 [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget)이 적용되면 그 값, 아니면 Agent 자체 설정에 이미 있는 값, 그것도 없으면 문서화된 기본값입니다. 경고는 이 중 앞의 두 가지를 이름으로 표시합니다. 전역 target의 `listing_budget`은 `sync`가 쓸 수 있을 때 적용됩니다. 값이 유효하지 않거나, 키에 skillshare 밖에서 설정한 값이 있거나, codex와 universal처럼 두 target이 같은 키에 서로 다른 값을 설정하면 Agent는 자체 값을 유지하고 비교에도 그 값을 사용합니다. 전역 target의 한도가 Agent 설정에 이미 있는 값이면 `sync`가 그 값을 바꾸지 않으므로, 경고는 `listing_budget` 대신 그 설정에서 올리라고 안내합니다. 전역 `sync`는 Agent 자체 설정이 있는 경우 그곳에 `listing_budget`을 씁니다:

```
✓ Set skillListingBudgetFraction in /home/me/.claude/settings.json = 0.02 (claude)
```

`sync`는 쓴 다음에 비교하므로 경고에는 Agent가 그 이후 읽는 값이 쓰입니다. `--dry-run`은 `Would set`을 출력하고 아무것도 쓰지 않으며, 썼을 때 남을 값과 비교합니다. skillshare 밖에서 설정되거나 변경된 값은 절대 덮어쓰지 않습니다. `sync`는 `Skill listing limit not written`이라고 경고하고 어디에서 변경해야 하는지 알려 주며, Agent가 계속 적용하는 그 값과 비교합니다. 읽거나 쓸 수 없는 키가 있으면 실행이 실패하며, 각 쓰기는 operations 로그에 `sync listing`으로 기록됩니다. 각 쓰기 전에 `sync`는 바꾸는 값을 state 디렉터리 아래 `listing/backups/`에 보관하고, 쓰기가 기록될 때까지 `listing/pending.json` 저널을 남기므로 중단된 쓰기는 다음 `sync`가 마무리합니다. 이 키를 쓰는 동안 다른 `sync`를 시작하면 오류로 중단됩니다. `sync` 실행 중에 키가 바뀌면 그 값은 그대로 두고 실행이 실패하므로 `sync`를 다시 실행할 수 있습니다. `--quiet`는 비교 결과를 숨기지만 쓰기와 그 경고는 숨기지 않습니다. 프로젝트 sync는 비교만 합니다. 대시보드의 Sync도 같은 키를 쓰고 이를 `listing_settings`로 반환합니다. 실패하면 500 응답에도 그 실행에서 동기화된 내용이 `listing_error`와 함께 담깁니다.

### MCP Tool Definitions

`skillshare sync mcp`와 `skillshare sync --all`은 MCP 단계가 끝난 뒤(바뀐 파일이 없어도) 각 MCP target의 도구 정의 비용도 출력하고, target(또는 `mcp.projects` 루트)이 `warn_mcp_tool_tokens`를 넘으면 경고합니다. 집계 값은 [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens)에서 가져오므로, live 검사로 서버를 집계하기 전에는 아무것도 출력되지 않습니다. 아직 집계되지 않은 서버는 0으로 세지 않고 이름으로 표시합니다:

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K
! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
```

### Quiet 모드

token summary와 budget warning을 표시하지 않으려면 `--quiet` 또는 `-q`를 사용하세요.

```bash
skillshare sync --quiet
```

JSON 출력(`--json`)은 `--quiet` 여부와 무관하게 항상 `context_cost`를 포함합니다. 마지막 `analyze`가 해당 target의 skill 사용 횟수를 집계했다면, always-loaded 경고에는 `unused`(`days`, `unused_skills`, `unused_tokens`)도 포함됩니다. `context_cost.skill_listing`은 Agent의 목록 한도를 넘은 target을 나열하고(`target`, `agent`, `unit`, `listing`, `limit`, `limit_source`(`default`, `listing_budget` 또는 `agent setting`), 윈도우 비율인 경우 `fraction`과 `window`, `shared`와 `pool_tokens`(`listing`에 포함된 MCP 도구 정의), `pool_uncounted`(아직 세지 않은 MCP 서버), `reader`와 `others`(한도를 적용하는 프로그램, 그리고 같은 폴더를 읽는 다른 프로그램이 skill을 나열하는 방식), `overflow`, `setting`, 여러 Agent가 폴더를 공유할 때 `target`이 속한 분석 대상인 `group`, 같은 Agent 설정으로 같은 폴더에 쓰며 이 한 번의 비교가 대신하는 다른 대상인 `also`, 한도를 정하는 `skills.listing_budget`이 있는 전역 대상인 `budget_target`. `budget_target`은 대상 자신(자체 `config_dir`이 있는 계정 대상 포함)이고, 프로젝트 대상이면 Agent의 전역 대상입니다. Agent에 skillshare가 쓰는 설정이 없을 때, 비교만 바꾸는 프로젝트 대상 자체의 `skills.listing_budget`이 한도를 정할 때, `sync`가 거부하거나 쓸 수 없어 대상의 budget이 적용되지 않을 때, 그리고 전역 대상의 한도가 Agent 설정에 이미 있는 값일 때는 없습니다), `context_cost.listing_settings`는 `sync`가 Agent의 native 키에 한 작업을(`changes`와 그 안의 `targets`, `file`, `key`, `action`(`add`, `update`, `remove`, `unchanged` 또는 `conflict`), `value`, `current`, `message`), `context_cost.listing_settings_error`는 키를 읽거나 쓸 수 없었던 이유를 담습니다.

---

## 참고

- [status](/docs/reference/commands/status) — sync 상태 표시
- [diff](/docs/reference/commands/diff) — 차이점 표시
- [Targets](/docs/reference/targets) — target 관리
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 여러 컴퓨터 간 sync
- [install](/docs/reference/commands/install) — skill 설치
- [Configuration](/docs/reference/targets/configuration#extras) — extras config 참고 자료

`skillshare sync hooks`는 hooks만 동기화합니다. [hooks](./hooks.md)를 참고하세요.
