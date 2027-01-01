---
sidebar_position: 3
description: skillshare run 레퍼런스. target의 Agent를 해당 target의 계정으로 시작하고, 인수를 그대로 전달하며, 시작할 수 있는 target 목록을 보여 줍니다.
---

# run

현재 폴더에서 target의 Agent를 해당 target의 계정으로 시작합니다.

```bash
skillshare run claude-work            # claude-work 계정으로 Claude Code 실행
skillshare run claude-work -p "hi"    # target 뒤의 모든 내용은 Claude Code에 전달
skillshare run codex                  # 기본 폴더로 Codex 실행
skillshare run                        # 여기서 시작할 수 있는 target 나열
```

`run`은 한 Agent의 계정을 두 개 이상 사용하는 사람을 위한 명령입니다. 이미 sync하고 있는 [계정 target](/docs/reference/targets/configuration#agent-config-dir)에서 폴더를 읽으므로, Agent마다 어떤 변수가 필요한지 기억하거나 계정마다 셸 alias를 만들 필요가 없습니다. Agent가 `skillshare` 프로세스를 대체하므로 터미널, Ctrl+C, 종료 코드는 Agent 자체의 것입니다.

:::note Windows
Windows에서 skillshare는 Agent가 끝날 때까지 실행 상태로 남아 있다가 Agent의 종료 코드로 종료합니다. pnpm처럼 npm이 아닌 도구가 배치 파일로 설치한 Agent는 `cmd.exe`를 거쳐 인수를 받습니다. `%`가 들어 있는 경우처럼 `cmd.exe`가 인수를 바꾸게 되면 `run`은 이유를 알리고 멈춥니다. OpenCode 계정에는 npm으로 설치한 OpenCode를 쓰거나 `cli`에 `opencode.exe`의 경로를 지정해야 합니다.
:::

## 옵션 {#options}

`run`의 옵션은 target **앞**에 둡니다. target 뒤의 모든 내용은 Agent에 전달됩니다. `--dry-run`, `-p`, `--`도 마찬가지입니다.

| 옵션 | 설명 |
|--------|-------------|
| `--dry-run`, `-n` | 프로그램, 그 인수, 설정하거나 제거할 변수의 이름을 보여 줍니다. 값은 절대 출력하지 않습니다 |
| `--json` | target 없이: 시작할 수 있는 target을 JSON으로 나열합니다 |
| `--help`, `-h` | 도움말을 표시합니다 |

`run`은 항상 global config를 사용합니다. 인수에 프롬프트가 들어 있을 수 있으므로, config를 바꾸지 않고 [작업 로그](/docs/reference/commands/log)에도 기록하지 않습니다.

## 시작할 수 있는 대상 {#targets}

`skillshare run`은 Agent에 터미널 명령이 있고 이 컴퓨터에 설치되어 있는 target을 나열합니다. `--json`을 붙이면 다음과 같습니다.

```json
{
  "targets": [
    { "name": "claude", "agent": "claude" },
    { "name": "claude-work", "agent": "claude" }
  ]
}
```

- [`cli`](/docs/reference/targets/configuration#agent-config-dir)가 있는 계정은 Agent 자체 대신 그 프로그램을 시작합니다.
- 일부 도구는 세션을 열려면 하위 명령이 필요합니다. Skillshare는 그 하위 명령을 사용자의 인수 앞에 추가합니다. `skillshare run goose -r`은 `goose session -r`을 실행합니다.
- Windsurf 편집기처럼 Skillshare가 터미널 명령을 모르는 도구는 시작할 수 없습니다. `app@claude` 같은 [관리 프로젝트](/docs/reference/commands/project)의 target도 시작할 수 없습니다. 프로젝트 폴더로 이동한 뒤 `skillshare run claude`를 사용하세요.

## 계정이 선택되는 방식 {#accounts}

| Agent | 계정에 설정하는 변수 | 제거하는 변수 |
|-------|--------------------|---------|
| Claude Code | `CLAUDE_CONFIG_DIR` | |
| Codex | `CODEX_HOME` | |
| OpenCode | `OPENCODE_CONFIG_DIR`, OpenCode 2에서는 `--standalone`도 추가 | |
| Pi | `PI_CODING_AGENT_DIR`, 그리고 Pi 포크인 senpi와 omo용 `SENPI_CODING_AGENT_DIR`, `OMO_CODING_AGENT_DIR` | |
| Oh My Pi, 이름 있는 profile | `OMP_PROFILE` | `PI_CONFIG_DIR` |
| Oh My Pi, 다른 폴더 | `PI_CODING_AGENT_DIR` | `OMP_PROFILE`, `PI_PROFILE` |
| Muse Code | `XDG_CONFIG_HOME`, `data_dir`이 있으면 `XDG_DATA_HOME`도 | `SKILLSHARE_CONFIG` |

`claude` 같은 일반 target에는 이 중 어느 것도 설정되지 않습니다. 또한 어떤 target이든, 다른 계정을 여전히 가리키는 변수가 있으면 `run`이 제거합니다(예: `claude-work` 세션 안에서 실행할 때). 그 밖의 폴더를 가리키는 변수는 그대로 둡니다.

- **OpenCode** 계정은 설정은 각각 따로지만 로그인 하나를 공유합니다. OpenCode가 로그인을 config 폴더 밖에 보관하기 때문입니다. OpenCode 2는 보통 여러 터미널이 백그라운드 서버 하나를 공유하며, 그 서버는 시작할 때의 폴더를 계속 사용합니다. `--standalone`은 계정에 전용 서버를 줍니다. `--server`를 전달하거나, `serve`, `mcp add`, `plugin add`처럼 이 옵션을 받지 않는 하위 명령을 쓸 때는 `run`이 이 옵션을 붙이지 않습니다. `service`, `pair`, `machine`, `debug heap-dump`는 공유 서버를 다루므로 계정으로 실행할 수 없습니다. `opencode`를 직접 사용하세요. `acp --login`도 공유 서버를 사용하므로 대신 `auth login`으로 로그인하세요.
- **Muse Code**는 `XDG_CONFIG_HOME`으로 폴더를 찾는데, `git`, `gh`, `skillshare`처럼 Muse가 실행하는 다른 도구도 이 변수를 읽습니다. 그래서 Muse 계정의 세션 안에서는 `skillshare run`을 포함한 `skillshare`가 "config not found"로 멈춥니다. 그곳에서 `skillshare init`을 실행하지 말고 다른 터미널을 사용하세요.

## API 키와 기타 로그인 {#unset-env}

export한 키가 계정 자체의 로그인보다 우선할 수 있습니다. 예를 들어 Claude Code는 계정 폴더의 로그인 대신 `ANTHROPIC_API_KEY`를 사용할 수 있습니다. Skillshare는 `unset_env`에 이름을 지정하지 않는 한 이런 변수를 건드리지 않습니다.

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
```

`unset_env`에는 변수 이름만 넣으며, 일반 target에서도 동작합니다. `skillshare run`에만 적용되고, 직접 시작한 Agent에는 적용되지 않습니다. `--dry-run`으로 결과를 확인하세요.

```console
$ skillshare run --dry-run claude-work -p "hi there"
  Program    /usr/local/bin/claude
  Arguments  -p 'hi there'
  Sets       CLAUDE_CONFIG_DIR
  Removes    ANTHROPIC_API_KEY
```

## 참고

- [Agent의 다른 계정](/docs/reference/targets/configuration#agent-config-dir)
- [target](/docs/reference/commands/target)
