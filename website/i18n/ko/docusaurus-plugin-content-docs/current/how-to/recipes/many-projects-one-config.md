---
sidebar_position: 8
---

# Recipe: Many Projects, One Config

> 한 번의 sync로 global 설정에서 여러 프로젝트 폴더에 Skill과 MCP 서버를 보내세요.


## 시나리오 {#scenario}

`~/.claude/skills`와 같은 Global target은 모든 프로젝트에서 읽히므로, 모든 프로젝트가 같은 skill을 보게 됩니다. 그것이 원하는 바라면 이 recipe는 필요하지 않습니다.

이 recipe는 프로젝트마다 **다른** 것을 받아야 할 때를 위한 것입니다:

- 설치된 skill이 많은데 frontend 프로젝트에는 `frontend-*`만 필요합니다. 세션의 skill이 적을수록 설명에 쓰이는 context가 줄고 잘못 선택할 가능성도 낮아집니다.
- 클라이언트의 저장소처럼, 다른 곳에서는 문제없는 MCP 서버를 특정 프로젝트 하나에는 로드하면 안 됩니다.
- 프로젝트가 Skillshare 설정은 커밋하지 않으면서, skill의 실제 사본을 커밋할 수 있어야 합니다.
- 사용하는 tool이 프로젝트 내부의 폴더 하나만 읽습니다.

global 설정의 `projects`는 한 번의 동기화로 각 폴더에 개별 설정을 제공합니다.

| | Global targets | Registered projects | Project mode |
|---|---|---|---|
| **Skill을 받는 대상** | 모든 프로젝트, 동일한 세트 | 나열한 폴더들, 폴더마다 별도 세트 | 해당 프로젝트 하나 |
| **설정이 저장되는 위치** | global 설정 | global 설정 또는 이 기기에만 | 프로젝트 저장소 |
| **팀원도 받는지** | 아니요 | 아니요 | 예, clone하면 받음 |
| **프로젝트에 추가되는 파일** | 없음 | 동기화된 skill과 agent만 | `.skillshare/`와 동기화된 파일 |
| **Sync** | 어디서든 `sync` 한 번 | 어디서든 `sync` 한 번 | 각 프로젝트 안에서 `sync` |

설정이 저장소와 함께 이동해야 한다면 project mode를 선택하세요. 여러분 자신의 프로젝트, `.skillshare/`를 추가할 수 없는 클라이언트나 오픈소스 저장소, 그리고 한 번의 `sync`로 모두 업데이트하고 싶을 때는 `projects`를 선택하세요.

## 해결 방법

### Skill과 Agent: `projects`

아래 명령은 프로젝트를 global `config.yaml`의 `projects`에 저장하므로 그 파일을 쓰는 모든 기기에 적용됩니다. 이 기기에만 있는 폴더에는 `--machine-local`을 붙이세요. 이를 기본값으로 하려면 [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage)을 설정하세요. 저장된 프로젝트는 `skillshare project localize` 또는 `skillshare project share`로 옮깁니다. `origin`과 `originPath`는 `project list --json`으로 확인합니다. [프로젝트 저장 위치](/docs/reference/commands/project#local-registrations)를 참고하세요.

```bash
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents --dry-run
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents
```

```bash
skillshare sync --dry-run   # 미리보기
skillshare sync
```

- `targets`는 해당 프로젝트에서 사용하는 tool을 지정합니다. Skillshare는 각 tool의 프로젝트 경로(여기서는 `.claude/skills`와 `.agents/skills`)에 기록하므로 따로 입력할 경로가 없습니다.
- `skills`와 `agents`는 해당 부분을 켜는 스위치입니다. 비워 두면 모든 것을 동기화하며, `include`와 `exclude`로 범위를 좁힐 수 있습니다. [Filtering skills](/docs/how-to/daily-tasks/filtering-skills)를 참고하세요.
- `copy`는 실제 파일을 작성하므로 프로젝트에서 커밋할 수 있습니다. 심볼릭 링크로 충분하다면 기본값인 `merge`를 그대로 두세요.

```bash
skillshare project list --json
skillshare project edit project01 --skills-include= --skills-include 'core-*'
skillshare project sync project01 --dry-run --json
skillshare project sync project01
```

[`skillshare project`](/docs/reference/commands/project)로 프로젝트를 추가·편집·동기화·제거하거나 대시보드의 **프로젝트** 페이지를 사용하세요. 모든 필드는 [`projects`](/docs/reference/targets/configuration#projects)를 참고하세요.

### MCP 서버: `mcp.projects`

MCP 서버는 각 Agent의 자체 설정 파일에 작성되므로, 경로가 아니라 프로젝트 폴더 단위로 나열합니다:

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [opencode]
  projects:
    ~/work/project01:
      servers:
        context7:            # 다른 곳에서는 로드되고, 여기서만 꺼짐
          disabled: true
          targets: [opencode]
```

```bash
skillshare sync mcp --dry-run   # 모든 파일 미리보기
skillshare sync mcp
```

서버를 한 번 정의하고 선택한 프로젝트에서만 로드하려면, `global: false`로 표시하고 `use`에 나열하세요:

```yaml
mcp:
  targets: [claude]
  servers:
    internal-docs:
      global: false          # root가 사용하지 않으면 어떤 project에도 로드되지 않음
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
```

`internal-docs`를 한 번 수정하면 다음 `skillshare sync mcp`에서 두 프로젝트가 모두 갱신됩니다. 대시보드에서는 프로젝트의 **MCP** 탭에서 **Opt-in MCPs** 아래의 스위치로 켭니다.

필드와 제한 사항은 [`mcp`: manage several projects](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)를 참고하세요.

## 검증

- `skillshare sync`가 프로젝트의 target들을 보고함. 예: `project01@claude  1 copied`
- `~/work/project01/.claude/skills/`에 `include`와 일치하는 Skill만 들어 있음
- `skillshare sync mcp --dry-run`이 프로젝트 파일마다 한 줄씩 나열함
- `skillshare sync mcp`를 다시 실행하면 모든 항목이 `unchanged`로 보고됨

## 변형

- **Tool 경로 밖의 폴더**: Target은 이름과 경로일 뿐이므로, 어떤 tool의 프로젝트 경로도 해당하지 않는 폴더에는 `skillshare target add project01 ~/work/project01/some/folder`가 여전히 사용됩니다. 이런 Target이 실제로 어떤 tool의 프로젝트 경로를 가리키면, 대시보드의 **프로젝트** 페이지가 이를 변환하도록 제안합니다.
- **복사본과 매니페스트를 함께 커밋하기**: `copy` 모드에서는 각 대상의 `.skillshare-manifest.json`을 복사본과 함께 커밋하세요. 새로 복제한 저장소에서도 관리 중인 복사본을 업데이트하고 정리할 수 있습니다. 체크아웃 시간만 다르면 Git이 추적하는 매니페스트는 바뀌지 않습니다. 매니페스트가 없으면 sync는 기존 폴더를 로컬 폴더로 취급합니다. 복사본도 로컬에서만 사용할 때만 매니페스트를 무시하세요. 이 기기에서만 sync가 배치한 모든 항목을 `git status`에서 제외하려면 [`git_exclude`](/docs/reference/commands/project#git-exclude)를 켜세요.
- **경로 중복 경고**: 프로젝트 폴더가 다른 Target이 이미 사용하는 폴더이면 `sync`가 경로 중복(path overlap) 경고를 출력합니다. 어떤 Target이 같은 폴더를 공유하는지 보려면 `skillshare doctor`를 실행하세요.
- **여러 프로젝트에 같은 서버**: 프로젝트마다 사본을 두는 대신 위와 같이 `global: false`와 `use`를 사용하세요. [Share a server with chosen projects](/docs/reference/commands/mcp#share-a-server-with-chosen-projects)를 참고하세요. 기존 사본은 변환되지 않으므로 직접 옮기세요.
- **한 프로젝트만 다른 설정이 필요할 때**: 사본을 두는 대신 그 root의 `overrides`에 shared 서버를 적습니다(Pi의 `exposure: direct` 등). 연결 설정은 계속 공유됩니다. [한 프로젝트에서만 shared 서버 바꾸기](/docs/reference/commands/mcp#override-a-shared-server)를 참고하세요. 모든 프로젝트에서 로드되는 서버는 Pi의 exposure만 override할 수 있습니다. [한 프로젝트에서만 global 서버의 Pi exposure 바꾸기](/docs/reference/commands/mcp#override-a-global-server)를 참고하세요.
- **공유 프로젝트**: 프로젝트를 clone한 팀원은 여러분의 global 설정을 받지 못합니다. 설정이 저장소와 함께 이동해야 한다면 [project mode](/docs/how-to/recipes/skill-per-project-workflow)를 사용하세요.

## 관련 문서

- [`target` command reference](/docs/reference/commands/target)
- [`mcp` command reference](/docs/reference/commands/mcp)
- [Sharing MCP servers](/docs/how-to/daily-tasks/sharing-mcp)
