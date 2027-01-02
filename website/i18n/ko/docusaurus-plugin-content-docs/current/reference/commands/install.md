---
sidebar_position: 3
---

# install

GitHub repo, git URL, 또는 로컬 경로에서 skill을 추가합니다.

Tracked repo의 Agent별 복사본이 더 적은 논리 Skill을 나타내면 `Found N skills, M variants`를 표시합니다. 모든 물리 변형은 Source에 유지되며 merge/copy Sync는 일치하는 Agent의 지침을 선택합니다.

### HTTPS 아카이브 {#https-zip-archives}

```bash
skillshare install https://host/pack.zip -s brief --into legal
```

URL 경로는 `.zip`, `.tar`, `.tar.gz` 또는 `.tgz`로 끝나야 합니다. 형식은 다운로드한 바이트로 판단하므로, 어느 형식이든 URL에는 이 확장자 중 무엇이든 쓸 수 있습니다. 아카이브는 일반 skill 탐색, 선택(`-s`, `--name`, `--into`), 보안 감사를 거칩니다. 다운로드는 10 MiB, 압축 해제는 25 MiB와 항목 1,000개로 제한되며, [환경 변수](../appendix/environment-variables.md#archive-limits)로 이 제한을 늘릴 수 있습니다. 안전하지 않은 경로, 링크 또는 `.git` 항목이 있는 아카이브는 거부합니다. URL 또는 아카이브 멤버에서 가져온 기본 이름은 유효한 skill 이름으로 바꿉니다(`brief-1.0.0`은 `brief-1-0-0`).

메타데이터에는 URL, `#skill=<path>` 형식의 선택 멤버, 설치한 파일 전체의 해시를 기록합니다. [`check`](./check.md)와 [`update`](./update.md)는 새로 다운로드한 멤버의 파일로 같은 해시를 구해 비교하므로, 아카이브를 다시 패킹하거나 다른 멤버가 바뀐 것은 업데이트로 보지 않습니다. 아카이브 소스는 skill만 설치하며 Git 추적이나 참조는 지원하지 않습니다. 새 파일명으로 게시된 버전은 새 URL로 설치합니다.

서명된 다운로드 링크처럼 쿼리(`?…`)가 있는 URL은 토큰을 담을 수 있으므로 메타데이터나 프로젝트 설정에 기록하지 않습니다. skill은 경고와 함께 관리되지 않는 복사본으로 설치됩니다. 해당 경로에 있던 이전 기록이나 프로젝트 설정 항목은 제거되고, `check`와 `update`는 이를 건너뛰며, 대시보드도 이 URL을 skill의 소스로 저장하지 않습니다. 업데이트하려면 `--force`와 같은 `--name`, `--into`를 붙여 해당 URL을 다시 설치하세요.

## 개요

```mermaid
flowchart TD
    INSTALL["install"] --> SOURCE["source"]
    SOURCE --> SYNC1["sync"] --> TARGETS["targets"]
    SOURCE --> UPDATE["update"]
    SOURCE --> UNINSTALL["uninstall"] --> SYNC2["sync"] --> REMOVED["removed from targets"]
```

## 언제 사용하나요

- GitHub, GitLab, Bitbucket, Azure DevOps, 또는 로컬 경로에서 새 skill을 추가할 때
- `--track`으로 조직의 공유 skill repository를 설치할 때
- 기존 skill을 다시 설치하거나 업데이트할 때(`--update` 또는 `--force` 사용)

---

## 빠른 예시

```bash
# GitHub에서 (shorthand)
skillshare install anthropics/skills/skills/pdf

# repo 내 사용 가능한 skill 둘러보기
skillshare install anthropics/skills

# 로컬 경로에서
skillshare install ~/Downloads/my-skill

# tracked repo로 설치 (팀 공유용)
skillshare install github.com/team/skills --track

# 하위 디렉터리로 설치 (카테고리별 정리)
skillshare install ~/my-skill --into frontend

# config에 있는 모든 skill 설치 (인자 없음)
skillshare install
```

## Source 형식

### CLI에 포함된 skill {#cli-skills}

일부 CLI와 앱은 자체 skill과 이를 설치하는 명령을 제공합니다. 그 명령을 Skillshare에 전달하세요.

```bash
skillshare install --from-command "yaak agent install"
```

Skillshare는 임시 홈 폴더로 명령을 실행한 뒤, 명령이 쓴 skill을 감사하고 source로 복사합니다. [`update`](./update.md#cli-skills)가 같은 명령을 다시 실행하므로 명령을 기억할 필요가 없습니다. `-s`, `--name`, `--into`는 다른 source와 똑같이 동작합니다. `--track`, `--branch`, agent는 지원하지 않습니다.

- **승인은 이 컴퓨터에서만 유효합니다.** 명령을 입력하면 이 컴퓨터에서 승인한 것입니다. 다른 컴퓨터에서는 실행하기 전에 명령을 보여 주고 묻습니다. 터미널이 없거나 `--json`을 사용하면 실행을 거부합니다. 명령이 바뀌면 다시 승인해야 합니다. 승인은 `~/.local/state/skillshare/approved-commands.json`에 저장되며, 그 명령을 쓰는 skill이 더 이상 없으면 삭제됩니다(마지막 skill을 제거하거나 새 명령으로 바꾼 경우 등). 그 전에 취소하려면 목록에서 해당 항목을 삭제하세요. 파일을 삭제하면 모든 승인이 취소됩니다.
- **shell 없이 실행하는 명령 하나만 가능합니다.** 파이프, 변수, 리디렉션은 거부되며 제한 시간은 2분입니다. 명령은 `PATH`와 언어 설정을 받지만 다른 환경 변수는 받지 않습니다.
- **신뢰하는 프로그램에만 사용하세요.** 임시 홈 폴더는 샌드박스가 아닙니다. `HOME`을 무시하는 프로그램은 여전히 사용자의 파일에 쓸 수 있습니다.
- **비밀번호나 토큰을 명령에 넣지 마세요.** 명령은 `.metadata.json`에, 프로젝트에서는 `.skillshare/config.yaml`에도 일반 텍스트로 저장됩니다.

CLI의 설치 명령이 바뀌면 `skillshare install --from-command "<새 명령>"`을 실행하세요. `--force` 없이 이전 명령으로 설치한 skill을 교체하고, 기존 복사본은 [휴지통](./trash.md)으로 옮깁니다. 폴더 안에 있거나 다른 이름을 쓰는 skill이라면 같은 `--into`, `-s`, `--name`도 붙이세요. `update`가 실패하면 전체 명령을 보여 줍니다.

`install -p --frozen`은 이런 skill을 설치할 수 없습니다. 명령에는 고정할 commit이 없기 때문입니다.

### GitHub Shorthand

`owner/repo` 형식을 사용하세요 — 자동으로 `github.com/owner/repo`로 확장됩니다.

```bash
skillshare install anthropics/skills                    # Browse 모드
skillshare install anthropics/skills/skills/pdf         # 직접 설치
skillshare install ComposioHQ/awesome-claude-skills     # 다른 repo
```

### GitLab / Bitbucket / 기타 호스트

GitHub이 아닌 호스트에는 `domain/owner/repo` 형식을 사용하세요.

```bash
skillshare install gitlab.com/user/repo                 # GitLab
skillshare install bitbucket.org/team/skills            # Bitbucket
skillshare install git.company.com/team/skills          # Self-hosted
```

전체 URL과 SSH도 사용할 수 있습니다.

```bash
skillshare install https://gitlab.com/user/repo.git
skillshare install git@gitlab.com:user/repo.git
```

:::tip 커스텀 도메인에서의 self-managed GitLab
호스트 이름에 `gitlab` 또는 `jihulab`이 포함되어 있으면 nested subgroup 지원과 함께 자동으로 감지됩니다. 커스텀 도메인의 다른 self-managed GitLab 인스턴스(예: `git.company.com`)의 경우, 설정의 [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts)에 해당 호스트 이름을 추가하면 skillshare가 전체 URL 경로를 repository로 취급합니다. 설정 없이도 우회 방법으로 `.git`을 붙일 수 있습니다: `git.company.com/team/frontend/ui.git`.
:::

### Azure DevOps

`ado:` shorthand 또는 전체 Azure DevOps URL을 사용하세요.

```bash
# Shorthand (ado:org/project/repo)
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react    # 하위 디렉터리 포함

# 전체 HTTPS URL
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# 레거시 형식 (자동 정규화됨)
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## Discovery 모드 (Skill 둘러보기)

경로를 지정하지 않으면, skillshare는 repo를 clone하고 skill을 스캔한 후 인터랙티브 선택 화면을 표시합니다.

```bash
skillshare install anthropics/skills
```

```text
$ skillshare install anthropics/skills
✓ Source    github.com/anthropics/skills
  Found     20 skills

? Install which skills?
› ○ academy-guide        Complete terms in LICENSE.txt
  ○ algorithmic-art      Complete terms in LICENSE.txt
  ○ brand-guidelines     Complete terms in LICENSE.txt
  ○ canvas-design        Complete terms in LICENSE.txt
  ○ claude-api           Complete terms in LICENSE.txt
  ○ discernment-nudge
  ○ doc-coauthoring
  ○ docx                 Proprietary. LICENSE.txt has complete terms
  …

  ↑↓ move · space toggle · ctrl+a all · enter confirm · / filter · esc cancel
```

Discovery는 `.git`과, 보통 저장소 skill의 복사본을 담는 `.claude/`, `.agents/` 같은 타깃 디렉터리를 제외한 모든 디렉터리에서 `SKILL.md` 파일을 스캔합니다. `.curated/`나 `.system/`과 같은 그 밖의 숨김 디렉터리는 스캔되므로 그 안의 skill도 자동으로 발견됩니다. 다른 skill이 없는 저장소는 대신 루트의 `.agents/skills/`를 스캔합니다. Discovery는 저장소 안의 폴더를 가리키는 링크도 따라가지만, `.git` 안으로는 따라가지 않고, skill 폴더 안의 링크는 그 skill의 일부이므로 따라가지 않습니다. 직접 경로와 링크 양쪽으로 도달할 수 있는 skill은 직접 경로로 한 번만 표시됩니다. `--track` 설치는 이 링크를 따라가지 않으며, `sync`가 보는 내용과 일치합니다. 여러 skill이 발견되면, 선택 화면은 같은 폴더의 skill을 함께 나열하고 각 skill의 설명과 폴더를 보여 줍니다. 목록이 길면 `/`로 필터링할 수 있습니다.

`.agents/skills/` 폴백은 `.agents`와 `skills` 모두 실제 디렉터리여야 하며, `follow_source_links: true`여도 symlink나 junction은 허용하지 않습니다. 의도적으로 따라가는 저장소 루트는 계속 지원됩니다. 발견한 agent 설치 및 업데이트는 중간 또는 최종 대상 링크를 거부하고 게시 전에 감사합니다. 감사가 차단되면 기존 agent 내용은 유지됩니다. Git 소스에서 설치하는 skill, agent, 추적 저장소의 symlink가 저장소 밖이나 `.git` 폴더를 가리키면, 설치와 업데이트는 오류로 중단되며, 그 저장소나 커밋의 내용은 아무것도 설치되지 않습니다. 따라서 저장소가 컴퓨터의 다른 위치에 있는 파일을 skill이나 copy 모드 target으로 복사할 수 없습니다. 같은 저장소의 다른 파일이나 폴더를 가리키는 링크는 그 파일이나 폴더로 복사되며, 저장소의 폴더 하나만 설치할 때도 마찬가지입니다. 두 번째 링크로 같은 폴더에 다시 도달하거나, 복사 중인 폴더로 되돌아가는 링크가 있으면 설치가 오류로 멈춥니다.

repository 루트에 `.skillignore` 파일이 있으면, 일치하는 skill은 discovery에서 자동으로 제외됩니다. 아래 [.skillignore](#skillignore)를 참고하세요.

skill의 `SKILL.md`에 `license:` frontmatter 필드가 있으면, 선택 화면(예: `my-skill (MIT)`)과 단일 skill 설치의 확인 화면에 라이선스가 표시됩니다.

**팁**: 설치하지 않고 미리보려면 `--dry-run`을 사용하세요.
```bash
skillshare install anthropics/skills --dry-run
```

## 선택적 설치 (비인터랙티브)

프롬프트 없이 여러 skill이 있는 repo에서 특정 skill을 선택할 수 있습니다. `--skill` 플래그는 **fuzzy matching**과 **glob 패턴**을 지원합니다 — 정확한 이름을 찾지 못하면 glob 매칭(`*`, `?`, `[...]`)을 시도한 후, 가장 가까운 substring 매치로 폴백하고, 마지막으로 소스 기준 skill 상대 경로와 비교합니다.

```bash
# 이름으로 특정 skill 설치 (정확히 일치 또는 fuzzy)
skillshare install anthropics/skills -s pdf,commit

# glob 패턴에 일치하는 skill 설치
skillshare install anthropics/skills -s "core-*"

# 소스 기준 상대 경로로 설치 (예: 이름이 같은 skill이 두 개일 때)
skillshare install anthropics/skills -s skills/pdf

# 발견된 모든 skill 설치
skillshare install anthropics/skills --all

# 자동 승인 (multi-skill repo에서는 --all과 동일)
skillshare install anthropics/skills -y

# 다른 플래그와 조합
skillshare install anthropics/skills -s pdf --dry-run
skillshare install anthropics/skills --all -p
```

Glob 매칭은 대소문자를 구분하지 않습니다: `"Core-*"`는 `core-auth`, `CORE-DB` 등에 일치합니다.

소스에 이름이 같은 skill이 여러 개 있으면 `-s`는 각 경로를 표시하고 아무것도 설치하지 않습니다. 원하는 skill의 경로를 지정하세요(소스 루트에 있는 skill은 `.`). 이름이 그 경로 중 하나와도 같으면(예: 최상위 `pdf/` 폴더에 대한 `pdf`) 해당 skill이 설치됩니다. Git 소스에서는 `--all`과 glob 패턴이 그중 하나를 설치하고 다른 skill을 추가하는 명령을 표시합니다. `--update`를 함께 쓰거나 ZIP에서 설치할 때는 설치하지 않고 중단합니다.

:::tip Shell glob 보호
`*`가 현재 디렉터리의 파일 이름으로 확장되지 않도록 glob 패턴은 항상 따옴표로 감싸세요(`"core-*"`).
:::

CI/CD 파이프라인과 스크립트 워크플로우에 유용합니다.

## 직접 설치 (특정 경로)

전체 경로를 지정해 즉시 설치할 수 있습니다.

```bash
# 하위 디렉터리를 포함한 GitHub
skillshare install anthropics/skills/skills/pdf
skillshare install google-gemini/gemini-cli/packages/core/src/skills/builtin/skill-creator

# Fuzzy 하위 디렉터리 — 정확한 경로가 없으면 skill 이름으로 매칭
skillshare install runkids/my-skills/vue-best-practices

# 전체 URL
skillshare install github.com/user/repo/path/to/skill

# SSH URL
skillshare install git@github.com:user/repo.git

# 하위 디렉터리를 포함한 SSH URL (// 구분자 사용)
skillshare install git@github.com:user/repo.git//path/to/skill

# 로컬 경로
skillshare install ~/Downloads/my-skill
skillshare install /absolute/path/to/skill
```

로컬 경로는 source 디렉터리로 복사됩니다. Global mode에서는 `./my-skill` 같은 상대 경로가 절대 경로로 기록되므로 `update`와 [`check`](./check.md#local-path-installs)가 어느 디렉터리에서든 해당 경로를 찾을 수 있습니다. Project mode에서는 `.skillshare/config.yaml`을 여러 머신에서 공유하므로 입력한 그대로 기록됩니다. skill이 없는 폴더(예: 잘못 입력한 경로)는 거부되며 아무것도 복사되지 않습니다. `.claude` 같은 도구 폴더 안의 skill은 세지 않습니다. 절대 경로에서 프로젝트로 복사한 skill은 팀원에게 그 폴더가 없으므로 `config.yaml`에 기록되지 않습니다. 대신 skill 파일을 커밋하세요. `--track`을 사용하거나 skills 폴더가 프로젝트 밖에 있으면 그대로 기록되며, 팀원이 받을 수 없다는 경고가 표시됩니다.

:::tip Fuzzy 하위 디렉터리 해석
`owner/repo/skill-name`과 같은 하위 디렉터리 경로를 지정할 때, repo에 정확한 경로가 없으면 skillshare는 모든 `SKILL.md` 파일을 스캔하여 디렉터리 basename으로 매칭합니다. 같은 이름을 가진 skill이 여러 개면, 전체 경로와 함께 모호성 오류가 표시되어 정확한 것을 지정할 수 있습니다.
:::

## Config에서 설치 (인자 없음) {#install-from-config-no-arguments}

source 인자 없이 실행하면, `skillshare install`은 기록된 remote skill 메타데이터(global 모드) 또는 project `skills:` manifest(project 모드)를 읽어 로컬에 아직 없는 모든 remote skill을 설치합니다. 없는 agent도 설치합니다. global 모드에서는 [기록된 agent](#recorded-agents)를, project에서는 [`agents:` 목록](/docs/understand/agents#share-project-agents)을 설치합니다.

```bash
# Global — ~/.config/skillshare/skills/.metadata.json, ~/.config/skillshare/agents/.metadata.json을 읽음
skillshare install

# Project — .skillshare/config.yaml을 읽음
skillshare install -p
```

이를 통해 기록된 메타데이터/manifest는 **이식 가능한 skill 설정**이 됩니다 — 어떤 머신에서도 동일한 skill 구성을 재현하려면 공유하면 됩니다.

```bash
# 새 머신 설정
skillshare install       # 메타데이터로부터 remote skill과 tracked repo를 복원
skillshare sync          # target에 동기화

# 새 팀원 온보딩
git clone github.com/team/project && cd project
skillshare install -p    # project config의 remote skill과 agent 설치
skillshare sync
```

`tracked: true`인 skill은 전체 git 히스토리와 함께 clone되므로(--track과 동일), `skillshare update`가 정상적으로 동작합니다. 프로젝트의 고정 커밋이 바뀌었거나 tracked repo 폴더에 [`.git`이 없는](/docs/understand/tracked-repositories#files-without-git) 경우를 제외하고 디스크에 이미 존재하는 skill은 건너뜁니다. 그 경우에도 직접 편집한 skill, 직접 만든 커밋이 있는 저장소, 설치 기록이 없는 폴더(예: 직접 작성한 skill)는 `--force`를 사용할 때만 교체됩니다. [Lockfile](/docs/understand/project-skills#lockfile)을 참고하세요. 프로젝트에서 팀원이 config에서 옮긴 skill은 다시 설치되지 않고 [내 로컬 복사본도 함께 옮겨집니다](/docs/understand/project-skills#teammate-moves). 이는 tracked repo 디렉터리가 gitignore되어 로컬에 없는 fresh clone 이후 실행하는 복구 명령입니다. `--json`을 사용하면 프로젝트 잠금 파일이 다른 커밋을 가리켜도 기존 복사본을 건너뜁니다. 해당 고정 커밋으로 맞추려면 `--force`를 추가하세요. 옮겨진 skill은 `moved`에 나열되며 `skills`, `skipped`, `failed` 중 하나에도 포함됩니다. 이동으로 skill의 활성화 여부가 바뀌면 `warnings`에 표시됩니다.

### 기록된 agent {#recorded-agents}

global mode에서는 설치한 agent와 tracked agent repo가 agents source(기본값 `~/.config/skillshare/agents/`)의 `.metadata.json`에 기록됩니다. `skillshare install -g`는 그중 없는 것을 기록된 source와 branch에서 설치합니다. 이미 있는 파일이나 폴더는 바꾸지 않습니다. 직접 삭제한 agent는 다시 설치됩니다. 완전히 제거하려면 `skillshare uninstall agents <name> -g`를 실행하세요. 파일이 이미 없어도 동작합니다.

이전 버전으로 설치한 tracked agent repo에는 아직 기록이 없습니다. 다음에 `skillshare update agents --all -g` 또는 `skillshare install -g`를 실행하면 추가됩니다. 단, 하위 폴더에서 설치한 repo는 제외되므로 다시 설치해야 기록됩니다.

설치하지 못한 agent는 목록에 표시되고, `--json`에서는 `failed`에 들어갑니다. 기록된 skill이 없고 기록된 agent가 하나도 갖춰지지 않았거나 모든 skill이 실패하면 0이 아닌 코드로 종료합니다.

이 파일이 다른 머신에 전달되어야 기록을 쓸 수 있습니다. `skillshare push`와 `pull`은 기본적으로 skills source만 옮기므로, 함께 옮기려면 [`git_root`](/docs/reference/targets/configuration#git-root)를 `agents` 또는 `root`로 설정하세요. project는 대신 `config.yaml`에 agent를 나열합니다. [project agent를 팀과 공유하기](/docs/understand/agents#share-project-agents)를 참고하세요. 개별 agent의 소스는 skill과 마찬가지로 업데이트에 사용되므로 입력한 그대로 기록됩니다. 비공개 저장소에는 URL에 토큰을 넣지 말고 SSH나 [환경 변수](#private-repositories)를 사용하세요.

소스에 연결할 수 없는 등의 이유로 설치하지 못한 skill은 project 설정이나 global 기록에 남으므로, `skillshare install`을 다시 실행하면 재시도합니다. 이후 다른 skill을 설치하거나 이동해도 여기에서 제거되지 않습니다. global mode에서는 감사 확인에서 거부한 skill의 기록이 제거되며, Esc나 Ctrl-C로 확인을 닫으면 유지됩니다. 소스가 사라진 skill을 더 이상 설치하지 않으려면 [`skillshare uninstall <name>`](./uninstall.md#skills-without-a-folder)를 실행하세요.

:::tip push/pull vs config에서 설치
`push`/`pull`은 git을 통해 실제 skill **파일**을 동기화합니다. `install`은 config에서 실행 시 **source URL**로부터 다시 다운로드합니다. 이 둘은 상호 보완적입니다 — 어떤 상황에 어느 것을 써야 하는지는 [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync#alternative-install-from-config)를 참고하세요.
:::

인자 없이 install을 사용할 때는 `--name`, `--into`, `--track`, `--skill`, `--exclude`, `--all`, `--yes`, `--update`는 지원되지 않습니다(source 인자가 필요하기 때문). `--dry-run`, `--force`, `--skip-audit`, threshold override(`--audit-threshold` / `--threshold` / `-T`)는 예상대로 동작합니다. 프로젝트에서 `--dry-run`은 fetch하지 않습니다. tracked 저장소나 자체 `.git`이 있는 skill에 로컬 커밋이 있으면 잠긴 커밋으로의 이동이 거부될 수 있다고 경고만 합니다.

### CI용 frozen 설치 {#frozen-install}

`-p`와 함께 사용하면 `--frozen`은 인자 없는 install을 `.skillshare/skills.lock.json`과 대조하는 검사로 바꿉니다. 잠금 파일과 `config.yaml`은 쓰지 않습니다. `config.yaml`의 원격 skill이 다음 중 하나에 해당하면 종료 코드 1로 실패합니다.

- 잠금 항목이 없거나, 항목이 다른 source로 만들어졌습니다.
- 항목에 전체 커밋 SHA가 없어 검증할 수 없습니다.
- 다른 커밋으로 설치되어 있습니다. `--frozen`은 설치된 복사본을 옮기지 않으므로 `skillshare install -p`로 잠긴 커밋에 맞추세요.
- 설치 기록이 없는 폴더(예: 직접 작성한 skill)와 이름이 같습니다. 폴더 이름을 바꾸거나 `skillshare install -p --force`로 교체하세요. 추적 중인 저장소에 `.git`이 없으면 `install -p`는 `.metadata.json`이 없어도 파일을 고정된 커밋과 비교합니다. 일치하면 `.git`만 복원합니다. 다르면 `--force`를 사용해도 폴더를 변경하지 않습니다.
- 로컬 변경이 있습니다. 잠긴 `tree_hash` 또는 설치된 내용과 다른 파일이 있거나, tracked 저장소 checkout에 커밋되지 않은 변경이 있습니다.

신뢰할 수 없는 잠금은 아무것도 설치하기 전에 실패합니다. 없는 skill만 평소처럼 audit을 거쳐 잠긴 커밋으로 설치되므로 새 CI checkout도 통과합니다. 로컬 경로 source의 skill은 잠기지 않으며 그렇게 표시됩니다. 설치할 수 없으면 역시 종료 코드 1로 실패하고, 잠금 불일치와 별도로 보고됩니다.

`config.yaml`에 `skills:` 목록이 없는데 로컬 설치 기록에 설치되지 않은 원격 skill이 있으면, `install -p`는 목록을 다시 써 넣고(커밋하세요) `--frozen`은 실패합니다.

tracked agent repo도 같은 방식으로 `.skillshare/agents.lock.json`과 대조합니다. 각 repo는 커밋되지 않은 변경 없이 잠긴 커밋에 있어야 합니다. 이미 있는 agent 파일은 검사하지 않습니다. 어떤 버전인지는 project 자체의 커밋이 이미 말해 주기 때문입니다. 없는 agent는 잠긴 커밋으로 설치됩니다.

```bash
skillshare install -p --frozen
skillshare check -p --exit-code
```

첫 번째 명령은 잠금과 config가 어긋나면 작업을 실패시킵니다. 두 번째 명령은 upstream에 잠금에 아직 없는 커밋이 있으면 실패시킵니다. `--frozen`은 source 인자, `--dry-run`, `--force`와 함께 쓸 수 없고, 프로젝트에 `.skillshare/config.yaml`이 없으면 만들지 않고 실패합니다. project 모드에서만 동작합니다(`-p`를 쓰거나 프로젝트 안에서 실행하세요. 글로벌 모드에는 잠금 파일이 없습니다). 자동으로 켜지지 않습니다.

`--json`을 쓰면 불일치하거나 설치에 실패한 skill이 `failed`에도 담기고 `frozen` 배열에 skill마다, 그리고 agent마다(`"kind": "agent"` 포함) `{name, status, commit}`이 담깁니다. `status`는 `match`, `local`, `not_locked`, `source_differs`, `no_commit`, `commit_differs`, `tree_differs`, `install_failed` 중 하나입니다.

## Project 모드

프로젝트의 `.skillshare/skills/` 디렉터리에 skill을 설치합니다.

```bash
# 프로젝트에 skill 설치
skillshare install anthropics/skills/skills/pdf -p

# 프로젝트 내 하위 디렉터리에 설치
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/

# config에서 모든 remote skill 설치 (새 팀원용)
skillshare install -p
```

:::caution 프로젝트 루트를 자기 자신에게 설치하지 마세요
project 모드에서 프로젝트 루트로 해석되는 로컬 경로를 설치하는 것(예: `skillshare install ./ -p`)은 거부됩니다 — 루트를 그 자신의 `.skillshare/skills/` 하위 트리로 복사하면 destination으로 재귀하게 되기 때문입니다. 대신 특정 skill 하위 디렉터리를 지정하세요.

```bash
skillshare install ./my-skill -p
```

이 가드는 CLI와 Web UI([`skillshare ui`](./ui.md)) 모두에 적용됩니다.
:::

### 차이점

| | Global | Project (`-p`) |
|---|---|---|
| Destination | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| `--track` | 지원됨 | 지원됨 |
| Config 업데이트 | `config.yaml`의 `skills:`를 자동으로 재조정 | `.skillshare/config.yaml`의 `skills:`를 자동으로 재조정 |
| 인자 없는 install | config에 나열된 모든 skill 설치 | config에 나열된 모든 skill 설치 |

다른 source나 브랜치에서 같은 skill을 다시 설치하면(제거한 뒤, 또는 `--force`로 기존 복사본 위에) `.skillshare/config.yaml`의 항목과 `skills.lock.json`의 pin이 교체되어 팀원도 새 source에서 설치합니다. 그 밖의 항목은 이 머신의 설치 기록으로 다시 쓰이지 않습니다.

프로젝트에 설치된 skill이나 agent를 변경하는 명령은 차례대로 실행됩니다. `install -p`, `update`, `uninstall`, `move`, `link`, `unlink`, `trash restore`, `search`에서의 설치, plugin bundle, 그리고 대시보드의 같은 작업이 해당됩니다. 단, 모든 실행이 같은 상태 디렉터리(`XDG_STATE_HOME`)를 사용하고 macOS에서 프로젝트 경로의 대소문자 표기도 같아야 합니다. 하나가 실행 중이면 다른 명령은 끝날 때까지 최대 1분간(대시보드에서는 10초) 기다린 뒤, 그래도 끝나지 않으면 아무것도 변경하지 않고 `another skillshare process is still changing this project; retry when it finishes` 메시지와 함께 중단됩니다(`plugin update --all`은 네이티브 plugin을 먼저 업데이트하고 bundle만 기다립니다). 프롬프트에서 대기 중인 명령도 프로젝트를 점유하므로, 다른 명령이 계속 진행되게 하려면 프롬프트에 답하거나 취소하세요. `--dry-run`은 `.skillshare/config.yaml`이 없고 Git에서 무시될 때(`init -p --config local`)만 기다립니다. 이때는 새 파일을 쓰기 때문입니다. 상태 디렉터리를 사용할 수 없으면(홈 디렉터리가 없는 CI 사용자처럼 쓸 수 없거나 절대 경로가 아닌 경우) 명령은 기다리지 않고 진행하며 경고를 표시합니다(`--json`에서 `install`은 `warnings`에 넣고, 다른 명령은 stderr에 출력하며, 대시보드는 자체 로그에 기록하고 휴지통 화면에는 표시되지 않습니다). 그런 환경에서는 명령을 한 번에 하나씩 실행하세요.

**project 모드의 tracked repo**는 global과 동일하게 동작합니다 — repo는 `.git`이 보존된 채 clone되고 `.skillshare/.gitignore`에 추가됩니다(기본적으로 `.skillshare/logs/`, `.skillshare/trash/`, `.skillshare/backups/`, `.metadata.json` 파일도 함께 무시됩니다). `tracked: true` 플래그는 `.skillshare/config.yaml`에 자동으로 기록됩니다.

```bash
skillshare install github.com/team/skills --track -p
skillshare sync
```

전체 가이드는 [Project Setup](/docs/how-to/sharing/project-setup)을 참고하세요.

## 옵션

| 플래그 | 짧은 형식 | 설명 |
|------|-------|-------------|
| `--name <name>` | | 정확히 하나의 skill이 설치될 때 설치된 이름을 재정의 |
| `--into <dir>` | | 하위 디렉터리에 설치 (예: `--into frontend` 또는 `--into frontend/react`) |
| `--force` | `-f` | 기존 skill을 덮어쓰기; audit findings 차단(스캔 실패 제외) 및 cross-path 중복 검사를 재정의. 새 버전 설치가 실패하거나 차단되면 설치된 skill은 그대로 유지됨. 폴더 안에 따로 설치한 다른 skill이 있는 skill은 교체하지 않음 |
| `--update` | `-u` | 존재하면 업데이트 (git pull 또는 재설치) |
| `--branch <ref>` | `-b` | 설치할 git branch, tag 또는 commit SHA (기본값: remote 기본 브랜치) |
| `--track` | `-t` | tracked repo용으로 `.git`을 유지. `--all`, `--yes`, `--skill`, `--agent`와 함께 사용할 수 없습니다. |
| `--kind <skill\|agent>` | | 설치를 하나의 리소스 종류로 제한 |
| `--agent <names>` | `-a` | repo 또는 로컬 폴더에서 특정 agent만 선택 (쉼표로 구분) |
| `--skill` | `-s` | multi-skill repo 또는 로컬 폴더에서 특정 skill 선택 (쉼표로 구분; `core-*`와 같은 glob 패턴과 `skills/pdf`와 같은 소스 기준 상대 경로 지원). `--all`, `--yes`와 함께 사용할 수 없습니다. |
| `--exclude` | | 설치 중 특정 skill 건너뛰기 (쉼표로 구분; `test-*`와 같은 glob 패턴 지원) |
| `--all` | | 선택 프롬프트 없이 발견된 모든 skill 설치 |
| `--yes` | `-y` | 모든 프롬프트 자동 승인 (CI/CD에 적합). 터미널에서는 audit findings 확인을 계속 묻습니다 |
| `--skip-audit` | | 이번 설치에 대한 보안 감사를 건너뜀 |
| `--audit-threshold <t>`, `--threshold <t>` | `-T` | 이 명령의 audit 차단 threshold를 재정의 (`critical\|high\|medium\|low\|info`; 축약형: `c\|h\|m\|l\|i`, 추가로 `crit`, `med`) |
| `--audit-verbose` | | skill별 전체 audit 결과 표시 (기본값: 요약) |
| `--project` | `-p` | 프로젝트 `.skillshare/skills/`에 설치 |
| `--global` | `-g` | global `~/.config/skillshare/skills/`에 설치 |
| `--dry-run` | `-n` | 미리보기만 |
| `--frozen` | | `-p`와 함께, source 인자 없이 사용합니다. 원격 skill이 `.skillshare/skills.lock.json`과, 또는 tracked agent repo가 `.skillshare/agents.lock.json`과 일치하지 않으면 실패하며 두 잠금 파일 모두 쓰지 않습니다([CI용 frozen 설치](#frozen-install)) |
| `--from-command <command>` | | CLI의 설치 명령을 실행해 포함된 skill을 설치하고, 업데이트할 때 다시 실행합니다([CLI에 포함된 skill](#cli-skills)). source 인자 대신 사용합니다 |
| `--json` | | 비인터랙티브 JSON 출력. `--skill`/`--agent` 필터가 없으면 모두 선택. 기존 skill과 agent를 덮어쓰려면 `--force`가 필요하며 감사 차단은 계속 적용됨 |

## JSON 출력

```bash
skillshare install anthropics/skills --json
```

JSON 출력만으로는 기존 skill과 agent를 덮어쓰지 않습니다. 덮어쓰려면 `--force`를 명시하세요. 중복 검사로 건너뛴 이름은 `skipped` 배열에 표시되며, 다른 충돌은 `error` 또는 `failed`로 보고됩니다. `skills` 배열에는 설치된 이름만 포함됩니다. 프로젝트가 없는 폴더에서 실행한 `install -p --dry-run`처럼 프로젝트를 찾거나 만들 수 없으면 `{"error": "..."}`만 출력합니다.

명시적으로 지정한 비추적 skill 소스에 `--dry-run --json`을 추가하면 설치하지 않고 `{name, path}` 객체의 `planned` 배열을 받을 수 있습니다. Git 소스의 경우 dry-run 출력에 해석된 Git 클론 URL인 `clone_url`과, 브랜치 또는 ref가 해석되었을 때 `branch`도 함께 포함됩니다. 이름은 CLI의 설치 이름이며, Git 경로는 선택한 하위 디렉터리를 포함한 저장소 루트 기준 상대 경로입니다. 로컬 skill은 `.`을 사용하고, `--skill`로 고른 경우 폴더 안의 경로를 사용합니다. 설치될 agent도 `"kind": "agent"`와 함께 포함됩니다. 검색, `.skillignore`, 선택 규칙이 적용되며 JSON 모드에서 필터가 없으면 모두 선택됩니다. `skills`는 계속 설치된 이름만 보고하므로 dry-run에서는 비어 있습니다. 검색 후 선택한 skill이 없으면 `planned: []`를 반환합니다. 추적 및 설정 파일 기반 설치는 이 필드를 제공하지 않습니다. 기존 설치 대상과 다른 경로의 중복 설치는 이 읽기 전용 미리보기를 막지 않습니다.

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "skills": ["pdf", "commit", "review"],
  "skipped": [],
  "failed": [],
  "duration": "2.345s"
}
```

`--into`를 사용하면 `into` 필드가 포함됩니다.

```bash
skillshare install anthropics/skills --json --into frontend
```

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "into": "frontend",
  "skills": ["pdf", "commit"],
  "skipped": [],
  "failed": [],
  "duration": "1.890s"
}
```

agent 전용 설치의 경우에도, JSON 출력은 설치된 이름을 보고하기 위해 `skills` 배열을 그대로 사용합니다.

```bash
skillshare install github.com/user/agents --kind agent --json
```

```json
{
  "source": "github.com/user/agents",
  "tracked": false,
  "dry_run": false,
  "skills": ["reviewer", "tutor"],
  "skipped": [],
  "failed": [],
  "duration": "1.234s"
}
```

tracked 저장소, 단일 skill, 또는 소스나 config의 모든 skill이 보안 감사에 차단되는 등 설치 전체가 실패하면 명령은 0이 아닌 코드로 종료되고 `error` 필드에 실패한 각 skill과 이유가 담깁니다. 일부 skill만 실패하면 `failed`에 기록되고 명령은 0으로 종료됩니다. 단, config 설치에서는 skill의 `group`이 그 skill을 담을 수 없으면(group이 skill이거나, skill 안에 있거나, 파일이거나, tracked 저장소 안에 있는 경우) `--dry-run`에서도, 다른 skill이 설치되었어도 0이 아닌 코드로 종료합니다. 소스에서 설치하는 중에 중단되거나 기록을 저장하지 못하면 아직 처리하지 못한 skill도 `failed`에 들어가고 명령은 0이 아닌 코드로 종료됩니다. 선택한 agent 중 하나라도 실패하면 skill이 설치되었더라도 명령은 0이 아닌 코드로 종료되고 `error` 필드에 실패한 각 agent가 담깁니다. 감사 결과가 있어도 설치하려면 `--force`를 추가하세요. `--frozen`에서는 하나라도 불일치하거나 설치에 실패하면 종료 코드 1이 되며, 다른 skill이 일치해도 해당 skill이 `failed`에 나열됩니다.

```json
{
  "source": "github.com/user/evil-skills",
  "tracked": true,
  "dry_run": false,
  "skills": [],
  "skipped": [],
  "failed": [],
  "duration": "0.412s",
  "error": "blocked by security audit (use --force to override)"
}
```

## 중복 감지

skillshare는 이미 존재하는 것을 다시 설치하려는 시점을 자동으로 감지합니다.

### 동일 repo 재설치

skill이 이미 존재하고 **동일한 repo**에서 설치된 것이라면, skillshare는 실패 대신 경고와 함께 건너뜁니다.

```bash
skillshare install anthropics/skills/skills/pdf
# ✓ Installed pdf

skillshare install anthropics/skills/skills/pdf
# ⊘ pdf — already installed from same repo
```

새로고침하려면 `--update`를, 덮어쓰려면 `--force`를 사용하세요.

파일 해시가 기록된 Git 또는 로컬 경로의 개별 스킬의 경우 `install --update`는 `--dry-run`에서도 로컬 파일 수정, 추가 및 삭제를 확인합니다. `--force`로 변경 사항을 버리기 전에 다른 곳에 저장하세요.

skill의 경우 `--update`는 해당 source에서 설치한 항목만 새로고침합니다. `--name` 등으로 지정한 폴더에 직접 만든 skill이나 다른 source의 skill이 있으면 설치가 실패합니다. 덮어쓰려면 `--force`를 추가하세요. 여러 skill이 든 폴더에 무언가를 추가했다면 `--update` 없이 `--force`를 사용해야만 폴더를 교체합니다.

건너뛰는 것은 같은 repo의 같은 skill뿐입니다. `--name` 등으로 같은 repo의 다른 skill이 같은 폴더를 쓰게 되면, [아래](#conflict-with-different-repo)와 같이 충돌로 실패합니다.

tracked repo가 기록된 브랜치가 아닌 다른 브랜치를 체크아웃한 상태에서 `--update`를 사용하면, [`update`](./update.md#충돌-처리)와 마찬가지로 pull을 거부합니다.

[따라간 source 링크](../targets/configuration.md#follow_source_links) 뒤의 tracked repo에 `--update`를 사용하면, checkout에 커밋되지 않은 변경 사항이 있을 때 pull을 거부합니다. 먼저 commit하거나 stash하세요.

### Cross-path 중복

repo가 이미 한 위치에 설치되어 있는데 **다른** 위치에 설치하려고 하면, skillshare는 작업을 차단합니다.

```bash
# 첫 설치 (하위 디렉터리에)
skillshare install runkids/feature-radar --into feature-radar

# 나중에, 첫 설치를 잊어버리고
skillshare install runkids/feature-radar
# ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
#   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
```

이는 서로 다른 경로에서의 우발적인 중복을 방지합니다. 의도적으로 허용하려면 `--force`를 사용하세요.

### 다른 Repo와의 충돌 {#conflict-with-different-repo}

destination 디렉터리가 존재하지만 **다른** repo에서 설치된 것이라면, 오류 메시지에 원래 source가 포함됩니다.

```bash
skillshare install owner/repo-b --name my-skill
# ✗ my-skill already exists (installed from https://github.com/owner/repo-a.git). To overwrite, run the same install again with --force ("Force overwrite" in the dashboard). --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.
```

`--name`, `--into` 같은 다른 옵션은 그대로 두고, 같은 명령에 `--force`를 추가해 다시 실행하세요. `--force`는 명령이 선택하는 모든 항목에 적용되며, 해당 항목의 audit findings도 수락합니다. 일부 skill만 교체하려면 `--all`이나 `--yes` 대신 `--skill`을 사용하세요. `--json`도 이름을 지정하지 않으면 모두 선택합니다. `--track`에서는 항상 저장소 전체가 교체됩니다.

그 이름이 다른 skill을 묶는 폴더의 이름이면 `--force`는 안의 모든 skill과 함께 폴더를 삭제합니다. 다른 이름(`--name`)이나 다른 폴더(`--into`)에 설치하세요.

### 설치 기록이 없는 폴더 {#folder-without-an-install-record}

기록을 저장하는 동안 디스크가 가득 찬 경우처럼 폴더에 설치 기록이 없을 수 있습니다. 같은 설치를 다시 실행하세요. 폴더의 내용이 설치하려는 skill과 정확히 같으면 기록만 추가되고 폴더는 그대로 유지됩니다. 하나라도 다르면(`.DS_Store`처럼 시스템이 추가하는 파일은 제외) 폴더를 유지하고, 이미 존재한다고 알려 줍니다.

## 일반적인 시나리오

**기본 설치 이름:** 일반적으로 skill 디렉터리 이름을 사용합니다. 이름이 일반적인 `skill` 또는 `skills`이면 `SKILL.md` frontmatter의 유효한 `name`을 사용하고 소문자로 변환하고 공백을 하이픈으로 바꿉니다(예: `MinerU Document Extractor` → `mineru-document-extractor`). 이름이 없거나 유효하지 않거나 다른 skill 이름과 충돌하면 디렉터리 이름을 사용합니다. `--name`은 이 기본값을 덮어씁니다. 업데이트는 기존 설치 이름을 유지하며 `--track`의 저장소 이름 규칙은 바뀌지 않습니다.

**커스텀 이름으로 설치:**
```bash
skillshare install google-gemini/gemini-cli/.../skill-creator --name my-creator
# Installed as: ~/.config/skillshare/skills/my-creator/
```

`--name`은 install이 단일 skill로 해석될 때만 동작합니다.
`--track` 모드에서는 커스텀 이름이 tracked repo 디렉터리로 저장되며(자동으로 `_`가 접두사로 붙음), path separator나 `..`를 포함할 수 없습니다.
`--track`은 경로가 git 저장소의 루트이면 로컬 경로도 받습니다(`file:///path`처럼 clone됩니다). 그 외의 로컬 폴더는 `--track` 없이 설치하세요. `--track --force`는 새 clone이 성공한 뒤에만 기존 tracked repo를 교체하므로, 재설치가 실패해도 기존 repo는 남습니다. 그 tracked repo 자체이거나 그 안에 있는 로컬 소스(경로 또는 `file://` URL)는 거부됩니다. 하위 폴더에서 설치한 tracked repo에는 그 하위 폴더만 들어 있습니다. 같은 repo의 다른 하위 폴더를 추적하려고 하면 이미 설치된 것으로 건너뛰지 않고 거부됩니다([Tracked Repo](../../understand/tracked-repositories.md#installing-a-tracked-repo) 참조).

```bash
# ✅ 단일 skill (동작함)
skillshare install comeonzhj/Auto-Redbook-Skills --name haha

# ❌ 여러 개가 발견된 skill (오류)
skillshare install anthropics/skills --name my-skill
```

**기존 skill을 강제로 덮어쓰기:**
```bash
skillshare install ~/my-skill --force
```

**기존 skill 업데이트:**
```bash
# skill 이름으로 (저장된 source 사용)
skillshare install pdf --update

# 경로로 지정 (폴더 안의 skill)
skillshare install tools/docx --update

# source URL로
skillshare install anthropics/skills/skills/pdf --update
```

프로젝트 모드에서 상대 경로와 절대 경로가 같은 로컬 원본을 가리키면 `--update`는 기존 별칭을 유지합니다. `--into`는 같은 폴더를 지정하세요.

`--update`를 사용하면 설치된 skill의 경로가 같은 모양의 GitHub 축약형 `owner/repo`보다 우선합니다. 그 저장소에서 설치하려면 전체 URL을 쓰거나 `--skill` 또는 `--track`을 지정하세요.

**하위 디렉터리에 설치:**
```bash
# 카테고리별 정리
skillshare install ~/my-skill --into frontend
# → ~/.config/skillshare/skills/frontend/my-skill/

# 다단계 nesting
skillshare install anthropics/skills -s pdf --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/pdf/

# sync 후, target에는 flat name으로 표시됨: frontend__my-skill, frontend__react__pdf
```

폴더 전략은 [Organizing Skills](/docs/how-to/daily-tasks/organizing-skills)를 참고하세요.

**특정 브랜치에서 설치:**
```bash
# 브랜치에서 일반 설치
skillshare install github.com/team/skills --branch develop --all

# 특정 브랜치를 tracking
skillshare install github.com/team/skills --track --branch frontend

# 동일한 repo, 다른 브랜치 (충돌을 피하기 위해 --name 사용)
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

**tag 또는 commit SHA로 고정 (재현 가능한 설치):**
```bash
# 릴리스 tag로 고정
skillshare install github.com/team/skills --branch v1.2.0 --all

# 특정 커밋으로 고정 (전체 또는 축약 SHA)
skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
```

웹 URL도 같은 방식으로 고정됩니다: `skillshare install github.com/team/skills/tree/v1.2.0/skills/foo`는 tag `v1.2.0`에서 설치합니다. GitLab(`-/tree/<ref>/`)과 Bitbucket(`src/<ref>/`) URL도 동작합니다. `tree/feature/x/skills/foo`처럼 `/`가 포함된 브랜치 이름은 remote의 브랜치와 tag에 대조해 매칭합니다. `main`으로 이름이 바뀐 뒤의 `tree/master/`처럼 remote에 더 이상 없는 ref는 기본 브랜치로 대체하지 않고 설치를 실패시킵니다. GitHub가 기본 브랜치에 사용하는 `tree/HEAD/` 링크는 remote의 기본 브랜치에서 설치합니다. 명시적인 `--branch`는 URL의 ref보다 우선합니다.

프로젝트에서는 보통 이 방법이 필요 없습니다: `.skillshare/skills.lock.json`이 이미 모든 원격 skill을 설치된 커밋에 고정해두며, `skillshare update`가 그 고정을 옮깁니다. 자세한 내용은 [Lockfile](/docs/understand/project-skills#lockfile)을 참고하세요.

고정된 ref는 skill 메타데이터에 저장되므로, `skillshare update`는 동일한 리비전을 다시 설치하고 `skillshare check`는 SHA 고정을 remote에 접속하지 않고 최신 상태로 보고합니다. `--track`에는 브랜치가 필요합니다. tag나 commit SHA는 clone을 detached 상태로 두어 `skillshare update`가 pull할 대상이 없으므로 설치가 거부됩니다.

**팀 repo 설치 (tracked):**
```bash
skillshare install addyosmani/web-quality-skills --track --name team-skills
```

```text
$ skillshare install addyosmani/web-quality-skills --track --name team-skills
✓ Source    github.com/addyosmani/web-quality-skills
  Found     6 skills
  Skills    accessibility, best-practices, core-web-vitals, performance, seo, web-quality-audit
! Audit     63 findings: HIGH=1, MEDIUM=1, LOW=60, INFO=1 — findings detected, but none at/above block threshold (CRITICAL) · risk CRITICAL (100/100)
✓ Install   _team-skills → ~/.config/skillshare/skills/_team-skills · 1.9s

Next
  skillshare sync                 link them into your targets
  skillshare update _team-skills  update this repo later
```

## Private Repository {#private-repositories}

### SSH (권장)

SSH가 가장 간단한 방법입니다 — SSH 키가 설정되어 있으면 바로 동작합니다.

```bash
skillshare install git@github.com:org/private-skills.git --track
skillshare install git@gitlab.com:org/skills.git --track
skillshare install git@bitbucket.org:team/skills.git --track
skillshare install git@ssh.dev.azure.com:v3/org/project/skills --track

# 하위 디렉터리 포함
skillshare install git@github.com:org/skills.git//frontend-react
```

### 토큰을 사용한 HTTPS

적절한 환경 변수를 설정하고 일반 HTTPS URL을 사용하세요. skillshare는 토큰을 자동으로 감지하여 clone 시 주입합니다.

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

| 플랫폼 | 환경 변수 | 토큰 종류 |
|----------|---------|------------|
| `github.com` | `GITHUB_TOKEN` | Personal access token (`repo` scope) |
| `gitlab.com` | `GITLAB_TOKEN` | Personal access 또는 CI job token |
| Bitbucket | `BITBUCKET_TOKEN` | Repository token, 또는 app password (`BITBUCKET_USERNAME`과 함께) |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` | Personal Access Token (Code: Read scope) |
| 모든 호스트 | `SKILLSHARE_GIT_TOKEN` | 범용 폴백 |

공급자 토큰은 HTTPS 기본 포트(또는 443)의 `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, `cnb.cool`에만 전송됩니다. 자체 호스팅 Gitea/CNB는 이름에 공급자 이름이 포함되어도 `gitea_hosts`/`cnb_hosts`에 정확한 호스트명을 등록해야 합니다. 자체 호스팅 GitHub/GitLab 등에는 호스트별 Git credential helper를 사용하거나 해당 실행에만 `SKILLSHARE_GIT_TOKEN`을 설정하세요. 이 범용 폴백은 **모든 HTTPS 소스**에 전송될 수 있습니다. 공급자처럼 보이는 이름만으로는 공급자 토큰 전송이 허용되지 않습니다.

플랫폼별 변수가 `SKILLSHARE_GIT_TOKEN`보다 우선합니다.

token은 URL의 호스트와 포트로 범위가 제한된 credential helper를 통해 git에 전달되므로 `ps` 출력 같은 프로세스 인자에 나타나지 않습니다. 호스트와 포트에 token이 적용되는 동안 git은 해당 주소에 대해 사용자의 credential helper나 키체인에 묻지 않으며 아무것도 저장하지 않습니다.

URL 자체에 token을 넣지 마세요. project의 `config.yaml`과 `skills.lock.json`, 그리고 [`hub index`](./hub.md)가 만드는 인덱스에는 소스 URL의 로그인 정보가 기록되지 않으므로, 팀원에게는 해당 저장소에 대한 자신의 접근 권한이 필요합니다. 로그인 정보로 설치한 머신은 업데이트를 위해 이를 설치 기록(`.metadata.json`)과 tracked repo의 clone에 보관하며, global 기록은 `skillshare push`로 함께 옮겨집니다. v0.38.10까지의 버전은 project 파일과 인덱스에도 로그인 정보를 기록했습니다. 인덱스는 `hub index`를 다시 실행하면 로그인 정보 없이 만들어집니다. 이미 로그인 정보가 있는 project 항목은 팀원이 그 정보로 설치할 수 있으므로 업데이트와 `install -p`가 바꾸지 않습니다. 해당 항목은 [`skillshare doctor -p`](./doctor.md)가 나열합니다. 두 파일의 URL에서 지우고, 이미 커밋한 token은 폐기하세요. 그 token으로 설치한 머신은 로그인 정보가 없는 URL을 원래와 같은 옵션(`--track`, `--into` 등)과 `--force`로 한 번 다시 설치할 때까지 계속 그것을 사용합니다. `--force`는 로컬 변경 사항을 버립니다.

공식 토큰 문서:
- GitHub: [Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab: [Token overview](https://docs.gitlab.com/security/tokens/)
- Bitbucket: [Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)
- Azure DevOps: [Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

Bitbucket app password의 경우, username도 함께 설정하세요.

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### CI/CD 예시

**GitHub Actions:**

```yaml
- name: Install shared skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: skillshare install https://github.com/org/skills.git --track
```

**GitLab CI:**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines:**

```yaml
- step:
    name: Install shared skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # app password용
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

**Azure Pipelines:**

```yaml
- script: skillshare install https://dev.azure.com/org/project/_git/skills --track
  env:
    AZURE_DEVOPS_TOKEN: $(System.AccessToken)
```

## 보안 스캐닝

모든 skill은 설치 중에 보안 위협에 대해 자동으로 스캔됩니다.

- 차단 임계값 이상의 findings는 **설치를 차단합니다**. 임계값은 `audit.block_threshold`, 없으면 `audit.profile`의 레벨, 그것도 없으면 `CRITICAL`입니다. 프로젝트에서 설정하지 않은 항목은 글로벌 config의 값을 따릅니다. 터미널에서는 먼저 확인합니다: [대화형 확인](#interactive-confirmation) 참고
- 스캔을 실행할 수 없으면(예: `audit-rules.yaml`에 잘못된 정규식이 있음) 설치가 차단되고 제거됩니다. `--force`로는 무시할 수 없으니 원인을 고치거나 `--skip-audit`을 사용하세요
- 그보다 낮은 findings는 경고로 표시되며 위험 점수 컨텍스트를 포함합니다
- `audit.block_threshold`는 차단 레벨만 제어합니다; 스캔 자체를 비활성화하지는 **않습니다**
- audit을 항상 건너뛰는 config 스위치는 없습니다; 필요할 때는 명령별로 `--skip-audit`을 사용하세요
- `--audit-threshold`, `--threshold`, 또는 `-T`로 명령별로 threshold를 재정의할 수 있습니다

Threshold 설정 예시:

```yaml
audit:
  block_threshold: HIGH
```

```bash
# 차단됨 — critical 위협 감지
skillshare install evil-skill
# → Installation blocked at active threshold. Use --force to override.

# 경고에도 불구하고 강제 설치
skillshare install suspicious-skill --force

# 스캔 완전히 건너뛰기 (주의해서 사용)
skillshare install suspicious-skill --skip-audit

# 명령별 threshold override (같은 의미)
skillshare install suspicious-skill --audit-threshold high
skillshare install suspicious-skill --threshold high
skillshare install suspicious-skill -T h
```

findings로 인한 차단 결정을 재정의하려면 `--force`를, 스캔 자체를 우회하려면 `--skip-audit`을 사용하세요. 스캐닝에 대한 자세한 내용은 [audit](/docs/reference/commands/audit)을 참고하세요.

### 대화형 확인 {#interactive-confirmation}

터미널에서는 findings가 threshold에 도달한 skill이나 agent를 곧바로 차단하지 않습니다. `install`은 findings를 나열하고 기본값을 **No**로 하여 묻습니다. 이는 `--all` 또는 여러 skill 설치의 모든 skill과 config로부터의 설치에도 적용됩니다:

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Destructive command in a shell snippet (SKILL.md:12)
? Install anyway?   Yes   No
```

- **Yes**는 skill을 설치하고, `--force`와 같이 수락한 findings를 `.metadata.json`에 기록하므로 이후 `skillshare update`는 해당 findings에서 다시 차단되지 않습니다
- **No**는 `Cancelled. Nothing was installed.`를 출력하고 아무것도 쓰지 않습니다. 이미 설치된 skill은 그대로 유지됩니다. 명령은 이를 security audit에 의한 차단으로 보고하고 0이 아닌 코드로 종료합니다

터미널이 없거나 `--json`을 사용하면 아무것도 묻지 않습니다. 설치는 차단되고 명령은 이전처럼 0이 아닌 코드로 종료됩니다. `--force`와 `--skip-audit`의 의미는 그대로입니다. 실행할 수 없는 스캔은 확인 대상으로 제시되지 않습니다. `--yes`는 모든 skill을 선택할 뿐 이 질문에는 답하지 않습니다. `--track`으로 설치하는 tracked 저장소는 묻지 않으며, `--force`를 사용하지 않으면 계속 차단됩니다. 잠금 파일에 고정된 커밋으로 옮기는 체크아웃은 같은 방식으로 묻습니다. 단, `--frozen`에서는 절대 묻지 않습니다.

install 결정은 **finding severity vs threshold**를 기준으로 합니다. Risk score/label은 컨텍스트로 보고될 뿐 그 자체로 설치를 차단하지 않습니다. 기본적으로 audit findings는 (severity와 메시지로 그룹화된) 요약으로 표시됩니다. 전체 목록을 보려면 `--audit-verbose`를 사용하세요.

### Tracked Repo Audit Gate (`--track`)

Tracked repo는 동일한 threshold 모델을 사용하지만, 스캔 범위와 실패 처리는 더 엄격합니다.

- 신규 `--track` 설치는 (skill 폴더 하나가 아니라) **clone된 repository 전체**를 스캔합니다
- threshold 이상의 findings는 `--force`가 사용되지 않는 한 설치를 차단합니다
- 스캔을 실행할 수 없는 경우에도 `--force`와 관계없이 설치를 차단합니다
- 신규 설치가 차단되면, skillshare는 source에서 clone된 repo를 자동으로 제거합니다
- 자동 정리가 실패하면, install은 명시적인 오류를 반환하고 경로를 수동으로 제거하라고 안내합니다

install을 통한 tracked repo 업데이트(`skillshare install <repo> --track --update`)도 동일한 격리 후보 감사 흐름을 사용합니다.

- 임시 checkout에서 pull과 감사를 실행하며 기존 source 디렉터리를 변경하지 않습니다
- 거부 또는 스캔 오류 시 기존 checkout과 metadata가 유지됩니다
- 승인한 정확한 commit을 게시하며 upstream에서 다시 pull하지 않습니다
- `--force`는 findings를 무시할 수 있지만 스캔 오류는 무시할 수 없습니다

### `--force` vs `--skip-audit`

둘 다 설치 차단을 해제할 수 있지만, 동작 방식은 다릅니다.

| 플래그 | Audit 실행 여부 | 동작 |
|------|------------------|------|
| `--force` | Audit은 계속 실행됨 | Findings는 계속 생성/기록됨; threshold에 걸려도 install은 계속 진행됨 |
| `--skip-audit` | Audit이 건너뛰어짐 | 이번 install에는 스캔이 수행되지 않음 |

권장 사용법:

- findings에 대한 가시성을 계속 유지하고 싶다면 `--force`를 선호하세요.
- 스캔을 의도적으로 우회해야 할 때만 `--skip-audit`을 사용하세요.
- 둘 다 설정된 경우, 실제로는 `--skip-audit`이 우선합니다 (스캔이 건너뛰어짐).

## Skill 제외하기 {#excluding-skills}

### `--exclude` 플래그

multi-skill repo에서 설치할 때 특정 skill을 건너뜁니다. 정확한 이름과 **glob 패턴** 모두를 지원합니다.

```bash
# 특정 skill을 제외한 나머지 전체 설치
skillshare install anthropics/skills --all --exclude cli-sentry,delayed-command

# glob 패턴으로 제외
skillshare install anthropics/skills --all --exclude "test-*"

# -y와 함께도 동작
skillshare install org/skills -y --exclude internal-tool

# 세밀한 제어를 위해 --skill과 조합
skillshare install org/skills -s pdf,commit,docs --exclude docs
```

skill이 제외되면, 무엇이 건너뛰어졌는지 메시지로 표시됩니다: `Excluded 2 skills: cli-sentry, delayed-command`.

`--exclude`는 이름만 받으며 경로는 받지 않습니다. `b[2]`와 `b2`라는 skill이 있으면 `--exclude "b[2]"`는 `b[2]`만 건너뜁니다. 정확히 일치하는 이름이 패턴보다 우선합니다.

:::note Multi-skill discovery 필요
`--exclude`는 여러 skill을 포함하는 **git repo** 또는 `--skill`을 쓴 로컬 폴더에서 설치할 때만 동작합니다. `--all`, `--yes`, `--skill`, 그리고 인터랙티브 선택 모드와 함께 동작합니다. 직접 설치(폴더 전체를 설치하는 로컬 경로 또는 단일 skill git URL)에는 `--exclude`가 적용되지 않으며, 지정하면 경고가 표시됩니다.
:::

### .skillignore {#skillignore}

Repository 관리자는 repo 루트에 `.skillignore` 파일을 만들어 discovery에서 skill을 숨길 수 있습니다. 해당 repo에서 설치하는 사용자는 선택 화면에서 이 skill들을 절대 보지 못합니다.

```text title=".skillignore"
# 내부 도구 — 공개용이 아님
validation-scripts
scaffold-template

# 모든 test/eval skill 제외
prompt-eval-*

# 그룹 디렉터리 전체 제외
internal-tools
```

**실제 예시** — [`runkids/my-skills`](https://github.com/runkids/my-skills)는 `.skillignore`를 사용해 skill이 아닌 디렉터리와 내부 도구를 제외합니다.

```text title=".skillignore"
skillshare
feature-radar
```

`--exclude`와 결합하면, 사용자는 선택 범위를 더 좁힐 수 있습니다.

```bash
skillshare install runkids/my-skills --exclude seo
```

**형식** — [gitignore 문법](https://git-scm.com/docs/gitignore)을 사용합니다.

| 패턴 | 예시 | 동작 |
|---------|---------|------|
| 정확한 이름 | `validation-scripts` | 해당 경로의 skill에 일치 |
| 그룹 매치 | `feature-radar` | `feature-radar/` 아래 **모든** skill에 일치 |
| 정확한 경로 | `feature-radar/feature-radar` | 해당 특정 skill만 |
| `*` 와일드카드 | `prompt-eval-*` | 한 세그먼트에 일치 (`/`를 넘지 않음) |
| `**` | `**/temp` | 임의의 디렉터리 깊이에 일치 |
| `?` | `?.md` | 문자 하나에 일치 |
| `[abc]` | `[Tt]est` | 문자 클래스 |
| `!pattern` | `!important` | 부정 — 이전에 매치된 skill을 un-ignore |
| `/pattern` | `/root-only` | `.skillignore` 위치에 anchor됨 |
| `pattern/` | `build/` | 디렉터리 전용 매치 |
| `\#`, `\!` | `\#file` | 이스케이프된 리터럴 문자 |

`#`으로 시작하는 줄은 주석입니다. 빈 줄은 무시됩니다.

**권장 시나리오:**
- 내부 도구나 작업 중인 skill을 숨기면서 multi-skill repository를 공개할 때
- 그룹화된 skill 디렉터리가 있는 monorepo에서 그룹 전체를 제외할 때 (예: `internal-tools`)
- 관리자 수준의 가시성 규칙을 강제해 특정 skill을 모든 설치자가 절대 발견하지 못하게 할 때

**적합하지 않은 경우:**
- 직접 로컬 경로 설치 (discovery를 건너뜀)
- 단일 skill 직접 설치 (`--exclude`와 유사하게, 직접 설치 경로에서는 무시됨)

`.skillignore`는 git repo discovery 동안 적용되므로, discovery 기반의 모든 설치 경로(`--all`, `--skill`, `--yes`, 인터랙티브 선택)에 영향을 줍니다. 직접 로컬 경로 설치(discovery를 완전히 건너뜀)에는 적용되지 **않습니다**.

:::tip .skillignore의 범위
**Repo 레벨** `.skillignore`(repository 루트에 위치)는 사용자가 해당 repo에서 설치할 때 어떤 skill이 발견 가능한지를 제어합니다. 설치 후, tracked repo는 자신의 `.skillignore`를 유지하며, 이는 `doctor`, `status`, `list`, `sync`, `audit`, `diff`, `check`에서도 존중됩니다.

**Source-root** `.skillignore`(`~/.config/skillshare/skills/.skillignore`)는 tracked/non-tracked 여부와 관계없이 모든 skill에 전역으로 적용됩니다. skill을 삭제하지 않고 일시적으로 음소거하거나 패턴(예: `draft-*`)을 제외할 때 사용하세요.
:::

### `.skillignore` vs `--exclude`

| | `.skillignore` | `--exclude` |
|---|---|---|
| **제어 주체** | Repo 관리자 | 설치하는 사용자 |
| **위치** | repo 루트의 `.skillignore` | CLI 플래그 |
| **적용 시점** | discovery 중 (선택 이전) | discovery 이후 (프롬프트 이전) |
| **범위** | 이 repo에서 설치하는 모든 사용자 | 이번 설치만 |
| **요구 사항** | 여러 skill을 가진 git repo, 또는 `-s`를 쓴 로컬 폴더 | 여러 skill을 가진 git repo, 또는 `-s`를 쓴 로컬 폴더 |

## Agent 지원

repository를 설치할 때, skillshare는 skill과 함께 agent(독립된 `.md` 파일)를 자동으로 감지합니다.

- repo에 `agents/` 디렉터리가 있으면, 그 안의 `.md` 파일이 agent 후보로 발견됩니다
- repo에 `skills/`와 `agents/`가 모두 있으면, 둘 다 설치됩니다
- repo 루트에 (`SKILL.md` 없이) 느슨한 `.md` 파일만 있으면, agent로 취급됩니다

### 명시적 Agent 플래그

```bash
# repo에서 agent만 설치
skillshare install github.com/user/repo --kind agent

# 이름으로 특정 agent 설치 (-a shorthand)
skillshare install github.com/user/repo -a tutor,reviewer

# 파일 경로로 agent 하나 설치
skillshare install github.com/user/repo/agents/tutor.md

# project 모드와 조합
skillshare install github.com/user/repo --kind agent -p
```

`-a <name>` 플래그는 skill의 `-s <name>`에 해당하는 agent용 플래그입니다. Agent는 `~/.config/skillshare/agents/`(global) 또는 `.skillshare/agents/`(project)에 설치됩니다. 전체 개념은 [Agents](/docs/understand/agents)를 참고하세요.

agent 파일 하나를 가리키는 경로는 그 agent만 설치하고 `-a`와 같은 source를 기록하므로, 이후 업데이트는 파일이 있는 디렉터리를 읽습니다. `--track`과 함께 쓸 수 없습니다.

로컬 폴더도 무엇을 가져올지 지정하면 같은 방식으로 검색합니다. `-s <names>`, `-a <names>`, `--kind agent` 중 하나를 쓰면 지정한 것만 설치됩니다. 아무것도 쓰지 않으면 `--all`을 붙여도 폴더 전체가 skill 하나로 설치됩니다. 로컬 git 저장소의 agent를 추적하려면 agent를 commit한 뒤 저장소의 루트 폴더를 `--track --kind agent`와 함께 지정하세요. agent가 없는 저장소는 거부됩니다.

### 혼합 Repo에서 Skill과 Agent 범위 지정

repo에 skill과 agent가 모두 있을 때, 필터는 정확히 무엇이 설치될지를 제어합니다.

| 플래그 | 설치되는 것 |
|-------|---------------------|
| _(없음)_ | 모든 skill과 모든 agent |
| `--all` / `--yes` | 모든 skill과 모든 agent |
| `-s <names>` | 지정한 skill만 — **agent는 제외** |
| `-s <names> -a <names>` | 지정한 skill과 지정한 agent |
| `-a <names>` | 지정한 agent만 |
| `--kind agent` | agent만 — **skill은 제외** |

```bash
# 혼합 repo에서 skill 하나만 설치 — agent는 딸려오지 않음
skillshare install github.com/user/repo -s pdf

# skill 하나와 agent 하나를 함께 설치
skillshare install github.com/user/repo -s pdf -a tutor
```

알 수 없는 `-a` 이름은 어떤 skill도 설치되기 전에 명령 전체를 즉시 실패시킵니다 — 따라서 자동화가 절반만 완료된 설치를 보는 일은 없습니다.

## 설치 이후

항상 sync를 실행해 target에 배포하세요.

```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync  # ← 잊지 마세요!
```

## 참고 항목

- [list](/docs/reference/commands/list) — 설치된 skill 보기
- [update](/docs/reference/commands/update) — skill 또는 tracked repo 업데이트
- [upgrade](/docs/reference/commands/upgrade) — CLI 및 built-in skill 업그레이드
- [uninstall](/docs/reference/commands/uninstall) — skill 제거
- [sync](/docs/reference/commands/sync) — skill을 target에 동기화
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — tracked repo를 이용한 조직 공유
