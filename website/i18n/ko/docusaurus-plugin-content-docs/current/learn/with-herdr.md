---
sidebar_position: 8
type: Tutorial
title: Herdr에서 skillshare 사용하기
description: skillshare plugin add나 Herdr 대시보드로 Herdr 레이아웃에 skillshare 패널을 추가하고 최신 상태로 유지하며, 업데이트나 sync가 필요한 Skill을 확인하고 처리하는 방법을 설명합니다.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:40Z" }
---

# Herdr에서 skillshare 사용하기

> 에이전트 옆에 skillshare 패널을 두고, [Herdr](https://herdr.dev)를 벗어나지 않고 업데이트나 sync가 필요한 항목을 확인하고 바로 처리합니다.

![Herdr의 skillshare 패널](/img/herdr-panel-demo.png)

## 사전 요구 사항

- Herdr 0.1.12 이상
- Herdr가 연결하는 모든 머신에 skillshare가 설치되어 있고, `~/.local/bin`, `~/go/bin`, `/opt/homebrew/bin`, `/usr/local/bin` 중 한 곳에 있을 것

## 설정

아래 어느 방법이든 지금 사용 중인 레이아웃에 패널을 추가하며, 레이아웃의 나머지는 바꾸지 않습니다. Herdr는 자체 레이아웃(Herdr, Terminals, Herdr 98)을 시작할 때마다 교체하므로, 이 레이아웃에서는 한 번만 만드는 복사본에 패널을 넣고 Herdr가 그 복사본으로 전환합니다.

### skillshare의 플러그인 관리자 사용 (권장)

같은 컴퓨터에서 Herdr를 연 상태로 대시보드의 **플러그인 → 플러그인 추가**를 열고 [Mod 패키지](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod) 링크를 붙여 넣은 다음, **Herdr에 Skillshare 패널 표시**를 선택한 채 미리보기를 확인하고 적용합니다. 터미널에서 미리보고 적용할 수도 있습니다. Herdr가 열려 있으면 `add`는 플래그 없이 패널을 배치합니다.

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

이후 skillshare가 패널을 업데이트하고 제거합니다. [다른 Herdr mod와 launcher](#other-herdr-mods-and-launchers)를 참고하세요.

### Herdr 안의 에이전트 사용

Herdr 안의 에이전트에 다음 프롬프트를 붙여 넣습니다. 사용 중인 skillshare에 플러그인 관리자가 있으면 그것을 쓰고, 없으면 Mod 패키지의 레시피를 따릅니다.

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

레시피는 skillshare 버튼과 패널만 추가하거나 재사용하며, 상태 표시줄, CLI 사용량 표시, 테마와 다른 사용자 설정을 보존합니다.

### Herdr layouts에서

이 패널은 [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/)에도 등록되어 있습니다. Herdr 안의 에이전트에 다음 프롬프트를 붙여 넣습니다.

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

에이전트는 먼저 모든 파일을 읽습니다. 이 레이아웃의 레시피에 따라 위와 같이 현재 창에 패널을 추가합니다. 별도 창으로 전체 레이아웃을 원하면 에이전트에게 그렇게 요청하세요.

### 직접 설치

패널은 skillshare 저장소의 [`herdr/skillshare`](https://github.com/runkids/skillshare/tree/main/herdr/skillshare)에 있습니다.

1. `mods/skillshare/`를 `~/.config/herdr-app/mods/skillshare/`에 복사합니다.
2. 폴더의 `README.md`에 나온 두 블록을 사용 중인 레이아웃에 추가합니다. Herdr 기본 레이아웃은 먼저 복제하세요. 전체 레이아웃을 별도 창으로 쓰려면 `layouts/herdr-skillshare.json`과 `layouts/herdr-skillshare.png`를 `~/.config/herdr-app/layouts/`에 복사한 뒤 Herdr 설정에서 `herdr-skillshare`로 전환합니다.
3. `herdr-app check ~/.config/herdr-app/mods/skillshare`를 실행합니다.

탭 바에 **skillshare** 버튼이 나타나 패널을 표시하거나 숨깁니다. space를 전환해도 패널의 열림 상태는 그대로 유지됩니다.

## 패널 업데이트

skillshare의 플러그인 관리자로 설치한 패널은 `skillshare plugin update skillshare -g`로 업데이트합니다. 그렇지 않으면 에이전트로 업데이트할 때 설치된 skillshare mod만 백업하고 교체합니다. 현재 선택된 레이아웃, 모든 레이아웃, 사용자 상태 표시줄, 사용량 표시, 설정, 키 바인딩과 다른 mod를 보존하세요. 레이아웃 조정이 필요해도 전체 레이아웃을 다시 적용하지 말고 skillshare 자체 노드만 병합합니다.

패널은 표시되는 동안 한 시간에 한 번 GitHub에 최신 skillshare 릴리스를 확인합니다. 새 릴리스가 게시되면 패널 헤더에 **Update panel**이 나타납니다. 먼저 확인을 받습니다. skillshare의 플러그인 관리자로 설치한 패널은 이어서 `skillshare plugin update skillshare -g --source-ref <tag>`로 업데이트되고, 그렇지 않으면 `~/.config/herdr-app/mods/skillshare/`의 파일을 해당 릴리스에 포함된 파일로 교체하며 교체된 파일은 그 폴더의 `.bak-update-<version>`에 보관됩니다. 그 파일에 직접 한 변경은 유지되지 않습니다. 어느 쪽이든 Herdr가 패널을 다시 불러오며 레이아웃은 바뀌지 않습니다.

이 버튼이 생기기 전에 설치한 패널은 업데이트를 확인하지 않습니다. 최신 릴리스의 `mods/skillshare/`를 `~/.config/herdr-app/mods/skillshare/`에 한 번 직접 덮어써 주세요. 이후 업데이트는 버튼으로 할 수 있습니다.

## 패널 기능

패널은 Herdr가 보여 주는 space를 따라가며, 그 space의 머신에서 포커스된 터미널의 폴더를 기준으로 skillshare를 실행합니다.

- **Overview**는 먼저 답을 보여 줍니다. "Everything is in sync"이거나, 동기화가 필요한 타깃의 수와 Sync 버튼 하나입니다. 그 아래에는 source에 있는 종류별 개수와 각 타깃으로 이어지는 줄이 있어 어느 타깃이 대기 중인지 알 수 있습니다. 탭의 나머지에는 처리가 필요한 것만 나열합니다. 동기화를 기다리는 항목, 업데이트가 있는 항목, hooks 알림, 소스가 없는 extras입니다. `.skillshare/config.yaml`이 있는 프로젝트에서는 탭 옆의 All · Project · Global로 범위를 고릅니다.
- **Library**는 skills, agents, MCP 서버, plugins, hooks, extras(파일·폴더 extras)를 "Needs sync", "Update available", "In sync"로 나누고, 비활성화된 항목은 "Off"로 묶어 보여 줍니다. 메모리 노트는 동기화 상태가 없으므로 extras 아래에 따로 보여 줍니다. skills와 agents는 "In sync"에서 같은 저장소의 항목을 접을 수 있는 그룹으로 묶으며, List로 바꾸면 목록으로 보여 줍니다.
- **행**을 열면 미리보기가 나타납니다. skill은 `SKILL.md`와 파일을, MCP 서버는 비밀 값을 가린 설정을, extra는 그 파일이나 폴더 안의 파일을 보여 주고, 미리보기의 Targets 탭은 타깃별 상태를 보여 줍니다. skills와 agents에는 Update, Diff, Disable(비활성화된 항목은 Enable, 다음 sync에서 적용), Uninstall, 그리고 확인 후 해당 항목을 Herdr에서 포커스된 에이전트에 넘기는 "Ask &lt;agent&gt; to audit…"가 있습니다. 최상위에 선언된 hooks는 확인 후 Enable, Disable, Remove를 제공하며, 저장된 변경은 Sync로 적용합니다.
- hooks 개수에는 이름이 있는 항목과 정리 대기 항목이 포함되며, 진단 알림은 별도의 행으로 표시됩니다. hooks 충돌은 CLI나 대시보드에서 해결할 때까지 모든 리소스의 동기화를 차단합니다. 계획을 읽을 수 없으면 항목은 그룹 밖에서 동기화 상태를 알 수 없음으로 표시됩니다.
- **Install**은 저장소 URL을 받습니다. skills가 여러 개인 저장소는 목록에서 고를 수 있습니다. 패널은 클론에 [`skillshare audit`](/docs/reference/commands/audit)을 실행하고 통과한 경우에만 설치합니다. audit에 막히면 findings와 함께 "Install anyway"(`--force`)와 "Ask &lt;agent&gt; to review…"를 보여 줍니다.
- **Source**는 source 저장소의 상태를 보여 주며, 대화상자에서 Pull, Commit and push, Sync both ways를 제공합니다. 두 머신이 모두 바꾼 파일 때문에 pull이 멈추면, 좌우 비교 미리보기에서 파일마다 남길 버전을 고릅니다. `.metadata.json`은 [`skillshare pull`](/docs/reference/commands/pull)과 같은 방식으로 항목별로 병합됩니다.
- **Machines**는 Herdr 각 머신의 skillshare 버전, remote, source, 타깃 상태와 doctor 경고를 보여 주고, Pull and sync와 새 릴리스가 있을 때 Update를 제공합니다. 커밋하지 않았거나 push하지 않은 변경이 있는 머신에는 일반 pull이 거부되므로 대신 Sync both ways를 제공합니다.

패널은 표시되는 동안 20초마다 새로 고치고 10분마다 `skillshare check`를 실행하며, 숨겨져 있을 때는 아무것도 하지 않습니다.

## 다른 Herdr mod와 launcher {#other-herdr-mods-and-launchers}

[`skillshare plugin`](/docs/reference/commands/plugin#herdr-app)의 `herdr-app` target으로 다른 Herdr mod와 Lantern 같은 launcher 앱을 설치할 수 있습니다. 다른 plugin처럼 `check`와 `update`로 최신 상태를 유지합니다.

```bash
skillshare plugin add owner/herdr-mods --target herdr-app -g
```

큰 저장소 안의 모드는 패키지 폴더나 `mods/<id>/main.js`의 GitHub 링크를 대시보드의 플러그인 추가 창에 붙여넣어 설치할 수 있습니다. [이 패널의 Mod 패키지](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)와 같은 패널을 설치하는 [Layout 패키지](https://github.com/runkids/skillshare/tree/main/herdr/skillshare)도 사용할 수 있습니다. 같은 컴퓨터에서 Herdr를 연 상태로 **Herdr에 Skillshare 패널 표시**를 선택하세요(CLI는 기본으로 배치하며, 건너뛰려면 `--no-place`). 미리보기에는 버튼과 패널을 추가할 레이아웃이 표시됩니다. 지금 사용 중인 레이아웃이거나 Herdr 기본 레이아웃으로 만든 복사본입니다. 자체 dock이 있는 모드도 같은 방식으로 배치되며 각각 고유한 노드를 사용하므로 여러 모드가 하나의 레이아웃을 공유합니다. 모드를 일시 중지하거나 제거하면 그 모드의 노드만 빠집니다.

## 관련 문서

- [Sync](/docs/reference/commands/sync)
- [Push](/docs/reference/commands/push)와 [Pull](/docs/reference/commands/pull)
- [Audit](/docs/reference/commands/audit)
