---
sidebar_position: 2
---

# 환경 변수

skillshare의 동작을 바꾸는 환경 변수입니다. skillshare가 다른 도구의 파일을 찾으려고 따르는, 그 도구 쪽 변수는 [다른 도구의 변수](#other-tools)에 정리했습니다.

## 설정

### SKILLSHARE_AUTO_UPDATE_CHECK {#skillshare_auto_update_check}

전역 config.yaml의 `updates.auto_check`보다 우선합니다. `false`이면 CLI, Web UI 및 이 설정을 지원하는 데스크톱 앱의 자동 버전 확인, 업데이트 알림과 버전 배지를 끕니다. 수동 확인과 업그레이드는 계속 사용할 수 있습니다. 설정 파일은 변경하지 않습니다. 미설정 시 설정 파일을 따르며 기본값은 `true`입니다. `true/false`, `1/0`, `t/f` 및 Go 불리언 대소문자 표기를 허용하고 빈 값이나 잘못된 값은 무시합니다. GUI 앱은 시작할 때 이 환경 변수를 상속해야 합니다.

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

데스크톱 지원에는 [skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126)이 포함된 앱 릴리스가 필요합니다. CLI만 업그레이드해도 이전 데스크톱 버전의 자동 확인은 꺼지지 않습니다.

[updates](/docs/reference/commands/updates)

### SKILLSHARE_CONFIG

설정 파일 경로를 재정의합니다.

```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

**기본값:** `~/.config/skillshare/config.yaml`

---

### XDG_CONFIG_HOME

[XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/)에 따라 기본 설정 디렉터리를 재정의합니다.

```bash
export XDG_CONFIG_HOME=~/my-config
# skillshare는 ~/my-config/skillshare/를 사용합니다
```

**기본 동작:**

| 플랫폼 | 기본값 |
|----------|---------|
| Linux | `~/.config/skillshare/` |
| macOS | `~/.config/skillshare/` |
| Windows | `%AppData%\skillshare\` |

**우선순위:** `SKILLSHARE_CONFIG` > `XDG_CONFIG_HOME` > 플랫폼 기본값.

OpenCode, Crush 등 일부 target도 skills를 이 위치에 보관합니다. [`~/.config` 아래의 Target](../targets/supported-targets.md#targets-under-config)을 참고하세요.

:::note
초기 설정 이후 `XDG_CONFIG_HOME`을 설정한 경우, 기존 `~/.config/skillshare/` 디렉터리를 새 위치로 직접 이동해야 합니다.
`config.yaml`의 `sources:`에서 이전 디렉터리를 가리키는 경로만 변경한 다음 `skillshare sync -g`로 전역 링크를 갱신하세요.
:::

---

### XDG_DATA_HOME

데이터 디렉터리(백업, 휴지통)를 재정의합니다.

```bash
export XDG_DATA_HOME=~/my-data
# skillshare는 ~/my-data/skillshare/backups/ 및 ~/my-data/skillshare/trash/를 사용합니다
```

**기본값:** `~/.local/share/skillshare/`

---

### XDG_STATE_HOME

상태 디렉터리(작업 로그, 머신 로컬 프로젝트 등록 및 변경 잠금)를 재정의합니다.

```bash
export XDG_STATE_HOME=~/my-state
# skillshare는 ~/my-state/skillshare/logs/, ~/my-state/skillshare/projects/를 사용합니다
```

**기본값:** `~/.local/state/skillshare/`

설정하지 않으면 Windows의 프로젝트 등록과 잠금은 `%LOCALAPPDATA%\skillshare\state`에 저장됩니다. 이 재정의 경로는 머신 로컬로 유지하세요. [로컬 등록과 공유 선언](../commands/project.md#local-registrations)을 참고하세요.

---

### XDG_CACHE_HOME

캐시 디렉터리(버전 확인 캐시, UI dist 캐시)를 재정의합니다.

```bash
export XDG_CACHE_HOME=~/my-cache
# skillshare는 ~/my-cache/skillshare/를 사용합니다
```

**기본값:** `~/.cache/skillshare/`

:::tip 자동 마이그레이션
v0.13.0부터 skillshare는 백업, 휴지통, 로그에 대해 XDG Base Directory Specification을 따릅니다. 이전 버전에서 업그레이드하는 경우, 첫 실행 시 이 디렉터리들이 `~/.config/skillshare/`에서 올바른 XDG 위치로 자동 마이그레이션됩니다.
:::

---

### SKILLSHARE_GITLAB_HOSTS

중첩된 하위 그룹(subgroup)을 지원하는 방식으로 처리할, 자체 관리형 GitLab 호스트명을 쉼표로 구분한 목록입니다. 설정 파일이 없을 수도 있는 CI/CD 환경에서 유용합니다.

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

환경 변수와 설정 파일의 [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts)가 모두 설정된 경우, 두 값은 **병합**됩니다(중복 제거). 잘못된 항목(스킴, 경로, 포트를 포함하거나 비어 있는 경우)은 조용히 건너뜁니다.

**기본값:** 없음 (설정 파일의 값만 사용됨)

---

### SKILLSHARE_AZURE_HOSTS

자체 호스팅 Azure DevOps Server 호스트명을 쉼표로 구분한 목록입니다.

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com,tfs.internal.io
```

환경 변수와 설정 파일의 [`azure_hosts`](/docs/reference/targets/configuration#azure_hosts)가 모두 설정된 경우, 두 값은 **병합**됩니다(중복 제거). 환경 변수 내 잘못된 항목은 조용히 건너뜁니다.

**기본값:** _(없음)_

### SKILLSHARE_GITEA_HOSTS

자체 호스팅 Gitea 호스트명을 쉼표로 구분한 목록입니다. 이름에 `gitea`가 포함된 호스트는 이 값 없이도 감지됩니다.

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com,code.internal.io
```

설정 파일의 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts)와 병합됩니다.

**기본값:** _(없음)_

### SKILLSHARE_CNB_HOSTS

자체 호스팅 CNB 호스트명을 쉼표로 구분한 목록입니다. `cnb.cool`은 이 값 없이도 감지됩니다.

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com
```

설정 파일의 [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts)와 병합됩니다.

**기본값:** _(없음)_

---

## 웹 UI

### SKILLSHARE_UI_BASE_PATH

리버스 프록시 뒤에서 웹 대시보드를 제공할 URL 하위 경로를 설정합니다.

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare skillshare ui --host 0.0.0.0 --no-open
```

`--base-path /skillshare`와 동일합니다. 둘 다 설정된 경우 플래그가 우선합니다.

**기본값:** 없음 (대시보드는 루트 `/`에서 제공됨)

Nginx 및 Caddy 예제는 [리버스 프록시](/docs/reference/commands/ui#reverse-proxy)를 참고하세요.

### SKILLSHARE_UI_TRUSTED_ORIGINS

`localhost`와 IP 주소 외에 웹 대시보드가 응답하는 주소를 쉼표로 구분해 지정합니다. reverse proxy의 도메인 등입니다.

```bash
SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

`--trusted-origin https://tools.example.com`과 동일합니다. 플래그가 주어지면 이 변수는 무시됩니다.

**기본값:** 없음

[리버스 프록시](/docs/reference/commands/ui#reverse-proxy)를 참고하세요.

### SKILLSHARE_UI_HOST

`skillshare ui start`가 바인딩하는 주소이자 `skillshare ui stop`이 중지하는 주소입니다.

```bash
SKILLSHARE_UI_HOST=0.0.0.0 skillshare ui start --no-open
```

`--host`가 우선합니다. `skillshare ui`만 실행할 때는 이 변수를 읽지 않으므로 그 경우에는 `--host`를 지정하세요. 이 변수, `SKILLSHARE_UI_PORT`, `SKILLSHARE_UI_BASE_PATH` 중 하나가 설정되어 있으면 `start`와 `stop`은 마지막 백그라운드 서버가 기록한 주소 대신 이 변수들을 사용합니다.

**기본값:** `127.0.0.1`

### SKILLSHARE_UI_PORT

`skillshare ui start`가 수신 대기하는 포트이자 `skillshare ui stop`이 중지하는 포트입니다.

```bash
SKILLSHARE_UI_PORT=8080 skillshare ui start
```

`--port`가 우선합니다. `skillshare ui`만 실행할 때는 이 변수를 읽지 않으므로 그 경우에는 `--port`를 지정하세요.

**기본값:** `19420`

### SKILLSHARE_HEADLESS

원격 호스트나 컨테이너처럼 서버 화면 앞에 아무도 없는 환경에서는 `1`로 설정합니다. 그러면 대시보드에서 서버 머신의 파일 관리자나 편집기를 여는 버튼은 그곳에 창을 여는 대신 오류로 응답합니다. 다른 값은 효과가 없습니다.

```bash
SKILLSHARE_HEADLESS=1 skillshare ui --host 0.0.0.0 --no-open
```

**기본값:** 없음

### VISUAL / EDITOR

대시보드가 파일을 편집기로 열 때 선택된 편집기가 없으면 `$VISUAL`, 그다음 `$EDITOR`를 시도합니다. 값에는 `code --wait`처럼 인자를 포함할 수 있습니다. 대시보드에는 터미널이 없어 실행할 수 없으므로 터미널 편집기(`vi`, `vim`, `nvim`, `nano`, `pico`, `micro`, `hx`, `helix`)는 건너뜁니다.

```bash
export VISUAL="code --wait"
```

**기본값:** 사용할 수 있는 값이 없으면 `PATH`에서 가장 먼저 발견되는 `code`, `cursor`, `zed`, `subl`, `windsurf`, `idea` 중 하나, 그다음 해당 파일에 대한 운영체제의 기본 앱

---

## MCP 서버 {#mcp-server}

### SKILLSHARE_MCP_TOKEN

HTTP 클라이언트가 [`skillshare mcp serve --http`](/docs/reference/commands/mcp#serve-skills-over-mcp)에 보내야 하는 Bearer 토큰입니다. 주소가 루프백 주소가 아니면 필수입니다. 설정하면 모든 요청에 이 토큰이 있어야 합니다.

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem
```

**기본값:** 없음

---

## 터미널 색상 {#terminal-colors}

### SKILLSHARE_THEME

CLI와 TUI 출력의 팔레트로, `light`, `dark`, `auto` 중 하나입니다. `auto`이거나 알 수 없는 값이거나 설정하지 않으면 skillshare는 터미널에 배경색을 물어보고 응답을 최대 300밀리초 기다립니다. 응답이 없으면 `COLORFGBG`가 설정된 경우 그 값에서 배경색을 읽고, 아니면 `dark`를 사용합니다. `light`나 `dark`로 설정하면 물어보지 않습니다. 사용 중인 테마는 [`doctor`](/docs/reference/commands/doctor)가 보고합니다.

```bash
export SKILLSHARE_THEME=light
```

**기본값:** `auto`

### NO_COLOR

비어 있지 않은 값이면 [no-color.org](https://no-color.org/)의 정의대로 색을 끕니다. `SKILLSHARE_THEME`보다 우선합니다.

```bash
NO_COLOR=1 skillshare status
```

### CI / TERM

Windows 외에서는 stdin과 stdout이 모두 터미널이고, `CI`가 설정되어 있지 않으며, `TERM`이 비어 있지도 `dumb`이지도 않을 때만 skillshare가 터미널에 배경색을 묻습니다. 그 외에는 `SKILLSHARE_THEME`가 없으면 `dark` 팔레트를 사용합니다. screen이나 tmux 안에서는(`TERM`이 `screen` 또는 `tmux`로 시작하면) 묻지 않고 `COLORFGBG`만 읽습니다.

---

## GitHub API

### GITHUB_TOKEN

공급자 토큰은 HTTPS 기본 포트(또는 443)의 `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, `cnb.cool`에만 전송됩니다. 자체 호스팅 Gitea/CNB는 이름에 공급자 이름이 포함되어도 `gitea_hosts`/`cnb_hosts`에 정확한 호스트명을 등록해야 합니다. 자체 호스팅 GitHub/GitLab 등에는 호스트별 Git credential helper를 사용하거나 해당 실행에만 `SKILLSHARE_GIT_TOKEN`을 설정하세요. 이 범용 폴백은 **모든 HTTPS 소스**에 전송될 수 있습니다. 공급자처럼 보이는 이름만으로는 공급자 토큰 전송이 허용되지 않습니다.

GitHub 개인 액세스 토큰입니다.

**사용처:**
- GitHub API 요청(`skillshare search`, `skillshare install`)
- **Git clone 인증** — HTTPS를 통해 비공개 저장소를 설치할 때 자동으로 주입됩니다

**토큰 생성 방법:**
1. https://github.com/settings/tokens 로 이동
2. 새 토큰 생성 (classic)
3. Scope: 비공개 저장소는 `repo`, 공개 저장소는 없음
4. 토큰 복사

공식 문서: [개인 액세스 토큰 관리](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

**사용법:**
```bash
export GITHUB_TOKEN=ghp_your_token_here
skillshare install https://github.com/org/private-skills.git --track
```

**Windows:**
```powershell
# 현재 세션
$env:GITHUB_TOKEN = "ghp_your_token"

# 영구 설정
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

### GH_TOKEN

대체 GitHub 토큰 변수입니다. [GitHub CLI (`gh`)](https://cli.github.com/)에서 사용되며 skillshare에서도 대체 값으로 인식합니다.

**토큰 확인 순서:** `GITHUB_TOKEN` → `GH_TOKEN` → `gh auth token`

이미 `gh`를 사용 중이고 `gh auth login`으로 인증했다면, skillshare가 별도의 환경 변수 없이 자동으로 토큰을 가져옵니다.

```bash
export GH_TOKEN=ghp_your_token_here
skillshare search "react patterns"
```

---

## Git 인증 {#git-authentication}

이 변수들은 비공개 저장소에 대한 HTTPS 인증을 활성화합니다. 설정되어 있으면 skillshare는 `install`과 `update` 시 URL 수정 없이 토큰을 자동으로 주입합니다.

자세한 내용과 CI/CD 예제는 [비공개 저장소](/docs/reference/commands/install#private-repositories)를 참고하세요.


### GITLAB_TOKEN

GitLab 개인 액세스 토큰 또는 CI job 토큰입니다. GitLab에 호스팅된 비공개 저장소를 HTTPS로 clone할 때 사용됩니다.

**토큰 생성 방법:**
1. https://gitlab.com/-/user_settings/personal_access_tokens 로 이동
2. 새 토큰 추가
3. Scope: `read_repository`(pull 전용) 또는 `read_repository` + `write_repository`(push & pull)
4. 토큰 복사 (접두사 `glpat-`)

공식 문서: [토큰 개요](https://docs.gitlab.com/security/tokens/)

:::warning 토큰 유형
git 작업에는 **Personal Access Token**(`glpat-`)과 **Project/Group Access Token**만 사용할 수 있습니다. Feed Token(`glft-`)은 git 접근 권한이 **없습니다**.
:::

```bash
export GITLAB_TOKEN=glpat-xxxxxxxxxxxxxxxxxxxx
skillshare install https://gitlab.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxxxxxxxxxxxxxxxxxx"
```

### BITBUCKET_TOKEN

Bitbucket 저장소 액세스 토큰, 또는 앱 비밀번호입니다. Bitbucket에 호스팅된 비공개 저장소를 HTTPS로 clone할 때 사용됩니다.

**토큰 생성 방법 (저장소 액세스 토큰):**
1. Repository → Settings → Access tokens로 이동
2. **Read** 권한(pull 전용) 또는 **Read + Write**(push & pull)로 토큰 생성
3. 토큰 복사 — `x-token-auth`를 자동으로 사용합니다(사용자 이름 불필요)

**토큰 생성 방법 (앱 비밀번호):**
1. https://bitbucket.org/account/settings/app-passwords/ 로 이동
2. **Repositories: Read**(pull 전용) 또는 **Repositories: Read + Write**(push & pull)로 앱 비밀번호 생성
3. `BITBUCKET_USERNAME`도 함께 설정하세요 (또는 URL에 `https://<username>@bitbucket.org/...` 형태로 포함)

공식 문서: [액세스 토큰](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

**Windows:**
```powershell
$env:BITBUCKET_USERNAME = "your_bitbucket_username"
$env:BITBUCKET_TOKEN = "your_app_password"
```

### BITBUCKET_USERNAME

`BITBUCKET_TOKEN`이 앱 비밀번호일 때 함께 사용하는 Bitbucket 사용자 이름입니다.

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### AZURE_DEVOPS_TOKEN

Azure DevOps 개인 액세스 토큰(PAT)입니다. Azure DevOps에 호스팅된 비공개 저장소를 HTTPS로 clone할 때 사용됩니다.

**토큰 생성 방법:**
1. `https://dev.azure.com/{org}/_usersSettings/tokens`로 이동
2. **+ New Token** 선택
3. Scope: **Code → Read**(pull 전용) 또는 **Code → Read & Write**(push & pull)
4. 토큰 복사 (`AZDO` 시그니처가 포함된 84자 문자열)

공식 문서: [개인 액세스 토큰 사용하기](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo --track
```

**Windows:**
```powershell
$env:AZURE_DEVOPS_TOKEN = "your_pat_here"
```

### GITEA_TOKEN

Gitea 액세스 토큰입니다. `gitea.com` 및 자체 호스팅 Gitea의 비공개 저장소를 HTTPS로 clone할 때, 그리고 전체 clone 없이 하위 디렉터리를 설치할 때 Gitea Contents API에 사용됩니다.

**토큰 생성 방법:**
1. Gitea에서 **Settings → Applications**로 이동
2. 새 토큰 생성
3. 권한: `repository: Read`(pull 전용) 또는 `repository: Read and Write`(push & pull)

```bash
export GITEA_TOKEN=your_token
skillshare install https://gitea.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITEA_TOKEN = "your_token"
```

자체 호스팅 Gitea는 이름에 `gitea`가 포함되어도 `GITEA_TOKEN` 전송을 위해 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts)에 정확한 호스트명을 등록해야 합니다. 공급자 인증은 HTTPS 기본 포트 또는 443으로 제한됩니다.

### CNB_TOKEN

저장소에 대한 read 권한을 가진 [CNB](https://cnb.cool) 액세스 토큰입니다. `cnb.cool` 및 자체 호스팅 CNB의 비공개 저장소를 HTTPS로 clone할 때 사용됩니다.

```bash
export CNB_TOKEN=your_token
skillshare install https://cnb.cool/org/skills --track
```

**Windows:**
```powershell
$env:CNB_TOKEN = "your_token"
```

다른 도메인에 있는 비공개 배포에는 [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts) 설정이 필요합니다.

### SKILLSHARE_GIT_TOKEN

모든 HTTPS git 호스트에 사용할 수 있는 범용 대체 토큰입니다. 플랫폼별 토큰이 설정되지 않은 경우 사용됩니다.

```bash
export SKILLSHARE_GIT_TOKEN=your_token
skillshare install https://git.example.com/org/skills.git --track
```

**Windows:**
```powershell
$env:SKILLSHARE_GIT_TOKEN = "your_token"
```

**토큰 우선순위:** 플랫폼별 토큰(`GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, `AZURE_DEVOPS_TOKEN`, `GITEA_TOKEN`, `CNB_TOKEN`) > `SKILLSHARE_GIT_TOKEN`.

---

## Plugin과 hook {#plugins}

### SKILLSHARE_CODEX_CLI

[plugin 명령](/docs/reference/commands/plugin)과 [`skillshare run`](/docs/reference/commands/run)이 사용할 Codex CLI를 이 머신에서만 지정합니다. Skillshare가 Codex를 스스로 찾지 못할 때 설정하세요. 환경 변수에서 읽으므로 macOS와 Windows가 같은 `config.yaml`을 공유해도 다른 쪽에서 틀린 경로를 적을 필요가 없습니다.

설정하지 않으면 Skillshare는 먼저 `PATH`의 `codex`를 실행하고, 그다음 아래 위치를 차례로 시도합니다.

| OS | 위치 |
|---|---|
| macOS | `/opt/homebrew/bin/codex`, `/usr/local/bin/codex`, 그리고 Codex app에 포함된 CLI(`/Applications` 또는 `~/Applications`의 `ChatGPT.app` 또는 `Codex.app`) |
| Windows | 공식 PowerShell 설치 프로그램의 `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`, 그다음 Codex app이 설치하는 CLI: `%LOCALAPPDATA%\OpenAI\Codex\bin\<version>\codex.exe`(가장 최신 것) |

```bash
export SKILLSHARE_CODEX_CLI=/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex
```

**Windows:**
```powershell
$env:SKILLSHARE_CODEX_CLI = "C:\Tools\codex.exe"
```

자체 `cli`를 설정한 [account target](/docs/reference/commands/plugin#accounts)은 그 `cli`를 계속 사용합니다.

### SKILLSHARE_OPENCODE_CLI

[plugin 명령](/docs/reference/commands/plugin), [hooks](/docs/reference/commands/hooks), [`skillshare run`](/docs/reference/commands/run)이 사용할 OpenCode CLI를 이 머신에서만 지정합니다. 모두 CLI에 버전을 물어 OpenCode v1과 v2 중 하나를 고릅니다. AppImage처럼 Skillshare가 OpenCode를 스스로 찾지 못할 때 설정하세요. 환경 변수에서 읽으므로 여러 머신이 공유하는 `config.yaml`에 머신별 경로를 적을 필요가 없습니다.

설정하지 않으면 Skillshare는 먼저 `PATH`의 `opencode`를 실행하고, 그다음 OpenCode Desktop에 포함된 CLI를 아래 순서로 시도합니다. 안정 버전 앱이 먼저, 그다음 Beta와 Dev, 마지막으로 이전 릴리스가 설치하던 폴더입니다.

| OS | 위치 |
|---|---|
| macOS | `/Applications` 또는 `~/Applications`의 `OpenCode.app`, `OpenCode Beta.app`, `OpenCode Dev.app` 안 `Contents/Resources/opencode-cli`(이전 릴리스: `Contents/MacOS/opencode-cli`) |
| Windows | `%LOCALAPPDATA%\Programs\ai.opencode.desktop\resources\opencode-cli.exe`. 다른 채널은 앱 ID 뒤에 `.beta` 또는 `.dev`가 붙습니다(이전 릴리스: `%LOCALAPPDATA%\Programs\@opencodedesktop\resources\opencode-cli.exe`, 또는 `%LOCALAPPDATA%\OpenCode`, `OpenCode Beta`, `OpenCode Dev`의 `opencode-cli.exe`) |
| Linux | deb 또는 rpm 패키지의 `/opt/OpenCode/resources/opencode-cli`. 다른 채널은 `/opt/OpenCode Beta/…` 또는 `/opt/OpenCode Dev/…`(이전 릴리스: `/usr/bin/opencode-cli`) |

```bash
export SKILLSHARE_OPENCODE_CLI=/path/to/opencode-cli
```

**Windows:**
```powershell
$env:SKILLSHARE_OPENCODE_CLI = "C:\Tools\opencode.exe"
```

자체 `cli`를 설정한 account target은 [plugins](/docs/reference/commands/plugin#accounts)와 [hooks](/docs/reference/commands/hooks#accounts) 모두에서 그 `cli`를 계속 사용합니다.

---

## HTTPS 아카이브 {#archive-limits}

[HTTPS 아카이브 URL에서 설치한 skill](/docs/reference/commands/install#https-zip-archives)에 적용되는 제한입니다. 각 값은 양의 정수를 받으며, 그 밖의 값이면 기본값을 유지하고, `1099511627776`(1 TiB)보다 큰 값은 그 값으로 취급합니다. 기본값은 Vercel `skills` CLI와 같습니다.

### SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES

아카이브 다운로드의 최대 크기(바이트)입니다. 기본값은 `10485760`(10 MiB)입니다.

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES

압축 해제한 파일 전체의 최대 크기(바이트)입니다. 기본값은 `26214400`(25 MiB)입니다.

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES

아카이브 하나에 들어갈 수 있는 최대 항목 수입니다. 기본값은 `1000`입니다.

```bash
SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES=52428800 skillshare install https://host/large-pack.zip
```

---

## Git SSL / TLS {#git-ssl--tls}

이 표준 Git 환경 변수들은 모든 git 작업에 전달됩니다. 자체 서명 인증서나 내부 CA를 사용하는 자체 호스팅 Git 서버(GitLab, Gitea 등)에서 유용합니다.

### GIT_SSL_CAINFO

커스텀 CA 인증서 번들의 경로입니다. 자체 호스팅 Git 서버가 내부 CA로 서명된 인증서를 사용하는 경우 사용하세요.

```bash
export GIT_SSL_CAINFO=/path/to/ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

### GIT_SSL_NO_VERIFY

SSL 인증서 검증을 완전히 비활성화합니다. CA 인증서 설정이 불가능할 때 최후의 수단으로만 사용하세요.

:::warning 보안 위험
SSL 검증을 비활성화하면 연결이 중간자 공격(man-in-the-middle)에 취약해집니다. 가급적 적절한 CA 번들과 함께 `GIT_SSL_CAINFO`를 사용하거나, SSH를 사용하세요.
:::

```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**대안: SSL을 아예 사용하지 않으려면 SSH를 사용하세요:**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

### GIT_SSH_COMMAND

git이 사용하는 SSH 명령으로, 위의 변수들처럼 git에 그대로 전달됩니다. 별도의 키나 프록시를 쓸 때 사용합니다.

```bash
GIT_SSH_COMMAND="ssh -i ~/.ssh/skills_key" skillshare install git@github.com:org/skills.git --track
```

설정하지 않으면 [`init --remote`](/docs/reference/commands/init)의 원격 확인은 `ssh -o BatchMode=yes -o ConnectTimeout=8`을 실행하므로, 키가 없어도 패스프레이즈를 기다리지 않고 몇 초 안에 실패합니다.

---

## 테스트

### SKILLSHARE_TEST_BINARY

통합 테스트에서 사용할 CLI 바이너리 경로를 재정의합니다.

```bash
SKILLSHARE_TEST_BINARY=/path/to/skillshare go test ./tests/integration
```

**기본값:** 프로젝트 루트의 `bin/skillshare`

---

## 다른 도구의 변수 {#other-tools}

skillshare가 동기화하는 대상 도구에 속한 변수입니다. 각 도구의 문서대로 설정하세요. skillshare는 그 도구가 쓰는 파일을 찾으려고 이 변수들을 읽습니다.

| 변수 | 도구 | skillshare의 동작 |
|----------|------|----------------------|
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`, `GROK_HOME`, `COPILOT_HOME` 및 기타 Agent 홈 | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Grok, Copilot 등 | 변수가 가리키는 홈에 해당 Agent의 전역 MCP 및 hook 파일을 씁니다. 목록은 [네이티브 대상](/docs/reference/commands/mcp#native-destinations)을 참고하세요. Claude Code, Codex, OpenCode, Pi, Oh My Pi에서는 값이 선언된 [account의 `config_dir`](/docs/reference/targets/configuration#agent-config-dir)와 일치하면 일반 target은 기본 홈에 그대로 둡니다. [이 표](/docs/reference/targets/supported-targets#tool-folder-variables)의 도구에서는 skills, agents, 지침 파일도 변수를 따릅니다 |
| `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT` | OpenCode | 전역 [plugin](/docs/reference/commands/plugin) 동기화는 절대 경로인 `OPENCODE_CONFIG`를 따릅니다. 프로젝트 plugin 동기화는 `OPENCODE_CONFIG` 또는 `OPENCODE_CONFIG_DIR`이 설정되어 있으면 거부하고, `OPENCODE_CONFIG_CONTENT`가 설정되어 있으면 모든 plugin 동기화를 거부합니다. [Hooks](/docs/reference/commands/hooks)는 `OPENCODE_CONFIG` 또는 `OPENCODE_CONFIG_CONTENT`가 설정되어 있는 동안 OpenCode 등록 관리를 거부합니다 |
| `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE`, `OPENCODE_DISABLE_EXTERNAL_SKILLS` | OpenCode | skillshare는 OpenCode가 건너뛰는 폴더(`~/.claude/skills`, `.claude/skills` 등)를 OpenCode가 읽는 폴더로 더 이상 세지 않습니다. [`doctor`](/docs/reference/commands/doctor)가 이를 보고합니다 |
| `PI_CODING_AGENT_SESSION_DIR` | Pi | [`analyze`](/docs/reference/commands/analyze#skill-usage)는 이 절대 경로 폴더에 있는 Pi 세션 로그의 skill 로드도 집계합니다 |
| `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR` | Oh My Pi | OMP [plugin 관리](/docs/reference/commands/plugin)를 차단합니다. 이름 있는 profile은 `PI_CODING_AGENT_DIR`을 무시합니다 |
| `OMP_PROFILE`, `PI_PROFILE` | Oh My Pi | OMP [plugin 관리](/docs/reference/commands/plugin)가 사용하는 이름 있는 profile과 plugin store를 선택합니다(정의된 `OMP_PROFILE`이 우선) |
| `PI_CONFIG_FILES` | Oh My Pi | 설정 오버레이가 바꿀 수 있으므로 활성화된 OMP 확장을 알 수 없음으로 보고합니다 |
| `XDG_DATA_HOME` | Muse Code | Muse는 설치된 plugin을 `$XDG_DATA_HOME/muse` 아래에 보관합니다. Skillshare는 그곳에 설치한 [plugin](/docs/reference/commands/plugin)을 해당 폴더에 묶어 두므로, 변수가 바뀌면 원래대로 되돌릴 때까지 이를 차단합니다. Muse 계정의 [`data_dir`](/docs/reference/targets/configuration#agent-config-dir)는 그 계정에만 `XDG_DATA_HOME`으로 설정됩니다. 변수가 계정의 저장소를 가리키는 동안에는 일반 `muse` target이 차단됩니다 |
| 계정을 선택하는 변수 | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Muse Code | [`skillshare run`](/docs/reference/commands/run#accounts)이 시작하는 Agent에 설정합니다 |
| `HERDR_APP_HOME` | Herdr | [`herdr-app`](/docs/reference/commands/plugin) target의 홈으로, `~/.config/herdr-app` 대신 사용됩니다 |
| `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT`, `CRUSH_SKILLS_DIR` | OpenCode, Kilo Code, Goose, Crush | 전역 skills, agents, 지침 파일과 Goose의 MCP `config.yaml`은 도구가 읽는 위치에 들어갑니다. [각 도구 자체의 폴더 변수](/docs/reference/targets/supported-targets#tool-folder-variables)를 참고하세요 |
| `CLAW_CONFIG_HOME` | Claw Code | 전역 skills는 `<CLAW_CONFIG_HOME>/skills`에 들어갑니다. [지원 target](/docs/reference/targets/supported-targets)을 참고하세요 |
| `DSH_HOME` | DeepSeek Harness | 전역 skills는 `<DSH_HOME>/skills`에 들어가며, 대시보드는 [DeepSeek Harness의 MCP 서버](/docs/reference/commands/mcp#deepseek-harness)도 여기에서 읽습니다. [지원 target](/docs/reference/targets/supported-targets)을 참고하세요 |
| `GLAB_CONFIG_DIR` | GitLab Duo | 전역 skills는 `<GLAB_CONFIG_DIR>/skills`에 들어갑니다. [지원 target](/docs/reference/targets/supported-targets)을 참고하세요 |
| `GIT_CONFIG_GLOBAL` | Git | [Git hooks](/docs/reference/commands/hooks#git-hooks)는 일반적인 전역 Git 설정 대신 이 파일에 include를 추가합니다 |

---

## 사용 예시

### 임시 재정의

```bash
# 단일 명령어
SKILLSHARE_CONFIG=/tmp/test-config.yaml skillshare status

# 여러 명령어
export SKILLSHARE_CONFIG=/tmp/test-config.yaml
skillshare status
skillshare list
unset SKILLSHARE_CONFIG
```

### 영구 설정 (macOS/Linux)

`~/.bashrc` 또는 `~/.zshrc`에 추가:
```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

### 영구 설정 (Windows)

```powershell
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

## 요약

| 변수 | 용도 | 기본값 |
|----------|---------|---------|
| `SKILLSHARE_AUTO_UPDATE_CHECK` | 릴리스 버전 자동 확인 | `updates.auto_check`, 없으면 `true` |
| `SKILLSHARE_CONFIG` | 설정 파일 경로 | `~/.config/skillshare/config.yaml` |
| `SKILLSHARE_UI_BASE_PATH` | 리버스 프록시용 웹 UI 하위 경로 | 없음 |
| `SKILLSHARE_UI_TRUSTED_ORIGINS` | localhost와 IP 외에 웹 UI가 응답하는 주소(쉼표로 구분) | 없음 |
| `SKILLSHARE_UI_HOST` | `ui start`와 `ui stop`의 주소 | `127.0.0.1` |
| `SKILLSHARE_UI_PORT` | `ui start`와 `ui stop`의 포트 | `19420` |
| `SKILLSHARE_HEADLESS` | `1`이면 대시보드가 파일 관리자나 편집기를 열지 않음 | 없음 |
| `VISUAL`, `EDITOR` | 대시보드가 파일을 여는 편집기 | `PATH`의 알려진 편집기, 그다음 시스템 기본값 |
| `SKILLSHARE_MCP_TOKEN` | `mcp serve --http`용 Bearer 토큰 | 없음 |
| `SKILLSHARE_THEME` | CLI와 TUI 팔레트(`light`, `dark`, `auto`) | `auto` |
| `NO_COLOR` | 색 끄기 | 없음 |
| `SKILLSHARE_GITLAB_HOSTS` | 커스텀 GitLab 호스트명 (쉼표로 구분) | 없음 |
| `SKILLSHARE_AZURE_HOSTS` | 커스텀 Azure DevOps Server 호스트명 (쉼표로 구분) | 없음 |
| `SKILLSHARE_GITEA_HOSTS` | 커스텀 Gitea 호스트명 (쉼표로 구분) | 없음 |
| `SKILLSHARE_CNB_HOSTS` | 커스텀 CNB 호스트명 (쉼표로 구분) | 없음 |
| `XDG_CONFIG_HOME` | 기본 설정 디렉터리 | `~/.config` (Linux/macOS), `%AppData%` (Windows) |
| `XDG_DATA_HOME` | 데이터 디렉터리 (백업, 휴지통) | `~/.local/share` |
| `XDG_STATE_HOME` | 상태 디렉터리 (로그, 로컬 프로젝트 등록 및 잠금) | `~/.local/state` |
| `XDG_CACHE_HOME` | 캐시 디렉터리 (버전 확인, UI) | `~/.cache` |
| `GITHUB_TOKEN` | GitHub API + git clone 인증 | 없음 |
| `GH_TOKEN` | GitHub API (`GITHUB_TOKEN`의 대체 값) | 없음 |
| `GITLAB_TOKEN` | GitLab git clone 인증 | 없음 |
| `BITBUCKET_TOKEN` | Bitbucket git clone 인증 | 없음 |
| `BITBUCKET_USERNAME` | 앱 비밀번호 인증용 Bitbucket 사용자 이름 | 없음 |
| `AZURE_DEVOPS_TOKEN` | Azure DevOps git clone 인증 | 없음 |
| `GITEA_TOKEN` | Gitea git clone + Contents API 인증 | 없음 |
| `CNB_TOKEN` | CNB git clone + contents API 인증 | 없음 |
| `SKILLSHARE_GIT_TOKEN` | 범용 git clone 인증 (대체 값) | 없음 |
| `SKILLSHARE_CODEX_CLI` | 이 머신에서 plugin 명령과 `skillshare run`이 사용하는 Codex CLI | `PATH`의 `codex`, 그다음 알려진 설치 위치 |
| `SKILLSHARE_OPENCODE_CLI` | 이 머신에서 plugin 명령, hooks, `skillshare run`이 사용하는 OpenCode CLI | `PATH`의 `opencode`, 그다음 OpenCode Desktop |
| `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES` | HTTPS 아카이브 다운로드의 최대 크기(바이트) | `10485760` (10 MiB) |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` | HTTPS 아카이브 압축 해제 결과의 최대 크기(바이트) | `26214400` (25 MiB) |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` | HTTPS 아카이브의 최대 항목 수 | `1000` |
| `GIT_SSL_CAINFO` | 커스텀 CA 인증서 번들 경로 | 시스템 기본값 |
| `GIT_SSL_NO_VERIFY` | SSL 인증서 검증 비활성화 | `false` |
| `GIT_SSH_COMMAND` | git용 SSH 명령 | git 기본값, `init --remote` 확인에는 배치 모드 |
| `SKILLSHARE_TEST_BINARY` | 테스트 바이너리 경로 | `bin/skillshare` |

---

## 관련 문서

- [Configuration](/docs/reference/targets/configuration) — 설정 파일 레퍼런스
- [Windows Issues](/docs/troubleshooting/windows) — Windows 환경 설정
