---
sidebar_position: 7
---

# Project Skills

skillshare를 프로젝트 레벨에서 실행하세요 — 하나의 저장소에 국한된 skill을 git을 통해 공유합니다.

:::tip 언제 중요한가요?
개인 global skill 컬렉션에 넣고 싶지 않은 저장소 전용 AI 지침(코딩 표준, 배포 가이드, API 관례)이 팀에 필요할 때 project skill을 사용하세요.
:::

## 사용 시나리오

| 시나리오 | 예시 |
|----------|---------|
| **모노레포 온보딩** | 새 개발자가 repo를 clone한 뒤 `skillshare install -p && skillshare sync`를 실행 — 즉시 프로젝트 컨텍스트 확보 |
| **API 관례** | API 스타일 가이드를 skill로 임베드하여 모든 AI assistant가 팀 관례를 따르게 함 |
| **도메인 특화 컨텍스트** | 규제 규칙이 있는 금융 앱, 규정 준수 가이드라인이 있는 헬스케어 앱 |
| **프로젝트 도구** | 이 repo 전용 CI/CD 배포 지식, 테스트 패턴, 마이그레이션 스크립트 |
| **온보딩 가속화** | "여기서 인증은 어떻게 동작하나요?" — 커밋된 project skill 덕분에 AI가 이미 알고 있음 |
| **오픈소스 프로젝트** | 유지관리자가 `.skillshare/`를 커밋하면 기여자가 clone 시 프로젝트 전용 AI 컨텍스트를 얻음 |
| **커뮤니티 skill 큐레이션** | repo의 `config.yaml`의 `skills:` 섹션이 큐레이션된 skill 목록 역할을 함 — 누구나 `install -p`로 동일한 설정을 얻을 수 있음 |

---

## 개요

```mermaid
flowchart TD
    SRC["`.skillshare/skills/
(project source — committed to git)

my-skill/ &nbsp; remote-skill/`"]
    CLAUDE[".claude/skills"]
    CURSOR[".cursor/skills"]
    CUSTOM["custom/skills"]

    SRC -->|sync| CLAUDE
    SRC -->|sync| CURSOR
    SRC -->|sync| CUSTOM
```

---

## 자동 감지

현재 디렉터리에 `.skillshare/config.yaml`이 존재하면 skillshare는 자동으로 project mode로 진입합니다:

```bash
cd my-project/           # Has .skillshare/config.yaml
skillshare sync          # → Project mode (auto-detected)
skillshare status        # → Project mode (auto-detected)
```

:::tip 설정 불필요
`.skillshare/`가 있는 어떤 프로젝트로든 그냥 `cd`하면 skillshare가 자동으로 감지합니다. 플래그도, 환경 변수도, 설정도 필요 없습니다.
:::

특정 mode를 강제하려면:

```bash
skillshare sync -p       # Force project mode
skillshare sync -g       # Force global mode
```

---

## Global vs Project

| | Global Mode | Project Mode |
|---|---|---|
| **Source** | `~/.config/skillshare/skills/` | `.skillshare/skills/` (프로젝트 루트) |
| **Config** | `~/.config/skillshare/config.yaml` | `.skillshare/config.yaml` |
| **Targets** | 시스템 전체 AI CLI 디렉터리 | 프로젝트별 디렉터리 |
| **Sync mode** | Merge, copy, symlink (target별) | Merge, copy, symlink (target별, 기본값 merge) |
| **Tracked repos** | 지원 (`--track`) | 지원 (`--track -p`) |
| **Git 통합** | 선택 사항 (`push`/`pull`) | skill이 프로젝트 repo에 직접 커밋됨 |
| **범위** | 머신 상의 모든 프로젝트 | 단일 저장소 |

개인 프로젝트 폴더는 [`skillshare project add`](/docs/reference/commands/project) 또는 대시보드의 **Projects**에서 추가하세요. global 설정의 [`projects`](/docs/reference/targets/configuration#projects)에 저장되며, 원하면 이 기기에만 저장할 수도 있습니다. 저장소 설정을 추가하지 않고 한 번의 동기화로 각 폴더에 스킬과 agent를 배포합니다. MCP와 hooks는 global 설정에서 별도의 선언을 유지합니다. [프로젝트 저장 위치](/docs/reference/commands/project#local-registrations)와 [Many Projects, One Config](/docs/how-to/recipes/many-projects-one-config#scenario)를 참고하세요.

---

## `.skillshare/` 디렉터리 구조

```
<project-root>/
├── .skillshare/
│   ├── config.yaml              # Targets + settings (incl. extras)
│   ├── skills.lock.json         # Commit each remote skill is pinned to (auto-managed, commit it)
│   ├── skills/.metadata.json     # Runtime metadata (hashes, timestamps — auto-managed, gitignored)
│   ├── .gitignore               # Ignores logs/, trash/, backups/, .metadata.json, and the skills that install -p fetches
│   ├── extras/                  # Extras source directories
│   │   └── rules/               # e.g. extras init rules --target .claude/rules -p
│   │       └── coding.md
│   └── skills/
│       ├── my-local-skill/      # Created manually or via `skillshare new`
│       │   └── SKILL.md
│       ├── remote-skill/        # Installed via `skillshare install -p`
│       │   └── SKILL.md
│       ├── tools/               # Category folder (via --into tools)
│       │   └── pdf/             # Installed via `skillshare install ... --into tools -p`
│       │       └── SKILL.md
│       └── _team-skills/        # Installed via `skillshare install --track -p`
│           ├── .git/            # Git history preserved
│           ├── frontend/ui/
│           └── backend/api/
├── .claude/
│   └── skills/
│       ├── my-local-skill → ../../.skillshare/skills/my-local-skill
│       ├── remote-skill → ../../.skillshare/skills/remote-skill
│       ├── tools__pdf → ../../.skillshare/skills/tools/pdf
│       ├── _team-skills__frontend__ui → ../../.skillshare/skills/_team-skills/frontend/ui
│       └── _team-skills__backend__api → ../../.skillshare/skills/_team-skills/backend/api
└── .cursor/
    └── skills/
        └── (same symlink structure as .claude/skills/)
```

project mode의 symlink는 **상대 경로**를 사용합니다 (예: `../../.skillshare/skills/...`). 덕분에 프로젝트 디렉터리를 이식할 수 있습니다 — 이름을 바꾸거나, 옮기거나, 다른 머신에서 clone해도 모든 symlink가 계속 동작합니다. global mode는 source와 target이 서로 다른 파일시스템 위치에 있으므로 절대 경로를 사용합니다.

---

## 보이는 Project 디렉터리 {#visible-project-directory}

skill을 도구 상태가 아니라 검토 가능한 콘텐츠로 취급하는 저장소는 숨김 `.skillshare/` 대신 보이는 `skillshare/` 디렉터리를 사용할 수 있습니다:

```bash
skillshare init -p --visible
```

```
<project-root>/
├── skillshare/
│   ├── config.yaml
│   └── skills/
└── src/
```

그 외에는 모두 동일합니다 — `config.yaml`, `skills/`, `agents/`, `extras/`, 그리고 운영용 `trash/`, `backups/`, `logs/` 디렉터리가 모두 사용 중인 프로젝트 디렉터리 안에 위치합니다.

감지는 먼저 `.skillshare/config.yaml`을 확인하고 그다음 `skillshare/config.yaml`을 확인하므로:

- 기존 프로젝트는 영향받지 않습니다.
- 두 디렉터리가 모두 존재하면 `.skillshare/`가 우선합니다.
- 기존 프로젝트를 옮기려면 `mv .skillshare skillshare`를 실행한 뒤 `skillshare sync -p --all`을 실행하여 여전히 기존 디렉터리를 가리키는 target을 복구하세요. `sources` 설정이 명시적으로 `.skillshare/`를 참조한다면, sync 전에 `config.yaml`에서 해당 경로를 업데이트하세요.

`--visible` 없이 실행하는 `init -p`는 계속 `.skillshare/`를 생성합니다.

:::note
global config 디렉터리도 `skillshare`라고 불립니다 (`~/.config/skillshare/`). 프로젝트 루트 안의 `skillshare/` 디렉터리만 프로젝트로 취급됩니다.
:::

### 누락된 Config

skillshare 프로젝트가 없는 디렉터리에서 project 모드로 `status`, `list`, `diff`, `diff agents`, `target list`, `target <name>`(target 상세 보기), `sync --dry-run`(`sync mcp --dry-run`이나 `hooks sync --dry-run`처럼 한 종류만 실행하는 경우 포함)을 실행하면 `skillshare init -p`를 실행하라는 안내가 표시되며 디렉터리는 변경되지 않습니다. `--json`을 지정하면 `error` 필드가 있는 JSON 객체를 반환합니다. `config.yaml`도 skill이나 agent도 없이 로그나 빈 폴더만 남은 프로젝트 디렉터리도 마찬가지입니다.

`install`, `sync`, `update`, `uninstall`, `target add`, `target remove` 같은 쓰기 명령은 여전히 프로젝트를 자동으로 초기화합니다. 이 명령들의 `--dry-run`은 미리 보기이므로 대신 `skillshare init -p`를 실행하라고 안내합니다. `--config local`로 만든 [공유 skill repo](/docs/how-to/recipes/centralized-skills-repo)는 `.skillshare/.gitignore`에 `config.yaml`이 들어 있으므로 읽기 전용 명령을 포함한 모든 명령에서 `config.yaml`을 다시 생성합니다.

프로젝트 디렉터리에 skill이나 agent가 있고 gitignore되지 않은 `config.yaml`이 누락되었다면 버전 관리에서 파일을 복원하거나, `skillshare init -p`를 직접 실행해 새 config를 만드세요.

---

## Config 형식

`.skillshare/config.yaml`:

```yaml
targets:
  - claude                    # Known target (uses default path)
  - cursor                         # Known target
  - name: custom-ide               # Custom target with explicit path
    path: ./tools/ide/skills
    mode: symlink                  # Optional: "merge" (default), "copy", or "symlink"
  - name: codex                    # Optional filters (merge mode)
    include: [codex-*]
    exclude: [codex-experimental-*]
```

**Targets**는 두 가지 형식을 지원합니다:
- **짧은 형식**: target 이름만 (예: `claude`). 알려진 기본 경로와 merge mode를 사용합니다.
- **긴 형식**: `name`, 선택적 `path`, 선택적 `mode`(`merge`, `copy`, `symlink`), 그리고 선택적 `include`/`exclude` 필터를 가진 객체. 상대 경로(프로젝트 루트 기준으로 해석됨)와 `~` 확장을 지원합니다.

원격 skill 의존성은 `config.yaml`의 `skills:` 아래에 선언됩니다:

```yaml
targets:
  - claude
  - cursor

skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true
  - name: review
    source: github.com/team/skills/code-review
    group: frontend
```

**Skills** 목록은 `install -p`가 가져올 수 있는 것을 선언합니다. repo의 skill과 `./vendor/review`처럼 상대 경로로 지정한 로컬 폴더입니다. 그 밖의 skill은 팀원이 Git에서 파일을 받으므로 항목이 필요 없습니다. `.skillshare/skills/`에 직접 작성한 skill과 절대 경로에서 설치한 skill이 여기에 해당합니다(셸은 `~/Downloads/review`도 절대 경로로 바꿉니다). 대시보드에서처럼 `~/review` 그대로 전달된 경로는 그대로 선언되며, 같은 폴더가 있는 팀원만 사용할 수 있습니다. 설치 후 커밋할 폴더를 알려 줍니다.

이미 내 머신의 경로를 가리키는 항목은 그대로 남습니다. 그 skill을 공유하려면 제거한 뒤 다시 설치하고 파일을 커밋하세요.

- `tracked: true`: `--track`으로 설치됨 (`.git/`이 보존된 git repo). 누군가 `skillshare install -p`를 실행하면, tracked skill은 전체 git 히스토리와 함께 clone되어 `skillshare update`가 올바르게 동작합니다.
- `group`: 하위 디렉터리 경로 (install 중 `--into`에 해당).

런타임 메타데이터(설치 타임스탬프, 파일 해시, 커밋 SHA)는 `.skillshare/skills/.metadata.json`에 별도로 저장됩니다 — 이 파일은 자동으로 관리되며 gitignore됩니다. 이 규칙이 생기기 전에 이미 커밋한 프로젝트라면 `git rm --cached .skillshare/skills/.metadata.json`를 한 번 실행해 추적을 중지하세요. 그 변경을 pull한 팀원은 자신의 파일을 잃게 되므로 설치된 skill의 폴더를 삭제한 뒤 `skillshare install -p`를 실행해 다시 설치하고 기록을 만들어야 합니다.

:::tip 이식 가능한 Skill Manifest
`config.yaml`은 선언적 skill manifest입니다. 프로젝트에서는 git에 커밋하면 누구나 `skillshare install -p && skillshare sync`를 실행할 수 있습니다. global mode의 경우, global config는 git으로 공유할 필요가 없으므로 `.metadata.json`이 manifest 역할을 합니다.
:::

---

### Lockfile {#lockfile}

`config.yaml`은 skill이 따르는 대상 — 예를 들어 repo의 기본 브랜치 — 을 나타냅니다. `.skillshare/skills.lock.json`은 누군가 마지막으로 설치하거나 업데이트했을 때 그것이 어떤 커밋이었는지를 기록합니다. 둘 다 커밋해두면, upstream repo가 그 사이 진행되었더라도 `skillshare install -p`를 실행하는 모든 사람이 동일한 콘텐츠를 받게 됩니다.

```json
{
  "version": 1,
  "skills": {
    "pdf": {
      "source": "github.com/anthropics/skills/skills/pdf",
      "commit": "8f14e45fceea167a5a36dedd4bea2543ce848564",
      "tree_hash": "f88c87101780018cfabdd229d5d92abedd6f640e"
    }
  }
}
```

Skillshare는 소스 URL의 로그인 정보를 두 파일에 기록하지 않으므로, 비공개 저장소에는 팀원이 [자신의 접근 권한](/docs/reference/commands/install#private-repositories)을 갖고 있어야 합니다.

이 파일은 자동으로 작성됩니다. 직접 편집할 일은 없습니다:

| Command | Lockfile에 대한 효과 |
|---------|------------------------|
| `skillshare install <source> -p` | 새 skill을 설치된 커밋에 고정합니다 |
| `skillshare install -p` | 모든 skill을 고정된 커밋으로 설치합니다. 이미 다른 커밋으로 설치되어 있는 skill은 고정된 커밋으로 이동됩니다 |
| `skillshare install -p --json` | `--json`을 사용하면 프로젝트 잠금 파일이 다른 커밋을 가리켜도 기존 복사본을 건너뜁니다. 해당 고정 커밋으로 맞추려면 `--force`를 추가하세요. |
| `skillshare install -p --frozen` | 잠금 파일을 쓰지 않고 모든 skill이 잠금과 일치하는지 검증합니다. [CI용 frozen 설치](/docs/reference/commands/install#frozen-install)를 참고하세요 |
| `skillshare update <name> -p` | skill을 최신 커밋으로 이동시키고 고정을 다시 씁니다. 그러면 코드 리뷰에 변경 사항이 나타납니다 |
| `skillshare uninstall <name> -p` | 고정을 제거합니다 |

Tracked repo도 고정됩니다. 고정된 커밋으로 초기화되지만 브랜치는 그대로 유지되므로 `skillshare update`는 계속 pull할 수 있습니다. `config.yaml`의 skill `source`가 더 이상 일치하지 않게 되면 고정은 무시됩니다. Local-path source는 커밋이 없으므로 고정되지 않습니다.

고정은 `update`나 강제 재설치로 skill을 직접 움직일 때만 이동합니다. 팀원의 고정이 내 로컬 복사본보다 최신이면 다른 명령은 그 고정을 건드리지 않으며, `skillshare install -p`를 실행하면 로컬 복사본이 해당 커밋으로 맞춰집니다. `install -p`는 직접 편집한 skill이나 직접 만든 커밋이 있는 Tracked repo를 이동시키지 않고 그 이유를 알려줍니다. `install -p --dry-run`은 fetch하지 않으므로, 직접 만든 커밋이 있는 repo에 대해서는 이동이 거부될 수 있다고 경고만 합니다. `skillshare install -p --force`를 실행하면 내 변경이 고정된 커밋으로 교체됩니다. Git 체크아웃(Tracked repo 또는 자체 `.git`이 있는 skill 폴더)에 커밋되지 않은 변경이 있으면 `--force`로도 이동하지 않습니다. 먼저 커밋하거나 변경을 버리세요. 설치 기록이 없는 같은 이름의 폴더(예: 직접 작성한 skill)도 그대로 두고 실패로 보고합니다. 파일이 프로젝트에 커밋되어 있으면 `--frozen`을 제외하고 오류 없이 건너뜁니다. 직접 수정했거나 pull로 바뀐 커밋된 복사본도 마찬가지입니다. 둘 다 유지하려면 이름을 바꾸고, 교체하려면 `skillshare install -p --force`를 실행하세요. `--force`는 audit이 차단할 skill도 설치하지만, 폴더를 삭제하고 `skillshare install -p`를 실행하면 그대로 차단됩니다.

추적 중인 저장소에 `.git`이 없으면 `install -p`는 `.metadata.json`이 없어도 파일을 고정된 커밋과 비교합니다. 일치하면 `.git`만 복원합니다. 다르면 `--force`를 사용해도 폴더를 변경하지 않습니다.

이전 버전의 skillshare로 설치한 skill에는 기록된 커밋이 없습니다. 다음에 업데이트하거나 재설치할 때 고정됩니다.

agent에는 별도의 lockfile인 `.skillshare/agents.lock.json`이 있습니다. [project agent를 팀과 공유하기](./agents.md#share-project-agents)를 참고하세요.

Lockfile은 `--branch <sha>`와 다릅니다: 그 flag는 skill을 영구적으로 고정하며, `update`는 동일한 리비전을 다시 설치합니다. Lockfile을 사용하면 skill은 계속 브랜치를 따라가며, 명시적으로 `update`를 실행해야만 이동합니다.

### 팀원이 skill을 옮긴 경우 {#teammate-moves}

팀원이 skill을 다른 폴더로 옮겼다면 `skillshare install -p`는 내 로컬에 설치된 복사본도 그 위치로 옮깁니다. 직접 편집한 내용과 승인한 audit 결과는 그대로 유지되며, 고정이 더 최신이 아니라면 아무것도 다운로드하지 않습니다. 같은 소스에서 설치되었고 `config.yaml`이 더 이상 그 경로에 나열하지 않는 복사본이 대상입니다. 여러 개이면 폴더 이름이 같은 것을 옮깁니다. 이름만으로 어느 것이 옮겨졌는지 알 수 없거나, Tracked repo·링크·압축을 푼 플러그인의 일부이거나, 폴더에 팀이 커밋한 파일 또는 그 자리에 여전히 선언된 skill이 있으면 복사본은 원래 위치에 남고 skill은 새 경로에 설치됩니다. `--frozen`은 복사본을 옮기지 않습니다. `install -p`는 `config.yaml`에 없는 설치된 skill을 제거 명령과 함께 나열하며, 다시 추가하지 않습니다.

---

## 커스텀 Source 디렉터리 {#custom-source-directories}

기본적으로 project mode는 `.skillshare/skills/`, `.skillshare/agents/`, `.skillshare/extras/`에서 skill, agent, extras를 읽습니다. skill 콘텐츠를 다른 프로젝트 문서와 함께 두고 싶다면, 선택적인 `sources` map으로 이 경로들을 재정의하세요:

```yaml
sources:
  skills: ./docs/skills
  agents: ./docs/agents
  extras: ./docs/extras
targets:
  - claude
```

각 키는 선택 사항입니다 — 키를 생략하면 기본 `.skillshare/<type>/` 경로로 대체됩니다. 경로는 프로젝트 루트를 기준으로 해석되며, 절대 경로(`~` 포함)도 동작합니다.

**일반적인 구성:**

```yaml
# Co-locate skill content with existing project docs
sources:
  skills: ./docs/skills

# Keep agents in an AI-focused subdirectory
sources:
  agents: ./ai/agents
```

**제약 조건:**

- **target 경로와 별칭 불가.** `skillshare sync -p`는 source가 target과 동일한 디렉터리로 해석되거나(또는 한쪽이 다른 쪽을 포함하는) config를 거부합니다. 이는 `sync --force`가 구성된 source를 지워버리는 것을 방지합니다. 예를 들어, `claude` target과 함께 사용된 `sources.skills: .claude/skills`는 `overlaps` 오류와 함께 거부됩니다.
- **외부 경로는 gitignore 관리를 건너뜁니다.** source가 프로젝트 루트 바깥(디스크의 다른 절대 경로)으로 해석되면, skillshare는 프로젝트의 `.gitignore`에 항목을 추가하지 않습니다. 필요하다면 source 디렉터리에서 직접 ignore 규칙을 관리하세요.
- **운영 디렉터리는 프로젝트 디렉터리에 남습니다.** Trash, backup, 운영 로그는 `sources` 설정과 무관하게 항상 활성 프로젝트 디렉터리(`.skillshare/` 또는 `skillshare/` — 아래 참고) 아래에 위치합니다.
- **`init -p`는 항상 프로젝트 디렉터리에 `{skills,agents}/`를 시드합니다.** 커스텀 source는 `config.yaml`을 편집한 후에만 적용됩니다.

---

## Mode 제한 사항

Project mode에는 의도적인 몇 가지 제한이 있습니다:

| 기능 | 지원? | 참고 |
|---------|-----------|-------|
| Merge sync mode | ✓ | 기본값, skill별 symlink |
| Copy sync mode | ✓ | `skillshare target <name> --mode copy -p`를 통해 target별로 |
| Symlink sync mode | ✓ | `skillshare target <name> --mode symlink -p`를 통해 target별로 |
| `--track` repos | ✓ | `.skillshare/skills/_repo/`에 clone되어 `.gitignore`에 추가됨 (`logs/`, `trash/`, `backups/`, `.metadata.json` 파일도 기본적으로 무시됨) |
| `--discover` | ✓ | 기존 프로젝트 config에 새 target을 감지하여 추가 |
| `push` / `pull` | ✗ | 프로젝트 repo에서 직접 git 사용 |
| `collect` | ✓ | 프로젝트 target에서 로컬 skill을 `.skillshare/skills/`로 수집 |
| `extras` | ✓ | Extras sync, init, list, remove, collect — 모두 `-p` 지원 |
| `backup` / `restore` | ✗ | 필요 없음 (프로젝트 target은 재현 가능함) |

---

## 언제 사용하나요: Project vs Organization

| 필요 | 사용 |
|------|------|
| **하나의 repo**에 특화된 skill (API 스타일, 배포, 도메인 규칙) | **Project skill** — repo에 커밋됨 |
| **모든 프로젝트**에서 공유되는 skill (코딩 표준, 보안 감사) | **Organization skill** — `--track`을 통한 tracked repo |
| 특정 프로젝트에 새 멤버 **온보딩** | **Project skill** — clone + install + sync |
| 조직에 새 멤버 **온보딩** | **Organization skill** — 하나의 install 명령 |
| repo 컨텍스트 **와** 조직 표준 모두 | **둘 다 사용** — 독립적으로 공존함 |

---

## 참고

- [Project Setup](/docs/how-to/sharing/project-setup) — 단계별 설정 가이드
- [Project Workflow](/docs/how-to/daily-tasks/project-workflow) — project mode의 일상적인 사용법
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — 팀 전체 공유
