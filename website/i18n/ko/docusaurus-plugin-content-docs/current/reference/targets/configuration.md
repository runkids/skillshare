---
sidebar_position: 4
---

# Configuration

skillshare의 config 파일 참조 문서입니다.

## Overview

```text
~/.config/skillshare/
├── config.yaml          ← Configuration 파일
├── skills/              ← Source 디렉터리 (여러분의 skill)
│   ├── .metadata.json   ← Skill 메타데이터 (자동 관리)
│   ├── my-skill/
│   ├── another/
│   └── _team-repo/      ← Tracked repository
├── extras/              ← Extras source root
│   └── rules/           ← Extra 리소스 (예: rules)

~/.local/share/skillshare/
└── backups/             ← 자동 백업
    └── 2026-01-20.../
```

---

## IDE Support (JSON Schema) {#ide-support}

Config 파일에는 지원되는 에디터에서 **자동완성**, **유효성 검사**, **호버 문서**를 제공하는 YAML Language Server 지시문이 포함되어 있습니다.

`skillshare init`으로 생성된 새 config에는 이 지시문이 자동으로 포함됩니다.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
source: ~/.config/skillshare/skills
targets:
  claude:
    path: ~/.claude/skills
```

### Adding to an existing config

이 기능이 추가되기 전에 생성된 config라면, 첫 줄에 다음 주석을 추가하세요.

**Global config** (`~/.config/skillshare/config.yaml`):
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
```

**Project config** (`.skillshare/config.yaml`):
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json
```

또는 단순히 `skillshare init --force` (global) 또는 `skillshare init -p --force` (project)를 다시 실행하여 schema 주석이 포함된 config를 재생성할 수 있습니다.

### Supported editors

| Editor | Extension required |
|--------|-------------------|
| VS Code | Red Hat의 [YAML](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml) |
| JetBrains IDEs | 내장 YAML 지원 |
| Neovim | LSP를 통한 [yaml-language-server](https://github.com/redhat-developer/yaml-language-server) |

---

## Config File

**Location:** `~/.config/skillshare/config.yaml`

### Full Example

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json

# skills source 바로 아래의 디렉터리 링크 따라가기 (opt-in)
# follow_source_links: true

# 새 Target의 기본 Sync 모드
mode: merge

# 기본 Target 네이밍 (flat, standard 또는 prefixed)
# target_naming: flat

# Targets (AI CLI skill 디렉터리)
targets:
  claude:
    path: ~/.claude/skills
    # mode: merge (기본값을 상속함)

  codex:
    path: ~/.codex/skills
    mode: symlink  # 기본 모드를 재정의
    include: [codex-*] # merge/copy 모드에서만 사용

  cursor:
    path: ~/.cursor/skills
    mode: copy  # Cursor를 위한 실제 파일
    exclude: [experimental-*] # merge/copy 모드에서만 사용

  # Custom target
  myapp:
    path: ~/apps/myapp/skills

# Remote skill — install/uninstall에 의해 자동 관리됨
skills:
  - name: pdf
    source: anthropics/skills/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true

# 저장 시 $HOME → ~ 로 접기 (dotfiles 친화적)
# preserve_tilde_on_save: true

# commit/push/pull 대상 디렉터리 (skills 기본값, agents, extras, root)
# git_root: skills

sources:
  skills: ~/.config/skillshare/skills
  agents: ~/my-agents
  extras: ~/my-extras

# 동기화할 non-skill 리소스
extras:
  - name: rules
    source: ~/company-shared/rules   # extra별 선택적 재정의
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy

# Sync 중 무시할 파일
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
  - "**/*.log"
```

---

## Fields

### `source`

여러분의 skill 디렉터리 경로 (단일 진실 공급원).

```yaml
source: ~/.config/skillshare/skills
```

**Default:** `~/.config/skillshare/skills`

### `follow_source_links` {#follow_source_links}

skills source 바로 아래에 둔 symlink(Unix) 또는 junction(Windows)을 통해 skill을 발견하도록 opt-in합니다.

| Field | Type | Default | Scope |
|-------|------|---------|-------|
| `follow_source_links` | boolean | `false` | Global 및 project config |

```yaml title="~/.config/skillshare/config.yaml"
follow_source_links: true
```

기본값 `false`에서는 discovery가 첫 번째 수준의 링크를 무시하며, `skillshare doctor`는 이를 따라가지 않은 것으로 보고합니다. `true`로 설정하면 디렉터리를 가리키는 첫 번째 수준의 링크는 링크 이름을 가진 해당 디렉터리로 취급됩니다. 트리 더 깊은 곳에 있는 링크는 discovery에서 따라가지 않습니다. 이 설정은 source 루트 자체를 링크하는 것과는 별개이며, 그쪽은 opt-in 없이 이미 지원됩니다.

예를 들어, [`skillshare link`](../commands/link.md)로 기존 checkout을 source에 링크합니다:

```bash
skillshare link ~/code/dev-skills --enable
skillshare sync
```

이 명령은 `~/.config/skillshare/skills/_dev-skills`를 만들고, `--enable`을 주면 `follow_source_links: true`도 설정합니다. 아래 안전 장치가 건너뛸 대상은 거부하며, [`skillshare unlink _dev-skills`](../commands/unlink.md)로 링크를 다시 제거할 수 있습니다.

:::note 수동 링크
직접 만든 링크(`ln -s ~/code/dev-skills ~/.config/skillshare/skills/_dev-skills`)도 같은 방식으로 따라갑니다. 이 경우 안전 장치는 만든 뒤에 `skillshare doctor`에서만 보고됩니다.
:::

`~/code/dev-skills`에 `.git` 항목이 있으면 `_dev-skills`는 tracked repo 그룹이 되고, 그 하위 항목들이 skill로 발견됩니다. sync는 다른 skill과 마찬가지로 이를 링크하거나 복사합니다. symlink 모드에서는 실제 checkout에서 편집한 파일이 target에 즉시 반영되며, copy 모드에서는 sync를 한 번 더 실행해야 합니다.

`.git` 파일이 있는 Git worktree와 submodule도 체크아웃입니다. `update --all`은 이들을 건너뛰며 대시보드는 업데이트를 거부합니다.

:::warning update는 실제 checkout을 변경합니다
`skillshare update _dev-skills`는 격리된 후보를 준비하고 audit한 뒤 승인된 revision을 `~/code/dev-skills`에 게시합니다. 거부하면 실제 checkout은 변경되지 않습니다. `skillshare update _dev-skills --force`는 후보를 게시할 때만 커밋하지 않은 변경 사항을 버립니다. `skillshare update --all`은 `--force`를 지정해도 따라간 링크를 경고와 함께 건너뛰므로, 이름을 지정해 update하세요. `skillshare install <url> --track --update`는 여전히 커밋하지 않은 변경이 있는 연결된 체크아웃을 거부합니다. 먼저 커밋하거나 stash하세요. 대시보드는 강제 재시도를 포함해 연결된 Git 체크아웃을 업데이트하지 않습니다. 사용자가 직접 관리합니다.
:::

#### 안전 장치 {#safety-guards}

- source 루트 또는 그 상위 디렉터리를 가리키는 링크는 건너뜁니다.
- sync target과 겹치는 링크는 건너뜁니다. 이는 링크 텍스트로 판단하므로, target 디렉터리가 아직 존재하지 않는 경우에도 적용됩니다.
- 대상이 없거나 읽을 수 없는 링크는 경고와 함께 건너뜁니다. 대상이나 그 하위 디렉터리를 순회하는 중 읽기에 실패해도, 일부 skill이 이미 발견되었더라도 해당 링크를 사용할 수 없는 것으로 처리합니다. 그 실행에서는 **pruning, orphan 복사본 삭제, 메타데이터 삭제를 전혀 수행하지 않습니다**. 링크 안의 skill과 이름이 같은 skill은 그 실행에서는 겹치지 않는 것처럼 보이므로 자기 이름을 쓰고, 링크가 돌아오면 전체 경로 이름으로 돌아갑니다. copy 모드에서는 그때마다 다시 복사됩니다. 마운트되지 않은 외장 드라이브는 안전합니다. 다시 마운트하고 sync를 다시 실행하세요. `skillshare doctor`는 그 source 링크 뒤에 있는 dangling target 링크를 prune할 깨진 링크가 아니라, 해당 source 링크를 기다리는 중으로 표시합니다. 이 분류는 링크에 저장된 경로를 사용하므로 `target_naming: standard`에서도 동작합니다.
- 파일을 가리키는 링크(예: 공유 `.skillignore`)는 디렉터리 링크가 아닙니다. 일반 항목으로 남으며 pruning에 영향을 주지 않습니다.

#### discovery의 판단 방식 {#how-discovery-decides}

source를 읽는 모든 명령(`list`, `sync`, `update`, `status`, 대시보드)은 하나의 공유 walker를 통해 source를 순회합니다. 첫 번째 수준의 각 항목에 대해 다음과 같이 판단합니다:

```mermaid
flowchart TD
    A[skills source 아래의 첫 번째 수준 항목] --> B{symlink 또는 junction인가?}
    B -- 아니오 --> C[일반 디렉터리 또는 파일]
    B -- 예 --> D{follow_source_links가 켜져 있는가?}
    D -- 아니오 --> E[무시됨; doctor가 따라가지 않은 것으로 보고]
    D -- 예 --> H{링크가 source 루트 또는 그 상위를 가리키는가?}
    H -- 예 --> I[경고와 함께 건너뜀: 순환]
    H -- 아니오 --> J{링크가 sync target 안쪽이나 주변을 가리키는가?}
    J -- 예 --> K[경고와 함께 건너뜀: target 겹침]
    J -- 아니오 --> F{대상이 존재하는가?}
    F -- 아니오 --> G[경고와 함께 건너뜀; 이 실행에서는 아무것도 삭제하지 않음]
    F -- 예 --> N{대상이 디렉터리인가?}
    N -- 아니오 --> O[일반 항목, 예를 들어 공유 파일에 대한 링크]
    N -- 예 --> R{대상을 읽을 수 있는가?}
    R -- 아니오 --> G
    R -- 예 --> L[링크 이름을 가진 디렉터리로 취급, 한 수준만]
    L --> M[skill은 source/_dev-skills/foo 같은 논리 경로를 유지]
```

#### 외장 드라이브의 Skills {#skills-on-an-external-drive}

외장 드라이브에 checkout을 두고 source에 링크합니다:

```bash
skillshare link /Volumes/Work/dev-skills --enable
skillshare sync
```

드라이브가 마운트되어 있는 동안 `_dev-skills`는 다른 tracked repo 그룹과 똑같이 동작합니다. 마운트되어 있지 않을 때는:

- `list`, `sync`, `status`, `update --all`, `audit`, 대시보드는 링크를 건너뛰고 그 이름을 담은 경고를 하나 출력합니다. `sync --json`은 이를 `warnings`에 나열하고, `audit --format json`은 이를 `warnings`에 나열하면서 `incomplete: true`를 설정하므로, 자동화에서 부분 실행과 완전한 실행을 구분할 수 있습니다.
- 그 실행에서는 **아무것도 삭제하지 않습니다**: 드라이브에서 온 target 링크와 복사본은 그대로 유지되고, orphan 복사본은 정리되지 않으며, 해당 skill의 install 메타데이터도 보존됩니다. 사용할 수 없는 링크는 인벤토리가 불완전하다는 뜻이지 skill이 제거되었다는 뜻이 아니기 때문입니다.
- symlink 모드에서는 target 링크가 마운트되지 않은 경로를 가리키므로, 드라이브가 돌아올 때까지 AI 도구가 해당 skill을 읽을 수 없습니다. copy 모드에서는 복사본이 계속 동작합니다.
- `skillshare doctor`는 해당 target 링크를 source 링크를 기다리는 중으로 경고 수준에서 표시하며, prune을 제안하지 않습니다.
- 다시 등록할 것은 없습니다. 드라이브를 마운트하고 `skillshare sync`를 다시 실행하세요.

마운트 경로는 세션 간에 동일하게 유지되어야 합니다. macOS에서는 `/Volumes/<name>`이므로 볼륨 이름을 고정하세요. Windows에서는 연결할 때마다 드라이브 문자가 바뀌면 junction이 잘못된 위치를 가리키게 되므로, 디스크 관리에서 고정 문자를 할당하거나 마운트된 폴더 경로를 대신 사용하세요.

#### 빈 source 폴더 {#empty-source-folders}

드라이브는 source 폴더 자체나 `skills/nas/`처럼 그 안의 폴더에 마운트할 수도 있습니다. 마운트되어 있지 않으면 그 폴더는 그대로 있지만 비어 있습니다. `sync`는 이를 직접 손으로 삭제한 skill, agent, extras 파일과 구분할 수 없으므로, 빈 source 폴더를 가리키는 target 링크와 복사본을 유지하고 해당 폴더 이름을 담은 경고를 출력합니다:

```text
! claude: kept 2 skills from /Users/me/skills/nas, which is empty: if its drive is not connected, connect it and sync again; if you deleted the skills on purpose, delete that folder too, or sync with --force
```

- 나머지는 평소대로 sync되며, 다른 orphan은 계속 prune됩니다. skill과 agent의 경우 `diff`와 대시보드의 Sync 페이지에도 그 폴더 이름이 표시됩니다. `doctor`는 해당 링크를 경고로 나열합니다(복사본은 제외하며, extras는 target 폴더 바로 아래의 링크만 해당).
- source 안의 빈 폴더에 있던 skill의 경우, install 메타데이터와 프로젝트의 `skills:` 항목도 유지됩니다.
- `skillshare uninstall`, `skillshare move`, `skillshare update --prune`은 작업 결과 비게 된 폴더를 제거하므로, 다음 `sync`는 평소대로 prune합니다. 링크된 폴더나 실제 마운트 지점은 비어도 제거할 수 없으므로, 이때는 `uninstall` 출력의 안내대로 `sync --force`를 사용하세요. `skillshare uninstall agents`와 memory 노트의 삭제 및 이동도 비게 된 폴더를 제거합니다. 마지막 memory 노트를 삭제한 뒤에는 `sync extras --force`를 실행하세요. 폴더의 마지막 파일을 직접 삭제했다면 그 폴더도 삭제하세요.
- `sync --force`는 skill만 다룹니다. agent에는 `sync agents --force`, extras에는 `sync extras --force`, 전체에는 `sync --all --force`를 사용하세요. 각 명령은 target에서 수정한 파일이나 source의 것과 같은 이름으로 target에 추가한 파일도 교체합니다.
- source 폴더 전체를 링크하는 symlink mode에서는 source 바로 아래에 빈 폴더가 하나라도 있으면 `target remove`가 실행을 거부합니다. 더 이상 쓰지 않는 폴더를 삭제하거나, 나머지 skill을 다시 복사하는 `--force`를 추가하세요.
- 숨김 파일이라도 파일이 하나라도 있는 폴더는 비어 있는 것이 아닙니다.
- 권한 등의 이유로 읽을 수 없는 폴더도 target 링크와 복사본, install 메타데이터를 유지합니다. skill과 복사된 agent의 경우 경고에 `which cannot be read`라고 표시됩니다. 폴더에 무엇이 있는지 알 수 없으므로 `--force`를 사용해도 제거하지 않습니다. 읽을 수 있게 한 뒤 다시 sync하거나, 더 이상 쓰지 않는 폴더라면 삭제하세요.
- `copy` mode의 extra는 원래 prune되지 않으므로 달라지지 않습니다. 파일 링크를 사용할 수 없어 복사되는 flatten extra는 source 폴더 전체가 비어 있을 때만 파일을 유지합니다.

#### 링크를 통한 쓰기 {#writes-through-the-link}

링크 뒤에 있는 skill에 대한 쓰기는 실제 checkout에 반영됩니다. 대시보드에서 내용을 편집하거나, `skillshare install --into _dev-skills`를 실행하거나, 링크된 디렉터리 안의 일반 skill을 교체하는 것은 모두 `~/code/dev-skills`를 변경합니다. `skillshare uninstall _dev-skills/<child>`는 그 하위 항목을 실제 checkout에서 휴지통으로 이동합니다. `skillshare unlink _dev-skills`는 링크 항목만 제거하며 실제 checkout은 결코 제거하지 않습니다. 휴지통에는 링크가 나열되고 `restore`는 링크를 다시 만듭니다. `skillshare trash restore _dev-skills/<child>`는 같은 정책에 따라 하위 항목을 실제 checkout에 되돌려 놓으며, checkout 아래에 다른 곳으로 이어지는 중첩 링크가 있으면 복원은 실패하고 휴지통 항목은 유지됩니다. checkout을 벗어나는 경로(`..`, 또는 바깥으로 이어지는 중첩 링크)는 여전히 거부됩니다.

링크된 폴더 바로 아래에 `SKILL.md`가 있는 경우도 같습니다. 해당 루트 skill의 `uninstall`은 거부됩니다. 대시보드의 **Unlink** 또는 `skillshare unlink _dev-skills`로 대상을 변경하지 않고 링크만 제거하세요.

대시보드의 **Remove the targets limit**이 frontmatter를 쓸 때도 같은 쓰기 경계가 적용됩니다. 중첩된 `SKILL.md` 링크는 대상을 변경하지 않고 거부하며, 나머지 Skill은 계속 업데이트됩니다.

따라가는 링크 내부의 Skill을 교체할 때는 교체가 성공할 때까지 기존 Skill을 보존하고, 복사가 실패하면 복원합니다. 가져오는 콘텐츠의 링크는 실제 파일이나 디렉터리로 복사하며, 대상이 없는 링크는 건너뜁니다.

Skill을 다른 파일시스템의 trash로 옮길 때 내부 파일 및 디렉터리 링크는 원래 대상 문자열을 가진 링크로 보존됩니다. 링크 대상은 복사하거나 삭제하지 않습니다. Windows에서는 junction이 junction으로 유지되므로 개발자 모드가 필요 없습니다.

`--group`은 `update`와 `check`에서 링크 이름을 받습니다(`skillshare update --group _dev-skills`). `_dev-skills/sub`처럼 링크 아래에 중첩된 그룹은 `--group`에서 받지 않으므로, 대신 skill 이름을 지정하세요. `skillshare uninstall --group _dev-skills`는 실제 checkout을 비워 버리기 때문에 거부됩니다. 링크를 제거하려면 `skillshare unlink _dev-skills`를 사용하고, 휴지통으로 보낼 skill은 이름을 지정하세요.

Unix에서 source repo를 commit하면 checkout의 파일이 아니라 링크 항목 자체, 즉 보통 머신 로컬 절대 경로인 링크의 대상 텍스트가 stage됩니다. skills 디렉터리의 `.gitignore`에 `/_dev-skills`를 추가하세요. `skillshare commit`, `push`, `init`은 링크가 stage될 때 경고를 출력합니다.

#### Windows

디렉터리 junction이 의도된 방식입니다. `skillshare link D:\code\dev-skills`는 junction을 만들며, 개발자 모드나 관리자 권한이 필요 없습니다. junction을 만들 수 없을 때만 디렉터리 symlink로 대체합니다. junction을 직접 만들려면:

```powershell
cmd /c mklink /J "%APPDATA%\skillshare\skills\_dev-skills" "D:\code\dev-skills"
```

드라이브 문자는 안정적으로 유지되어야 합니다. `ai_docs/tests/windows_follow_source_links_runbook.md`로 Windows 11 ARM64에서 검증되었습니다.

### `mode`

모든 Target에 대한 기본 Sync 모드.

```yaml
mode: merge
```

| Value | Behavior |
|-------|----------|
| `merge` | 각 skill이 개별적으로 symlink됨. 로컬 skill이 보존됨. **(기본값)** |
| `copy` | 각 skill이 실제 파일로 복사됨. symlink를 따라갈 수 없는 AI CLI에 적합. |
| `symlink` | Target 디렉터리 전체가 하나의 symlink가 됨. |

### `target_naming`

merge/copy Sync를 위한 기본 Target 네이밍 전략.

```yaml
target_naming: flat
```

| Value | Behavior |
|-------|----------|
| `flat` | 중첩된 skill이 `__` 구분자로 평탄화됨 (예: `frontend__dev`). **(기본값)** |
| `standard` | SKILL.md의 `name` 필드를 그대로 사용 (예: `dev`). [Agent Skills spec](https://agentskills.io/specification)을 따름. |
| `prefixed` | Copy mode 전용. `standard`와 같지만(`name:`이 폴더 이름과 같을 필요는 없음) tracked repo 안의 skill은 `<repo>-<name>`으로 이름이 지정되며, 복사본의 폴더 이름과 `name:` 모두 해당됩니다(예: `_mattpocock-skills`의 `prototype` → `mattpocock-skills-prototype`). 다른 skill은 이름을 그대로 유지합니다. [Target Naming](/docs/understand/sync-modes#target-naming) 참고. |

merge 또는 symlink mode에서 `prefixed`로 결정되는 target은 검증에 실패하며 sync에서 건너뛰어집니다. 링크는 source를 가리키고, 그곳의 `name:`은 바꿀 수 없기 때문입니다.

모든 naming에서 `include` / `exclude`는 계속 flat 이름(`frontend__dev`)을 기준으로 매칭하므로, `standard`에서는 filter 이름과 `sync`가 만드는 폴더 이름이 다릅니다. [include / exclude](#include--exclude-target-filters) 참고.

### `targets`

동기화 대상이 되는 AI CLI skill 디렉터리.

```yaml
targets:
  <name>:
    path: <path>
    mode: <mode>  # 옵션, 기본값을 재정의
    include: [<glob>, ...]  # 옵션, merge/copy 모드에서만 사용
    exclude: [<glob>, ...]  # 옵션, merge/copy 모드에서만 사용
```

**Example:**
```yaml
targets:
  claude:
    path: ~/.claude/skills

  codex:
    path: ~/.codex/skills
    mode: symlink

  custom:
    path: ~/my-app/skills
```

#### Another account of an Agent {#agent-config-dir}

target은 내장 Agent의 두 번째 config 디렉터리일 수 있습니다. `CLAUDE_CONFIG_DIR`로 시작한 Claude Code, `CODEX_HOME`을 쓰는 Codex, `OPENCODE_CONFIG_DIR`을 쓰는 OpenCode, `PI_CODING_AGENT_DIR`을 쓰는 Pi가 그렇습니다. Agent와 디렉터리를 지정하면 skills와 agents 경로는 그에 따라 정해집니다.

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work   # skills는 ~/.claude-work/skills로, agents는 ~/.claude-work/agents로
  codex-work:
    agent: codex
    config_dir: ~/.codex-work    # skills는 ~/.codex-work/skills로
```

Codex는 공유되는 `~/.agents/skills`도 읽지만, 계정은 자기 디렉터리만 소유하므로 그 skill은 `<config_dir>/skills`로 갑니다. Pi와 OMP도 같은 방식입니다. Claude, OpenCode, Muse는 agents 디렉터리도 가집니다.

| Field | Description |
|-------|-------------|
| `agent` | 내장 Agent. `claude`(`CLAUDE_CONFIG_DIR`), `codex`(`CODEX_HOME`), `opencode`(`OPENCODE_CONFIG_DIR`), `pi` 또는 `omp`(둘 다 `PI_CODING_AGENT_DIR`), `muse`(Muse가 `$XDG_CONFIG_HOME/muse`로 읽는 디렉터리이므로 `~/.muse-work/muse`처럼 이름이 `muse`인 폴더) |
| `config_dir` | 해당 계정의 config 디렉터리. 절대 경로이거나 `~`로 시작해야 하고, Agent의 기본 디렉터리가 아니어야 하며, 하나의 target만 사용 |
| `cli` | 선택 사항. 이 계정의 [plugin 명령](/docs/reference/commands/plugin#accounts)을 Agent 자체 대신 호환 CLI로 실행합니다(예: Pi의 `omo`). `PATH`에 있는 이름이나 절대 경로(`~`로 시작 가능). 인수 없는 실행 파일 하나만 가능하며, shell alias는 인식되지 않음 |
| `data_dir` | Muse 계정 전용, 선택 사항. 그 계정의 Muse가 `$XDG_DATA_HOME/muse`로 읽는 폴더로, [plugin](/docs/reference/commands/plugin#accounts)이 설치되는 곳입니다. 이름이 `muse`인 폴더(예: `~/.local/share/muse-work/muse`, `~/.local/share/muse`는 불가)이며 하나의 target만 사용할 수 있습니다. 없으면 그 계정에는 plugin이 없습니다 |

Agent의 명령을 그대로 따르는 호환 CLI라면 이 계정의 plugin을 실행할 수 있습니다. 예를 들어 omo는 Pi를 기반으로 합니다.

```yaml
targets:
  omo:
    agent: pi
    config_dir: ~/.omo/agent
    cli: omo
```

`cli`는 plugin을 설치하고 제거하는 프로그램만 바꿉니다. Skill, agent, MCP 서버는 이전처럼 `config_dir`에 기록됩니다.

`mode`, `include`, `exclude` 및 그 밖의 target 설정은 다른 target과 동일하게 동작합니다. 직접 작성한 `skills.path`나 `agents.path`는 파생된 경로보다 우선합니다. target 이름은 [MCP target](/docs/reference/commands/mcp#accounts)으로도 사용할 수 있습니다. 해당 리소스를 지원하는 Agent라면 [plugin target](/docs/reference/commands/plugin#accounts)이나 [hooks target](/docs/reference/commands/hooks#accounts)으로도 사용할 수 있습니다. OMP 계정은 skills, instructions, files, MCP, 네이티브 코드 hooks를 지원하며, `config_dir`이 이름 있는 profile의 agent 디렉터리 `~/.omp/profiles/<name>/agent`이면 plugin target이기도 합니다. Extensions 탭은 네이티브 모듈 목록을 보여 주며, 네이티브 버전, 파일 식별 정보, 설정 scope가 검증된 경우에만 [선택 편집](/docs/reference/commands/plugin#omp)을 제공합니다. 런타임 상태 모니터는 아닙니다.

#### 지침 파일 {#target-instructions}

skillshare는 많은 내장 target의 지침 파일(`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, ...)을
알고 있습니다. 그 밖의 도구에는 `instructions`로 도구가 읽는 파일을 알려 주면, 대시보드에서
그 파일을 보고 편집하며 [공유 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)를
연결할 수 있습니다. 여기서 설정한 값은 내장 파일을 대신합니다.

```yaml
targets:
  myagent:
    path: ~/.myagent/skills
    instructions:
      path: ~/.myagent/AGENTS.md
      import: true        # the tool follows @path lines
```

| Field | Description |
|-------|-------------|
| `instructions.path` | 도구가 읽는 파일. global config에서는 절대 경로이거나 `~/`로 시작하는 경로. 프로젝트 config에서는 `.myagent/AGENTS.md`처럼 프로젝트 루트 기준 상대 경로. 디렉터리가 아니라 파일이어야 함 |
| `instructions.import` | 도구가 `@path` 줄을 따르면 `true`. 이때 여러 공유 파일을 동시에 쓸 수 있으며, 파일마다 import 줄 하나가 추가됨. 기본값 `false`: 도구는 공유 파일 하나를 쓰며, 자체 파일 자리에 링크됨 |

대시보드는 target을 추가할 때 **사용자 지정 대상** 대화 상자에서, 또는 나중에 target의 지침 탭에서 이 필드를 작성합니다. target이 공유 파일을 사용하는 동안에는
변경하거나 제거하지 않습니다. 제거해도 파일은 삭제되지 않습니다.

#### 그 밖의 파일 {#target-files}

도구는 지침 파일 외에도 Pi의 `APPEND_SYSTEM.md` 같은 일반 파일을 읽을 수 있습니다.
대시보드는 이런 파일을 각각 target 페이지의 탭으로 보여 줍니다. skillshare는 `pi`와
`omp`에 `APPEND_SYSTEM.md`를 추가하며, `files`에는 사용자가 추가한 파일이 나열됩니다.

```yaml
targets:
  pi:
    files:
      - SYSTEM.md
      - prompts/review.md
```

각 항목은 도구 폴더 기준 상대 경로입니다. pi의 경우 global config에서는 `~/.pi/agent`(또는 `PI_CODING_AGENT_DIR`이 가리키는 폴더),
프로젝트에서는 `.pi`입니다. 항목에 하위 폴더를 쓸 수 있지만 그 폴더를 벗어날 수는 없습니다.
절대 경로, `..`, 폴더 밖을 가리키는 링크 폴더는 거부됩니다. 이 폴더는 codex의 `~/.codex`나
계정의 [`config_dir`](#agent-config-dir)처럼 도구 자체의 config 폴더이며, skillshare가 알지
못하면 skills 폴더의 상위 폴더입니다. 폴더가 홈 디렉터리나 프로젝트 루트가 되는 target에는
**+** 버튼이 없습니다.

대시보드는 탭을 추가하거나 제거할 때 이 필드를 작성합니다. 탭을 제거해도 파일은 삭제되지
않습니다.

#### Skills 끄기 {#skills-enabled}

`skills.enabled: false`는 target으로의 skill 동기화를 중지하고, skillshare는 agents, MCP 서버, 지침을 계속 관리합니다. 다른 target의 skills 폴더를 이미 읽는 도구에 사용하면 그 도구가 각 skill을 두 번 찾지 않게 됩니다.

```yaml
targets:
  pi:
    skills:
      path: ~/.pi/agent/skills
      enabled: false
```

경로, 모드, 필터는 나중에 skills를 다시 켤 때를 위해 config에 남아 있습니다. `skillshare target <name> --skills=false`로 설정하면 폴더에서 source로 향하는 링크도 함께 제거되며, `--no-skills`로 target을 추가할 수도 있습니다. [Skills 켜기/끄기](/docs/reference/commands/target#skills-off)를 참조하세요.

#### Skill 목록 한도 {#skills-listing-budget}

일부 Agent는 skill의 이름과 설명을 자체 한도까지만 모델에 보여 주고, 나머지는 알리지 않고 숨깁니다. `sync`와 `analyze`는 각 target의 목록을 그 한도와 비교합니다([sync — Skill 목록 한도](/docs/reference/commands/sync#skill-listing-limits) 참조). Agent에 이를 위한 설정이 있으면 `skills.listing_budget`으로 한도를 높일 수 있으며, `sync`가 그 값을 Agent 자체 설정에 씁니다:

```yaml
targets:
  claude:
    skills:
      listing_budget: 0.02   # 2% of the context window
  codex:
    skills:
      listing_budget: 8000   # tokens
```

| Agent | 기본 한도 | `listing_budget` 단위 | 기록 위치 |
|-------|---------------|--------------------------|------------|
| `claude` | 컨텍스트 윈도우의 1%(1M에서 30,000자, 200K에서 6,000자), 각 skill의 `description`과 `when_to_use`는 합쳐서 1,536자에서 잘림(`skillListingMaxDescChars`), `disable-model-invocation: true`인 skill은 목록에 없음 | 윈도우 대비 비율, 최대 `1` | `settings.json`의 `skillListingBudgetFraction` |
| `codex` | 컨텍스트 윈도우의 2%(272K에서 5,440 token, 500K에서 10,000 token) | token 수, `10000`까지의 정수 | `config.toml`의 `skills.max_context_tokens` |
| `universal` | Codex의 한도 (Codex는 `~/.agents/skills`를 자신의 폴더로 읽음) | `codex`와 같은 token 수 | Codex의 `skills.max_context_tokens` |
| `copilot` | 같은 폴더를 읽는 VS Code에서 15,000자 (Copilot CLI는 문서화된 한도 없음), `disable-model-invocation: true`인 skill은 목록에 없음 | 문자 수, 비교만 함 | 없음 |
| `qwen` | 8,000자 | 문자 수, 비교만 함 | 없음 |
| `antigravity` | 20,000 token, MCP 도구, 서브에이전트, 워크플로와 공유 (센 MCP 도구를 더함) | token 수, 비교만 함 | 없음 |

- 파일은 Agent의 config 디렉터리에 있습니다. `~/.claude`와 `~/.codex`, 또는 `CLAUDE_CONFIG_DIR`이나 `CODEX_HOME`이 가리키는 디렉터리입니다. [다른 계정](#agent-config-dir)의 target은 자신의 `config_dir`에 쓰며, 환경 변수가 계정의 디렉터리를 가리키는 경우 일반 target은 기본 디렉터리를 유지합니다. 환경 변수를 설정한 셸과 대시보드처럼 `sync`를 환경 변수가 있을 때와 없을 때 모두 실행하면, 키는 두 디렉터리에 모두 쓰이고, `listing_budget`을 제거할 때까지 양쪽 모두 그 값을 따릅니다. 키가 삭제된 디렉터리에는 다시 쓰지 않습니다.
- 비교에는 Agent가 적용하는 값을 사용합니다. `listing_budget`이 설정되어 있으면 그 값, 아니면 Agent의 파일에 이미 있는 값, 그것도 없으면 기본값입니다. 전역 target의 `listing_budget`은 skillshare 밖에서 설정한 값이 있으면 그 값에 양보합니다. `sync`가 그 값을 덮어쓰지 않기 때문입니다. `listing_budget`이 유효하지 않거나 codex와 universal처럼 두 target이 같은 키에 서로 다른 값을 설정한 경우에도 Agent는 자체 값을 유지합니다. 전역 `sync`는 키를 쓴 다음에 비교하고, `--dry-run`은 쓸 값과 비교합니다. `.claude/settings.json` 같은 프로젝트 안의 설정 파일은 읽지 않습니다. 윈도우에 대한 비율은 Claude Code는 1M, Codex는 272K를 기준으로 비교합니다. Claude Code의 경우 skillshare는 `description`만 기본 상한으로 셉니다.
- CLI에서든 대시보드에서든 전역 `sync`가 키를 씁니다. 프로젝트 target은 비교만 하며 Agent의 사용자 전체 설정을 바꾸지 않습니다.
- `sync`는 자신이 설정한 키만 씁니다. 주석을 포함해 파일의 나머지는 그대로 두고, 쓴 내용을 state 디렉터리 아래 `listing/state.json`에 기록합니다. 다른 사람이 설정하거나 변경한 값은 보고하고 그대로 둡니다.
- 각 쓰기 전에 `sync`는 바꾸는 값을 `listing/backups/`(파일마다 최신 20개)에 보관하고, 쓰기가 기록될 때까지 `listing/pending.json` 저널을 남기므로 중단된 쓰기는 다음 `sync`가 마무리합니다. 이 키를 쓰는 동안 다른 `sync`를 시작하면 오류로 중단됩니다. `sync` 실행 중에 키가 바뀌면 그 값은 그대로 두고 실행이 실패하므로 `sync`를 다시 실행할 수 있습니다.
- `listing_budget`을 제거하면 다음 `sync`가 키를 썼던 모든 디렉터리에서 키도 다시 제거합니다. 단, 그 사이에 키가 변경되었다면 제거하지 않습니다. `sync`가 `config.toml`에 추가한 `[skills]` 테이블은 비게 되면 함께 제거됩니다.
- `sync --dry-run`은 변경 사항을 쓰지 않고 보여 줍니다. 읽거나 쓸 수 없는 키가 있으면 sync가 실패합니다.
- 알려진 한도가 없는 Agent의 target에서는 `listing_budget`이 경고와 함께 무시되고, target은 평소처럼 sync됩니다.

### `include` / `exclude` (target filters) {#include--exclude-target-filters}

**merge 및 copy 모드**에서 어떤 skill이 동기화될지 제어하려면 Target별 필터를 사용하세요.

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

Rules:
- 매칭 대상은 Target의 flat 이름입니다 (예: `team__frontend__ui`)
- 어떤 skill에도 일치하지 않는 `include` 패턴은 보고됩니다. 그런 target은 아무것도 동기화하지 못하고 이전 패턴이 링크한 항목을 제거하기 때문입니다. `target_naming: standard`로 Target 폴더에 SKILL.md 이름만 표시되어도 filter는 flat 이름을 기준으로 합니다
- `include`가 고른 skill을 모두 제거하는 `exclude`(예: `include: [tdd]`와 `exclude: ["t*"]`)도 보고됩니다. 그런 target은 skill을 하나도 받지 못하기 때문입니다. Agent filter에는 두 경고가 모두 적용되며, `doctor`가 이를 모두 보고합니다
- `include`와 `*`로만 이루어진 `exclude` 패턴(예: `exclude: ["*"]`)을 함께 쓰면 아무것도 sync되지 않으므로 잘못된 설정입니다. `sync`는 그 target을 건너뛰고 오류를 보고하며, `status`와 `doctor`도 이를 표시합니다. `target`과 `project` 명령, target list TUI, 대시보드는 이 설정을 저장하지 않습니다. `include` 없는 `exclude: ["*"]`는 계속 사용할 수 있습니다
- `include`가 먼저 적용됨
- `include` 이후에 `exclude`가 적용됨
- 패턴 문법은 Go의 `filepath.Match` (`*`, `?`, `[...]`)를 사용
- `symlink` 모드에서는 include/exclude가 무시됨
- 이전에 동기화된 Source의 링크가 제외 대상이 되면, `sync`가 해당 Target 항목을 제거함
- Target에 이미 존재하던 로컬 non-symlink 폴더는 보존됨

#### Pattern cheat sheet

| Pattern | Matches | Typical use |
|---------|---------|-------------|
| `codex-*` | `codex-agent`, `codex-rag` | 접두사 기반 그룹화 |
| `team__*` | `team__frontend__ui` | Repo/그룹 네임스페이스 |
| `*-experimental` | `rag-experimental` | 접미사 기반 정리 |
| `core-?` | `core-a`, `core-1` | 단일 문자 변형 |
| `[ab]-tool` | `a-tool`, `b-tool` | 소규모 명시적 집합 |

#### Scenario A: include only

Target이 한정된 하위 집합만 받아야 할 때 `include`를 사용하세요.

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, shared-*]
```

Use case:
- Codex를 코딩 워크플로우에만 집중시키기
- 글쓰기/리서치 전용 skill을 이 Target에 보내지 않기

#### Scenario B: exclude only

Target이 알려진 일부를 제외한 거의 모든 것을 받아야 할 때 `exclude`를 사용하세요.

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: [*-experimental, codex-*]
```

Use case:
- 하나의 주요 Target을 폭넓게 유지
- 불안정하거나 Target 전용인 skill을 숨기기

#### Scenario C: include + exclude

폭넓게 include한 뒤 예외를 골라내고 싶을 때 둘 다 사용하세요.

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, team__*]
    exclude: [*-deprecated, team__legacy__*]
```

Evaluation order:
1. `include`와 일치하는 이름만 유지
2. `exclude`와 일치하는 항목 제거

Given source skills:
- `core-auth`
- `core-deprecated`
- `team__frontend__ui`
- `team__legacy__docs`
- `misc-tool`

Result for `cursor`:
- Synced: `core-auth`, `team__frontend__ui`
- Not synced: `core-deprecated`, `team__legacy__docs`, `misc-tool`

#### Managing filters via CLI

YAML을 직접 편집하는 대신 `target` 명령어를 사용하세요.

```bash
# Skills
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"

# Agents (agents 경로가 있는 Target에서만)
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"

skillshare sync  # 변경 사항 적용
```

중복 패턴은 조용히 무시됩니다. 잘못된 glob 패턴은 오류를 반환합니다. Agent 필터는 skill 필터와 동일한 glob 문법을 사용하지만, `merge` 및 `copy` 모드에서만 동작합니다. `symlink` 모드에서는 agents 디렉터리 전체가 하나의 단위로 링크되기 때문에 agent 필터가 무시됩니다.

전체 참조 문서는 [target command](/docs/reference/commands/target#target-filters-includeexclude)를 확인하세요.

#### Skill-level targets {#skill-level-targets}

Skill은 SKILL.md의 `metadata.targets`를 사용해 어떤 Target과 호환되는지 선언할 수 있습니다. 최상위 `targets` 필드는 이전 skill과의 하위 호환을 위해 여전히 폴백으로 지원되지만, 둘 다 있을 경우 `metadata.targets`가 우선합니다.

```yaml
---
name: claude-prompts
metadata:
  targets: [claude]
---
```

이는 config 수준 include/exclude와 함께 동작하는 **두 번째 계층**의 필터링입니다.

```
Source Skills
  │
  ├─ Config include/exclude    ← Target별, 소비자가 설정
  │
  └─ Skill targets field       ← skill별, 작성자가 설정
      │
      ▼
  Skills synced to target
```

**Evaluation order:**
1. `include` — 일치하는 이름만 유지
2. `exclude` — 일치하는 이름 제거
3. `targets` 필드 — 이 Target을 포함하지 않는 targets 목록을 가진 skill 제거

두 계층 모두 통과해야 합니다 (AND 관계). Config 필터가 항상 우선합니다 — skill이 `targets: [claude]`를 선언하더라도, config의 `exclude: [claude-*]`가 여전히 그 skill을 제외시킵니다.

**Cross-mode matching:** `targets: [claude]`는 global Target `claude`와 project Target `claude` 모두와 일치합니다. 둘 다 동일한 AI CLI를 가리키기 때문입니다. 다른 도구는 sync하는 모드에서 기본 skills 폴더가 같을 때만 일치합니다. 예를 들어 `targets: [cursor]`는 둘 다 `.agents/skills`를 사용하는 project에서는 `codex`와도 일치하지만, global에서는 일치하지 않습니다. [supported targets](/docs/reference/targets/supported-targets)를 참고하세요.

:::tip
**소비자**가 무엇을 어디로 보낼지 제어하고 싶을 때는 config 필터(`include`/`exclude`)를 사용하세요. **작성자**가 특정 AI CLI에서만 동작한다는 것을 알고 있을 때는 skill 수준의 `targets`를 사용하세요.
:::

#### Existing target entries when filters change

필터를 추가하거나 변경한 뒤 `skillshare sync`를 실행하면:

| Existing item in target | What happens |
|-------------------------|--------------|
| 필터로 제외된 Source 연결 symlink/junction | 제거됨 (링크 해제) |
| 필터로 제외된 관리형 복사본 (copy 모드) | 제거됨 |
| Target에 생성된 로컬 non-symlink 디렉터리 | 보존됨 |
| 관련 없는 로컬 콘텐츠 | 보존됨 |

### `skills`

원격으로 설치된 skill을 추적합니다. `skillshare install`과 `skillshare uninstall`에 의해 자동 관리됩니다.

```yaml
skills:
  - name: pdf
    source: anthropics/skills/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true
```

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Skill 디렉터리 이름 |
| `source` | Yes | GitHub URL 또는 로컬 경로 |
| `tracked` | No | `--track`으로 설치된 경우 `true` (기본값: `false`) |

인자 없이 `skillshare install`을 실행하면, 아직 설치되지 않은 목록의 모든 skill이 설치됩니다. 이 덕분에 `config.yaml`은 이식 가능한 skill 매니페스트가 됩니다 — 다른 머신으로 복사한 뒤 `skillshare install && skillshare sync`를 실행하면 됩니다.

`skills:` 목록은 각 `install`과 `uninstall` 작업 후 자동으로 업데이트됩니다. 수동으로 편집할 필요가 없습니다.

:::note Migrated to .metadata.json
v0.16.2부터 설치된 skill 항목이 `config.yaml`에서 별도 파일로 이동했습니다. 현재 버전에서는 모든 설치 메타데이터가 `skills/` 디렉터리 내부의 중앙화된 `.metadata.json`에 저장됩니다. 이전 형식(`registry.yaml`, skill별 `.skillshare-meta.json`)에서의 마이그레이션은 처음 실행 시 자동으로 이루어집니다.
:::

### `sources.agents` {#agents-source}

전역 설정에서 기본 경로 `~/.config/skillshare/agents/`를 바꾸려면 `config.yaml`의 `sources.agents`를 수정하세요. 이 값은 `agents_source`보다 우선합니다. 프로젝트의 기본 경로는 `.skillshare/agents/`입니다. `.skillshare/config.yaml`의 `sources.agents`로 변경할 수 있습니다.

v0.19.16부터 전역 설정은 소스별로 결정됩니다. 왼쪽 값이 비어 있지 않으면 우선하며, 없거나 비어 있으면 오른쪽의 이전 키가 적용됩니다. 기존 설정은 그대로 사용할 수 있습니다.

| 우선 | 이전 키 |
|---|---|
| `sources.skills` | `source` |
| `sources.agents` | `agents_source` |
| `sources.extras` | `extras_source` |

예를 들어 `agents_source: ~/my-agents`를 이전하려면 `skillshare init`이 만든 `sources` 블록의 다른 항목은 유지하고 아래와 같이 `agents`를 수정한 후 최상위 `agents_source`를 삭제하세요. 두 값이 모두 설정되면 `skillshare doctor`가 이전 키를 무시한다고 경고합니다.

```yaml
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/my-agents
```

Agent 파일 형식, Sync 동작, 지원되는 Target에 대한 자세한 내용은 [Agents](/docs/understand/agents)를 참고하세요.

### `projects` {#projects}

이 global 설정에서 skill과 agent를 받는 프로젝트 폴더. 폴더는 자체 `.skillshare/`가 필요 없으며, 어디서든 `skillshare sync`를 한 번 실행하면 모두 기록됩니다.

`skillshare project add`와 대시보드의 **프로젝트 추가**는 새 프로젝트를 여기에 저장하므로 이 설정을 쓰는 모든 기기에 적용됩니다. 프로젝트는 이 파일 밖, 이 기기에만 보관할 수도 있습니다. `project add --machine-local`을 지정하거나, 대시보드의 **프로젝트 추가**에서 아래쪽 **저장 위치**에서 **이 기기에만**을 고르거나, [`projects_storage`](#projects-storage)를 설정하세요. 편집과 제거는 프로젝트가 저장된 곳에서 이루어집니다. 기기 전용 프로젝트는 정규화된 루트가 같은 여기의 항목 전체를 대체하며, 서로 다른 루트의 이름은 고유해야 합니다. `project list/show`는 `origin`과 `originPath`를 포함합니다. [프로젝트 저장 위치](/docs/reference/commands/project#local-registrations)를 참고하세요.

프로젝트마다 다른 skill을 받아야 할 때 사용하세요. Global target은 이미 모든 프로젝트에 같은 세트로 도달하고, [project mode](/docs/understand/project-skills)는 팀원을 위해 설정을 프로젝트 저장소에 보관합니다. [Many Projects, One Config](/docs/how-to/recipes/many-projects-one-config#scenario)에서 세 가지를 비교합니다.

```yaml
projects:
  <folder>:                  # 절대 경로 또는 ~로 시작
    name: <name>             # 옵션, 기본값은 폴더 이름
    targets: [<target>, ...] # 이 프로젝트에서 사용하는 tool
    skills:                  # 있으면 skill 동기화, 비어 있으면 전체
      mode: <mode>
      target_naming: <flat|standard|prefixed>
      include: [<glob>, ...]
      exclude: [<glob>, ...]
    agents:                  # 있으면 agent 동기화, 비어 있으면 전체
      mode: <mode>
      include: [<glob>, ...]
      exclude: [<glob>, ...]
    git_exclude: <bool>      # 옵션, 기본값은 projects_git_exclude
    extras:                  # 옵션, 이 프로젝트에 속한 extras
      - name: <name>
        file: <file>         # 옵션, 최상위 extra와 동일
        source: <dir>        # 옵션, 기본값은 extras source 아래의 projects/<name>
        targets:             # 옵션, 기본값은 폴더
          - path: <dir>      # 폴더 기준 상대 경로 또는 절대 경로
```

**Example:**
```yaml
projects:
  ~/work/shop-web:
    targets: [claude, cursor, codex]
    skills:
      mode: copy
      include: ["frontend-*"]
    agents: {}
  ~/work/api-server:
    targets: [claude]
    skills: {}
    extras:
      - name: instructions
        file: AGENTS.md      # extras/projects/api-server/AGENTS.md에서
```

`targets`의 각 항목은 [supported target](./supported-targets.md) 이름입니다. Skillshare는 폴더 내부의 해당 tool의 프로젝트 경로에 기록합니다. 예를 들어 `claude`의 경우 `.claude/skills`와 `.claude/agents`입니다. 설정할 `path`는 없습니다.

- **공유 폴더는 한 번만 기록됩니다.** 여러 tool이 같은 프로젝트 폴더를 읽는 경우(`cursor`와 `codex` 모두 `.agents/skills`를 읽음) 하나의 sync target으로 합쳐집니다.
- **출력에 표시되는 이름.** `sync`, `status`, `diff`, `doctor`, `backup`은 프로젝트의 target을 `<name>@<target>` 형태로 표시합니다. 예: `shop-web@claude`. `name`에는 `@`, `/`, `\`를 포함할 수 없으며, 두 프로젝트가 같은 이름을 공유할 수 없습니다.
- **Agent**는 프로젝트 agent 폴더가 있는 tool에만 기록됩니다. `cursor`와 `muse`를 모두 지정하면 먼저 적은 tool의 agent 폴더에만 기록됩니다. `agents`만 있고 `skills`가 없는 프로젝트는 agent만 동기화합니다.
- **폴더가 없으면 건너뜁니다.** 전역 Skill 동기화는 없는 프로젝트 폴더 수를 경고 한 줄로 요약하며, 이동하거나 삭제한 프로젝트를 다시 만들지 않습니다. `skillshare project list`로 전체 목록을 확인하거나 `skillshare project list --json`으로 각 항목의 `missing` 필드를 읽을 수 있습니다.
- **`target`과 `collect`는 프로젝트를 건드리지 않습니다.** `skillshare target`은 `targets` 섹션만 나열하고 편집하며, `collect`는 프로젝트 자체 skill을 source로 가져오지 않습니다. [`skillshare project`](/docs/reference/commands/project)로 프로젝트를 추가·편집·동기화·제거하거나 대시보드의 **프로젝트** 페이지를 사용하세요.
- `targets` frontmatter 필드가 있는 skill은 tool을 기준으로 매칭되므로, `targets: [claude]`는 `shop-web@claude`에 도달합니다.
- **`git_exclude: true`**는 sync가 폴더에 배치한 항목을 checkout의 `.git/info/exclude`에 나열하여 이 기기의 `git status`에 나타나지 않게 합니다. [`projects_git_exclude`](#projects-git-exclude)가 켜져 있을 때 `false`는 프로젝트 하나에서만 끕니다. [sync한 파일을 git status에서 제외하기](/docs/reference/commands/project#git-exclude)를 참고하세요.
- **`extras`**는 프로젝트에 속한 [extras](#extras)이며, 최상위 extra와 필드가 같습니다. `source`의 기본값은 extras source 아래의 `projects/<name>`이고, 상대 `source`는 extras source를 기준으로 해석됩니다. `targets`의 기본값은 폴더이며, 상대 `path`는 폴더를 기준으로 해석되고 폴더 밖으로 나갈 수 없습니다. 디렉터리 extra는 폴더 자체에 `symlink` mode를 쓸 수 없습니다. 폴더가 링크로 바뀌기 때문입니다. 다른 extras와 함께(`sync --all`, `sync extras`), 그리고 프로젝트와 함께(`project sync`, `--sync`) `<name>@<extra>`(예: `api-server@instructions`)로 sync되며, extras만 선언한 프로젝트도 해당됩니다. 폴더가 없으면 아무것도 배치되지 않습니다. 프로젝트 이름을 바꾸면 `source`가 없는 각 extra에 `source: projects/<old name>`이 기록되므로, 기존 폴더를 계속 사용합니다. 나중에 다른 프로젝트에 이전 이름을 붙이면 기본값이 같은 폴더가 되므로, 서로 분리하려면 둘 중 하나에 `source`를 지정하세요. 프로젝트와 함께 이 기기의 레지스트리로 이동했다가 다시 돌아옵니다(`project localize`, `project share`). `project show`가 이를 나열하고, `project remove`는 폴더에서 이를 제거합니다. source 폴더가 프로젝트 extra의 source를 포함하는 최상위 디렉터리 extra는 그 프로젝트의 파일까지 sync하게 되므로 sync가 거부합니다. `projects`라는 이름의 최상위 extra는 둘 중 하나에 `source`를 지정하지 않으면 여기에 해당합니다. `skillshare extras`는 `<project>@<extra>`라는 이름으로, 대시보드는 프로젝트의 **Extras** 탭에서 이들을 편집하며, target 경로는 프로젝트 폴더 기준 상대 경로입니다. [프로젝트의 extra](/docs/reference/commands/extras#project-extras)를 참고하세요.

같은 폴더의 MCP 서버는 같은 폴더를 키로 하는 [`mcp.projects`](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config) 아래에 나열됩니다. `global: false`로 설정한 서버는 `use`에 나열한 폴더에서만 로드됩니다. [Share a server with chosen projects](/docs/reference/commands/mcp#share-a-server-with-chosen-projects)를 참고하세요. 단계별 설정은 [Many Projects, One Config](/docs/how-to/recipes/many-projects-one-config)를 참고하세요.

### `projects_storage` {#projects-storage}

새 프로젝트를 저장할 위치입니다.

| 값 | 효과 |
|-------|--------|
| `shared`(기본값) | 이 파일의 `projects` 아래. 이 설정을 쓰는 모든 기기에 프로젝트가 적용됩니다. |
| `machine-local` | 설정 디렉터리 밖에 있는 이 기기의 프로젝트 레지스트리. 다른 기기에는 보이지 않습니다. |

```yaml
projects_storage: machine-local
```

추가하는 폴더가 다른 기기에는 거의 없을 때 `machine-local`을 사용하세요. `skillshare project add --shared` 또는 `--machine-local`로 프로젝트 하나에 대해 이 설정을 재정의할 수 있으며, 대시보드의 **프로젝트 추가** 대화상자도 이 설정을 초기값으로 사용합니다. 기존 프로젝트는 있던 곳에 그대로 남으며, `skillshare project share` 또는 `skillshare project localize`로 옮깁니다. [프로젝트 저장 위치](/docs/reference/commands/project#local-registrations)를 참고하세요.

### `projects_git_exclude` {#projects-git-exclude}

각 프로젝트의 `git_exclude` 기본값입니다. `true`이면 sync는 모든 프로젝트 checkout에서 폴더에 배치한 항목을 해당 checkout의 `.git/info/exclude`에 나열합니다. 기본값은 `false`입니다.

```yaml
projects_git_exclude: true
```

프로젝트 자체의 `git_exclude` 또는 `skillshare project edit --git-exclude` / `--no-git-exclude`가 이 설정을 재정의합니다. [sync한 파일을 git status에서 제외하기](/docs/reference/commands/project#git-exclude)를 참고하세요.

### `extras` {#extras}

임의의 디렉터리로 동기화할 non-skill 리소스(rules, commands, prompts 등).

```yaml
extras_source: ~/my-extras            # 옵션, 전역 기본 source
extras:
  - name: rules
    source: ~/company-shared/rules    # extra별 선택적 재정의
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                 # 하위 디렉터리 파일을 평탄화하여 동기화
  - name: commands
    targets:
      - path: ~/.claude/commands
```

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Extra 식별자 |
| `source` | No | 이 extra를 위한 Custom source 디렉터리 (`extras_source`와 기본값을 재정의) |
| `file` | No | source 디렉터리에서 이 파일만 동기화: `system.md`나 `AGENTS.md` 같은 단순한 파일 이름. [single-file extras](../commands/extras.md#single-file-extras) 참고 |
| `targets` | Yes | Target 경로 목록 |
| `targets[].path` | Yes | 대상 디렉터리 |
| `targets[].mode` | No | `merge` (기본값), `copy`, 또는 `symlink`. `import`는 single-file extra 전용 |
| `targets[].as` | No | single-file extra에서 target 쪽 파일 이름 (기본값: `file` 이름) |
| `targets[].flatten` | No | `true`이면 하위 디렉터리 파일을 Target 루트로 직접 동기화 (`symlink` 또는 `file`과 함께 사용 불가) |
| `targets[].include` | 아니요 | 이 `.gitignore` 스타일 pattern과 일치하는 source 파일만 동기화 (`symlink` 또는 `file`과 함께 사용 불가). [파일 고르기](../commands/extras.md#choosing-files) 참고 |
| `targets[].exclude` | 아니요 | 이 pattern과 일치하는 source 파일을 건너뜀. `include` 다음에 적용 (`symlink` 또는 `file`과 함께 사용 불가) |

`extras_source`는 `skillshare init` 또는 첫 `extras init` 시 기본 경로(`~/.config/skillshare/extras/`)로 자동 채워집니다. 모든 extra에 custom 위치를 사용하려면 이 값을 재정의하세요.

**Source resolution** (3단계 우선순위):
1. extra별 `source` → 정확한 경로 (예: `~/company-shared/rules`)
2. `extras_source` → `<extras_source>/<name>/` (예: `~/my-extras/rules/`)
3. Default → `~/.config/skillshare/extras/<name>/`

**Sync modes:**
- `merge` (기본값) — 파일별 symlink
- `copy` — 파일별 복사
- `symlink` — 디렉터리 전체 symlink

동기화하려면 `skillshare sync extras`를 실행하거나, skill과 extras를 함께 동기화하려면 `skillshare sync --all`을 실행하세요.

:::info Both modes supported
Extras는 global mode와 project mode 모두에서 동작합니다. Project mode에서는 source가 `.skillshare/extras/<name>/`입니다.
:::

사용법에 대한 자세한 내용은 [sync extras](/docs/reference/commands/sync#sync-extras)를 참고하세요.

### `bundles` {#bundles}

독립 skill과 MCP 서버로 unpack된 Agent Plugin입니다. [`plugin unpack`](../commands/plugin.md#unpack)과 dashboard의 Plugins 페이지가 기록하며, `plugin update`와 `plugin check`가 읽습니다. project config에도 같은 키가 있으며, 이때 skill은 project의 skills source로 갑니다.

```yaml
bundles:
  - name: review-kit
    source: https://github.com/owner/review-kit.git
    source_ref: v2
    plugin: review-kit
    into: review-kit
    skills:
      include: [review, lint]
    mcp:
      exclude: []
      targets: [claude, cursor]
```

| 필드 | 필수 | 설명 |
|-------|----------|-------------|
| `source` | 예 | plugin을 읽어 올 디렉터리, `owner/repo` 또는 HTTPS Git URL |
| `name` | 아니요 | unpack한 plugin의 이름(기본값: `plugin`). 영문자 또는 숫자로 시작하고 이어서 영문자, 숫자, `.`, `_`, `-`를 쓸 수 있으며, 파일 안에서 고유해야 함 |
| `source_ref` | 아니요 | 따라갈 Git 브랜치, 태그 또는 커밋 |
| `plugin` | 아니요 | source에 plugin이 여러 개일 때 unpack할 plugin |
| `into` | 아니요 | skill을 받는 skills source의 상대 하위 디렉터리 |
| `skills` | 아니요 | skill 이름의 `include` 또는 `exclude` 목록(둘 다는 불가). `exclude: []`는 나중에 추가되는 것을 포함해 모든 skill을 선택함. `skills`를 생략하면 skill을 unpack하지 않음 |
| `mcp` | 아니요 | 서버 이름의 `include` 또는 `exclude` 목록(둘 다는 불가)과, 서버를 기록할 Agent인 `targets`. `targets`가 없으면 서버는 MCP 기본값을 따름. `targets: []`는 어느 Agent에도 기록하지 않음. `mcp`를 생략하면 서버를 unpack하지 않음 |

각 bundle이 기록한 내용(소유권, 커밋, 해시)은 이 파일이 아니라 머신 로컬 state에 보관됩니다. 파일을 직접 고치지 말고 `plugin unpack`으로 편집하세요. 잘못된 항목이 있으면 `plugin check`와 `plugin update`는 실패하고 `plugin list`는 경고하며, 모두 해당 항목을 지목합니다.

### `ignore`

스킬을 검색할 때는 `ignore` 설정이 없어도 스킬 내부의 `node_modules`를 건너뜁니다. 따라서 의존 패키지의 `SKILL.md`가 별도 스킬로 등록되지 않습니다. 의존 파일을 복사하지 않으려면 `ignore`에 `**/node_modules/**`를 유지하세요. 링크를 통해 원본 파일을 읽을 수 있으므로 `audit`는 계속 검사합니다. symlink 모드로 소스 전체를 연결하면 `analyze`와 동기화 요약은 이 중첩된 스킬도 집계하지만 별도로 설치하지 않습니다.

Sync 중 건너뛸 파일에 대한 glob 패턴. `diff`도 copy 모드 target을 비교할 때 같은 파일을 제외합니다.

```yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

**Default patterns:**
- `.DS_Store`
- `.git/`
- `__pycache__/`

뒤에 오는 `!` 패턴은 무시된 폴더 안의 파일이라도 경로를 다시 포함합니다. `docs/`와 `!docs/keep.md`를 지정하면 `docs/`에서는 `docs/keep.md`만 복사됩니다. `!*.md`처럼 고정되지 않은 부정 패턴은 무시된 모든 폴더 안의 일치하는 파일을 다시 포함하므로, sync는 해당 폴더도 탐색합니다.

### `gitlab_hosts`

중첩된 subgroup을 사용하는 self-managed GitLab 인스턴스의 호스트명. 이름에 `gitlab` 또는 `jihulab`이 포함된 호스트는 자동으로 감지됩니다 — 이 필드는 다른 custom 도메인에만 필요합니다.

```yaml
gitlab_hosts:
  - git.company.com
  - code.internal.io
```

호스트명이 여기 나열되면, `skillshare install`은 표준 `owner/repo` 두 세그먼트 분할을 가정하는 대신, 전체 URL 경로를 repository로 취급합니다 (최대 20단계까지의 중첩 subgroup 지원).

**Without `gitlab_hosts`:**
```bash
# git.company.com/team/frontend/ui → "team/frontend"를 클론, 하위 디렉터리 "ui"
skillshare install git.company.com/team/frontend/ui
```

**With `gitlab_hosts: [git.company.com]`:**
```bash
# git.company.com/team/frontend/ui → "team/frontend/ui" (전체 경로)를 클론
skillshare install git.company.com/team/frontend/ui
```

**Workaround without config:** repo 경로의 끝을 표시하기 위해 `.git`을 붙이세요.
```bash
skillshare install git.company.com/team/frontend/ui.git
```

항목은 순수 호스트명이어야 합니다 (scheme, 경로, 포트 없음). 소문자로 정규화됩니다.

#### Environment variable

Config 파일이 없는 CI/CD 파이프라인에서는 `SKILLSHARE_GITLAB_HOSTS` (쉼표로 구분)를 사용하세요.

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

Config 파일과 환경 변수가 모두 설정된 경우, 값들은 **병합**됩니다 (중복 제거). 환경 변수의 잘못된 항목은 조용히 건너뜁니다.

### `azure_hosts`

Self-hosted Azure DevOps Server 인스턴스의 호스트명. `dev.azure.com`과 `*.visualstudio.com`에 대한 내장 패턴은 항상 활성화되어 있습니다 — 이 필드는 custom 도메인을 사용하는 온프레미스 Azure DevOps Server에만 필요합니다.

```yaml
azure_hosts:
  - azuredevops.mycompany.com
```

호스트명이 여기 나열되면, `/_git/`을 포함한 URL은 Azure DevOps 파싱 로직을 통해 라우팅되어, clone URL에 `.git`을 붙이지 않고도 org, project, repo를 정확히 추출합니다.

**Without `azure_hosts`:**

```bash
# 일반 HTTPS 파싱으로 넘어감 — clone URL은
# https://azuredevops.mycompany.com/Org/Project.git (WRONG)이 됨
skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

**With `azure_hosts: [azuredevops.mycompany.com]`:**

```bash
# 올바르게 파싱됨 — clone URL은
# https://azuredevops.mycompany.com/Org/Project/_git/Repo
skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

항목은 순수 호스트명이어야 합니다 (scheme, 경로, 포트 없음). 소문자로 정규화됩니다.

#### Environment variable

CI/CD 파이프라인에서는 `SKILLSHARE_AZURE_HOSTS` (쉼표로 구분)를 사용하세요.

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com skillshare install \
  https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

### `gitea_hosts`

자체 호스팅 Gitea는 이름에 `gitea`가 포함되어도 `GITEA_TOKEN` 전송을 위해 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts)에 정확한 호스트명을 등록해야 합니다. 공급자 인증은 HTTPS 기본 포트 또는 443으로 제한됩니다.

```yaml
gitea_hosts:
  - git.company.com
```

호스트명이 여기 나열되면:

- `install`과 `update`는 해당 호스트에서 HTTPS 인증을 위해 [`GITEA_TOKEN`](/docs/reference/appendix/environment-variables#gitea_token)을 사용합니다
- Sparse checkout을 사용할 수 없거나 실패할 경우, `install`은 전체 repository를 클론하는 대신 Gitea Contents API를 통해 하위 디렉터리를 다운로드합니다. API 호출마저 실패하면 전체 클론으로 폴백합니다.

항목은 순수 호스트명이어야 합니다 (scheme, 경로, 포트 없음). 소문자로 정규화됩니다.

#### Environment variable

CI/CD 파이프라인에서는 `SKILLSHARE_GITEA_HOSTS` (쉼표로 구분)를 사용하세요.

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com skillshare install https://git.company.com/team/skills/review
```

Config 파일과 환경 변수가 모두 설정된 경우, 값들은 **병합**됩니다 (중복 제거).

### `cnb_hosts`

Self-hosted [CNB](https://cnb.cool) 인스턴스의 호스트명. `cnb.cool`은 자동으로 감지됩니다. 이 필드는 다른 도메인에서의 private 배포에만 필요합니다.

```yaml
cnb_hosts:
  - cnb.company.com
```

나열된 호스트는 HTTPS 인증에 [`CNB_TOKEN`](/docs/reference/appendix/environment-variables#cnb_token)을 사용하며, 하위 디렉터리 설치는 동일한 전체 클론 폴백과 함께 CNB contents API를 통해 이루어질 수 있습니다.

항목은 순수 호스트명이어야 합니다 (scheme, 경로, 포트 없음). 소문자로 정규화됩니다.

#### Environment variable

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com skillshare install https://cnb.company.com/team/skills/review
```

### `audit`

보안 audit 설정.

```yaml
audit:
  block_threshold: CRITICAL
  profile: default
  dedupe_mode: global
  enabled_analyzers: [static, dataflow, tier, integrity]
```

| Field | Values | Default | Description |
|-------|--------|---------|-------------|
| `block_threshold` | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO` | `CRITICAL` | `skillshare install`을 차단할 최소 심각도 |
| `profile` | `default`, `strict`, `permissive` | `default` | Audit 프로파일 사전 설정 (threshold와 dedupe의 기본값 설정) |
| `dedupe_mode` | `legacy`, `global` | `global` | 발견 항목 중복 제거 모드 |
| `enabled_analyzers` | analyzer ID 배열 | *(전체)* | 실행할 analyzer의 allowlist (생략 시 전체) |

**Profiles**는 명시적 필드 값으로 재정의할 수 있는 합리적인 기본값을 설정합니다.

| Profile | Threshold | Dedupe | Description |
|---------|-----------|--------|-------------|
| `default` | `CRITICAL` | `global` | 현재 동작과 동일 |
| `strict` | `HIGH` | `global` | 보안을 중시하는 팀을 위한 더 엄격한 차단 |
| `permissive` | `CRITICAL` | `legacy` | 권고 전용, 최소한의 차단 |

**Analyzer IDs:** `static`, `dataflow`, `tier`, `integrity`, `metadata`, `structure`, `cross-skill`

**Precedence:** CLI flag → project config → global config → profile 기본값.

- `block_threshold`는 install이 **차단**되는 시점만 제어합니다 — 스캔은 항상 실행됩니다
- 단일 install에 대해 스캔을 우회하려면 `--skip-audit`을 사용하세요
- 차단을 재정의하려면 `--force`를 사용하세요 (발견 항목은 여전히 표시됨)

### `context_budget`

토큰 예산 경고 임계값. `sync`와 `analyze` 이후 토큰 수가 예산을 초과하면 경고가 표시됩니다.

```yaml
context_budget:
  warn_always_loaded_tokens: 10000
  warn_on_demand_tokens: 100000
  warn_mcp_tool_tokens: 30000
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `warn_always_loaded_tokens` | integer | `10000` | Always-loaded 토큰이 이 값을 초과하면 경고. `0`은 비활성화 |
| `warn_on_demand_tokens` | integer | `100000` | On-demand 토큰이 이 값을 초과하면 경고. `0`은 비활성화 |
| `warn_mcp_tool_tokens` | integer | `30000` | 한 곳(global 목록 또는 각 `mcp.projects` 루트)에서 MCP target 하나(skill target이 아니라 `claude` 같은 `mcp.targets` Agent)의 MCP 도구 정의가 이 값을 초과하면 경고. 집계 값은 `mcp check --live`에서 가져오며, 아직 집계되지 않은 서버는 제외됨. `0`은 비활성화 |

생략하면 기본값(10K / 100K / 30K)이 적용됩니다. 경고를 억제하려면 `skillshare sync --quiet`를 사용하세요. 출력 형식은 [sync — Context Cost](/docs/reference/commands/sync#context-cost)를 참고하세요.

### `preserve_tilde_on_save`

`true`이면 `config.yaml`을 쓰기 전에 `$HOME` 접두사를 다시 `~`로 접습니다. Config가 dotfiles(stow, chezmoi, yadm, bare git repo)를 통해 공유될 때 유용하며, 디스크상의 config를 여러 머신에서 이식 가능하게 유지합니다.

```yaml
preserve_tilde_on_save: true
```

**Default:** `false` (기존 동작 그대로 — 경로가 절대 경로로 저장됨).

이 flag가 없으면, 저장할 때마다 `~/...` 경로가 `/home/alice/...` (확장된 형태)로 다시 쓰입니다. Config가 버전 관리되고 여러 머신에서 공유될 때, 이는 지저분한 diff를 만들고 이식성을 깨뜨립니다.

이 flag를 활성화하면, 직렬화된 YAML은 `$HOME` 아래의 모든 경로에 `~`를 사용합니다.

```yaml
# Before (기본값): 절대 경로, 머신별
source: /home/alice/.config/skillshare/skills
targets:
  claude:
    skills:
      path: /home/alice/.claude/skills

# After (preserve_tilde_on_save: true): 이식 가능
source: ~/.config/skillshare/skills
targets:
  claude:
    skills:
      path: ~/.claude/skills
```

메모리 상의 config는 영향받지 않습니다 — `Load()`는 여전히 평소처럼 `~`를 확장합니다. Home이 아닌 절대 경로(예: `/opt/shared/skills`)는 그대로 통과합니다.

:::note Global mode only
이 옵션은 global `config.yaml`에만 적용됩니다. Project config(`.skillshare/config.yaml`)는 일반적으로 상대 경로를 사용하며 tilde 접기가 필요하지 않습니다.
:::

### `git_root` {#git-root}

`skillshare commit`, `push`, `pull`이 어떤 디렉터리에서 동작할지 선택합니다.

```yaml
git_root: skills
```

| Value | Directory versioned |
|-------|---------------------|
| `skills` (기본값) | Skill source (`~/.config/skillshare/skills/`) |
| `agents` | Agent source (`~/.config/skillshare/agents/`) |
| `extras` | Extras source (`~/.config/skillshare/extras/`) |
| `root` | Config root (`~/.config/skillshare/`) — skill + agent + extras를 하나의 repo에; `config.yaml`은 자동으로 무시됨 |

**Default:** `skills`

`skillshare init --git-root <scope>`로 init 중에 설정하거나, init 요약에서 **Change settings**를 선택해 변경하세요.

#### Changing the scope after init

이미 초기화된 설정에서 헤드리스로 scope를 전환할 수 있습니다.

```bash
skillshare init --git-root <scope>   # global mode; cwd가 project라면 -g 추가
```

이 명령은 새 scope 디렉터리에 git repo를 만들고(이미 있다면 재사용), config에 `git_root`를 저장하며, 프롬프트를 표시하거나 `--remote`를 요구하지 않습니다. 기존 repo를 이동시키지 않습니다 — scope 전환은 "다른 디렉터리를 버전 관리하기 시작한다"는 의미이지, "히스토리를 이전한다"는 의미가 아닙니다.

- **Fresh history** — 위의 명령을 실행하세요. 기존 repo가 `root`에 있을 때의 `skills`처럼 scope 디렉터리가 이미 다른 repo 안에 있다면, 이 명령은 그곳에 repo를 만들지 않습니다. 이 경우 먼저 `git init`을 실행하세요.

  ```bash
  git init "<scope-dir>"
  # Git에 user.name과 user.email이 없는 경우에만 실행. 없으면 commit이 실패함
  git -C "<scope-dir>" config user.name "Your Name"
  git -C "<scope-dir>" config user.email "you@example.com"
  skillshare init --git-root <scope>
  ```

- **Keep history** — `git_root`를 repo가 있는 scope로 그대로 두거나 되돌리세요. `.git`을 다른 scope의 디렉터리로 옮기지 마세요. repo 안의 파일 경로는 scope 디렉터리를 기준으로 하므로, 옮기면 다음 `push`가 remote의 파일을 삭제하거나 이동시킵니다.

`config.yaml`에서 `git_root`를 직접 편집할 수도 있습니다. 어떤 방법으로 변경했든 `git_root`가 repo가 없는 디렉터리를 가리키는데 다른 scope 디렉터리에는 repo가 있다면, `commit`/`push`/`pull`은 "Git root mismatch" 오류를 출력합니다. 이 오류는 기존 repo를 계속 사용하기 위한 `git_root` 값을 항상 제시하고, `skillshare init --git-root <scope>`로 새 repo를 만들 수 있는 경우에는 그 명령도 제시합니다.

:::note Global mode only
`git_root`는 global mode에만 적용됩니다. Project mode는 `.skillshare/` 디렉터리를 사용하며 이 필드를 지원하지 않습니다.
:::

---

## Project Config

**Location:** `.skillshare/config.yaml` (프로젝트 루트 안)

Project config는 global config와 다른 형식을 사용합니다.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json
# project skills source 바로 아래의 디렉터리 링크 따라가기 (opt-in)
# follow_source_links: true

# Targets — 문자열 또는 객체 형태
targets:
  - claude                    # 문자열: 기본값을 가진 알려진 Target
  - cursor
  - name: custom-ide               # 객체: custom 경로와 모드
    path: ./tools/ide/skills
    mode: symlink
  - name: codex                    # 필터가 있는 객체
    include: [codex-*]
    exclude: [codex-experimental-*]

# Remote skill — install/uninstall에 의해 자동 관리됨
skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true                  # git 히스토리와 함께 클론됨

# 설치한 agent — install/uninstall에 의해 자동 관리됨
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true

# Audit — global과 동일한 필드
audit:
  block_threshold: HIGH
  profile: strict
```

### `follow_source_links` (project)

| Field | Type | Default | Scope |
|-------|------|---------|-------|
| `follow_source_links` | boolean | `false` | Project config (`.skillshare/config.yaml`) |

```yaml title=".skillshare/config.yaml"
follow_source_links: true
```

project skills source(보통 `.skillshare/skills/`) 바로 아래의 디렉터리 링크를 한 수준만 따라갑니다. global mode와 동일한 [discovery 동작, 안전 장치, 현재 제한 사항](#follow_source_links)이 적용됩니다.

### `targets` (project)

두 가지 YAML 형태를 지원합니다.

| Form | Example | When to use |
|------|---------|-------------|
| **String** | `- claude` | 알려진 Target, 기본 경로와 merge 모드 |
| **Object** | `- name: x, path: ..., mode: ..., include: [...], exclude: [...]` | Custom 경로, 모드 재정의, 또는 Target별 필터 |

Object 항목에는 프로젝트 루트 기준 상대 경로로 [`instructions`](#target-instructions)도 설정할 수 있습니다.

### `skills` (project)

[Global `skills` 필드](#skills)와 동일한 스키마입니다. `skillshare install -p`와 `skillshare uninstall -p`에 의해 자동 관리됩니다.

:::tip Portable Manifest
`config.yaml`은 global mode와 project mode 모두에서 이식 가능한 skill 매니페스트입니다. 새 머신에서 `skillshare install && skillshare sync`(또는 프로젝트에서 `skillshare install -p`)를 실행하면 동일한 설정을 재현할 수 있습니다.
:::

---

## Managing Config

### View current config

```bash
skillshare status
# Source, Targets, 모드를 표시
```

### Edit config directly

```bash
# 에디터에서 열기
$EDITOR ~/.config/skillshare/config.yaml

# 그런 다음 변경 사항을 적용하기 위해 동기화
skillshare sync
```

### Reset config

```bash
# 대상 백업에는 config.yaml이 포함되지 않습니다. 원본을 보관하고 동기화 전에 MCP, 훅, extras, 필터 설정을 복원하세요.
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

---

## Custom Audit Rules

**Location:**

| Mode | Path |
|------|------|
| Global | `~/.config/skillshare/audit-rules.yaml` |
| Project | `.skillshare/audit-rules.yaml` |

규칙은 다음 순서로 병합됩니다: **내장 → global → project**. 새 규칙을 추가하거나, 내장 규칙을 비활성화하거나, 심각도를 재정의할 수 있습니다.

```yaml
rules:
  # Custom 규칙 추가
  - id: flag-todo
    severity: MEDIUM
    pattern: todo-comment
    message: "TODO comment found"
    regex: '(?i)\bTODO\b'

  # 내장 규칙 비활성화
  - id: insecure-http-0
    enabled: false
```

| Field | Required | Description |
|-------|----------|-------------|
| `id` | Yes | 고유 규칙 식별자 |
| `severity` | Yes | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO` |
| `pattern` | Yes | 패턴 카테고리 이름 |
| `message` | Yes | 사람이 읽을 수 있는 발견 항목 설명 |
| `regex` | Yes | 매칭할 정규 표현식 |
| `exclude` | No | 라인이 이 정규 표현식에도 일치하면 매칭을 억제 |
| `enabled` | No | 내장 규칙을 비활성화하려면 `false`로 설정 |

시작 파일을 생성하려면:

```bash
skillshare audit --init-rules       # Global
skillshare audit --init-rules -p    # Project
```

전체 내용은 [audit command](/docs/reference/commands/audit)를 참고하세요.

---

## Environment Variables

| Variable | Description |
|----------|-------------|
| `SKILLSHARE_CONFIG` | Config 파일 경로 재정의 |
| `GITHUB_TOKEN` | API rate limit 문제 해결용 |

**Example:**
```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

---

## Skill Metadata

Skill을 설치하면, skillshare는 중앙화된 `.metadata.json` 파일에 해당 메타데이터를 기록합니다.

```json
{
  "version": 1,
  "entries": {
    "pdf": {
      "source": "anthropics/skills/skills/pdf",
      "type": "github-subdir",
      "installed_at": "2026-01-20T15:30:00Z",
      "repo_url": "https://github.com/anthropics/skills.git",
      "subdir": "skills/pdf",
      "version": "abc1234"
    }
  }
}
```

각 skill 항목은 다음을 포함합니다.

| Field | Description |
|-------|-------------|
| 항목 키 | Source 디렉터리 기준 Skill의 상대 경로 (예: `pdf`, `frontend/react-skill`) |
| `source` | 원래 install source 입력값 |
| `type` | Source 유형 (`github`, `local` 등) |
| `installed_at` | 설치 타임스탬프 |
| `repo_url` | Git clone URL (git source에만 해당) |
| `subdir` | 하위 디렉터리 경로 (모노레포 source에만 해당) |
| `version` | 설치 시점의 Git commit hash |

이는 `skillshare update`와 `skillshare check`가 업데이트를 어디서 가져올지 알기 위해 사용됩니다.

**이 파일을 수동으로 편집하지 마세요.**

---

## Platform Differences

### macOS / Linux

```yaml
source: ~/.config/skillshare/skills
targets:
  claude:
    path: ~/.claude/skills
```

symlink를 사용합니다.

### Windows

```yaml
source: %AppData%\skillshare\skills
targets:
  claude:
    path: %USERPROFILE%\.claude\skills
```

폴더는 NTFS junction으로 링크됩니다 (관리자 권한 불필요). 단일 파일 — `merge` 모드의 agents와 디렉터리 extras, 그리고 single-file extras — 은 파일 symlink가 필요하며, 이는 Developer Mode가 있어야 합니다. 없으면 대신 복사됩니다. [Windows 문제 해결](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)을 참고하세요.

---

## Related

- [Source & Targets](/docs/understand/source-and-targets) — 핵심 개념
- [Sync Modes](/docs/understand/sync-modes) — Merge vs copy vs symlink
- [Environment Variables](/docs/reference/appendix/environment-variables) — 모든 변수
