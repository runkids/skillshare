---
sidebar_position: 1
---

# ui

시각적인 Skill 관리를 위한 웹 대시보드를 실행합니다.

원격 검색(`GET /api/search`)과 설치 미리 보기(`GET /api/preview`)는 변경 작업과 같은 origin 검사를 사용하며, cross-site 브라우저 요청은 가져오기 전에 거부합니다. 브라우저 origin/fetch 헤더가 없는 직접 클라이언트는 계속 지원됩니다. GitHub API 인증 정보는 HTTPS `api.github.com`, `raw.githubusercontent.com`의 기본 포트 또는 443으로 제한되며 cross-origin 리디렉션에서는 제거됩니다.

```bash
skillshare ui                  # 포그라운드에서 실행
skillshare ui start            # 백그라운드 서버 시작(또는 기존 서버 재사용)
skillshare ui stop             # 백그라운드 서버 중지
```

기본 브라우저에서 `http://127.0.0.1:19420`을 엽니다.

## 모드

| Mode | 동작 |
|------|----------|
| `skillshare ui` (기본값) | UI 서버를 포그라운드에서 실행합니다. `Ctrl+C`로 중지합니다 |
| `skillshare ui start` | UI를 백그라운드에서 시작합니다. 프로젝트 또는 전역 설정과 신뢰할 수 있는 출처가 모두 일치할 때만 정상 작동 중인 서버를 재사용합니다. 그렇지 않으면 다른 `--port`를 지정하거나 기존 서버를 먼저 중지하세요. |
| `skillshare ui stop` | `skillshare ui start`로 시작한 백그라운드 UI 서버를 중지합니다 |

## 사용 시점

- 시각적인 웹 인터페이스로 skill, target, sync를 관리
- CLI 플래그를 외우지 않고도 skill을 탐색하고 설치
- 시각적인 findings 리포트로 보안 감사를 실행
- CLI에 익숙하지 않은 팀원과 대시보드 화면을 공유

## 플래그

| Flag | 기본값 | 설명 |
|------|---------|-------------|
| `-p`, `--project` | | project mode로 실행합니다(`.skillshare/` 사용) |
| `-g`, `--global` | | global mode로 실행합니다(`~/.config/skillshare/` 사용) |
| `--port <port>` | `19420` | HTTP 서버 포트 |
| `--host <host>` | `127.0.0.1` | 바인딩 주소(Docker에서는 `0.0.0.0` 사용) |
| `-b`, `--base-path <path>` | | reverse proxy용 하위 경로(예: `/skillshare`) |
| `--trusted-origin <url>` | | 대시보드가 응답하는 또 다른 주소. [reverse proxy](#reverse-proxy) 뒤의 `https://tools.example.com` 등. 여러 개는 반복해서 지정 |
| `--no-open` | `false` | 브라우저를 자동으로 열지 않음 |
| `--app` | `false` | 가능한 경우 대시보드를 데스크톱 스타일의 Chromium 앱 창으로 엽니다(`start` mode 전용) |
| `--clear-cache` | | 포그라운드 형태에서는 캐시된 UI 자산을 지우고 종료합니다. `start`와 함께 사용하면 캐시를 지운 후 백그라운드에서 시작합니다 |

:::tip 자동 감지
현재 디렉터리에 `.skillshare/config.yaml`이 존재하면 대시보드가 자동으로 project mode로 시작됩니다. global mode를 강제하려면 `-g`를 사용하세요.
:::

## 예제

```bash
# 기본값: localhost:19420에서 브라우저를 엽니다(포그라운드)
skillshare ui

# Project mode(.skillshare/ skill 관리)
skillshare ui -p

# 사용자 지정 포트
skillshare ui --port 8080

# Docker / 원격 접속
skillshare ui --host 0.0.0.0 --no-open

# 백그라운드에서 시작하고 셸로 복귀
skillshare ui start

# 크롬 없는 데스크톱 스타일 앱 창으로 시작
skillshare ui start --app

# 백그라운드 서버 중지(기억된 host/port 사용)
skillshare ui stop

# 캐시된 UI 자산을 지운 후 백그라운드에서 새로 시작
skillshare ui start --clear-cache
```

## 대시보드 페이지

사이드바는 페이지를 작업별로 그룹화합니다: 동기화, 관리 대상, 배포 위치, 유지 관리. 이름 아래 줄에는 `Global · ~/.config/skillshare`처럼 mode와 해당 폴더가 표시됩니다.

일부 페이지는 주의가 필요할 때 사이드바에 개수를 표시합니다. 대시보드 탭이 열려 있는 동안 이 개수는 15초마다 새로고침됩니다:

- **Sync**: sync가 적용할 변경 사항
- **Git Sync**: 커밋되지 않은 파일, 또는 트리가 깨끗할 때 아직 push되지 않은 커밋
- **Audit**: 마지막 스캔에서 차단된 skill과 agent(스캔을 실행한 후 표시됨)

| Page | 설명 |
|------|-------------|
| **Dashboard** | skill, agent, extras, MCP 서버, hook, plugin, target의 개수와 주의가 필요한 항목. 커밋되지 않은 변경 사항이 있거나 git 상태를 읽을 수 없는 tracked repo를 제거하면 이유를 알려 주고 다시 확인한 뒤 repo를 그대로 휴지통으로 옮깁니다(`uninstall --force`와 같음). metadata에는 기록되어 있지만 이 컴퓨터에 clone되지 않은 tracked repo는 **이 컴퓨터에 체크아웃이 없습니다**로 표시되며, 제거하면 그 기록과 감사 승인만 삭제되고 휴지통으로 옮겨지는 것은 없습니다. 확인하기 전에 체크아웃이 생기면 그렇게 알려 주며, **제거**를 다시 선택하면 됩니다. **버전 상태**에는 CLI와 내장 스킬 버전이 표시되며, `.skillignore`가 스킬을 비활성화하면 sync가 symlink mode가 아닌 어떤 target에도 배포하지 않으므로 **비활성화됨**으로 표시됩니다. **관계도** 탭은 source에서 각 target으로 무엇이 가는지(skill, agent, extras, MCP 서버, hook, plugin)를 그림으로 보여 줍니다. 카드를 클릭하면 관계가 강조되고, 종류별 돋보기로 항목 하나가 어디로 가는지 볼 수 있습니다. **Skills**의 돋보기에서는 **일부 대상에 없음**만 추려 볼 수 있고, 각 skill에 그것이 있는 target 또는 없는 target이 표시됩니다. 다른 target의 폴더에서 읽는 skill도 있는 것으로 셉니다. 다른 target의 skills 폴더도 읽는 target에는 그곳에서 추가로 찾는 skill 수가 표시되고(예: **Skills 끔 · 계속 19개 읽음**) 그 폴더를 가진 target의 로고가 함께 나옵니다. 선택하면 그 target의 카드에서 화살표가 이어집니다. 선 위의 레이블에서 target의 skill을 켜거나 끄고, sync mode를 바꾸고, skill이나 agent 하나를 필터에 추가하거나 제외하고, MCP 서버를 연결할 수 있습니다. 프로젝트 카드는 보기 전용이며 해당 프로젝트 페이지로 연결됩니다. 변경 사항은 **저장**으로 `config.yaml`에 쓰기 전까지 초안이며, **Skills**를 끄면 저장할 때 그 target의 링크도 바로 제거됩니다. 그다음 **동기화**가 바뀔 내용을 나열하고 모든 부분을 sync합니다. 대상이 7개를 넘으면 설정이 같은 target은 카드 하나를 함께 씁니다. 드래그하거나 두 손가락으로 스크롤해 이동하고, 핀치하거나 마우스 휠로 확대·축소합니다 |
| **Sync** | target별로 기록 전에 모든 변경 사항을 미리 봅니다. 각 부분(Skills, Agents, Extras, MCP, Hooks)에는 섹션이 있고, sync할 내용이 있을 때는 체크박스도 있으며, 체크를 해제한 부분은 변경 개수만 보이고 sync되지 않습니다. target 내부에서 편집된 파일은 **Force**가 켜져 있지 않은 한 유지됩니다. **Force**는 **Sync** 옆 메뉴에 있으며, 편집된 파일이 있는 target이 있거나 **Force**로 해결할 수 있는 이유로 동기화가 실패했을 때 나타납니다. target에만 존재하는 항목은 여기서 source로 다시 수집할 수 있습니다. 다른 도구가 target에 링크한 skill은 **another tool** 태그와 함께 표시되며, sync와 collect는 건드리지 않습니다. 각 sync는 먼저 target 폴더를 백업합니다. target이 실패해도 다른 target은 sync됩니다. 실패한 target은 해당 부분(Skills, Agents, Extras, Config)과 오류와 함께 다른 경고보다 위에 표시되고, 흔한 원인(다른 곳을 가리키는 symlink, 권한 거부, 읽기 전용 파일 시스템, 없는 파일이나 폴더, 잘못된 target 설정)에는 쉬운 설명도 붙으며, 다른 곳을 가리키는 Skills symlink와 로컬 편집을 유지하려고 멈춘 symlink mode 전환에는 **Force 켜기**가 제공되며, 변경 목록에서도 해당 target이 표시됩니다. 모든 target이 실패해도 같은 방식으로 표시됩니다. 제목 아래 줄에는 대기 중인 변경 수, skills와 agents를 마지막으로 동기화한 시점과 성공 여부, 로그와 백업 링크가 표시되고, 실패했으면 실패한 target을 카드로 보여 줍니다. 각 변경은 한 번만, 받을 모든 target의 로고와 함께 나열되며 skill은 폴더별로 묶입니다. 프로젝트 target은 전역 target 뒤에, 폴더 아이콘이 붙은 배지 하나에 모여 표시되며 도구는 하나씩만 나오고, 여러 프로젝트가 변경을 받으면 그 수도 나옵니다. 어느 쪽에 마우스를 올려도 그 target을 프로젝트별로 보여 줍니다. target 필터로 목록을 target 하나, 또는 전역이나 프로젝트 하나로 좁힐 수 있지만 **동기화**가 쓰는 내용은 바꾸지 않습니다. 사본을 두는 target(copy 모드, 또는 파일 링크를 만들 수 없는 환경의 merge 모드)에서는 source 파일이 바뀐 skill이나 agent 이름을 열어 동기화로 바뀔 내용을 볼 수 있습니다. target 사본과 동기화가 쓸 내용 사이의 파일별 diff이며, target마다 사본이 다르면 전환해서 볼 수 있습니다. source와 다른 extra 파일도 **Force**가 꺼져 있어도 같은 화면으로 열 수 있습니다. MCP나 hooks 행을 열면 동기화가 그 파일에 쓸 서버 항목이나 hooks 이벤트만 보여 주며, env와 header 값 같은 비밀 정보는 가립니다. 가린 값이 바뀌면 끝에 `*`가 붙습니다. **Discard all**은 확인 후, 아직 어떤 target에도 전달되지 않은 skill을 휴지통으로 옮깁니다. target의 `include` 필터가 어떤 skill과도 일치하지 않으면 그 target이 skill을 하나도 받지 못한다는 알림이 표시되고, **Edit filter**로 그 필터를 설정하는 곳을 열 수 있습니다. Git Sync도 pull 후에 같은 알림을 표시합니다. 결과에는 sync가 Agent 설정에 설정, 변경 또는 제거한 skill 목록 키가 나열됩니다. 읽거나 쓸 수 없는 키가 있으면 sync가 실패하며, 페이지는 동기화된 내용 옆에 그 실패를 표시합니다 |
| **Git Sync** | source repo를 commit하고 push하며, 아직 remote에 없는 커밋을 push하고, pull합니다. 페이지를 열면 remote에서 fetch하므로 **Pull** 버튼에 remote에 있는 커밋 수가 표시됩니다. 두 컴퓨터 모두에 새 커밋이 있으면 **Pull and merge**가 push하기 전에 양쪽 기록을 모두 보존합니다. 커밋되지 않은 변경 사항이 있고 remote에 업데이트가 있으면 **Commit and pull**이 변경 사항을 먼저 저장합니다. Pull은 [`pull`](/docs/reference/commands/pull)과 마찬가지로 repo scope가 담고 있는 것(`skills`, `agents`, `extras`, 또는 `root`)을 동기화합니다. **Sync both ways**는 로컬 변경 사항을 commit하고, pull해 병합하고, target을 동기화한 뒤 push합니다([`push --pull`](/docs/reference/commands/push#push-and-pull-together)과 같음). 충돌이 발생하면 push하기 전에 멈춥니다. 충돌한 파일은 버전 비교 화면이 열립니다. 파일별로 전체 로컬 버전 또는 원격 버전을 선택한 뒤(전부 로컬 또는 전부 원격을 한 번에 선택할 수도 있음) **Apply choices and pull**을 실행하세요. 취소하면 파일은 바뀌지 않습니다. 첫 pull이 remote와 병합할 수 없을 때는 로컬 파일을 remote 브랜치로 교체하는 force pull을 제공합니다. pull 후 sync가 skill 목록 한도 키를 읽거나 쓰지 못하면, 그 sync의 결과 옆에 경고로 표시합니다 |
| **Hubs** | Skills 페이지에서 접근합니다. 내장 hub, 저장된 hub, 내 Hub(**내 Hub**)를 나열하며, 하나를 선택해 Skill을 필터링하고 설치합니다. **Hub 추가 또는 만들기**는 기존 hub 추가, 새 Hub 만들기, `skillshare-hub.json` 가져오기를 합니다. 내 Hub는 **편집**으로 변경하고 **공유**로 인덱스를 다운로드하고 `hub add` 명령을 만듭니다. 저장된 hub와 내장 hub는 **새로고침**으로 2분 캐시를 기다리지 않고 목록을 다시 불러옵니다. [`hub`](/docs/reference/commands/hub) 참고 |
| **Skills** / **Agents** | 설치된 항목, **Updates** 탭, **Trash** 탭. **Install**은 GitHub를 검색하거나 URL 또는 경로에서 설치합니다. 비어 있는 소스 필드를 클릭하거나 그 안에서 ↓를 누르면 설치된 항목의 출처가 repo와 branch마다 한 행씩 나열되고, 로컬 폴더는 따로 모아 표시됩니다. 입력하면 목록이 좁혀집니다. 행을 선택하면 소스와 설치 당시의 branch가 채워지며 둘 다 편집할 수 있습니다. 붙여 넣은 소스는 아무것도 채우지 않습니다. 메뉴에는 생성 마법사를 여는 **New skill**과 **Link folder**도 있습니다. config에 아직 설치되지 않은 항목이 있으면 **Updates** 탭과 설치 대화 상자에 **Install all**이 표시됩니다. 각 페이지는 자기 종류만 설치하고, 인자 없는 [`install`](/docs/reference/commands/install)은 둘 다 설치합니다. 확인을 실행한 후에는 소스 repo에서 삭제된 skill이 **Prune**, **Prune all**과 함께 표시되어 휴지통으로 옮길 수 있습니다. 여러 skill과 함께 설치한 폴더는 한 행으로 표시되며, 업데이트하면 그중 하나가 삭제되거나 다시 생기는 경우 **모두 업데이트**는 [폴더를 그대로 두고](/docs/reference/commands/update#folders-skipped-by---all) 그 행에 이유를 표시합니다. **Link folder**는 [`link`](/docs/reference/commands/link)처럼 폴더를 skills source에 링크합니다. 경로(이 필드에는 이미 링크된 폴더가 먼저 나열되어 채운 뒤 수정할 수 있고, 이어서 skill을 설치한 로컬 폴더가 나열됩니다), 선택적인 링크 이름, 그리고 `follow_source_links`가 꺼져 있는 동안에는 이를 켜는 체크박스를 받으며, 거부된 폴더에는 명령과 같은 이유를 표시합니다. 링크된 폴더는 링크 아이콘과 가리키는 폴더가 표시된 별도 그룹으로 나열됩니다. 그 행의 아이콘 버튼(마우스를 올리면 링크 아이콘이 링크 해제 아이콘으로 바뀜)은 확인을 거친 뒤 [`unlink`](/docs/reference/commands/unlink)처럼 링크를 해제합니다. 폴더 자체는 건드리지 않으며 링크는 **Trash** 탭에서 복원할 수 있습니다. 링크된 폴더 안의 skill은 개별로 제거할 수 있으며, 그 폴더에서 trash로 옮겨집니다. 링크된 폴더에는 **Update repo**와 **Uninstall repo**가 없습니다. 목록과 카드 보기는 **Folder**(tracked repo, `frontend/react` 같은 폴더, 또는 **Root**)로 필터링하고 **Folder**로 그룹화할 수 있으며, Root가 먼저 오고 나머지 폴더는 이름 A→Z 순입니다.소스별로 그룹화하면 같은 GitHub 저장소에서 설치한 skill은 그 저장소 이름(`owner/repo`)의 그룹 하나로 묶이고, 각 그룹 제목에는 skill 수와 그중 비활성화된 수가 표시됩니다. **Set targets**는 target마다 스위치 하나를 열고, 각 target이 skill 중 몇 개를 받는지 보여 줍니다. 그룹 제목(목록과 카드 보기의 **N/M targets** 버튼), skill의 오른쪽 클릭 메뉴, 선택 막대, tree 보기의 상세 정보에서 열 수 있습니다. target을 끄면 확인을 거쳐 해당 skill이 그 target의 `exclude` 목록에 추가되어 다음 sync 때 거기서 제거되고, 같은 skills 폴더에 쓰는 target도 함께 전환되어 그 필터가 그대로 유지되며, 켜면 그 항목이 다시 빠지며 `include` 목록에 없는 skill은 그 목록에 추가됩니다. 그 skill 하나에만 일치하는 항목만 제거하므로 직접 쓴 다른 패턴은 그대로 남고, 패턴이 여전히 제외하는 skill 수는 알림으로 알려 줍니다. symlink 모드 target은 모든 skill을 받고, skill 자신의 `targets` 필드가 제외한 target은 켤 수 없으며, 둘 다 잠긴 상태로 표시됩니다. 일부 skill만 그 필드로 target을 제외하면, 그 target의 개수는 행의 로고처럼 그 skill도 세고, 스위치는 나머지 skill을 바꿉니다. target 아래에는 [프로젝트](/docs/reference/commands/project)마다 스위치가 하나씩 있고, 그 위에 **All projects**가 있습니다. 같은 규칙으로 그 프로젝트 자신의 skills 필터를 모든 도구에 대해 한 번에 바꾸며, 프로젝트를 선언한 파일에 기록합니다. symlink 모드이거나 skill이 꺼져 있거나 폴더를 찾을 수 없는 프로젝트는 잠깁니다. 잠긴 행의 아이콘을 가리키면 이유가 표시됩니다. 스위치 아래쪽의 **Remove the targets limit**은 그 필드가 있는 skill에서 이를 제거하며(설치한 skill이나 tracked repo 안의 skill은 `.metadata.json`에 빈 목록을 저장하며), 그러면 필터가 허용하는 모든 target으로 갑니다. 비활성화된 skill은 어디에도 sync되지 않으므로 전환할 target이 없고, 스위치는 그 필터를 건드리지 않습니다. 그룹 제목(소스별 또는 폴더별)의 체크박스는 그 그룹에서 검색과 필터에 맞는 skill을 뒤쪽 페이지나 접힌 행에 있는 것까지 모두 선택하며, 다른 곳에서 이미 선택한 항목은 그대로 둡니다. 목록 보기에서는 다른 skill의 폴더 안에 있는 skill이 그 skill 아래에 표시됩니다. 패키지 이름 뒤의 개수 버튼을 누르면 그 skill들이 아래에 열리고 옅은 트리 선으로 패키지와 이어지며(패키지는 처음에 접혀 있음), 더 깊은 패키지는 한 단계 더 들여쓰기됩니다. 검색하면 일치 항목이 있는 패키지가 열리고 `1 / 3` 같은 개수를 보여 주며, 이름에서 일치하는 부분을 강조합니다. 검색 중에 닫은 패키지는 검색이 바뀌면 다시 열리고, 그 전에 열어 둔 패키지는 그대로 유지됩니다. 페이지 나눔은 최상위 행만 셉니다. 각 행에는 frontmatter의 `description`이 한 줄로 표시되고, 행에 키보드 포커스가 있으면 전체가 표시됩니다. **그룹 및 정렬** → **표시** → **설명**으로 숨길 수 있습니다. **모두 펼치기** / **모두 접기**는 패키지도 열고 닫으며, 선택 바는 선택했지만 보이지 않는 항목 수를 알려 줍니다. 상세 페이지는 이름을 클릭할 때만 열립니다. 패키지를 제거하면 그 폴더 안의 skill도 trash로 옮겨지며, 확인 창에 그 개수가 표시됩니다. **tree** 보기는 왼쪽에 source 폴더를, 오른쪽에 상세 정보를 보여 줍니다. 폴더나 skill을 클릭해 선택하고, Cmd/Ctrl 클릭으로 선택에 추가하고, Shift 클릭으로 범위를 선택하며, skill을 더블클릭하면 열립니다. 오른쪽에서는 선택한 모든 항목을 스위치 하나로 켜거나 끄고(`.skillignore.local`의 `!` 규칙이 켜 둔 채로 유지하는 항목은 이유와 함께 실패로 보고됩니다), 같은 target 스위치를 열고, 각 skill을 개별 스위치와 함께 나열합니다. tracked repo에는 **Update repo**와 **Uninstall repo**도 있습니다. `disable-model-invocation: true`가 설정된 skill은 목록, 타일, 상세 페이지에 **manual only** 태그가 표시되며, 이는 [`list`](/docs/reference/commands/list)에서 `m`으로 전환하는 것과 같은 상태입니다. 원격 기본 브랜치가 아닌 브랜치에서 설치한 skill 또는 agent(`install --branch`)는 목록, 타일, **Updates** 탭에 그 브랜치가 태그로 표시됩니다. frontmatter에 `metadata.version`이 있는 skill과 agent는 목록, 타일, 트리 보기의 세부 정보, **Updates** 탭에 그 값을 `v1.2.0` 같은 태그로 표시합니다. **Updates**의 tracked repo 행은 여러 skill을 묶고 있어 표시하지 않습니다. 상세 페이지에서는 **Version**으로 표시되며, 그 아래 **Commit**은 설치할 때의 commit입니다. 원격 소스에서 설치한 skill의 상세 페이지에서는(tracked repo 제외, tracked repo는 **Git Sync**에서 브랜치를 바꿉니다) **Branch**에 소스의 브랜치가 나열됩니다. 호스트와 관계없이 모든 Git 원격(HTTPS 또는 SSH)에서 사용할 수 있습니다. 브랜치를 고르면 확인을 거친 뒤 update와 같은 보안 감사와 로컬 변경 검사를 거쳐 그 브랜치에서 다시 설치합니다. 그 브랜치에 해당 skill이 없으면 현재 설치가 그대로 유지됩니다. 프로젝트에서는 전환에 성공하면 그 브랜치가 `.skillshare/config.yaml`에도 기록되어 팀원도 그 브랜치에서 설치합니다. skill 편집기에서 **Add field**는 각 frontmatter 필드가 하는 역할을 설명합니다. **Sync skills** / **Sync agents**는 미리 본 뒤 해당 종류만 모든 target에 동기화합니다. 업데이트, 제거 또는 collect 후에는 **Sync Now**에서 같은 대화상자가 열립니다. 파일 브라우저는 연결된 source 링크 자체가 skill의 루트인 경우에도 링크를 통해 `SKILL.md`와 첨부 파일을 나열합니다. 같은 repo, 같은 경로에서 두 번 이상 설치된 skill에는 **Duplicate** 태그가 붙고, 목록 위의 알림에서 **Choose which to keep…**을 열 수 있습니다. 각 skill의 복사본을 하나 남기고(폴더 안의 것, 최상위의 것, 가장 최근 것, 또는 직접 고른 것), **Compare**로 두 복사본을 파일별로 나란히 비교하며, 나머지 복사본은 [`doctor`](/docs/reference/commands/doctor#duplicate-installs)의 제안대로 비활성화됩니다. Dashboard의 **Needs attention**과 Doctor 페이지에서도 같은 대화 상자가 열립니다. GitHub에서 온 source 그룹에는 소유자의 아바타가 표시되며, 브라우저가 `avatars.githubusercontent.com`에서 불러옵니다. |
| **Extras** | **폴더**: skill과 함께 동기화되는 rules, commands, 기타 폴더. **Edit target**으로 target의 폴더, 파일 이름, 모드, flatten 설정, [파일 필터](./extras.md#choosing-files)를 미리 보며 바꿀 수 있고, **Edit extra**로 extra 이름을 바꾸거나 다른 소스 폴더를 가리키게 할 수 있습니다. global 모드에서는 목록에 [`projects`](/docs/reference/targets/configuration#projects)에서 프로젝트가 선언한 extras도 `<project>@<extra>` 형태로 나타나며, 프로젝트를 여는 태그가 붙습니다. 여기와 **Sync**에서 동기화되며, 이들의 메뉴는 프로젝트의 **Extras** 탭을 열고 거기서 편집합니다. 이 페이지의 **Add extra**는 최상위 extra를 추가합니다. **관계도**는 각 extra가 어떤 target에 동기화되는지 그림으로 보여 주고 동기화가 필요한 항목을 표시합니다. extra나 target을 고르면 무엇과 연결되어 있는지 볼 수 있습니다. 최상위 extras만 나오며, 프로젝트의 extras는 프로젝트의 **Extras** 탭에 따로 그림이 있습니다. [프로젝트의 extra](./extras.md#project-extras)를 참고하세요. **AGENTS.md**: global 모드에서는 공유 `AGENTS.md`와 그것을 쓰는 target, 프로젝트에서는 프로젝트의 `./AGENTS.md`와 각 target이 그것을 읽는지 여부. [여러 도구에서 하나의 AGENTS.md 공유하기](../../how-to/daily-tasks/sharing-instructions.md)를 참고하세요  **Memory**: [메모리 공유 가이드](../../how-to/daily-tasks/sharing-memory.md)(영어 스크린샷). 노트 검색, 미리 보기, 편집, 삭제, INDEX 링크, **관계도**에서 노트 사이의 링크와 인덱스에서 닿지 않는 노트 확인, 충돌 시 초안 보존, 파일 백업 기록과 복원, **연결 → 파일 N개 변경**. 설정 상태는 읽기를 증명하지 않습니다 |
| **MCP** | 서버당 한 행이며, 행의 카운트 버튼에 동기화 대상인 Agent의 로고가 표시되고, 이 버튼을 누르면 해당 토글이 열리며, **기본 대상**을 따르거나, 어떤 Agent에도 동기화되지 않거나, Pi가 도구를 사용하는 방식이 기본값과 다르면 이름 아래에 한 줄로 표시됩니다. 토글에서 **기본 대상으로 되돌리기**를 누르면 서버 자체 목록이 제거됩니다. 서버 대화상자에서는 **Target** 옆에 **기본 대상 사용** 또는 **사용자 지정**이 표시되고 같은 링크가 있습니다. **MCP 추가**는 URL, command, 붙여넣은 snippet 또는 파일을 받습니다. **target에서 가져오기**는 설치된 Agent가 이미 가지고 있는 것을 읽어옵니다. 서버 대화상자는 왼쪽에 섹션 목록을 보여 주며, 각 섹션에 현재 담긴 내용이 표시됩니다. **연결**(필수인 유일한 섹션이며, **명령 또는 URL**은 입력한 내용으로 전송 방식을 정함), **로드 범위**, **도구**, **Target**, 그다음 체크한 Agent 또는 체크는 해제했지만 필드가 설정된 Agent마다 해당 Agent의 네이티브 필드용 섹션이 하나씩 있습니다. 프로젝트에는 **로드 범위**가 없고, `skillshare mcp serve`에는 **도구**가 없으며, 끄기 스위치는 이름과 **Target**만 있는 짧은 폼 하나입니다. 각 서버의 메뉴에는 **각 Agent에 기록될 설정 보기**가 있어 source와 모든 Agent의 파일을 나열하고, 선택한 파일을 저장되지 않은 편집을 포함해 보여줍니다. 충돌 시 **해당 Agent에서 가져오기** 또는 **원본으로 덮어쓰기**를 제공합니다. 서버 대화상자의 **도구** 섹션은 [도구 정책](./mcp.md#tool-policy)을 설정합니다: 저장 여부와 관계없이 대화상자의 현재 설정으로 서버를 한 번 시작해 도구를 선택할 수 있는 목록으로 보여 주는 **도구 불러오기**, `*` 패턴용 **제외 규칙** 행이 있습니다. 이 섹션은 정책 일부를 적용하지 않는 선택된 Agent를 각각 나열하며, 정책이 설정되면 행에 태그가 표시됩니다. Pi 서버의 경우, 대화상자에는 [Pi 내장 MCP](./mcp.md#pi) 설정도 있습니다: 설명, Pi가 도구를 사용하는 방식, 기타 Pi 설정이며, 이 설정은 [`piOptions`](./mcp.md#pi-options)를 JSON으로 받고 도움말은 정보 툴팁에 있습니다. **기본 대상**은 `mcp.targets`를 편집합니다. Sync 박스의 **Sync MCP**는 대기 중인 변경 사항을 나열하고 MCP 설정 파일만 작성하며, 각 파일의 백업을 남깁니다. 그 아래에서 [**검사**](./mcp.md#check-servers-before-an-agent-starts-them)는 서버를 검사하고, **백업 및 복원**는 그 백업을 미리 보고 복원합니다. 서버 대화 상자의 **로드 범위**에서 **모든 프로젝트** 또는 **지정한 프로젝트**를 고릅니다. 후자는 [shared 서버](./mcp.md#share-a-server-with-chosen-projects)가 되며, 이런 서버가 있으면 서버 목록이 **전역**과 **지정한 프로젝트만**으로 나뉘고, 그 행에 **프로젝트 N개**가 표시됩니다. 그 행을 펼치거나 대화 상자에서 **지정한 프로젝트**를 고르면 로드할 프로젝트를 체크할 수 있고, **폴더 추가…**로 목록에 없는 프로젝트를 추가합니다. 그 서버를 쓰는 각 프로젝트에는 [재정의](./mcp.md#override-a-shared-server)(상속하면 Pi가 도구를 사용하는 방식)가 표시되고, 행에서는 버튼을 누르면 해당 프로젝트의 **재정의** 대화 상자가 열립니다. 같은 이름의 서버를 자체적으로 가진 프로젝트에는 **자체 … 있음**이 표시됩니다. 각 프로젝트의 화살표는 체크와 대화 상자의 필드가 저장되거나 취소된 뒤 그 프로젝트의 **MCP** 탭을 엽니다. 프로젝트가 [Pi용으로 재정의](./mcp.md#override-a-global-server)한 전역 서버에는 **재정의 N개**가 표시되고, 그 행에 해당 프로젝트와 각각 바꾼 내용이 나열됩니다. 프로젝트 링크는 체크가 저장되거나 취소된 뒤 그 프로젝트의 **MCP** 탭을 엽니다. 그 서버를 제거하면 해당 프로젝트의 파일도 변경 목록에 나오고, **지정한 프로젝트**를 고르면 체크한 프로젝트를 포함해 저장 시 재정의가 사라진다고 경고합니다. |
| **Plugins** | plugin당 한 행이며, 해당 Agent가 토글로 표시됩니다. 행을 펼치면 소스가 지원하는 다른 Agent도 나열되며, 하나를 선택하면 설치를 미리 봅니다. 행 메뉴는 sync, update, remove를 수행하거나, Skillshare가 검토한 로컬 사본을 읽기 전용으로 탐색하는 **View files**를 엽니다. 같은 소스에서 추가한 plugin은 한 행으로 묶이며, 그 메뉴는 모두에 적용됩니다. 행 앞의 상자로 그 행을 선택하고, **모두 선택**으로 섹션 전체를 선택하며, 아래쪽 바에서 선택한 항목의 동기화를 시작·일시 중지하거나 업데이트, 제거할 수 있습니다. **Share**는 선택한 plugin을 HTTPS 소스에서 추가하고 선택한 npm Pi 패키지를 Pi가 설치하게 하는 명령 하나를 복사합니다. **config.yaml** 버튼은 **Settings → Files**를 `plugins:` 섹션 위치에서 엽니다. **Add plugin**에서 **Skills and MCP servers** 탭(검색 후)으로 가면 Agent Plugin을 [unpack](./plugin.md#unpack)할 수 있습니다. plugin의 skill과 MCP 서버, 서버를 기록할 Agent, 저장할 이름, skill을 둘 폴더를 고른 뒤 **Review changes**, **Apply changes** 순으로 진행합니다. 검토 화면에는 audit 차단과 실행하거나 받는 내용이 달라지는 서버가 표시되며, **Add anyway**로 그 버전의 finding을 승인할 수 있습니다. **A plugin** 탭은 대신 네이티브 plugin으로 설치합니다. unpack한 plugin은 다른 plugin과 함께 나열되며 **Unpacked** 태그, 버전, 업데이트 상태가 표시됩니다. 행을 펼치면 추가한 skill과 서버가 보이고, 메뉴에는 **Check for updates**, **Update**, **Choose skills and MCP servers…**, **Remove**가 있습니다. **Remove**는 skill을 trash로 옮기고 편집한 skill은 남겨 둡니다. 서버를 추가하거나, 서버가 실행하거나 받는 내용이 바뀌는 업데이트는 먼저 확인을 요청합니다. dashboard에는 `--force`, `--skip-audit`, threshold 옵션이 없으므로 그 용도에는 CLI를 쓰세요. 이 skill과 서버는 plugin 이름이 표시된 읽기 전용 상태로 Skills 및 MCP 페이지에 남습니다. [Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins) 참고 |
| **Targets** | 상태가 표시된 target 목록. **대상 추가**는 **다른 계정**도 받습니다. 이미 사용 중인 Agent의 두 번째 config 폴더입니다. **사용자 지정 대상**은 목록에 없는 도구용입니다. 둘 다 skillshare가 동기화하는 내용을 도구가 어디에서 읽는지 보여줍니다. 각 target의 페이지에서 include/exclude 필터를 편집하고 로컬 전용 skill을 source로 다시 수집합니다. 계정 target에는 목록과 해당 페이지에 [`skillshare run`](/docs/reference/commands/run) 명령을 복사하는 터미널 버튼이 있습니다. 오른쪽 열은 필터 요약이며, **필터 편집**(필터가 없으면 **필터 설정**)을 누르면 규칙과 그 규칙이 통과시키는 행이 나란히 있는 대화상자가 열립니다. 대화상자에서 패턴에는 일치하는 행 수가 붙고, 아무것도 일치하지 않는 규칙은 그렇게 표시되며, 입력하면 이름과 패턴을 제안하며, 같은 이름으로 시작하는 규칙이 셋 이상이면 하나의 패턴으로 합칠 수 있고, 각 행의 스위치로 제외하거나 다시 넣습니다. 변경은 바로 페이지에 반영되며, **취소**는 대화상자를 열 때의 규칙으로 되돌리고 페이지의 **저장**이 기록합니다. 규칙에 마우스를 올리면 일치하는 행이 표시되고, 행에 올리면 **제외**, **포함**, **제외 해제**가 나타나며, 변경으로 결과가 바뀐 행은 잠시 색이 칠해집니다. 필터 미리보기 위의 검색 상자로 행을 이름으로 좁히고 일치하는 부분을 강조합니다. 보이는 행만 바뀌고 필터는 바뀌지 않습니다. 프로젝트 페이지와 Extras의 **Edit target** 대화상자도 같은 미리보기와 검색을 씁니다. **Syncing** 열에는 각 target이 받는 것이 링크로 표시됩니다. **Skills**, **Agents**, **MCP**, **Hooks**와 그 수, Pi의 **Extensions**, 그리고 공유 `AGENTS.md`가 연결된 target의 지침 파일이며, 클릭하면 target 페이지의 해당 탭이 열립니다. MCP 설정 파일이 있는 target에는 **MCP** 탭이 있어 서버마다 한 행으로 고릅니다. 클릭하면 바로 저장되고 **Sync all targets**가 모든 target의 MCP 파일에 기록합니다. 각 target에는 지침 파일 이름을 딴 탭(**CLAUDE.md**, **GEMINI.md**, **AGENTS.md**, ...)도 있어, 읽는 순서를 보여 주고 파일을 편집하며 `AGENTS.md`로 변환합니다. Agent에 [skill 목록 한도](/docs/reference/commands/sync#skill-listing-limits)가 있는 target은 페이지에 skill 목록이 한도를 얼마나 쓰는지와 한도를 넘었는지를 보여 주며, Agent 자체 단위로 [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget)을 설정하거나 해제합니다. 다음 sync가 아직 한도를 쓰지 않았을 때와 skillshare 밖에서 설정한 값 때문에 적용되지 않을 때는 그 사실을 알려 줍니다. 편집기는 global 모드에서 sync가 설정을 쓰는 Agent(Claude Code와 Codex)에만 있으며, 다른 Agent와 project 모드에서는 이미 설정된 한도를 해제하는 것만 할 수 있습니다. 관리되는 프로젝트의 target은 편집기 없이 한도만 보여 줍니다 |
| **프로젝트** | Global mode 전용. global 설정이 동기화하는 프로젝트 폴더이며, `config.yaml`의 [`projects`](/docs/reference/targets/configuration#projects), 이 기기에만 보관한 프로젝트(**이 기기**으로 표시), [`mcp.projects`](./mcp.md#projects-in-the-dashboard)에서 옵니다. 같은 프로젝트는 터미널에서 [`skillshare project`](./project.md)로도 관리할 수 있습니다. **프로젝트 추가**는 폴더, 그 target, 동기화할 항목을 받고, 대화 상자 아래쪽 **저장 위치**에서 **이 기기에만**을 고르지 않으면 `config.yaml`에 저장합니다([`projects_storage`](/docs/reference/targets/configuration#projects-storage)가 `machine-local`이면 이것이 기본값입니다). **안의 모든 Git repo를 프로젝트로 만들기**는 [`project add --scan`](./project.md#scan)과 같습니다. **찾을 위치**에 `.worktrees` 같은 폴더를 적고 **검토**를 누르면, 저장하기 전에 각 폴더가 Added, Kept, Skipped 중 무엇인지와 이유를 보여 줍니다. MCP와 Hooks를 고르면 추가된 각 프로젝트에 설정합니다. 편집은 프로젝트가 저장된 곳에 저장됩니다. 저장된 프로젝트를 옮기려면 `skillshare project localize` 또는 `share`를 사용하세요. 이 기기가 재정의한 프로젝트를 제거하면 이 기기의 사본만 제거할지 `config.yaml`의 항목도 함께 제거할지 묻습니다. 제거한 프로젝트의 `mcp.projects`와 `hooks.projects` 항목은 남으므로 폴더는 목록에 계속 표시됩니다. 한 번 더 제거하면 이 항목들도 삭제됩니다. 각 프로젝트에는 필터, 미리보기, 기록될 폴더를 보여주는 **Skills**와 **Agents** 탭, 그리고 해당 폴더에서 global 서버를 끄거나 프로젝트 자체 서버를 부여하며 그 서버를 위한 **검사**가 있는 **MCP** 탭이 있습니다. **Sync project**는 미리 본 뒤 해당 프로젝트의 skill, agent, extras, MCP만 동기화합니다. 이미 프로젝트 폴더를 가리키는 Target은 변환할 수 있습니다. 프로젝트의 **MCP** 탭은 **선택형 MCP**에서 [shared 서버](./mcp.md#share-a-server-with-chosen-projects)를 켜며, 연필 버튼으로 이 프로젝트가 [재정의](./mcp.md#override-a-shared-server)하는 내용을 바꾸고 재정의한 서버에는 **재정의됨** 태그가 붙습니다. Pi가 로드하는 global 서버 행에도 같은 연필 버튼이 있어 [그 프로젝트의 Pi exposure](./mcp.md#override-a-global-server)를 바꿉니다. **로드 흐름**은 서버가 어디서 오는지와 global 서버를 포함해 어떤 Agent가 불러오는지를 그림으로 보여 줍니다. 상자에 포인터를 올리거나 포커스를 맞추면 그 안의 서버가 표시됩니다. **Skills**와 **Agents** 탭은 target, **동기화된 파일을 git status에서 숨기기**(프로젝트의 [`git_exclude`](./project.md#git-exclude), 저장할 때 적용됨), 스위치, 동기화되는 항목과 건너뛰는 항목을 나눠 보여 주는 미리보기가 딸린 필터, 기록될 폴더와 동기화 모드를 보여 줍니다. **Extras** 탭은 프로젝트가 선언한 extras를 나열하고 추가, 편집, 제거를 지원하며, target 경로는 프로젝트 폴더 기준 상대 경로입니다. **Edit extra**는 이름만 바꾸고, **Remove**는 extra가 배치한 파일을 폴더에서 꺼낼 수도 있습니다. **Hooks** 탭은 프로젝트의 hook을 나열하며, **여기서 hook 관리 중지**는 폴더를 `hooks.projects`에서 뺍니다. 다음 sync 때 Skillshare가 거기에 쓴 hook이 지워집니다 |
| **Context** | **Maintain** 아래, **Audit** 위에 있습니다. **Skills** 탭은 선택한 skill target(`?target=`)에 대해 각 skill이 target의 context에 추가하는 토큰 수를 [`analyze`](./analyze.md)처럼 추정하고, 그 target의 skill 목록이 Agent 자체 한도를 넘으면 경고합니다([skill 목록 한도](./sync.md#skill-listing-limits)). skill은 지난 사용 횟수(있는 경우)와 함께 바로 표시되고, 그동안 세션 로그를 읽어 횟수를 갱신합니다. **MCP** 탭(`?tab=mcp&agent=<target>`, project는 `<root>@<target>`)에는 Agent 선택기가 있으며, 집계된 토큰 수를 [`warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget)와 비교해 보여주고, 도구 수, 집계된 서버 수, 예산 초과 경고, 서버별 막대를 표시합니다. 어떤 live 검사로도 집계되지 않은 서버에는 **not counted** 태그가 붙습니다. 서버, 도구 또는 Tokens 열 제목을 선택해 정렬하고, 같은 제목을 다시 선택하면 오름차순과 내림차순이 전환됩니다. 도구 수나 토큰 수로 정렬할 때 집계되지 않은 서버는 항상 마지막에 표시됩니다. **Check live**는 모든 서버를 시작하는 [`mcp check --live`](./mcp.md#count-tool-tokens)를 실행해 집계 값을 갱신합니다. **Sync** 페이지는 sync 후 예산을 초과한 각 MCP target을 **Open Context**와 함께 경고하고, **MCP** 페이지의 오른쪽 레일에는 토큰이 가장 많은 global target(서버를 불러오는 것이 project뿐이면 가장 무거운 project target)의 **Context cost** 카드가 있습니다 |
| **Audit** | skill과 agent에 대한 보안 스캔이며, 심각도별로 findings를 표시합니다. [따라가는 source link](/docs/reference/targets/configuration#follow_source_links)를 읽지 못하면 Skills / Agents 탭 옆에 **스캔 미완료**가 표시되어 부분 스캔이 전체 스캔으로 오인되지 않습니다. 이때 스캔 후에는 문제 없음 대신 경고를 표시하고, 대시보드의 **Needs attention**에도 표시됩니다. **Rules** 탭에서는 카테고리별로 모든 rule을 탐색할 수 있습니다: rule을 끄거나, 심각도를 변경하거나, 카테고리 전체에 심각도를 적용하거나, 스캔 profile(`default`, `strict`, `permissive`. `strict`를 선택하면 더 느슨한 차단 임계값도 `HIGH`로 올라갑니다)을 선택하거나, 사용자 지정 `audit-rules.yaml` 편집기를 엽니다 |
| **Settings** | 탭으로 구성: **General**(source 경로, sync mode, 업데이트 확인, [내장 감사 규칙](./audit-rules.md#builtin-rules), 감사 임계값, 로그 보관 개수, [plugin 이전 사본](./plugin.md#prune-copies) 정리), **Appearance**(스타일, 모드, 언어, 사용자 지정 테마 편집기), **Backup**(대상 폴더 스냅샷, `AGENTS.md` 같은 파일의 이전 버전, MCP 설정 백업. [`backup`](./backup.md#dashboard) 참고), **Log**(작업 이력), **Health**([`doctor`](/docs/reference/commands/doctor)와 동일한 검사), **Extensions**(sync 시점의 파일 변환. **View files**는 extensions 폴더를 페이지 안에서 읽기 전용으로 보여 주고, **Open directory**는 파일 관리자로 엽니다), **Files**(`config.yaml`, `.skillignore`, `.agentignore`를 위한 직접 편집기. `.skillignore.local`이나 `.agentignore.local`이 있으면 파일 뒤에 적용되어 덮어쓸 수 있으므로 편집기 위에 그 규칙을 보여 줍니다) |

사이드바 아래쪽의 나침반 버튼을 누르면 **작동 방식 보기**가 열립니다. 처음 쓰는 사람을 위한 짧은 영상입니다. 위쪽 여섯 편은 설정 하나를 모든 도구에서 쓰거나 새 컴퓨터에서도 같은 skill을 쓰는 등 Skillshare로 할 수 있는 일을 소개합니다. 그 아래에는 사용 방법 영상이 페이지별로 모여 있습니다. 하나를 고르면 재생되고, 아래 막대로 일시 정지하거나 다른 장면으로 이동하며, 화살표를 누르면 목록으로 돌아갑니다. 동작 줄이기를 켜면 움직임 없이 장면만 바뀝니다.

아직 내용이 없는 페이지와, repo 추적이나 프로젝트 추가처럼 떠올리기 어려운 선택지에서는 짧은 예시가 한 번 재생됩니다. **다시 재생**을 누르면 다시 볼 수 있습니다. 설정 페이지의 예시는 다른 동기화 모드를 고를 때 재생됩니다. 동작 줄이기를 켜면 예시의 마지막 화면만 표시됩니다.

변경 목록 옆의 **변경 사항 버리기**는 확인 후 선택한 Git 범위 내의 추적 중인 파일과 스테이징 영역을 마지막 커밋으로 복원하고 추적되지 않은 파일과 폴더를 삭제합니다. Git에서 무시한 파일, 중첩된 Git 저장소, 남은 폴더 및 `root` 범위의 `config.yaml`은 유지됩니다. 커밋 기록을 변경하거나 원격 저장소로 푸시하지 않으며, 이 작업은 되돌릴 수 없습니다. **시험 실행**은 파일을 변경하지 않고 미리 봅니다. 변경 사항을 버리려면 저장소에 첫 번째 커밋이 있어야 합니다.

Git 충돌 비교에서는 파일 전체 버전을 선택합니다. 파일마다 로컬 또는 원격을 고르거나 **모두 로컬 유지**／**모두 원격 유지**로 한 번에 선택한 뒤 적용 전에 개별 선택을 바꿀 수 있습니다. 삭제된 쪽을 선택하면 병합에서 해당 파일이 삭제됩니다. 양쪽 커밋 기록은 유지되며 취소하면 파일은 바뀌지 않습니다.

**Updates** 탭의 진행률 표시줄은 업데이트 진행 상황을 보여 주며 업데이트 중인 행도 표시됩니다. 차단되거나 실패한 업데이트는 검색창 아래의 별도 섹션에 표시되며, 검색과 필터는 목록과 함께 이 섹션도 좁힙니다. 그 행 일부가 숨겨지면 숨겨진 개수와 **Clear filters**가 표시됩니다. 같은 저장소의 skill은 한 번만 가져오며, 그 행들은 함께 업데이트 중으로 표시되고 함께 완료됩니다. upstream에서 바뀌지 않은 skill은 그대로 두고 최신 상태로 표시합니다. 업데이트가 성공하면 해당 종류에 적용할 동기화 변경 사항이 있는지 확인합니다. **Sync Now**는 적용할 변경 사항이 있을 때만 표시되며, 없으면 동기화가 필요 없다고 안내합니다. 기존 symlink는 이미 갱신된 source 내용을 읽습니다. 동기화 확인에 실패하면 최신 상태라고 표시하는 대신 오류와 **Retry**를 표시합니다. 링크를 따라 발견한 Git 체크아웃은 링크 이름과 대상 경로가 있는 정보 행으로 표시됩니다. `skillshare update --all`처럼 이 탭에서는 확인, 업데이트 또는 강제 재시도를 하지 않습니다. 체크아웃을 직접 관리하거나 CLI에서 이름을 지정해 업데이트하세요. **Check for updates**는 설치된 skill, agent, 추적 저장소를 확인합니다. Skills 탭에서 행을 선택하면 **Check N selected**가 나타나며, 선택한 skill과 추적 저장소만 확인합니다. 다른 행은 이전 결과를 유지합니다. 검색 상자에는 텍스트나 `pr-*` 같은 glob을 입력할 수 있으며, 이름과 폴더와 일치시킵니다(glob이 아닌 텍스트는 source와도 일치시킵니다). **Source**, **Status**, **Folder** 필터로 목록을 좁힐 수 있고, 각 옵션에는 선택했을 때 남는 행 수가 표시됩니다. 검색이나 상태 필터를 설정하지 않은 동안에는 최신 상태인 행이 **Show N up to date**로 접혀 있습니다. **Update all**은 마지막 확인에서 최신 상태였던 행과 업스트림에서 삭제된 행(**Prune**에서 처리)을 건너뜁니다. 아직 확인하지 않은 행, 확인에 실패한 행, 로컬에서 수정한 항목은 계속 포함됩니다. 확인에 실패하면 행 이름 아래에 이유가 표시되며, 탭 제목 아래의 실패 횟수를 누르면 해당 행만 필터링됩니다. Skills 탭에서는 Git source에서 업데이트가 있는 행에 **Preview**가 있어 실행하기 전에 가져올 내용을 보여 줍니다. skill은 변경된 파일마다 설치된 커밋과 최신 커밋 사이의 diff를, 추적 저장소는 새 커밋과 그 커밋이 건드리는 파일을 보여 줍니다. 로컬에서 편집한 skill에는 **View changes**가 있어 해당 편집 내용을 보여 주고 **Merge** 또는 **Force overwrite local edits**를 선택할 수 있습니다. 각 행의 `⋯` 메뉴에는 그 행에 해당하는 작업으로 **Check for updates**(skill만), **Update**, 그리고 GitHub, GitLab, Bitbucket에 있는 source의 경우 **Open on GitHub**(또는 GitLab, Bitbucket)가 있습니다. 링크는 source가 따르는 브랜치를 엽니다. 브랜치 없이 설치한 source는 확인으로 원격의 기본 브랜치를 알게 되면 그 브랜치 이름으로 열고, 확인 전에는 `HEAD`를 엽니다. 전체 **Check for updates**는 마지막으로 설치하거나 업데이트한 뒤 소스 저장소에 추가된 skill도 **New upstream** 섹션에 나열합니다. **Install**과 **Install all**은 `skillshare install`과 같은 보안 감사를 실행하며, 결과도 같은 방식으로 보여 줍니다. 감사에서 차단된 skill은 발견 내용과 **Force install**이 있는 **Security threats detected**를 열고, 임계값 미만의 발견은 **Installed with warnings**를 엽니다. 차단된 행은 첫 번째 발견을 유지하고 **Retry**를 제공합니다.

Skills 탭의 **아직 업데이트되지 않음**에는 [Skillshare가 아는 CLI](/docs/reference/commands/update#cli-skills)에 포함되어 있지만 source 기록이 없는 skill과 이 컴퓨터에서 명령이 아직 승인되지 않은 skill이 나열됩니다. **업데이트 설정**은 실행할 명령이나 GitHub 폴더를 먼저 보여 준 뒤 **동의하고 업데이트**를 누르게 합니다. 명령으로 업데이트하는 skill에는 확인 결과 대신 **업데이트할 때 확인**이 표시됩니다. 명령이 실패하면 행에서 CLI의 메시지와 새 명령 입력란을 열 수 있습니다. 설치 대화 상자의 source 입력란에는 설치 명령도 넣을 수 있고, 수집 대화 상자에서는 이런 skill의 업데이트를 설정할 수 있습니다. 새 명령은 dashboard가 실행 중인 컴퓨터에서 리버스 프록시를 거치지 않고 열었을 때만 실행됩니다. 프로젝트에 적힌 이런 skill이 설치되어 있지 않으면 **누락 항목 설치**가 명령을 먼저 보여 줍니다.

`/collect`, `/install`, `/search`, `/trash`, `/backup`, `/log`, `/doctor`와 같은 이전 링크는 새 위치로 리디렉션되며, `/analyze`와 `/skills?tab=analyze`는 `target`을 유지한 채 `/context`의 **Context** 페이지로 리디렉션됩니다.

**Files** 탭은 편집기 옆에, 좁은 창에서는 아래에 패널을 배치합니다. `config.yaml`의 경우 커서 아래 필드가 하는 역할, 파일 구조, 저장되지 않은 변경 사항을 보여줍니다. ignore 파일의 경우 패턴이 현재 무엇을 숨기고 있는지 나열합니다. `Cmd+S` / `Ctrl+S`로 저장합니다. 파일을 연 뒤 `config.yaml`이 변경되었다면(예: 터미널에서 target을 추가한 경우) 저장해도 아무것도 기록되지 않고, 입력한 텍스트는 유지되며, 현재 파일을 다시 불러올 수 있습니다. 저장에 성공하면 교체된 버전이 [파일 이력](./backup.md#file-history)에 남습니다. **Audit -> Rules -> Edit YAML** 아래의 rules 편집기에는 동일한 패널과 함께, 붙여넣은 줄에 대해 rule의 regex를 실행하는 **Test** 탭이 있습니다.

### 테마 시스템

대시보드는 세 가지 스타일과 세 가지 색상 모드를 제공하며, 사이드바의 **Theme** 버튼 또는 **Settings -> Appearance**에서 전환할 수 있습니다:

| Setting | Options | 기본값 |
|---------|---------|---------|
| **Style** | `Clean`(차분하고 밀도 높은 느낌, 데스크톱 너비에서는 페이지가 안쪽으로 들어간 패널 위에 놓임), `Playful`(잉크 느낌의 외곽선, 오프셋 그림자, 손글씨 스타일 제목), `Custom`(Clean 또는 Playful 위에 직접 고른 색상 적용) | Clean |
| **Mode** | `Light`, `Dark`, `System`(OS 설정을 따름) | Light |

**Custom**을 선택하면 **Settings -> Appearance**에 테마 편집기가 열립니다. 14가지 프리셋(Clean 10개, Playful 4개) 중 하나에서 시작하거나, 기본 스타일, 강조 색상, 배경 색조, 모서리, 글꼴을 직접 고를 수 있습니다. 기본 스타일이 Clean이면 페이지에 점 질감을 더하고 카드와 목록이 떠 보이는 정도도 정할 수 있습니다. **Advanced**에서는 별도의 링크 색상을, 기본 스타일이 Clean이면 레이아웃, 제목과 버튼 스타일, 테두리와 아이콘 굵기, 유리 효과 범위도 설정할 수 있습니다: **Floating**(메뉴와 고정 툴바), **Everywhere**(카드, 목록, 사이드바까지, 페이지 뒤에 은은한 빛), **Solid**(유리 효과 없음). 다크 모드 색상은 다크용 강조 색상을 직접 지정하지 않는 한 강조 색상에서 자동으로 만들어집니다. 모든 텍스트 색상은 놓이는 표면 위에서 4.5:1 이상의 대비로 읽힐 때까지 조정되며, 선택한 색상을 바꾸면 편집기가 알려 줍니다. 글꼴은 라틴 문자와 숫자에만 적용되며, 한국어·중국어·일본어 텍스트는 시스템 글꼴을 유지합니다. 인터페이스가 이 언어 중 하나이면 스위치가 나타나며, 켜면 해당 Noto Sans도 불러옵니다. System 외의 글꼴은 Google Fonts에서 불러옵니다. 편집기 위쪽의 미리 보기는 옵션을 바꾸는 동안 계속 보이고 바뀐 부분을 잠깐 강조해 보여 주며, 수정한 프리셋은 수정됨으로 표시되고 다시 선택하면 원래대로 돌아갑니다. 각 색상 코드 칸에서 시스템 색상 선택기도 열 수 있습니다.

**Share**는 테마를 작은 JSON 파일로 내보내거나, JSON 파일을 가져오거나, 링크를 복사합니다. 링크를 열면 **Settings -> Appearance**가 열리고 테마를 적용할지 묻습니다. 링크는 복사한 것과 같은 대시보드 주소에서 열립니다.

커스텀 테마를 포함한 테마 설정은 이 브라우저의 localStorage에 유지됩니다. 대시보드 URL에 `?style=clean|playful|custom`과 `?mode=light|dark`를 붙이면 해당 브라우저에서 스타일이나 모드를 지정할 수 있습니다.

### Project Mode 차이점

project mode(`-p`)로 실행할 때 대시보드는 다음과 같이 달라집니다:

- **Sidebar**는 이름 아래에 `Project · <project path>`를 표시합니다
- **Git Sync page**는 숨겨집니다(project skill은 프로젝트 자체의 git을 사용)
- **Sync**는 `skillshare sync -p`와 마찬가지로 agent target 폴더만 백업합니다
- **Backup tab**은 Settings에서 숨겨집니다(대신 버전 관리를 사용)
- **Tracked Repos section**은 Dashboard에서 숨겨집니다(해당 없음)
- **Settings -> Files**는 global 버전 대신 `.skillshare/config.yaml`과 프로젝트 수준의 `.skillignore`를 표시합니다
- Dashboard의 **버전 상태**는 내장 스킬이 설치된 global source의 것을 **전역** 표시와 함께 보여 줍니다
- **Available targets**는 프로젝트 수준의 target을 나열합니다(예: 프로젝트 루트 기준 `.claude/skills/`)
- **Targets**는 프로젝트의 MCP 서버를 세고 켜고 끄며, 프로젝트 자체 파일(예: `.mcp.json`)에 기록합니다. Claude Code, OpenCode, Kilo Code, Pi의 **MCP** 탭에는 이 프로젝트에서 전역 서버를 끄는 스위치도 표시됩니다
- **Install**은 프로젝트 config의 `skills:` 항목을 자동으로 재조정합니다
- **Extras -> AGENTS.md**는 공유 파일 대신 프로젝트의 `./AGENTS.md`를 편집하며, 자체 파일만 읽는 target에는 간단한 수정을 제안합니다

## UI 미리보기

<div style={{display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '1rem'}}>
  <img src="/img/web-install-demo.png" alt="설치 흐름" />
  <img src="/img/web-dashboard-demo.png" alt="대시보드 관계도" />
  <img src="/img/web-skills-demo.png" alt="Skills 탐색기" />
  <img src="/img/web-skill-detail-demo.png" alt="Skill 상세 보기" />
  <img src="/img/web-sync-demo.png" alt="Sync 컨트롤" />
  <img src="/img/web-search-skills-demo.png" alt="GitHub 검색 화면" />
  <img src="/img/web-projects-demo.png" alt="프로젝트 폴더 목록을 보여 주는 Projects 페이지" />
</div>

## REST API

웹 대시보드는 `/api/`에서 REST API를 제공합니다. 모든 엔드포인트는 JSON을 반환합니다.

| Method | Path | 설명 |
|--------|------|-------------|
| GET | `/api/overview` | Skill/target 개수, mode, 버전, config 폴더(`configDir`) |
| GET | `/api/resources?kind=skill` | 메타데이터와 함께 모든 skill 목록 조회 |
| GET | `/api/resources/{name}` | Skill 상세 정보 + SKILL.md 내용 |
| GET | `/api/resources/templates` | skill 생성에 사용 가능한 패턴과 카테고리 조회 |
| POST | `/api/resources` | 새 skill 생성(name, pattern, category, scaffoldDirs) |
| DELETE | `/api/resources/{name}` | skill 제거 |
| GET | `/api/targets` | 상태, include/exclude 필터, target별 예상 개수, `skillListing`(각 target의 Agent가 적용하는 skill 목록 한도, 그 출처, target의 `listing_budget` 상태)과 함께 target 목록 조회 |
| POST | `/api/targets` | target 추가 |
| DELETE | `/api/targets/{name}` | target 제거. `warnings`에는 그 target을 여전히 지정하는 MCP와 hooks 설정, 그리고 동기화한 skill의 복사본이 폴더에 남을 때 그 폴더를 계속 읽는 target이 들어갑니다 |
| PATCH | `/api/targets/{name}` | target의 설정과 필터 업데이트. `listing_budget`은 `skills.listing_budget`을 설정하고 `0`이면 해제 |
| POST | `/api/targets/exclude` | skill을 하나 이상의 target의 `exclude` 목록에 추가하거나 거기서 제거합니다(`targets`, `names`, `exclude`). 각 이름은 리터럴 패턴으로 기록되며 그 항목만 제거됩니다. 켤 때는 `include` 목록에 없는 이름도 추가합니다. 같은 skills 폴더에 쓰는 target은 함께 기록됩니다. `kept`는 이름을 지정한 skill 중 패턴이 여전히 제외하는 것의 수를 target별로 셉니다. symlink 모드 target, skill이 꺼진 target, project target은 거부됩니다. 프로젝트에는 `/api/projects/exclude`를 사용합니다 |
| POST | `/api/projects/exclude` | 하나 이상의 프로젝트의 skills 필터에 같은 작업을 합니다(`projects`는 root로 지정, 그 밖에 `names`, `exclude`). 각각 그 프로젝트를 선언한 파일에 기록합니다. `kept`는 프로젝트 root별로 셉니다. symlink 모드이거나 skill이 꺼진 프로젝트는 거부되며, 이때는 아무것도 기록하지 않습니다. global mode 전용 |
| POST | `/api/sync` | sync 실행(`dryRun`, `force`, `kind`, 그리고 sync를 해당 프로젝트의 target으로 제한하는 선언된 프로젝트 루트인 `project` 지원). `dryRun`이 설정되지 않은 한 먼저 target을 백업합니다. 읽거나 쓸 수 없는 skill 목록 키가 있으면 500으로 응답하며, 본문에 sync 결과와 `listing_error`가 담깁니다 |
| POST | `/api/git/commit` | push 없이 source repo에서 로컬 git commit 생성 |
| POST | `/api/git/discard` | 설정된 Git 범위 내의 커밋되지 않은 변경 사항을 버립니다(전역 모드 전용, 저장소에 첫 번째 커밋 필요). `dryRun`을 지원합니다. Git에서 무시한 파일, 중첩된 Git 저장소, 남은 폴더 및 `root` 범위의 `config.yaml`을 유지합니다 |
| GET | `/api/git/status` | 아직 push되지 않은 커밋(`ahead`)과 마지막 fetch 기준으로 아직 pull하지 않은 upstream 커밋(`behind`)을 포함한 source repo 상태. fetch는 하지 않습니다 |
| POST | `/api/push` | 변경 사항을 commit한 후 push합니다. 첫 push 시 upstream을 설정합니다. remote에 이 repo에 없는 커밋이 있으면 `409`와 오류 코드 `push_rejected`로 실패합니다. pull한 후 다시 push하세요 |
| POST | `/api/pull` | pull한 후 repo scope가 담고 있는 것을 sync합니다. 갈라진 히스토리는 병합되며, `.gitignore` 관리 블록과 `.metadata.json` 충돌은 자동으로 해결됩니다. 다른 충돌은 병합을 되돌리고 `409 pull_conflict`와 함께 `error_params`에 `localHash`, `remoteHash`, 양쪽 미리 보기가 포함된 `files`를 반환합니다. `resolution: { localHash, remoteHash, choices }`로 다시 시도하고 `choices`에서 충돌 경로마다 `local` 또는 `remote`를 선택하세요. 버전이 오래되었거나 선택이 불완전하면 새 미리 보기를 반환합니다. `dryRun`을 지원합니다. 첫 pull이 병합에 실패하면 오류 코드 `merge_failed`로 실패합니다. 로컬 파일을 remote 브랜치로 교체하려면 `force: true`로 재시도하세요. `alwaysSync: true`를 지정하면 새로 가져온 것이 없어도 target을 sync합니다. 브랜치가 없는 remote에서는 `400 remote_empty`를 반환합니다 |
| GET | `/api/diff` | source와 target 간의 diff |
| GET | `/api/diff/changes?kind=&name=&target=&file=` | 복사된 skill, agent 또는 extra 파일(`kind`; extra의 `target`은 그 경로, `file`은 그 파일 중 하나)의 파일별 diff: 각 target 사본과 동기화가 쓸 내용 사이; 차이가 같은 target은 한 그룹으로 묶음 |
| GET | `/api/mcp/changes?path=&project=` | `path`의 Agent 파일에 동기화가 쓸 MCP 서버 항목별 diff, 비밀 정보는 가림; `project`는 Claude Code의 프로젝트별 끄기 목록을 고름 |
| GET | `/api/hooks/changes?path=` | `path`의 Agent 파일에 동기화가 쓸 hooks 이벤트별 diff, 비밀 정보는 가림 |
| GET | `/api/search?q=` | GitHub에서 skill 검색 |
| POST | `/api/install` | source에서 skill 설치 |
| GET | `/api/audit` | 모든 skill에 대해 보안 위협 스캔. 따라가는 source link를 읽지 못하면 `audit --format json`처럼 `warnings`와 `incomplete: true`를 추가. 이전에 승인한 발견 항목은 `acknowledged: true`를 갖고, 심각도 대신 `summary.accepted`에 집계 |
| POST | `/api/audit/accept` | 한 skill 또는 agent의 발견 항목 하나를 승인하거나 승인을 취소 (`{"kind": "skill", "path": "…", "key": "…", "accepted": true}`, `path`와 `key`는 스캔 결과의 `scanTarget`과 `acceptKey`). 발견 항목이 더 이상 없으면 `finding_changed`와 함께 `409` |
| GET | `/api/audit/rules` | 사용자 지정 audit rules YAML 조회 |
| PUT | `/api/audit/rules` | 사용자 지정 audit rules 저장(regex 검증) |
| POST | `/api/audit/rules` | 초기 audit-rules.yaml 생성 |
| GET | `/api/audit/rules/compiled` | built-in rule과 사용자 지정 rule을 병합한 모든 rule, 활성 profile, 현재 적용되는 차단 임계값, 그리고 built-in rule 실행 여부 |
| POST | `/api/audit/rules/builtin` | 모든 built-in rule을 끄거나 다시 켬 (`{"enabled": false}`) |
| POST | `/api/audit/rules/toggle` | rule 또는 패턴 전체를 활성화, 비활성화, 재평가 |
| POST | `/api/audit/rules/reset` | 사용자 지정 rule을 삭제하고 built-in 기본값으로 복원 |
| PATCH | `/api/audit/policy` | `blockThreshold`, `profile`, 또는 둘 다 설정. `profile`만 보내면 그 profile의 임계값이 더 엄격할 때 함께 저장합니다. 현재 적용되는 정책을 반환합니다 |
| GET | `/api/log` | 선택적 필터와 함께 로그 항목 조회 |
| GET | `/api/config` | config를 YAML로 조회하며, 정확한 내용에 대한 `revision`을 함께 반환 |
| PUT | `/api/config` | config YAML 업데이트. `GET`에서 받은 `revision`을 보내면 그 후 파일이 변경된 경우 `409`와 오류 코드 `config_changed`로 저장을 거부합니다. 보내지 않으면 현재 내용을 그대로 교체합니다 |
| GET | `/api/skillignore` | `.skillignore` 내용, 있으면 `.skillignore.local` 내용, ignore 통계 조회 |
| PUT | `/api/skillignore` | `.skillignore` 내용 업데이트. `/api/config`처럼 `GET`의 `revision`을 보낼 수 있습니다 |
| GET | `/api/doctor` | 모든 상태 검사 실행(JSON) |
| GET | `/api/doctor/stream` | 모든 상태 검사를 Server-Sent Events로 실행: 검사가 끝날 때마다 `check` 이벤트를 보냅니다. 오래 걸리는 검사는 먼저 `pending` 상태로 오고, 이름이 같은 이후 `check` 이벤트가 이를 대체합니다. 그 결과가 필요 없는 검사는 먼저 옵니다. 마지막에 `/api/doctor`와 같은 JSON을 담은 `done`을 보냅니다 |
| GET | `/api/health` | liveness probe. 서버가 준비되면 `200`을 반환합니다 |
| GET | `/api/version` | 현재/최신 버전 + 업그레이드 가능 여부(마지막 자동 확인에서 결과를 받지 못하면 `cliCheckFailed`가 true) + Nix, PyPI 또는 pixi 설치의 경우 CLI를 업데이트하는 명령(`nixUpgradeCommand`, `pypiUpgradeCommand` 또는 `pixiUpgradeCommand`) + `.skillignore`가 내장 스킬을 비활성화하면 `skillDisabled`가 true |
| POST | `/api/upgrade` | 제자리에서 `skillshare upgrade` 실행(바이너리가 dev build인 경우 `devMode: true` 반환, Nix, PyPI 또는 pixi 설치에서 새 CLI가 대기 중이면 코드 `upgrade.nix`, `upgrade.pypi` 또는 `upgrade.pixi`와 함께 `409` 반환) |
| POST | `/api/restart` | 로컬 UI 서버 재시작. 선택적으로 `{ "clearCache": true }` body를 전달하면 먼저 캐시된 UI 자산을 지웁니다 |

## 제자리 업그레이드

대시보드가 더 최신 CLI 릴리스가 있음을 감지하면, **Update** 대화상자와 **Settings → General**의 **Updates** 섹션 모두에 **Update now** 버튼이 표시됩니다:

1. UI가 `POST /api/upgrade`를 호출하여 호스트에서 `skillshare upgrade`를 실행합니다.
2. 새 바이너리가 준비되면 UI가 `POST /api/restart`를 호출하여 로컬 서버를 재시작합니다.
3. 브라우저는 `GET /api/health`를 폴링하며 새 서버가 준비되면 자동으로 새로고침합니다.

skillshare를 Nix로 설치한 경우에도 엔드포인트는 내장된 skillshare skill을 업데이트하지만 CLI 업데이트는 Nix에 맡깁니다. 새 CLI가 있으면 `409`(`upgrade.nix`)를 반환하고, 대화상자에 Nix로 업데이트하는 방법이 표시됩니다. 클릭하기 전부터 대화상자에 Nix로 CLI를 업데이트하는 방법이 표시됩니다. `nix profile` 설치에서는 `nix profile upgrade skillshare`, 그 외에는 Nix 구성 다시 빌드입니다. [upgrade](./upgrade.md#nix-users)를 참고하세요.

`skillshare-cli`를 uv, pipx, pip 또는 pixi로 설치한 경우도 같습니다. 엔드포인트는 내장 skill을 업데이트하고, 새 CLI가 있으면 `409`(`upgrade.pypi`)를 반환하며, 대화상자는 클릭 전후에 `uv tool upgrade skillshare-cli`처럼 해당 설치 도구의 명령을 보여 줍니다. [upgrade](./upgrade.md#pypi-users)를 참고하세요.

pixi로 설치한 `skillshare` conda 패키지도 같은 방식으로 `409`(`upgrade.pixi`)를 반환하며, `pixi global update skillshare` 또는 `pixi upgrade skillshare`를 안내합니다. [upgrade](./upgrade.md#pixi-users)를 참고하세요.

실행 중인 바이너리가 개발 빌드(`version == "dev"`)인 경우, upgrade 엔드포인트는 `devMode: true`를 반환하고 UI는 디스크의 어떤 것도 수정하지 않은 채 재시작을 시뮬레이션합니다.

자동 새로고침이 완료되지 않으면, 대화상자는 백그라운드 서버를 다시 시작하기 위해 `skillshare ui start`를 실행하라고 안내합니다.

## 리버스 프록시 {#reverse-proxy}

프록시 없이 SSH 또는 Tailscale 같은 사설 네트워크로 내 다른 머신의 대시보드를 열려면 [Machines on a Private Network](/docs/how-to/sharing/private-network)를 참고하세요.

공유 서버에서 reverse proxy(예: 홈랩, 내부 도구 플랫폼) 뒤에 대시보드를 실행하는 경우, 브라우저로 여는 주소를 `--trusted-origin`으로 전달하고, `--base-path`를 사용하여 다른 서비스와 함께 하위 경로에서 서비스할 수 있습니다:

```bash
skillshare ui --base-path /skillshare --host 0.0.0.0 --trusted-origin https://tools.example.com --no-open
```

또는 환경 변수를 통해:

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

대시보드는 `localhost`, `http://192.168.1.20:19420` 같은 IP 주소, `--host`로 지정한 이름, 그리고 각 trusted origin에서만 응답합니다. 그 밖의 도메인 이름은 403을 받습니다. DNS rebinding 공격은 공격자가 제어하는 도메인 이름을 내 머신으로 향하게 하기 때문입니다. 각 origin은 스킴과 호스트로 지정하고, 기본 포트가 아니면 포트도 포함합니다(예: `https://tools.example.com`, `http://nas.local:8080`). `--trusted-origin`을 반복하거나 `SKILLSHARE_UI_TRUSTED_ORIGINS`에 쉼표로 구분해 지정합니다. trusted 주소에 접근할 수 있는 사람은 Agent가 실행하는 명령을 기록하는 MCP, Hooks, Plugins 페이지를 포함해 대시보드 전체를 사용할 수 있으므로, 직접 제어하는 주소만 나열하고 프록시에서 접근 가능한 대상을 제한하세요.

### Nginx

```nginx
location /skillshare/ {
    proxy_pass http://127.0.0.1:19420;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 600s;
}
```

### Caddy

```
handle /skillshare/* {
    reverse_proxy 127.0.0.1:19420
}

redir /skillshare /skillshare/
```

두 예시처럼 브라우저의 `Host` 헤더를 포트까지 포함해 그대로 전달하세요. 대시보드는 `Host`를 trusted origin과 대조하고, 요청의 `Origin`이 `Host`와 일치하지 않으면 대시보드는 변경을 거부합니다. 이렇게 해서 다른 웹사이트가 브라우저를 통해 변경하지 못하게 합니다. Caddy는 기본적으로 `Host`를 유지합니다. `header_up Host`로 바꾸지 마세요.

느린 네트워크에서 큰 저장소로부터 설치하거나 업데이트하거나, 많은 리소스를 동기화하면 몇 분이 걸릴 수 있습니다. Nginx는 기본적으로 60초가 지나면 요청을 끊으므로, 예시에서는 `proxy_read_timeout`을 600초로 늘립니다. Caddy는 기본적으로 끝날 때까지 기다립니다.

:::tip
`--base-path` 없이는 대시보드가 이전과 동일하게 동작합니다 — `localhost:19420`에서 직접 접속할 때는 별도 설정이 필요 없습니다.
:::

## Docker 사용법

Docker 내부에서 웹 UI를 사용하려면(최초 UI 다운로드를 위해 네트워크 접속이 필요합니다):

```bash
make playground

# 컨테이너 내부:
skillshare ui --host 0.0.0.0 --no-open
```

그런 다음 호스트 머신에서 `http://localhost:19420`을 여세요(포트 19420은 자동으로 매핑됩니다).

## Project Mode

웹 대시보드는 프로젝트 수준의 skill을 완전히 지원합니다:

```bash
cd my-project
skillshare ui -p
```

`.skillshare/config.yaml`이 존재하면(자동 감지) 단순히 `skillshare ui`만 실행해도 됩니다.

대시보드는 CLI와 마찬가지로 `.skillshare/config.yaml`을 읽고 쓰며, 프로젝트 로컬 target으로 sync하고, 설치 후 원격 skill 항목을 재조정합니다.

## 런타임 UI 다운로드

`skillshare ui`는 최초 실행 시 일치하는 GitHub Release에서 미리 빌드된 UI 자산을 자동으로 다운로드합니다. 자산은 `~/.cache/skillshare/ui/<version>/`에 캐시되어(`XDG_CACHE_HOME`을 따름) 이후 실행은 즉시, 오프라인으로 이루어집니다.

- **First run**은 UI 자산(약 2MB)을 다운로드하기 위해 인터넷 연결이 필요합니다
- **Subsequent runs**은 캐시된 자산을 사용합니다 — 네트워크가 필요 없습니다
- **On upgrade** 시, `skillshare upgrade`는 새 UI를 미리 다운로드하고 새 버전과 업그레이드 전 버전의 캐시를 유지합니다. 그 외의 캐시된 버전은 정리됩니다
- **To clear the cache manually**, `skillshare ui --clear-cache`를 실행하세요

## Homebrew 참고 사항

모든 설치 방법(Homebrew, Nix, PyPI, 설치 스크립트, 수동 바이너리)은 런타임 UI 다운로드를 사용합니다. `skillshare ui`를 실행하면 최초 실행 시 GitHub에서 UI 자산을 자동으로 다운로드합니다. 이후에는 캐시된 자산이 오프라인으로 사용됩니다.

다운로드된 UI 캐시를 지우려면:

```bash
skillshare ui --clear-cache
```

## 아키텍처

웹 UI는 일치하는 GitHub Release에서 런타임에 다운로드되고 디스크 캐시(`~/.cache/skillshare/ui/<version>/`)에서 제공되는 단일 페이지 React 애플리케이션입니다.

```
skillshare ui
  ├── Go HTTP server (net/http)
  │   ├── /api/*    → REST API handlers
  │   └── /*        → Cached React SPA (runtime download)
  └── Browser opens http://127.0.0.1:19420
```

## 참고

- [status](/docs/reference/commands/status) — CLI 상태 확인
- [sync](/docs/reference/commands/sync) — CLI sync 명령
- [Project Setup](/docs/how-to/sharing/project-setup) — Project mode 설정 가이드
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) — Docker에서 UI 실행
