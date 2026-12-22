---
sidebar_position: 4
---

# analyze

각 target의 skill에 대한 context window 사용량과 skill 품질을 분석합니다.

```bash
skillshare analyze                    # Interactive TUI (default)
skillshare analyze claude             # Details for a single target
skillshare analyze --verbose          # Top 10 largest descriptions
skillshare analyze --json             # Machine-readable output
skillshare analyze -p                 # Project mode
```

## 사용 시점

### Context 예산 최적화

어떤 skill이 가장 많은 context window 토큰을 소비하는지 확인합니다:

```bash
skillshare analyze           # Browse all targets interactively
```

### Target 간 비교

target 간 context 사용량이 어떻게 다른지 확인합니다 (예: Claude vs Cursor):

```bash
skillshare analyze           # Tab to switch targets in TUI
```

### Skill 품질 확인

필드 누락, 짧은 description, trigger phrase가 없는 skill을 찾습니다:

```bash
skillshare analyze           # Lint icons (✗/⚠) appear in TUI
```

### 사용하지 않는 Skill 찾기

지난 30일 동안 어떤 skill이 로드되었고, 어떤 skill이 context만 차지하는지 확인합니다:

```bash
skillshare analyze claude --no-tui    # 아무도 로드하지 않은 skill의 수
```

### CI/스크립팅

기계 판독 가능한 context 지표와 lint 결과를 가져옵니다:

```bash
skillshare analyze --json | jq '.targets[].always_loaded.estimated_tokens'
skillshare analyze --json | jq '.targets[].skills[] | select(.lint_issues | length > 0)'
skillshare analyze --fail-on error      # exit 1 when a skill has a lint error
```

## 동작 방식

`analyze`는 각 skill에 대해 두 계층의 context 비용을 계산합니다:

1. **Always loaded** — SKILL.md frontmatter의 `name + description` (skill 매칭을 위해 모든 요청 시 context에 로드됨)
2. **On-demand** — frontmatter 이후의 skill 본문 (skill이 트리거될 때만 로드됨)

토큰 추정치는 근사값으로 `chars / 4`를 사용합니다.

각 target은 도구가 실제로 보는 내용으로 측정합니다.

- **merge / copy 모드** — target의 include/exclude와 `targets:` 필터를 통과한 source skills에서 `.skillignore`로 비활성화한 항목을 빼고, source에서 온 것이 아니라 원래 target 폴더에 있던 skills를 더한 것입니다(JSON에서 `local`로 표시). target 안의 숨김 폴더는 세지 않습니다. agent도 skills를 불러올 때 건너뛰기 때문이며, 예를 들어 Claude Code가 `.trash`에 두는 예전 복사본이 그렇습니다. skillshare가 관리하는 복사본과, Codex가 `~/.codex/skills`에 기본 skills를 설치하는 `.system` 폴더는 계속 셉니다. Claude target에서는 Claude Code가 claude.ai에서 `synced/<id>/skill-creator`로 동기화한 skill이 텍스트 출력과 dashboard에서 `skill-creator (claude.ai)`로 표시됩니다. JSON은 전체 `name`을 유지합니다.
- **symlink 모드** — `.skillignore`로 제외한 skills를 포함한 source 폴더 전체(JSON에서 `disabled`로 표시). symlink 때문에 도구가 어차피 그 skills를 보기 때문입니다.

### Skill 품질 Lint

토큰 분석 외에도 `analyze`는 모든 skill에 대해 내장 lint 엔진을 실행합니다. Lint 규칙은 SKILL.md 구조와 description 품질을 검사하며, TUI와 JSON 출력에 문제를 직접 표시합니다.

| Rule | Severity | 검사 내용 |
|------|----------|----------------|
| `missing-name` | error | `name` 필드가 비어 있거나 없음 |
| `missing-description` | error | `description` 필드가 비어 있거나 없음 |
| `empty-body` | error | skill 본문(frontmatter 이후)이 비어 있음 |
| `description-too-short` | warning | description이 50자 미만 |
| `description-too-long` | warning | description이 1024자 목표 제한을 초과 |
| `description-near-limit` | warning | description이 900–1024자 사이 |
| `body-too-long` | warning | skill 본문(front matter 이후)이 500줄을 초과함; 세부 내용은 reference 파일로 옮기세요 |
| `no-trigger-phrase` | warning | description에 trigger phrase가 없음 (예: "Use when…") |
| `unreadable-skill-file` | error | SKILL.md를 읽을 수 없음 (예: 끊어진 링크) |
| `description-over-token-budget` | warning | name과 description이 추정 약 300 토큰을 초과함 |
| `body-over-token-budget` | warning | skill 본문이 추정 약 5000 토큰을 초과함 (Agent Skills 사양의 권장 한도) |
| `hidden-files` | warning | skill 폴더 바로 아래에 점으로 시작하는 파일이나 폴더가 있음 (git 파일, `.skillignore`, `.DS_Store` 같은 OS 메타데이터, 설정의 `ignore:` 패턴으로 동기화에서 빠진 파일 제외) |
| `symlinks` | warning | skill 폴더 바로 아래에 링크가 있음; 복사되거나 설치된 위치에서 해석되지 않을 수 있음 |

TUI에서는 lint 문제가 있는 skill의 이름 옆에 ✗ (error) 또는 ⚠ (warning) 아이콘이 표시됩니다. detail 패널에는 모든 결과를 나열하는 **Quality** 섹션이 있습니다.

### Skill 사용량 {#skill-usage}

Claude Code, Codex, Pi, Oh My Pi(OMP) target의 경우 `analyze`는 지난 30일 동안 각 skill이 얼마나 자주 로드되었는지도 표시합니다. description이 모든 대화에 로드되지만 한 번도 사용되지 않는 skill은 target이 context 예산을 초과했을 때 가장 먼저 비활성화할 후보입니다.

횟수는 이 도구들이 이 컴퓨터에 이미 보관하고 있는 세션 로그에서 가져옵니다:

| Tool | 읽는 로그 | 사용으로 집계되는 경우 |
|------|-----------|----------------------|
| Claude Code | `~/.claude/projects/` | Claude가 skill을 로드하거나 사용자가 `/skill-name`을 입력함. 두 경우는 따로 집계됩니다 |
| Codex | `~/.codex/sessions/` | Codex가 skill의 `SKILL.md`를 읽음 |
| Pi | `~/.pi/agent/sessions/`와, `PI_CODING_AGENT_SESSION_DIR`이 가리키는 폴더(없으면 Pi 전역 `settings.json`의 절대 경로 또는 `~`로 시작하는 `sessionDir`) | Pi가 skill의 `SKILL.md`를 읽음 |
| Oh My Pi | `~/.omp/agent/sessions/` 또는 `PI_CODING_AGENT_DIR`이 가리키는 폴더 | OMP가 `skill://<name>` 또는 skill의 `SKILL.md`를 읽음. 서브에이전트 세션도 집계됩니다 |

`analyze`는 이 로그를 읽기만 합니다. hook을 설치하지 않고, 도구의 파일을 변경하지 않으며, 어디로도 아무것도 보내지 않습니다. 로그 파일 이름과 그 안에서 찾아낸 skill 폴더 및 시각을 skillshare의 cache 폴더(`usage/`)에 보관하므로, 다음 실행에서는 변경된 로그만 읽습니다. 이 폴더는 삭제해도 안전합니다. 두 번째 계정용 target은 자체 config 디렉터리에 있는 로그를 읽습니다.

수치를 읽을 때 알아 둘 점:

- 사용은 skill이 로드된 폴더가 속한 target에 집계됩니다. 따라서 project target은 그 project의 skill 폴더에서 로드된 횟수를 집계하고, global target은 나머지를 집계합니다. 한 번의 로드가 둘 이상의 target에 집계될 수 있습니다. Codex는 target의 폴더가 아니라 skill의 실제 폴더를 기록하므로, 같은 source에 연결된 두 Codex target은 모두 그 로드를 집계하고, `codex`와 `universal`(둘 다 `~/.agents/skills`)처럼 폴더를 공유하는 target도 그 폴더에서의 로드를 모두 집계합니다. 이런 target은 각각 다른 target을 **Also counted for** 아래에 표시하며, 터미널 UI의 skill 상세 정보와 대시보드 표 아래의 안내도 마찬가지입니다. 이들의 횟수를 더하면 해당 로드를 두 번 세게 됩니다.
- `universal`(`~/.agents/skills`)처럼 도구 자체가 읽을 수 있는 로그를 보관하지 않는 target에는 그 폴더를 읽는 위 도구들의 로드가 표시됩니다. `~/.agents/skills`를 읽는 도구는 Codex, Pi, OMP이며 Claude Code는 읽지 않습니다. 이 도구들의 두 번째 계정을 별도의 target으로 설정했다면 그 로그도 집계됩니다. 같은 폴더를 읽는 Cursor 같은 도구는 `analyze`가 읽을 수 있는 로그를 보관하지 않으므로 그 로드는 집계되지 않고, 그 도구만 쓰는 skill은 사용하지 않은 것으로 표시됩니다. 이런 target은 `by_user`와 `by_agent`를 구분하지 않으며, 미사용 줄에는 로그를 읽은 도구가 표시됩니다(`from omp, pi logs`). 대시보드의 **Context** 페이지에서는 표 아래 안내에 그 도구들의 로고가 표시됩니다.
- 로그는 도구가 보관하는 기간까지만 거슬러 올라갑니다. Claude Code는 기본적으로 30일이 지난 transcript를 삭제합니다.
- `--session-dir`, 또는 상대 경로나 프로젝트 수준의 `sessionDir`로 저장된 Pi 세션은 Skillshare가 그 폴더를 알 수 없으므로 읽지 않습니다.
- 지난 30일 동안 세션이 없는 target은 사용량을 전혀 표시하지 않습니다. "데이터 없음"은 "사용하지 않음"이 아니기 때문입니다. 이 도구들 중 어느 것도 읽지 않는 target(예: Cursor의 `~/.cursor/skills`)은 이전과 동일하게 표시됩니다.
- `analyze`가 읽을 수 없는 로그는 데이터 없음으로 처리됩니다. 이 때문에 명령이 실패하는 일은 없습니다.

텍스트 출력에서는 사용하지 않는 skill이 있는 target에 한 줄이 더 추가되며, `--verbose`는 나열하는 각 skill에 횟수를 덧붙입니다:

```
claude · 16 skills
  Always loaded        ~1,132 tokens
  On-demand max        ~163,826 tokens
  Not used in 30 days  9 skills, ~669 tokens

  Largest descriptions
    browser-agent  ~243 tokens · not used
    code-review    ~37 tokens · 14 uses
```

TUI에서는 선택한 skill의 세부 정보에 **Used** 줄이 추가됩니다. dashboard에서는 Context 페이지에 "최근 30일" 열, 사용하지 않는 skill의 수, "사용 안 함" 필터가 추가됩니다. **최근 30일**을 선택하면 사용 횟수로, **필요 시**를 선택하면 본문 토큰 수로 정렬합니다. 같은 열 제목을 다시 선택하면 오름차순과 내림차순이 전환됩니다. 사용 횟수로 정렬할 때 사용량 데이터가 없는 skill은 항상 마지막에 표시됩니다.

## Interactive TUI

TTY에서 `analyze`는 한 번에 하나의 target을 보는 대화형 화면을 엽니다. 왼쪽에는 토큰 사용량 순으로 정렬된 skill, 오른쪽에는 선택한 skill의 토큰 내역, lint 문제, 설명이 표시됩니다. skill을 열면 front matter를 포함한 파일 원문이 표시되어 lint 문제와 바로 대조할 수 있습니다. 키는 화면 아래쪽에 표시됩니다. 일반 텍스트로 보려면 `--no-tui`를 사용하세요. [공유 지침 파일](#shared-instruction-files)은 TUI를 닫은 뒤에 출력됩니다. TUI는 MCP 도구 정의를 표시하지 않으므로, 이를 보려면 `--no-tui` 또는 `--json`을 사용하세요.

### Color Coding

토큰 소비량 수준은 target별 동적 백분위 임계값을 사용합니다:

| Color | Meaning |
|-------|---------|
| 🔴 Red | P75 이상 (상위 25% 소비자) |
| 🟡 Yellow | P25–P75 (중간 50%) |
| 🟢 Green | P25 미만 (하위 25%) |

## Example Output

### Default (--no-tui)

```
claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Add -v for the 10 largest descriptions
```

### 공유 지침 파일 {#shared-instruction-files}

`--filter` 없이 실행하면 [공유 `AGENTS.md`](/docs/how-to/daily-tasks/sharing-instructions) 파일의 추정 토큰 수도 표시합니다. 먼저 target 연결 여부와 관계없이 모든 공유 파일을, 이어서 각 target에 연결된 파일을 나열합니다:

```
All shared instruction files
  house     ~412 tokens
  go        ~380 tokens
  notes     ~95 tokens

Shared instruction files
  claude    ~412 tokens
    house   ~412 tokens
    go      ~380 tokens (drift, not in total)
```

target의 합계에는 동기화된 파일만 포함되며, 나머지는 상태가 함께 표시됩니다. 프로젝트에서 import 줄, 링크 또는 대체 읽기로 `./AGENTS.md`를 읽는 target에는 그곳에 둔 파일도 포함되며, 양쪽에 둔 파일은 한 번만 집계합니다. 소스를 읽을 수 없는 파일은 숫자 없이 상태만 표시됩니다. target 자체의 지침 내용, 공유 파일이 import하는 파일, rules 폴더는 집계하지 않습니다. target 인수를 주면 skill이 없는 target이라도 그 target의 파일만 나열합니다. global 모드에서는 자체 target 없이 `universal`을 통해 skill을 읽는 도구(예: Codex)도 공유 파일이 연결되어 있으면 나열되지만, target 인수로 지정할 수는 없습니다.

### MCP tool definitions {#mcp-tool-definitions}

전체 source를 대상으로 한 실행(target 인수와 `--filter`가 없는 경우)은 MCP 서버의 도구 정의도 함께 추가하며, MCP target별로 집계합니다(`claude`, `codex`, `cursor` 같은 `mcp.targets` Agent이며, skill target과는 별개의 목록입니다):

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  1 MCP server not counted yet; run skillshare mcp check --live
```

집계 값은 [`mcp check --live`](/docs/reference/commands/mcp#probe-servers-live)에서 가져오며, 이 명령이 각 서버의 도구 이름, description, 입력 스키마를 추정합니다. `analyze`는 서버를 시작하지 않습니다. 어떤 live 검사로도 집계되지 않은 서버는 0이 아니라 집계되지 않음으로 표시됩니다. 집계된 서버가 하나도 없으면 `analyze`는 `MCP tool definitions have not been counted yet; run skillshare mcp check --live`를 출력합니다. 각 위치는 별도의 그룹입니다: global 목록과 각 `mcp.projects` 루트입니다. 루트의 그룹에는 그 project가 끄지 않은 global 서버도 포함됩니다. Agent가 거기서 그 서버들도 불러오기 때문입니다. 도구 정책은 적용되지 않으므로 합계는 상한값입니다. 경고에는 [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget)를 사용합니다.

### Verbose

```
skillshare analyze --verbose

claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Largest descriptions
    my-big-skill   ~180 tokens
    another-skill  ~120 tokens
    …
```

### Single Target

target 이름을 전달하면 자동으로 verbose 출력이 활성화됩니다:

```bash
skillshare analyze claude
```

### Filter by Group

```bash
# See total token cost of all frontend skills
skillshare analyze claude --json --filter frontend

# Pre-populate the search box in TUI
skillshare analyze --filter marketing
```

## Options

| Flag | 설명 |
|------|-------------|
| `[target]` | 단일 target의 상세 정보 표시 (자동으로 verbose 활성화) |
| `--verbose`, `-v` | target별 상위 10개 가장 큰 description 표시 |
| `--no-tui` | interactive TUI 비활성화, 일반 텍스트 출력 |
| `--project`, `-p` | 프로젝트 레벨 skill 분석 (`.skillshare/`) |
| `--global`, `-g` | 전역 skill 분석 (`~/.config/skillshare`) |
| `--filter <text>` | 이름/경로 부분 문자열로 skill 필터링 |
| `--fail-on <severity>` | `error` 또는 `warning` 이상의 lint 문제가 있는 skill이 있으면 종료 코드 1로 종료; TUI를 열지 않음 |
| `--json` | JSON으로 출력 (스크립팅/CI용) |
| `--help`, `-h` | 도움말 표시 |

`--fail-on`은 `.skillignore`로 비활성화되지 않은 소스의 모든 skill을 검사하며, 어떤 target에도 도달하지 않는 skill도 포함합니다. target 인수를 주면 해당 target의 skill을 검사하고, `--filter`는 두 경우 모두 대상을 좁힙니다. 일반 텍스트 출력에는 실패 원인이 된 문제가 나열됩니다. `--json`에서는 출력이 그대로이고 종료 코드만 달라집니다.

:::tip Auto-detection
`--project`와 `--global` 모두 지정하지 않으면, skillshare는 자동으로 감지합니다: 현재 디렉터리에 `.skillshare/config.yaml`이 존재하면 프로젝트 모드가 기본값이 되고, 그렇지 않으면 전역 모드가 기본값이 됩니다.
:::

## JSON Output

```bash
skillshare analyze --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "skill_count": 7,
      "always_loaded": {
        "chars": 1448,
        "estimated_tokens": 362
      },
      "on_demand_max": {
        "chars": 88,
        "estimated_tokens": 22
      },
      "skills": [
        {
          "name": "my-skill",
          "description_chars": 180,
          "description_tokens": 45,
          "body_chars": 400,
          "body_tokens": 100,
          "usage": {
            "count": 14,
            "by_user": 2,
            "by_agent": 12,
            "last_used": "2026-11-27T08:13:20Z"
          },
          "lint_issues": [
            {
              "rule": "no-trigger-phrase",
              "severity": "warning",
              "category": "format",
              "message": "Description lacks trigger phrases (e.g. 'Use when...'); agents may not know when to invoke this skill"
            }
          ]
        }
      ],
      "usage": {
        "days": 30,
        "who": true,
        "unused_skills": 3,
        "unused_tokens": 410
      }
    }
  ]
}
```

lint 문제가 없는 skill은 `lint_issues` 필드를 생략합니다.

`usage`는 target에 [사용량 데이터](#skill-usage)가 있을 때만 포함됩니다. target에서는 지난 `days`일 동안 사용하지 않은 skill과 그 skill들이 항상 로드하는 토큰을 합산하고, 각 skill에서는 로드 횟수를 제공하며 사용하지 않은 skill은 `count: 0`입니다. `who`는 횟수가 `by_user`(사용자가 skill 이름을 입력함)와 `by_agent`(도구가 로드함)를 구분하는지를 나타내며, Claude Code의 로그만 구분합니다. `from`은 `universal`처럼 도구 자체가 로그를 보관하지 않는 target에 대해 로그를 읽은 도구를 나열합니다. target과 각 skill의 `shared`는 같은 로드 중 일부를 집계한 다른 target을 나타냅니다. `usage`가 없는 target이나 skill은 데이터가 없는 것이며, 사용하지 않은 것과는 다릅니다.

`--filter` 없이 실행하면 각 target에 연결된 [공유 지침 파일](#shared-instruction-files)과 그 `status`를 담은 `instructions`도 추가됩니다. target 인수도 없으면 모든 공유 파일을 담은 `instruction_files`도 추가됩니다. 둘 다 비어 있으면 생략되며, 소스를 읽을 수 없는 파일에는 `estimated_tokens`가 없습니다:

```json
"instructions": [
  {
    "name": "claude",
    "estimated_tokens": 412,
    "files": [
      { "name": "house", "estimated_tokens": 412, "status": "synced" },
      { "name": "go", "estimated_tokens": 380, "status": "drift" }
    ]
  }
],
"instruction_files": [
  { "name": "house", "estimated_tokens": 412 },
  { "name": "go", "estimated_tokens": 380 },
  { "name": "notes", "estimated_tokens": 95 }
]
```

전체 source 실행은 `mcp` 객체도 추가하며, MCP target이 서버를 받지 않으면 생략됩니다:

```json
"mcp": {
  "budget": 30000,
  "groups": [
    {
      "target": "claude", "agent": "claude", "tokens": 6750, "measured": 4,
      "servers": [
        { "name": "github", "tools": 26, "tokens": 3276, "checked": "2026-11-25T08:30:00Z" }
      ]
    }
  ]
}
```

`root`(`mcp.projects` 폴더)는 project 그룹에 설정됩니다. 서버가 project에서 온 경우 `project`가 있고, live 검사로 집계된 경우에만 `checked`가 있습니다. `checked`가 없으면 `tokens`는 집계 값이 아닙니다. 그룹의 `tokens`는 집계된 서버를 합산한 값이며, `measured`는 그 서버 수입니다.

## Project Mode

```bash
skillshare analyze -p                  # Interactive TUI for project skills
skillshare analyze -p --verbose        # Verbose text output
skillshare analyze -p claude           # Single target details
skillshare analyze -p --json           # JSON output
```

## Filtering

`--filter`를 사용하여 결과를 skill의 부분 집합으로 좁힙니다. 이 필터는 skill의 상대 경로(group 디렉터리를 포함)에 대해 대소문자를 구분하지 않는 부분 문자열 매칭을 수행합니다.

예를 들어, `--into frontend`로 skill을 설치했다면:
- `--filter frontend`는 `frontend/` group의 모든 skill과 일치
- `--filter react`는 경로에 "react"가 포함된 모든 skill과 일치

TUI 모드에서는 `--filter`가 필터 입력란을 미리 채웁니다. `/` 키를 사용해 대화형으로 필터링을 시작할 수도 있습니다.

JSON 모드에서는 출력에 집계된 토큰 수를 포함하는 `filtered_summary`가 포함됩니다:

```json
{
  "filter": "frontend",
  "matched_count": 5,
  "total_count": 50,
  "filtered_summary": {
    "always_loaded": { "chars": 2400, "tokens": 600 },
    "on_demand": { "chars": 8000, "tokens": 2000 },
    "total": { "chars": 10400, "tokens": 2600 }
  },
  "skills": [...]
}
```

[사용 데이터](#skill-usage)가 있는 target의 경우 출력에 `usage`도 포함되며, 일치한 skill만 집계합니다.

Web UI도 검색이나 필터가 활성화되면 동적 토큰 요약 바를 표시합니다.

## Budget Warnings

`context_budget` 임계값이 설정되어 있으면, `analyze`는 target이 예산을 초과할 경우(MCP 도구 정의는 `warn_mcp_tool_tokens`) 경고를 표시합니다. 설정 세부 정보는 [sync — Context Cost](/docs/reference/commands/sync#context-cost)를 참고하세요.

`--filter`가 없으면 텍스트 출력(`--no-tui` 또는 터미널이 없는 경우)도 [`sync`와 마찬가지로](/docs/reference/commands/sync#skill-listing-limits) target의 skill 목록이 해당 Agent 자체 한도를 넘을 때 경고하며, `--json`은 그런 target을 `skill_listing`에 나열합니다. `analyze`는 비교만 하며 Agent의 설정을 쓰지 않습니다. TUI는 열려 있는 target에 대해 키 목록 위의 안내 줄에, 대시보드의 **Context** 페이지는 그 target의 합계 위에 이 경고를 표시합니다.

## See Also

- [list](/docs/reference/commands/list) — 설치된 skill 확인
- [audit](/docs/reference/commands/audit) — 보안 위협에 대해 skill 스캔
- [tui](/docs/reference/commands/tui) — interactive TUI 켜기/끄기
