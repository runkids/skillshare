---
sidebar_position: 3
---

# 필터링 레퍼런스

어떤 Skill이 어떤 Target에 도달할지를 제어하는 세 가지 필터링 레이어에 대한 완전한 명세입니다.

:::tip 빠른 가이드가 필요하신가요?
시나리오 중심의 가이드는 [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills)를 참고하세요.
:::

## 개요

| 레이어 | 범위 | 설정 위치 | 문법 | 평가 시점 |
|-------|-------|-------------|--------|-------------|
| `.skillignore` | 모든 Target에서 숨김 | Source 디렉터리 또는 Tracked 저장소 루트 | [gitignore](https://git-scm.com/docs/gitignore) | Discovery |
| SKILL.md `metadata.targets` | 나열된 Target으로만 Skill 제한 | Skill별 frontmatter | YAML 목록 | Sync (Discovery 시 파싱) |
| Agent `targets` | 나열된 Target으로만 Agent 제한 | Agent별 frontmatter | YAML 목록 | Sync (Discovery 시 파싱) |
| Target include/exclude | Target별, 리소스별 | `config.yaml` 또는 CLI 플래그 | Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) glob | Sync |

:::note Sync 모드 주의사항
이 세 가지 레이어는 모두 **merge** 및 **copy** Sync 모드에만 적용됩니다.
**symlink** 모드에서는 전체 Source 디렉터리가 하나의 단위로 링크되므로 — Skill별 필터링은 효과가 없습니다.
:::

## 평가 순서와 우선순위

Skill이 Target에 도달하려면 **모든** 레이어를 통과해야 합니다:

1. **`.skillignore`** — Discovery 시 평가됩니다. 일치하는 Skill은 Sync 파이프라인에 진입하지 않습니다.
2. **Target include/exclude** — Sync 시(`FilterSkills`) 평가됩니다. Skill은 Discovery되지만 일치하지 않는 Target에서는 건너뜁니다.
3. **SKILL.md `metadata.targets`** — Sync 시(`FilterSkillsByTarget`) 평가됩니다. Skill은 선언된 Target으로만 제한됩니다.

## .skillignore

**위치:**
- Source 루트: `~/.config/skillshare/skills/.skillignore` — 모든 Skill에 적용
- Tracked 저장소 루트: `_team-repo/.skillignore` — 해당 저장소 내에서만 적용

**문법:** 전체 [gitignore](https://git-scm.com/docs/gitignore) — `*`(단일 세그먼트), `**`(임의 깊이), `?`, `[abc]`, `!pattern`(부정), `/pattern`(경로 고정), `pattern/`(디렉터리 전용).

**`.skillignore.local`:** `.skillignore`와 함께 위치시킵니다. 패턴은 기본 파일 뒤에 추가되며 — 마지막에 일치하는 규칙이 우선합니다. `!pattern`으로 제외를 해제할 수 있습니다. 이 파일은 커밋하지 마세요. `/`가 없는 패턴은 어느 깊이의 같은 이름에도 일치하므로 `!feature-radar`는 `feature-radar/feature-radar`도 다시 활성화합니다. 최상위 폴더만 일치시키려면 `!/feature-radar`라고 쓰세요. 대시보드는 이 파일의 규칙을 **Settings → Files**에 보여 주고, 이 파일이 덮어쓴 전환을 실패로 보고합니다.

**CLI에서의 표시:**

| 명령어 | 출력 |
|---------|--------|
| `skillshare sync` | 개수 + Skill 이름 |
| `skillshare status --json` | 패턴과 제외된 목록이 담긴 `source.skillignore` 객체 |
| `skillshare doctor` | 패턴 개수와 제외된 개수 |

📖 [File structure reference](/docs/reference/appendix/file-structure#skillignore-optional)

## SKILL.md targets 필드 {#skillmd-targets-field}

**형식:** 최상위 또는 `metadata` 아래에 중첩:

```yaml
# 권장
metadata:
  targets: [claude, cursor]

# 레거시 대체 형식
targets: [claude, cursor]
```

**동작:** 화이트리스트 — 해당 Skill은 나열된 Target에만 Sync됩니다. 필드를 생략하면 모든 Target에 Sync됩니다. `metadata.targets`와 최상위 `targets`가 모두 존재하는 경우 `metadata.targets`가 우선합니다.

**Tracked repo:** tracked repo 안의 skill은 targets를 해당 SKILL.md 대신 source의 `.metadata.json`(`target_overrides`, 이전 dashboard가 기록한 것)에 둘 수도 있습니다. 그래서 clone은 깨끗하게 유지되고 `update`도 정상적으로 동작합니다. 이 설정은 skill의 `metadata.targets`보다 우선하며, 거기에 빈 목록이 있으면 모든 target을 뜻합니다.

**Dashboard 편집:** Skills 페이지의 [target 스위치](/docs/reference/commands/ui)에 있는 **Remove the targets limit**은 파일 frontmatter의 `targets` 줄만 제거합니다(tracked repo 안의 skill은 대신 재정의를 빈 목록으로 설정합니다). 다른 필드, 줄바꿈 형식, 본문은 그대로 유지됩니다. 이 방식으로 안전하게 편집할 수 없는 형태의 frontmatter는 거부되며 파일은 바뀌지 않습니다. 예를 들어 frontmatter 앞에 다른 텍스트가 있거나, `---` 줄이 들여쓰기되어 있거나 닫는 `---` 줄이 없거나, `metadata`가 YAML 별칭이거나 문자열이 아닌 키를 포함하거나, 최상위 mapping 전체가 들여쓰기되어 있거나, flow 형식의 `metadata: {...}`에서 target 목록이 `[a, b]` 형태가 아닌 경우입니다. 이런 경우에는 파일에서 `targets`를 직접 편집하세요.

### Tracked 저장소의 Agent별 변형본 {#agent-specific-variants-in-tracked-repositories}

```text
# skills/<agent>/<스킬-경로>: 저장소 안 어디서나
_team/internal/skills/claude/review/SKILL.md
_team/internal/skills/codex/review/SKILL.md

# <agent>/skills/<스킬-경로>: 저장소 루트에서만
_team/claude/skills/review/SKILL.md
_team/codex/skills/review/SKILL.md
```

Tracked 저장소는 위의 두 구조 중 어느 쪽으로든 Agent별 지침을 제공할 수 있습니다. 같은 위치에서 둘 이상의 Agent가 같은 스킬 경로를 제공할 때만 변형본으로 처리합니다. 한 Agent에만 있는 사본은 일반 Skill입니다. `claude-code` 같은 별칭도 쓸 수 있지만, 같은 Agent의 별칭들은 하나의 Agent로 셉니다. `<agent>/skills/` 바로 아래에 있는, Skill을 담은 폴더의 이름이 `agents`, `pi`, `warp`, `continue`처럼 Agent 이름이나 별칭이면 `skills/<agent>/` 구조로 읽습니다. 따라서 `claude/skills/agents/planner`와 `codex/skills/agents/planner`는 모든 Target에 전달되는 일반 Skill로 유지됩니다. 저장소, Agent 앞의 전체 경로, Agent 뒤의 전체 경로로 하나의 논리 Skill을 구분합니다. 한 Agent의 사본을 ignore해도 남은 사본이 일반 Skill로 바뀌지는 않습니다.

**merge/copy:** 각 Target은 자기 Agent의 사본만 받습니다. 맞는 사본이 없는 Target은 어떤 사본도 받지 않습니다. 두 번째 Codex 계정처럼 `agent: codex`를 설정한 Target은 Codex 사본을 받습니다. 같은 그룹에 동일 Agent를 가리키는 별칭 변형본이 중복되면 경고하고 건너뛰므로 필터나 재정의로 하나를 명시적으로 선택하세요. `universal`은 구조에 따라 다릅니다.

- `<agent>/skills/`: `universal`은 저장소 자체의 `agents/skills/` 또는 `universal/skills/` 폴더에 있는 사본을 받습니다. 그런 사본이 없을 때만 전역 skills 폴더가 `~/.agents/skills`인 Agent(Codex, Warp, Zed 등)의 사본을 받습니다. 이런 Agent의 사본이 여러 개면 아무것도 받지 않고 sync가 경고합니다.
- `skills/<agent>/`: `universal`만으로는 Codex 사본을 받지 않습니다.

**`--into`:** `--into claude/skills`처럼 Agent 폴더 아래에 설치한 저장소는 그 Agent에만 속합니다. 일반 Skill은 `claude`로 동기화되고 `codex`로는 동기화되지 않습니다. Target 이름으로 판단하므로 두 번째 계정의 Target은 받지 못하지만, 그 Agent와 기본 skills 폴더를 공유하는 Target은 받습니다. 저장소 자체에 변형본이 있으면 저장소 안의 Agent 폴더가 그 변형본의 대상을 정합니다. 이제 `agy`는 `antigravity-cli`의 별칭이므로, Source의 `agy/skills/`에 있는 Skill(`--into agy/skills`로 설치한 저장소 포함)은 모든 Target이 아니라 Antigravity CLI와 그 기본 skills 폴더를 공유하는 Target에만 동기화됩니다.

라우팅 우선순위는 Source의 `.metadata.json` Target 재정의 > 비어 있지 않은 frontmatter targets > 변형본 Agent 추론 > 기존 호스트 경로 추론입니다. 빈 Source 재정의는 모든 Target을 뜻하며, 명시적 Target 선언의 기존 일치 규칙은 유지됩니다. `.skillignore`와 include/exclude는 계속 물리 경로에 적용됩니다. 알 수 없는 Agent, `shared`/`default`, tracked 저장소 밖의 구조는 일반 discovery 동작을 유지하며 대체 변형본을 추론하지 않습니다.

`status`와 dashboard의 Source/저장소 합계는 논리 Skill 수입니다. 두 Skill의 파일 네 개는 `2 skills, 4 variants`로 표시됩니다. JSON의 `skill_count`/`skillCount`는 논리 수이고, `variant_count`/`variantCount`와 Target API의 `sourceVariantCount`는 일반 Skill을 포함한 활성 물리 파일 합계입니다. 리소스 목록, 작업 ID, Sync 결과, 컨텍스트 비용은 계속 물리 파일 단위입니다.

**symlink:** 전체 디렉터리가 노출되므로 변형본 라우팅을 적용할 수 없습니다. Agent별 선택에는 merge/copy를 사용하세요. 대상 디렉터리를 공유하는 Target도 서로 다른 선택을 분리할 수 없으며 기존 경로 중복 진단이 적용됩니다. Source 파일은 바꾸지 않지만 기존 prefixed copy 이름 지정은 사본의 `name:`을 바꿀 수 있습니다. Sparse checkout은 수행하지 않습니다.

업그레이드 후 첫 merge/copy sync는 이전에 Target에 배치한 사본 중 자동 라우팅이 더 이상 선택하지 않는 것을 제거합니다. 자기 Agent의 사본이 없는 Target에서는 모든 사본이 제거됩니다. CLI/서버는 dry-run에서도 경고합니다. Source 파일은 유지됩니다.

사본을 복원하려면 Source의 [`.metadata.json`](/docs/reference/appendix/file-structure)에 있는 `target_overrides`에 Source 기준 상대 경로를 추가한 뒤 다시 sync하세요.

```json
"target_overrides": { "_team/claude/skills/review": ["claude", "kiro"] }
```

이 목록은 해당 사본의 자동 라우팅을 대체하므로 사본을 받을 Target을 모두 적으세요. 빈 목록은 모든 Target을 뜻합니다. Target 열은 추론을 포함한 실제 라우팅을 표시하므로 제작자가 해당 필드를 선언했다는 뜻은 아닙니다.

**별칭(Alias):** Target 이름은 별칭을 지원합니다. `claude`는 `claude-code`로 설정된 Target과도 일치합니다. [Supported Targets](/docs/reference/targets/supported-targets)를 참고하세요.

📖 [Skill format — targets field](/docs/understand/skill-format#targets)

**Agent**도 Agent frontmatter의 최상위 `targets` 목록을 통해 동일한 화이트리스트를 지원합니다. 필드가 없는 Agent는 Agent를 지원하는 모든 Target에 Sync됩니다. [Agents — Agent File Format](/docs/understand/agents#agent-file-format)을 참고하세요.

## Target include/exclude 필터 {#target-includeexclude-filters}

**CLI로 설정:**

```bash
# Skill
skillshare target claude --add-include "team-*"
skillshare target cursor --add-exclude "legacy-*"
skillshare target claude --remove-include "team-*"

# Agent
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"
```

**저장 위치:** Skill의 경우 `config.yaml`의 `targets.<name>.include` / `targets.<name>.exclude`, Agent의 경우 `targets.<name>.agents.include` / `targets.<name>.agents.exclude`.

**문법:** 평탄화된 리소스 이름에 대해 매칭되는 Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) glob 패턴입니다. Skill은 평탄화된 Skill 이름(예: `_team__frontend__ui`)을 사용하고, Agent는 평탄화된 `.md` 파일 이름을 사용합니다.

| 지원됨 | 지원되지 않음 |
|-----------|--------------|
| `*` (임의 문자) | `**` (재귀) |
| `?` (단일 문자) | `{a,b}` (중괄호 확장) |
| `[abc]` (문자 클래스) | |

**우선순위:** `include`와 `exclude`가 모두 설정된 경우, `include`가 먼저 적용된 다음 `exclude`가 적용됩니다. 둘 다에 일치하는 리소스는 제외됩니다.

**시각적 편집기:** `skillshare ui` → target 페이지 → **필터 편집**(필터가 없으면 **필터 설정**).

📖 [Target command](/docs/reference/commands/target#target-filters-includeexclude) · [Filter behavior examples](/docs/reference/commands/sync#filter-behavior-examples) · [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters)

## 참고

- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — 시나리오 중심의 how-to 가이드
