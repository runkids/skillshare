---
sidebar_position: 3
type: Reference
title: upgrade
description: skillshare upgrade 레퍼런스로, skillshare CLI 바이너리, 내장 skillshare skill 또는 둘 다를 업그레이드합니다.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:44Z" }
---

# upgrade

skillshare CLI binary와/또는 내장된 skillshare skill을 업그레이드합니다.

```bash
skillshare upgrade              # CLI와 skill 모두 업그레이드
skillshare upgrade --cli        # CLI만
skillshare upgrade --skill      # skill만
```

## 사용 시점

- 새 버전의 skillshare CLI가 있을 때
- 내장된 skillshare skill 업데이트가 필요할 때
- `doctor`가 업데이트 가능 여부를 보고한 후

```text
skillshare upgrade --skill --dry-run
  Skill     v0.21.12 → v0.21.13 · would download

Dry run — nothing was written
```

## 동작 방식

```mermaid
flowchart TD
    TITLE["skillshare upgrade"]
    CLI["1. Upgrade CLI binary"]
    SKILL["2. Upgrade built-in skill"]
    TITLE --> CLI --> SKILL
```

## 옵션

| Flag | 설명 |
|------|-------------|
| `--cli` | CLI만 업그레이드 |
| `--skill` | skill만 업그레이드(설치되어 있지 않으면 프롬프트 표시) |
| `--force, -f` | 확인 프롬프트 생략 |
| `--dry-run, -n` | 변경 사항 적용 없이 미리보기 |
| `--help, -h` | 도움말 표시 |

## Homebrew 사용자

Homebrew로 설치했다면, `skillshare upgrade`는 자동으로 `brew upgrade`에 위임합니다.

```bash
skillshare upgrade
# → brew update && brew upgrade skillshare
```

Homebrew를 직접 사용할 수도 있습니다.

```bash
brew upgrade skillshare
```

## Nix 사용자 {#nix-users}

Nix로 설치한 경우, Nix store의 파일을 교체하면 store가 손상되므로 `skillshare upgrade`는 CLI를 건드리지 않습니다. 새 버전이 있으면 대신 업데이트 방법을 안내합니다. `nix profile add`로 설치했다면 다음 명령입니다.

```bash
nix profile upgrade skillshare
```

NixOS, Home Manager 또는 overlay 설정에서 skillshare를 제공한다면 해당 설정에서 skillshare를 업데이트하고(flake input이라면 `nix flake update skillshare`) 다시 빌드하세요. 대시보드의 업데이트 버튼도 같은 안내를 표시합니다.

내장 스킬은 여전히 `skillshare upgrade --skill`로 업데이트할 수 있습니다.

## PyPI 사용자 {#pypi-users}

`skillshare-cli` 패키지를 uv, pipx, pip 또는 pixi로 설치한 경우 `skillshare upgrade`는 CLI를 건드리지 않습니다. 설치 도구가 설치된 버전을 기록하고 있어서 바이너리를 교체하면 그 기록이 맞지 않게 되기 때문입니다. PyPI에 새 버전이 있으면 대신 설치 도구의 업데이트 명령을 안내합니다.

```bash
uv tool upgrade skillshare-cli                # uv tool install
pipx upgrade skillshare-cli                   # pipx
pip install --upgrade skillshare-cli          # pip
uv pip install --upgrade skillshare-cli       # uv pip, in a uv venv without pip
uvx --from skillshare-cli@latest skillshare   # uvx
pixi upgrade skillshare-cli                   # pixi add --pypi, in a pixi project
```

GitHub가 아니라 PyPI와 비교하므로, 설치 도구가 아직 가져올 수 없는 릴리스를 안내하는 일은 없습니다.

대시보드의 업데이트 버튼도 같은 안내를 보여 주며, `skillshare upgrade --skill`은 여전히 내장 skill을 업데이트합니다.

Windows에서는 uv와 pipx가 `skillshare.exe`의 복사본을 PATH에 두기 때문에 skillshare가 수동 설치와 구별하지 못하고, `skillshare upgrade`가 그 복사본을 직접 업데이트합니다. 기록을 최신으로 유지하려면 대신 설치 도구의 업데이트 명령을 실행하세요.

## pixi 사용자 {#pixi-users}

`skillshare` conda 패키지는 prefix.dev의 실험적 [`github-releases`](https://prefix.dev/channels/github-releases/packages/skillshare) 채널이 GitHub 릴리스 바이너리를 다시 패키징해 제공하며, 모든 릴리스가 포함되지는 않을 수 있습니다. pixi로 설치했다면 pixi가 설치된 버전을 기록하고 있으므로 `skillshare upgrade`는 CLI를 건드리지 않고, 대신 pixi의 명령을 안내합니다.

```bash
pixi global update skillshare   # pixi global install; use your environment's name if you chose one
pixi upgrade skillshare         # pixi add, in a pixi project
```

GitHub 릴리스와 비교하는데, 채널은 릴리스가 게시된 뒤 얼마 지나서 이를 반영하므로 pixi에는 최신 버전이 바로 보이지 않을 수 있습니다. 대시보드의 업데이트 버튼도 같은 안내를 보여 주며, `skillshare upgrade --skill`은 여전히 내장 skill을 업데이트합니다.

## 예시

```bash
# 표준 업그레이드(CLI와 skill 모두)
skillshare upgrade

# 업그레이드될 내용 미리보기
skillshare upgrade --dry-run

# 프롬프트 없이 강제 업그레이드
skillshare upgrade --force

# CLI binary만 업그레이드
skillshare upgrade --cli

# skillshare skill만 업그레이드
skillshare upgrade --skill
```

## 업그레이드 후

skill을 업그레이드했다면, 배포를 위해 `skillshare sync`를 실행하세요.

```bash
skillshare upgrade --skill
skillshare sync  # 모든 target으로 배포
```

## 업그레이드 대상

### CLI 바이너리

`skillshare` 실행 파일 자체입니다. GitHub 릴리스에서 다운로드합니다.

실행 중인 바이너리를 교체하기 전에 릴리스의 `checksums.txt` 와 대조해 아카이브를 검증하므로,
손상되었거나 일치하지 않는 다운로드는 설치되는 대신 업그레이드가 중단됩니다. 현재 바이너리는
그대로 유지되고, 오류 메시지가 불일치를 알려 줍니다.

터미널에서는 다운로드가 얼마나 받아졌는지 표시하므로, 연결이 느려도 멈춘 것처럼
보이지 않습니다. 아래의 Web UI 에셋도 동일하게 표시합니다.

```
Downloading v0.21.4...  3.2 MB / 9.1 MB
```

설치 스크립트의 기본 위치는 이제 `~/.local/bin`이며 일반적인 업데이트에는 `sudo`가 필요하지 않습니다. 기존 설치 위치는 유지됩니다.

binary가 보호된 디렉터리(예: `/usr/local/bin`)에 있으면, skillshare는 별도의 접두사 없이 `sudo`로 binary 교체만 수행합니다. 내장 skill, UI 에셋, 로그는 여전히 사용자 권한으로 기록되므로 업그레이드 전체를 `sudo`로 실행하지 마세요. skill 소스에 root 소유 파일이 남아 이후 `git pull`이 `Permission denied`로 실패합니다.

이전 업그레이드가 이미 그런 파일을 남겼다면 내장 skill 업데이트가 `permission denied`로 실패하며, 오류 메시지에 skill 소스를 다시 사용자 소유로 돌리는 명령이 표시됩니다. 예:

```bash
sudo chown -R "$(id -un)" ~/.config/skillshare/skills
```

비밀번호를 입력할 터미널이 없는 경우(대시보드의 **지금 업데이트** 버튼, CI)에는 입력을 기다리지 않고 업그레이드가 즉시 중단되며, 터미널에서 `skillshare upgrade`를 실행하라고 안내합니다. 캐시된 `sudo` 자격 증명이나 `NOPASSWD` 설정이 있으면 프롬프트 없이 업그레이드됩니다.

### Web UI 에셋

업그레이드 후, skillshare는 새 버전의 Web UI frontend asset을 미리 다운로드합니다. 이는 `~/.cache/skillshare/ui/<version>/`에 캐시되며 `skillshare ui`를 실행할 때 제공됩니다.

미리 다운로드할 때 새 버전과 업그레이드 전 CLI 버전의 에셋을 모두 유지하므로 실행 중인 UI 서버가 계속 파일을 로드할 수 있습니다. 다른 캐시 버전은 삭제됩니다. 업그레이드 사이에 앱이나 UI 서버를 다시 시작하세요. 다시 시작하지 않고 두 번 업그레이드하면 가장 오래된 서버의 에셋이 삭제될 수 있습니다.

미리 다운로드가 실패하면(예: network 문제), 다음 `skillshare ui` 실행 시 대신 다운로드됩니다.

### skillshare Skill

AI CLI에 `/skillshare` command를 추가하는 내장 `skillshare` skill입니다. 위치:
```
~/.config/skillshare/skills/skillshare/SKILL.md
```

대시보드 등에서 폴더로 옮긴 경우에도 `upgrade --skill`, `status`, `doctor`, 대시보드가 옮긴 위치에서 찾으며, `upgrade --skill`은 그 자리에서 업데이트합니다.

#### 각 머신에 로컬로 두기 {#local-only}

여러 머신이 Git으로 skills 소스를 공유하면, 내장 skill을 업데이트할 때 추적 중인 파일(skill 폴더와 `.metadata.json`의 항목)이 바뀝니다. pull만 하는 머신이나 pull request만 받는 브랜치에서는 로컬 변경 사항이 생깁니다. 대신 각 머신이 자기 사본을 갖게 하려면, 한 머신에서 skill을 저장소에서 한 번만 빼 주세요.

1. skill 폴더를 `.gitignore`에 추가합니다. 저장소가 설정 폴더 전체이면(`git_root: root`) `skills/skillshare/`, skills 폴더이면 `skillshare/`입니다.
2. 추적을 중단합니다. 예: `git rm -r --cached skills/skillshare`. 파일은 디스크에 그대로 남습니다.
3. `skillshare upgrade --skill --force`를 실행합니다. 이제 Git이 이 skill을 무시하므로, 이 명령이 `.metadata.json`에서 해당 항목을 삭제합니다.

변경 사항을 커밋하고 공유 브랜치에 반영하세요. 그 변경을 pull한 뒤, 다른 각 머신에서 `skillshare upgrade --skill`을 한 번 실행하고 설치를 확인하세요. 터미널이 없으면 답이 "아니요"가 되므로 스크립트에서는 `--force`가 필요합니다. 이후에는 `skillshare upgrade`와 대시보드 또는 app의 업데이트 버튼이 그 머신에 새 버전을 설치하고 `.metadata.json`은 건드리지 않으므로 체크아웃이 깨끗하게 유지되며, 결과에는 `local to this machine`이라고 표시됩니다. `skillshare update`는 이 skill을 업데이트하지 않고, `skillshare init`은 새 머신에서도 같은 방식으로 설치합니다.

Git이 아직 이 skill을 추적하는 동안에는 이전처럼 업데이트할 때마다 skill과 그 항목이 기록됩니다.

## 참고

- [update](/docs/reference/commands/update) — 다른 skill과 repo 업데이트
- [status](/docs/reference/commands/status) — 현재 버전 확인
- [doctor](/docs/reference/commands/doctor) — 문제 진단
