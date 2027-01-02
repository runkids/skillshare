---
sidebar_position: 6
---

# Agents

skill과 함께 관리되는 단일 파일 `.md` 리소스 — 동일한 sync, 감사, 생명주기를 가지지만 형태가 다릅니다.

:::tip 언제 중요한가요?
일부 AI CLI(Claude Code, Cursor, OpenCode, Augment, Copilot CLI, Droid, Junie, Muse Code, 확장을 통한 Pi)는 **skill**(`SKILL.md`를 포함하는 디렉터리)과 **agent**(독립적인 `.md` 파일)를 구분합니다. target이 agent를 지원한다면, skillshare는 단일 source of truth로부터 둘 다 관리할 수 있습니다.
:::

## Skill vs Agent

| | Skill | Agent |
|---|---|---|
| **형태** | `SKILL.md` + 선택적 파일을 포함하는 디렉터리 | 단일 `.md` 파일 |
| **이름 해석** | `SKILL.md` frontmatter의 `name` 필드 | 파일 이름 (예: `tutor.md` = "tutor"), 선택적으로 frontmatter의 `name`으로 재정의 |
| **Source 디렉터리** | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/` (`sources.agents`로 커스터마이즈 가능) |
| **Project source** | `.skillshare/skills/` | `.skillshare/agents/` |
| **Ignore 파일** | `.skillignore` | `.agentignore` |
| **Sync 단위** | 디렉터리 symlink (merge), 전체 디렉터리 symlink (symlink), 디렉터리 복사 (copy) | 파일 symlink (merge), 전체 디렉터리 symlink (symlink), 파일 복사 (copy) |
| **중첩 지원** | `path/to/skill`이 `path__to__skill`로 평탄화됨 | `dir/file.md`가 `dir__file.md`로 평탄화됨 |
| **Tracking** | 지원됨 | 지원됨 |
| **Audit** | 지원됨 | 지원됨 |
| **Collect** | 지원됨 | 지원됨 |

---

## 디렉터리 구조

### Global

```
~/.config/skillshare/
├── skills/              # Skill source (directories)
│   ├── my-skill/
│   │   └── SKILL.md
│   └── .skillignore
├── agents/              # Agent source (files)
│   ├── tutor.md
│   ├── reviewer.md
│   └── .agentignore
└── config.yaml
```

### Project

```
.skillshare/
├── skills/
│   └── api-conventions/
│       └── SKILL.md
├── agents/
│   ├── onboarding.md
│   └── .agentignore
└── config.yaml
```

### 커스텀 Source 디렉터리

global mode에서 agent source는 기본적으로 `~/.config/skillshare/agents/`입니다. 커스텀 위치를 사용하려면 `config.yaml`에 `sources.agents`를 설정하세요:

```yaml
sources:
  agents: ~/my-agents
```

전역 모드에서 `sources` 설정이 이전 키보다 우선하면 `skillshare doctor`가 경고합니다. 중첩된 값을 수정하고 중복 키를 삭제하세요. (`sources.agents` → `agents_source`)

프로젝트의 기본 경로는 `.skillshare/agents/`입니다. `.skillshare/config.yaml`의 `sources.agents`로 변경할 수 있습니다.

자세한 내용은 [Configuration — sources.agents](/docs/reference/targets/configuration#agents-source)를 참고하세요.

---

## Agent 파일 형식 {#agent-file-format}

agent는 일반 `.md` 파일입니다. frontmatter는 선택 사항입니다:

```markdown
---
name: math-tutor
description: Helps with math problems step by step
targets: [claude, cursor]   # optional — only sync to these targets
---

# Math Tutor

You are a patient math tutor. Walk through problems step by step.
```

**Agent별 targets:** 선택적인 `targets` 필드에 지정한 이름 또는 목록은 agent를 나열된 target으로 제한합니다 (`claude-code` 같은 별칭도 `claude`와 일치합니다). 도구 이름은 `claude-work`처럼 `--agent`로 추가한 그 도구의 계정과도 일치합니다. agent를 특정 계정으로 제한하려면 그 계정 target의 이름을 지정하세요. 그 밖의 target은 sync하는 모드(project 또는 global)에서 기본 agents 폴더가 나열된 target과 같을 때만 일치하며, skills 폴더만 같은 경우는 해당하지 않습니다. 생략하면 모든 곳에 sync됩니다. 다른 frontmatter 필드는 그대로 전달됩니다 — target이 [extension](#extensions)을 사용하지 않는 한 skillshare는 이를 도구 간에 변환하지 않으므로, 한 harness를 위해 작성된 agent는 다른 harness에서 이해되지 않을 수 있습니다. 동일한 agent의 harness별 변형을 나란히 유지하려면 `targets`를 사용하세요 (예: `targets: claude`인 `reviewer.md`와 `targets: [opencode]`인 `reviewer-opencode.md`).

**이름 짓기 규칙:**
- 파일 이름이 agent 이름을 결정: `tutor.md` = "tutor"
- YAML frontmatter의 선택적 `name` 필드가 파일 이름을 재정의
- 파일 이름은 문자나 숫자로 시작해야 하며, `a-z`, `A-Z`, `0-9`, `_`, `-`, `.`만 포함할 수 있음
- 최대 이름 길이: 128자

**관례적 제외 대상** — 다음 파일 이름은 discovery 중 항상 건너뜁니다:
`README.md`, `CHANGELOG.md`, `LICENSE.md`, `HISTORY.md`, `SECURITY.md`, `SKILL.md`

---

## 지원되는 Target {#supported-targets}

`agents` 경로 정의가 있는 target만 agent sync를 받습니다. 현재는 다음과 같습니다:

| Target | Global agents 경로 | Project agents 경로 |
|--------|-------------------|---------------------|
| `claude` | `~/.claude/agents` | `.claude/agents` |
| `cursor` | `~/.cursor/agents` | `.cursor/agents` |
| `opencode` | `~/.config/opencode/agents` | `.opencode/agents` |
| `augment` | `~/.augment/agents` | `.augment/agents` |
| `copilot` | `~/.copilot/agents` | `.github/agents` |
| `droid` | `~/.factory/droids` | `.factory/droids` |
| `junie` | `~/.junie/agents` | `.junie/agents` |
| `muse` | `~/.config/muse/agents` | `.agents/agents` |
| `pi` | — | `.pi/agents` |

`XDG_CONFIG_HOME`이나 `OPENCODE_CONFIG_DIR` 같은 도구 자체의 폴더 변수를 설정하면 OpenCode 등 위의 일부 `~/.config` 경로가 이동합니다. [`~/.config` 아래의 Target](../reference/targets/supported-targets.md#targets-under-config)을 참고하세요.

Pi에서 agent 파일을 읽으려면 [pi-subagents](https://github.com/nicobailon/pi-subagents/blob/f8248a7d0851df3dec8313764bd0be89d261003d/docs/agents.md#L19-L34) 같은 확장이 필요합니다. Skillshare는 확장 설치 여부와 관계없이 파일을 동기화합니다. 이 확장은 신뢰하지 않는 프로젝트의 agent를 읽지 않습니다.

`agents` 항목이 없는 target(대다수)은 skill만 받습니다.

---

## Sync 동작

Agent sync는 skill과 동일하게 세 가지 mode를 모두 지원합니다:

| Mode | 동작 |
|------|--------|
| **merge** (기본값) | 파일별 symlink. target에 있는 사용자의 agent 파일과 다른 위치의 파일을 가리키는 링크가 보존됨. Developer Mode가 없는 Windows에서는 agents를 대신 복사하며, 링크처럼 업데이트되고 정리됨 ([자세히](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)). |
| **symlink** | 전체 agents 디렉터리가 symlink됨. |
| **copy** | agent 파일이 실제 파일로 복사됨. target에 있는 사용자의 agent 파일과 다른 위치의 파일을 가리키는 링크가 보존됨. |

사용자의 파일이나 agents source 밖을 가리키는 링크가 이미 agent와 같은 이름을 쓰고 있으면, sync는 그것을 유지하고 `kept local agents`로 알립니다. `skillshare sync agents --force`로 교체할 수 있습니다. 같은 이름의 폴더에 내용이 있으면 `--force`를 써도 유지되므로 먼저 옮기세요. symlink mode에서는 다른 agents 폴더를 가리키는 링크도 똑같이 유지되며 `kept the agents folder as it is`로 알립니다. 가리키는 파일이 사라진 링크는 교체됩니다. `sources.agents` 변경 등으로 agents source가 새 폴더로 옮겨지고 이전 폴더가 그대로 남아 있으면, 이전 폴더를 가리키는 링크도 사용자의 것으로 취급되므로 `sync agents --force`를 한 번 실행하세요. [Extension](/docs/understand/agents#extensions)은 다릅니다. agent를 변환하면 출력과 이름이 같은 항목을 덮어씁니다.

```bash
# Sync skills, agents, extras, MCP, and hooks
skillshare sync --all

# Sync agents only
skillshare sync agents
```

orphan 정리도 동일하게 동작합니다 — source가 더 이상 없는 깨진 symlink나 복사된 파일이 자동으로 정리됩니다([source 폴더가 비어 있는](/docs/reference/targets/configuration#empty-source-folders) 경우 제외).

### extension으로 Agent 변환하기 {#extensions}

도구마다 agent frontmatter에 대한 합의가 없고, 일부는 Markdown을 아예 읽지 못합니다. target의 `agents` 블록에 `extension`을 설정하면 sync 중 각 agent가 transform 스크립트를 거치도록 할 수 있습니다:

```yaml
targets:
  opencode:
    agents:
      extension: opencode-agents   # implies mode: copy
  codex:
    skills:
      path: ~/.codex/skills
    agents:
      path: ~/.codex/agents
      extension: codex-agents      # tutor.md → tutor.toml
```

- `extension`은 `copy` mode를 암시합니다. `extension`이 있는 target에 `mode: merge` 또는 `mode: symlink`를 설정하면 오류입니다.
- Extension은 extras가 사용하는 것과 동일합니다: 단순 이름은 `~/.config/skillshare/extensions/`(project mode에서는 `.skillshare/extensions/`) 아래에서 해석되고, 경로는 그대로 사용됩니다. 스크립트 계약은 [Extension transforms](/docs/reference/commands/extras#extension-transforms)를 참고하세요.
- extension이 파일 확장자를 변경하면 orphan 정리도 새 이름을 따라가므로, target이 `tutor.toml`을 받으면 남아 있던 `tutor.md` 사본이 제거됩니다.
- 실패한 agent는 보고되고 기록되지 않으며, 다른 agent는 계속 sync됩니다. `.skillshare-manifest.json`에 기록된 이전 변환 결과와, merge mode에서 만든 agents source 링크는 삭제됩니다. 직접 작성하거나 수정한 파일, 기록을 남기지 않던 버전의 변환 결과처럼 그 밖의 파일은 그대로 남습니다.

웹 대시보드에서는 target의 **Agents** 탭에서 이를 설정합니다.

Agent의 `tools`가 텍스트나 목록이면(예: `tools: Read, Grep`) OpenCode가 시작되지 않을 수 있습니다. 확장 기능이 없으면 merge 및 copy 모드는 경고를 표시하고 OpenCode에서 해당 Agent를 건너뜁니다. `tools`가 매핑이거나 없는 Agent는 계속 동기화됩니다. symlink 모드는 폴더를 그대로 둡니다. 기존 링크에 호환되지 않는 파일이 있으면 merge 또는 copy로 전환한 후 다시 동기화하세요.

**`opencode-agents`**는 Claude 스타일 agent를 [OpenCode](https://opencode.ai/docs/agents/)용으로 변환합니다. OpenCode가 문서화한 필드(`description`, `mode`, `model`, `temperature`, `top_p`, `steps`, `permission`, `hidden`, `color`, `prompt`)만 유지하며, `mode`가 없으면 `mode: subagent`를 추가합니다. `provider/model-id` 형식이 아닌 `model`과 Claude의 `blue`처럼 OpenCode가 허용하지 않는 `color`는 제거합니다. OpenCode v2는 테마 색상 이름을 무시하므로 따옴표로 감싼 6자리 16진수 값을 사용하세요. OpenCode v1은 따옴표로 감싼 6자리 16진수 값(`"#FF5733"`)이나 테마 색상(`primary`, `secondary`, `accent`, `success`, `warning`, `error`, `info`)을 허용합니다. `description`이 없으면 실패합니다. Claude의 `tools:`, `disallowedTools:`, `permissionMode:` 중 하나를 설정한 agent는 추측해서 처리하는 대신 실패합니다: `permission:`과 `targets: [opencode]`를 사용하는 OpenCode 변형을 따로 작성하세요.

---

## Collect 동작

Agent collect는 skill collect와 동일한 CLI 계약을 사용하지만 `.md` agent 파일에 대해 동작합니다:

```bash
# Global
skillshare collect agents claude
skillshare collect agents --all
skillshare collect agents claude --dry-run
skillshare collect agents claude --json

# Project
skillshare collect -p agents claude
skillshare collect -p agents --all
skillshare collect -p agents --json
```

규칙:

- 기존 source agent는 기본적으로 건너뜀
- 기존 source agent를 덮어쓰려면 `--force` 사용
- `--json`은 확인 프롬프트를 건너뜀; source의 기존 agent를 덮어쓰려면 여전히 `--force` 필요
- `.agentignore` 또는 `.agentignore.local`에서 [비활성화](#agentignore)된 agent는 `--force`를 사용해도 collect되지 않습니다
- agent [extension](#extensions)이 있는 target은 변환된 파일을 보유하므로 collect 대상이 되지 않습니다: `--all`은 이를 건너뛰며, 이름을 직접 지정하면 오류입니다

---

## `.agentignore`

`.skillignore`와 동일하게 동작합니다 — sync에서 agent를 제외하는 gitignore 스타일 패턴입니다. `list`와 대시보드에는 무시된 agent도 비활성화 상태로 표시되며, `archive/`처럼 무시된 폴더 안의 모든 agent도 포함됩니다.

| 범위 | 경로 |
|-------|-------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

예시:

```gitignore
# Disable draft agents
draft-*
# Disable a specific agent
experimental-reviewer.md
```

항목을 관리하려면 `--kind agent`와 함께 `enable`/`disable`을 사용하세요:

```bash
skillshare disable --kind agent draft-reviewer
skillshare enable --kind agent draft-reviewer
```

---

## Repo에서 Agent 설치하기

저장소를 설치할 때, skillshare는 agent를 자동으로 감지합니다:

1. repo 안에서 `agents/` 관례 디렉터리를 찾음 — 그 안의 `.md` 파일(관례적 제외 대상 제외)이 agent 후보가 됨
2. repo에 `skills/`와 `agents/`가 모두 있으면 둘 다 설치됨
3. repo에 `agents/`만 있고(`SKILL.md` 마커 없음) 있으면 agent가 설치됨
4. repo에 `skills/`도 `agents/` 디렉터리도 없지만 루트에 느슨한 `.md` 파일이 있으면 — agent로 취급됨 (순수 agent repo)

### 명시적 플래그

```bash
# Install only agents from a repo
skillshare install github.com/user/repo --kind agent

# Install specific agents by name (-a shorthand)
skillshare install github.com/user/repo -a tutor,reviewer

# 같은 플래그로 로컬 폴더에서도 고를 수 있음
skillshare install ./my-pack -a tutor

# Install specific skills by name (unchanged)
skillshare install github.com/user/repo -s my-skill
```

---

## CLI 명령

agent로 범위를 좁히려면 대부분의 명령에서는 `agents` 위치 인자를, `install`, `enable`, `disable`에서는 `--kind agent`를 사용합니다:

| 명령 | 예시 | 하는 일 |
|---------|---------|--------------|
| `list agents` | `skillshare list agents` | source의 agent 목록 표시 |
| `check agents` | `skillshare check agents` | agent 무결성과 업데이트 상태 확인 |
| `audit agents` | `skillshare audit agents` | agent 보안 스캔 |
| `sync agents` | `skillshare sync agents` | agent만 target으로 sync |
| `collect agents` | `skillshare collect agents claude` | target의 로컬 agent를 source로 수집 |
| `update agents` | `skillshare update agents --all` | tracked agent repo와 메타데이터 기반 agent 업데이트 |
| `enable --kind agent` | `skillshare enable --kind agent tutor` | 비활성화된 agent 다시 활성화 |
| `disable --kind agent` | `skillshare disable --kind agent tutor` | `.agentignore`를 통해 agent 비활성화 |
| `install --kind agent` | `skillshare install repo --kind agent` | repo에서 agent만 설치 |
| `install -a` | `skillshare install repo -a tutor` | 이름으로 특정 agent(들) 설치 |

kind 필터가 없으면 위치 인자로 종류를 받는 명령(`list`, `check`, `audit`, `sync`, `collect`, `update`)은 기본적으로 **skill만** 대상으로 합니다 — skill과 agent 모두를 대상으로 하려면 `list`, `check`, `trash`, `backup`에 `--all`을 전달하고, skill, agent, extras, MCP, hooks를 함께 동기화하려면 `sync --all`을 사용하세요(plugin은 `--plugins`도 필요합니다). 반면에 `install`은 skill과 agent를 모두 자동 감지하고, `enable`/`disable`은 `--kind`를 생략하면 둘 다에 일치합니다.

---

## 데이터 흐름

```mermaid
flowchart TD
    SRC["Agent Source<br/>~/.config/skillshare/agents/"]
    DISC["AgentKind.Discover()<br/>Scan .md files, apply .agentignore"]
    SYNC["SyncAgents()<br/>merge / symlink / copy"]
    TGT_CLAUDE["~/.claude/agents/"]
    TGT_CURSOR["~/.cursor/agents/"]
    TGT_OC["~/.config/opencode/agents/"]
    PRUNE["PruneOrphanAgentLinks()<br/>Remove stale symlinks"]

    SRC --> DISC
    DISC --> SYNC
    SYNC --> TGT_CLAUDE
    SYNC --> TGT_CURSOR
    SYNC --> TGT_OC
    SYNC --> PRUNE
```

---

## Project Mode

Agent는 skill과 동일한 방식으로 project mode에서 동작합니다:

```bash
# Initialize project (.skillshare/agents/ is created with the first agent)
skillshare init -p

# Install agents into project
skillshare install github.com/user/repo --kind agent -p

# Update project agents in place
skillshare update agents --all -p

# Sync project agents
skillshare sync agents -p
```

Project agent source: `.skillshare/agents/`

### project agent를 팀과 공유하기 {#share-project-agents}

`.skillshare/`를 커밋하세요. 그 안의 두 파일이 설치한 agent를 설명하며, 둘 다 skillshare가 씁니다.

- `.skillshare/config.yaml`은 설치한 각 agent를 source와 함께 `agents:` 아래에 나열합니다.
- `.skillshare/agents.lock.json`은 각 agent의 버전을 기록합니다. skill만 담는 `skills.lock.json`과는 별개의 파일입니다.

```yaml
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true
```

project를 clone한 팀원이 받는 것:

| Agent | Git으로 함께 옴 | `skillshare install -p` |
|-------|----------------|-------------------------|
| 직접 작성한 `.md` 파일 | 예 | 할 일이 없습니다. 목록에 없습니다 |
| 설치한 agent | 예 | 파일이 없을 때만 설치합니다. `check agents -p`와 `update agents --all -p`가 동작합니다 |
| tracked agent repo | 아니요, `.gitignore` 줄이 있습니다 | 잠긴 커밋으로 clone하거나, 설치된 clone을 그 커밋으로 옮깁니다 |

`update agents --all -p`는 잠긴 버전을 이동하고, `uninstall agents -p`는 항목과 버전을 제거합니다. 팀이 설치한 agent를 편집한 내용은 유지됩니다. `update`는 그 파일을 그대로 두고, `--merge`는 upstream 변경을 병합합니다. 대시보드의 Force는 편집 내용을 덮어씁니다.

내 머신의 절대 경로에서 설치한 agent는 팀원에게 그 폴더가 없으므로 목록에 넣지 않습니다.

팀원이 agent repo를 제거해도 내 복사본은 uninstall할 때까지 남습니다. `install -p`는 그 이름을 알려 주며 다시 목록에 넣지 않습니다.

:::note v0.38.10 이하 버전도 함께 쓰는 project
해당 버전은 `agents:`를 알지 못해 `config.yaml`을 저장할 때마다 목록을 지웁니다. 목록 전체가 없으면 `skillshare install -p`와 `skillshare update agents --all -p`가 `agents.lock.json`, `.skillshare/agents/.gitignore`, agent 파일을 바탕으로 다시 쓰고 그 사실을 알려 줍니다. source가 어디에도 기록되지 않은 repo는 대신 이름을 알려 줍니다. source에서 다시 설치하거나 `skillshare uninstall agents <name> -p`로 제거하세요.
:::

global mode에서는 `skillshare install -g`가 기록된 agent와 tracked agent repo 중 없는 것을 설치합니다. [Install from Config](/docs/reference/commands/install#install-from-config-no-arguments)를 참고하세요.
