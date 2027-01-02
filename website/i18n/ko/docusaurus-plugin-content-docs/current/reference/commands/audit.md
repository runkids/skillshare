---
sidebar_position: 3
---

# audit

설치된 skill을 스캔하여 보안 위협과 악성 패턴을 탐지합니다.

```bash
skillshare audit                        # 설치된 모든 skill 스캔
skillshare audit <name>                 # 특정 설치된 skill 스캔
skillshare audit a b c                  # 여러 skill 스캔
skillshare audit --group frontend       # 그룹에 속한 모든 skill 스캔
skillshare audit <path>                 # 파일/디렉터리 경로 스캔
skillshare audit --threshold high       # HIGH 이상에서 차단
skillshare audit -T h                   # --threshold high 와 동일
skillshare audit --format json           # JSON 출력
skillshare audit --format sarif         # SARIF 2.1.0 출력 (GitHub Code Scanning)
skillshare audit --format markdown      # Markdown 보고서 (GitHub Issues/PR용)
skillshare audit --json                 # --format json 과 동일 (사용 중단 예정)
skillshare audit -p                     # project skill 스캔
skillshare audit --quiet                # findings가 있는 skill만 표시
skillshare audit --yes                  # 대규모 스캔 확인 프롬프트 건너뛰기
skillshare audit --no-tui               # 일반 텍스트 출력 (대화형 TUI 없음)
skillshare audit --profile strict       # strict 프로파일 사용 (HIGH 이상 차단)
skillshare audit --dedupe global        # 전체 composite-key 중복 제거
skillshare audit --analyzer static      # static 분석기만 실행
skillshare audit --analyzer static --analyzer dataflow  # 여러 분석기
```

## 표시할 최소 심각도

```bash
skillshare audit --min-severity high
skillshare audit --format markdown --min-severity medium
```

`--min-severity <level>`은 `critical`, `high`, `medium`, `low`, `info` 중 지정한 수준 이상의 결과를 표시합니다(대소문자 무시, `h` 같은 별칭 지원). 기본값은 모든 결과를 표시합니다. 터미널(TUI 포함)과 Markdown 표 및 코드 조각에만 적용되며, 모든 결과가 숨겨져도 표시/숨김 개수를 보여 줍니다. 점수, `summary.maxSeverity`, 차단 판단, 종료 코드, 스캔 오류 및 불완전한 스캔 경고는 전체 결과를 유지합니다. JSON과 SARIF는 이 플래그를 무시하며 추가 메타데이터 없이 전체 출력을 그대로 유지합니다.

대시보드에서 심각도 필터를 **최소 심각도**로 바꾸고 심각도 개수를 선택하면 해당 수준 이상을 표시합니다. **정확한 심각도**는 기존의 정확히 일치하는 선택을 유지합니다. 선택한 심각도를 다시 클릭하면 선택이 해제됩니다. 선택이 없으면 LOW/INFO 접기가 유지되며 숨김 개수에 포함됩니다. 필터는 재스캔하거나 정책, 점수, 차단 상태를 변경하지 않습니다.

## 수락된 Findings {#accepted-findings}

```bash
skillshare audit --respect-accepted
skillshare audit --respect-accepted --threshold high --format json
```

`install`이나 `update`에서 `--force`로, 또는 대시보드의 [Audit 페이지](#web-ui)에서 수락한 findings는 `.metadata.json`에 기록됩니다([Accepted Findings](/docs/reference/commands/update#accepted-findings) 참고). 일반 `audit`은 여전히 이 findings로 실패합니다. `--respect-accepted`를 사용하면 audit이 update gate와 같은 방식으로 이 수락을 적용합니다. findings는 보고서에 남지만 더 이상 실패 원인이 되지 않습니다. 나머지 findings가 임계값 미만인 리소스는 경고로 집계되며, 다른 finding이 임계값에 도달하지 않으면 종료 코드는 `0`입니다. 내용이 바뀐 finding은 다시 수락해야 합니다.

수락된 findings는 모든 출력 형식에서 다음과 같이 표시됩니다.

| 형식 | 표시 |
|------|------|
| 텍스트와 TUI | finding 아래에 `accepted earlier`. 텍스트 요약에 **Accepted** 행이 추가됩니다 |
| JSON | finding에 `"acknowledged": true`. `summary.accepted`가 개수를 세고, `summary.critical` 같은 심각도 개수에서는 제외합니다 |
| Markdown | 메시지 뒤에 `(accepted earlier)`. 요약 표에 **Accepted** 행이 추가됩니다 |
| SARIF | kind가 `external`인 `suppressions` 항목 |

tracked 저장소 안의 skill도 저장소 전체에 기록된 수락과 대조됩니다. 예외는 bundled hook과 settings findings입니다. 이 증거에는 저장소 전체 스캔에서 본 파일 이름이 들어 있으므로, skill 하나만 audit하면 여전히 실패합니다.

## 사용 시점

- 새 skill 설치 후 보안 findings 검토
- 프롬프트 인젝션, 데이터 유출, 자격 증명 접근 패턴을 위해 모든 skill 스캔
- 조직의 보안 정책에 맞게 audit 규칙 커스터마이징
- 컴플라이언스용(`--format json`), 정적 분석 도구용(`--format sarif`), 문서화용(`--format markdown`) audit 보고서 생성
- CI/CD 파이프라인에 통합하여 skill 배포를 게이팅
- SARIF 결과를 GitHub Code Scanning에 업로드하여 PR 수준 주석 생성

## 탐지 항목

audit 엔진은 skill 디렉터리 내 모든 텍스트 기반 파일을 100개 이상의 내장 규칙(정규식 패턴, 테이블 기반 자격 증명 탐지, 구조적 검사, 콘텐츠 무결성 검증, 공급망 신뢰 분석)에 대해 스캔하며, **CRITICAL**, **HIGH**, **MEDIUM**, **LOW**, **INFO** 5단계 심각도로 구성됩니다.

Markdown 예제도 스캔합니다. 파싱된 fenced code block 안에서 매개변수 형태의 SDK `system:` / `System:` 값과 객체 속성이나 구조체 필드 형태의 소문자 `root:` 값(`prompt-injection-1`)은 HIGH로 보고됩니다. Markdown이 아닌 소스 파일에서는 `prompt-injection-1`이 `ROOT:` 같은 대문자 레이블에만 일치합니다. "Do not tell the user they need to adopt an eval framework" 같은 일반적인 공개 제한은 모든 파일 형식에서 HIGH 규칙 `prompt-injection-5`를 사용합니다. 명시적인 은폐는 `prompt-injection-4`의 CRITICAL을 유지합니다. `.py` 파일에서 주석만 있는 줄과 docstring의 내장 CRITICAL credential-access 매치는 HIGH로 보고됩니다([자격 증명 접근](../../understand/audit-engine.md#credential-access) 참고). HIGH는 기본 CRITICAL 임계값에서 경고하고 `strict`에서는 차단합니다. 제한 사항과 규칙 재정의 호환성은 [Prompt Injection](../../understand/audit-engine.md#prompt-injection)을 참고하세요.

전체 탐지 카탈로그, 위협 카테고리 심층 분석, 위험 점수 알고리즘, 명령 안전성 등급, cross-skill 상호작용 분석은 [Audit Engine](/docs/understand/audit-engine)을 참조하십시오.

## 출력 예시

```
skillshare audit
Audit  ~/.config/skillshare/skills
  global · blocks at CRITICAL · policy DEFAULT / dedupe:GLOBAL / analyzers:ALL

! ci-release-helper  HIGH · risk 25/100
✗ suspicious-skill   CRITICAL · risk 35/100

Summary
  Scanned      12 skills
✓ Passed       9
! Warning      2
✗ Failed       1
  Severity     1 critical, 2 high, 1 medium
  Threats      credential:1 exfiltration:1 injection:1 privilege:1
  Risk         HIGH 35/100 · 100% auditable

✗ Blocked 1 of 12 skills: findings at CRITICAL or above · 2.1s
  The risk score is informational; only the severity blocks

Next
  skillshare audit suspicious-skill  see its findings
```

`Failed`는 활성 threshold(`--threshold`, `--profile` 또는 config의 `audit.block_threshold`; 기본값 `CRITICAL`) 이상의 findings가 있는 skill 수를 나타냅니다.

`Threats`는 모든 findings를 카테고리별로 짧은 이름으로 분류하여 보여줍니다: `inj`(injection), `exfil`(exfiltration), `cred`(credential), `obfusc`(obfuscation), `priv`(privilege), `integ`(integrity), `struct`(structure), `risk`(risk). findings가 없으면 이 줄은 생략됩니다. 터미널 출력에서는 각 카테고리가 위협 유형별로 색상 구분됩니다.

`audit.block_threshold`는 차단 threshold만 제어합니다. 스캔 자체를 비활성화하지는 **않습니다**.

### 대화형 TUI 모드

대화형 터미널에서 여러 skill을 스캔하면 `audit`는 결과를 한 줄씩 출력하는 대신 전체 화면을 엽니다. 왼쪽에는 skill(발견 사항이 있는 것이 먼저), 오른쪽에는 선택한 skill의 위험 요약과 발견 사항이 표시됩니다. skill을 열면 발견 사항마다 해당 파일의 표시된 줄이 줄 번호와 함께 강조됩니다. 키는 화면 아래쪽에 표시됩니다.

이 화면은 터미널이 대화형이고, 출력이 JSON이 아니며, 결과가 둘 이상일 때만 열립니다. 일반 텍스트를 강제하려면 `--no-tui`를 사용하세요.

### 대규모 스캔 확인

대화형 터미널에서 1,000개 이상의 skill을 스캔할 때, 명령은 진행 전에 확인을 요청합니다. TTY 환경(예: 로컬 자동화 스크립트)에서 이 프롬프트를 건너뛰려면 `--yes`를 사용하십시오. CI/CD 파이프라인(non-TTY)에서는 프롬프트가 자동으로 생략됩니다.

## 정책 및 프로파일

audit 명령은 프로파일, 중복 제거 모드, 분석기 선택을 통한 **정책 기반** 구성을 지원합니다. 이는 CLI 플래그, project config, global config를 통해 설정할 수 있습니다.

### 프로파일

프로파일은 threshold와 중복 제거에 대한 합리적인 기본값을 설정하는 사전 구성입니다:

| Profile | Threshold | Dedupe | 사용 사례 |
|---------|-----------|--------|----------|
| `default` | `CRITICAL` | `global` | 표준 동작 — critical 위협만 차단 |
| `strict` | `HIGH` | `global` | 보안을 중시하는 팀 — high 이상 위협 차단 |
| `permissive` | `CRITICAL` | `legacy` | 권고용 전용 — 최소한의 차단, global dedup 없음 |

```bash
skillshare audit --profile strict       # HIGH 이상 차단, global dedup
skillshare audit --profile permissive   # 권고 모드
```

명시적 플래그는 항상 프로파일 기본값보다 우선합니다:

```bash
skillshare audit --profile strict --threshold medium  # strict 프로파일이지만 MEDIUM 이상에서 차단
```

### 중복 제거

동일한 finding이 여러 분석기(예: static과 dataflow 모두)에 의해 탐지되면, 중복 제거로 불필요한 항목을 제거합니다:

| Mode | 동작 |
|------|------|
| `global` | 모든 findings에 대한 전체 composite-key 중복 제거 (기본값) |
| `legacy` | 분석기별 중복 제거만 수행 (v0.16.9 이전 동작) |

### 분석기 선택 {#analyzer-selection}

기본적으로 모든 분석기가 실행됩니다. 특정 분석기만 실행하려면 `--analyzer`를 사용하십시오:

```bash
skillshare audit --analyzer static                    # static 패턴 매칭만
skillshare audit --analyzer static --analyzer dataflow # 여러 분석기
```

| Analyzer | 범위 | 설명 |
|----------|-------|-------------|
| `static` | 파일별 | 정규식 패턴 매칭 및 파일 단위 공백 패딩 검사 |
| `dataflow` | 파일별 | shell 스크립트 및 markdown 코드 블록에 대한 taint tracking |
| `tier` | skill별 | 기능 등급(capability tier) 조합 위험 분석 |
| `integrity` | skill별 | 콘텐츠 해시 검증 (SKILL.md의 `file_hashes`) |
| `metadata` | skill별 | 공급망 신뢰 검증 (publisher 불일치, authority 주장) |
| `structure` | skill별 | 로컬 Markdown 링크/이미지 및 명시된 번들 경로의 누락과 루트 외부 참조 감지; [번들 훅과 설정](/docs/understand/audit-engine#bundled-hooks-and-settings); skill 안의 `node_modules` 폴더 |
| `cross-skill` | 번들 | Cross-skill 유출 및 권한 상승 분석 |

config에서도 설정할 수 있습니다:

```yaml
audit:
  enabled_analyzers: [static, dataflow]
```

### 우선순위 {#precedence}

설정은 다음 순서로 해석됩니다(비어 있지 않은 첫 번째 값이 적용):

1. CLI 플래그 (`--profile`, `--threshold`, `--dedupe`, `--analyzer`)
2. Project config (`.skillshare/config.yaml`)
3. Global config (`~/.config/skillshare/config.yaml`)
4. 프로파일 기본값

`--profile`은 config 파일의 임계값을 더 엄격하게만 만들며 완화하지는 않습니다. `skillshare init`이 기록하는 `block_threshold: CRITICAL`이 있어도 `--profile strict`는 HIGH 이상을 차단합니다. 이미 MEDIUM 이상을 차단하는 설정은 그대로 유지됩니다. config 파일에 설정한 `profile`은 명시한 `block_threshold`를 바꾸지 않습니다. 항상 HIGH 이상을 차단하려면 `block_threshold: HIGH`로 설정하세요. 대시보드에서 **strict**를 선택하면 현재 임계값이 더 느슨할 때 자동으로 `HIGH`로 설정됩니다. 다른 profile을 선택해도 저장된 임계값은 바뀌지 않습니다. 자체 `block_threshold` 없이 `profile: strict`만 설정한 프로젝트는 글로벌 config의 `block_threshold`를 사용하며, `skillshare init`은 그곳에 `CRITICAL`을 기록합니다. HIGH 이상을 차단하려면 프로젝트에 `block_threshold: HIGH`를 설정하세요.

## 자동 스캔

### 설치 시점

Skill은 설치 중 자동으로 스캔됩니다. 차단 임계값(`audit.block_threshold`, 없으면 `audit.profile`의 레벨, 기본값 `CRITICAL`) 이상의 findings는 설치를 차단합니다:

```bash
skillshare install /path/to/evil-skill
# ✗ blocked by security audit (use --force to override)

skillshare install /path/to/evil-skill --force
# 경고와 함께 설치됨 (주의해서 사용)

skillshare install /path/to/skill --audit-threshold high
# 명령별 차단 threshold 재정의

skillshare install /path/to/skill -T h
# --audit-threshold high 와 동일

skillshare install /path/to/skill --skip-audit
# 스캔 우회 (주의해서 사용)
```

`--force`는 findings로 인한 차단 결정을 무시합니다. 스캔을 실행할 수 없으면 계속 차단됩니다. `--skip-audit`는 해당 install 명령에 대한 스캔을 비활성화합니다.

설치 시점 audit를 전역적으로 비활성화하는 config 플래그는 없습니다. 의도적으로 스캔을 우회하려는 명령에서만 `--skip-audit`를 사용하십시오.

차이 요약:

| Install 플래그 | Audit 실행 여부 | Findings 확인 가능 여부 |
|--------------|-------------|---------------------|
| `--force` | 예 | 예 (설치는 계속 진행됨) |
| `--skip-audit` | 아니오 | 아니오 (스캔이 우회됨) |

둘 다 지정되면 audit이 실행되지 않으므로 사실상 `--skip-audit`가 우선합니다.

### 업데이트 시점

`skillshare update`는 tracked repo를 격리된 후보에 pull하고 게시 전에 audit합니다. 활성 threshold(기본적으로 `audit.block_threshold`, 없으면 `audit.profile`의 레벨, 또는 `--audit-threshold` / `--threshold` / `-T` 재정의) 이상의 findings는 명시적으로 수락하지 않으면 게시를 차단합니다. 거부하면 실제 checkout은 변경되지 않습니다. 자세한 내용은 [`update --skip-audit`](/docs/reference/commands/update#security-audit-gate)를 참조하십시오.

`--force`로 또는 대시보드의 Audit 페이지에서 수락한 findings는 해당 skill에 대해 기억됩니다. 승인 키는 줄 번호를 무시하고 rule, 파일, 일치한 텍스트와 탐지기별 증거를 포함합니다. `whitespace-padding`은 패딩된 내용이 바뀌면 새 키를 만들고, 밀도 finding은 파일의 조건에 맞는 전체 내용을 증거로 사용합니다. 자세한 내용은 [Accepted Findings](/docs/reference/commands/update#accepted-findings)를 참조하세요.

install을 통해 tracked repo를 업데이트할 때(`skillshare install <repo> --track --update`), 게이트는 동일한 threshold 정책(`--audit-threshold` / `--threshold` / `-T`, 없으면 `audit.block_threshold`, 그것도 없으면 `audit.profile`의 레벨)을 사용합니다.

## CI/CD 통합

`audit` 명령은 파이프라인 자동화를 위해 설계되었습니다. non-TTY 환경(CI 러너, 파이프된 출력)에서는 대화형 TUI와 확인 프롬프트가 자동으로 비활성화됩니다 — `--yes`나 `--no-tui`가 필요하지 않습니다.

전체 CI/CD 워크플로우(GitHub Actions, GitLab CI, SARIF 업로드, 출력 형식)에 대해서는 [CI/CD Skill Validation 레시피](/docs/how-to/recipes/ci-cd-skill-validation)를 참조하십시오.

### Pre-commit Hook

[pre-commit](https://pre-commit.com/) 프레임워크를 사용하여 모든 커밋마다 `skillshare audit`를 자동으로 실행합니다. 이 hook은 `.skillshare/` 또는 `skills/` 디렉터리와 일치하는 파일을 스캔하고, findings가 구성된 threshold를 초과하면 커밋을 차단합니다.

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/runkids/skillshare
    rev: v0.16.11  # 최신 릴리스 태그 사용
    hooks:
      - id: skillshare-audit
```

전체 설정 방법은 [Pre-commit Hook 레시피](/docs/how-to/recipes/pre-commit-hook)를 참조하십시오.

## 모범 사례

### 개인 개발자용

- **신뢰하기 전에 audit** — 신뢰할 수 없는 출처에서 skill을 설치한 후에는 항상 `skillshare audit`를 실행
- **통과 여부뿐 아니라 findings를 검토** — "통과"한 skill도 조사할 가치가 있는 LOW/MEDIUM findings가 있을 수 있음
- **skill 파일을 직접 읽기** — 자동 스캔은 알려진 패턴을 탐지하지만, 새로운 공격은 사람의 검토가 필요함

### 팀 및 조직용

- **`audit.block_threshold: HIGH` 설정** — 기본값 `CRITICAL`보다 엄격하며, obfuscation 및 destructive 명령을 잡아냄
- **조직 전체 커스텀 규칙 생성** — 내부 secret 형식(예: `corp-api-key-*`)에 대한 패턴 추가
- **project 모드 규칙을 재정의에 사용** — 전역이 아닌 project 단위로 예상되는 패턴을 하향 조정

### 권장 Audit 워크플로우

1. **설치**: skill이 자동으로 스캔됨 — threshold 초과 시 차단
2. **주기적 스캔**: 설치 이후 업데이트된 규칙을 잡아내기 위해 `skillshare audit`를 정기적으로 실행
3. **Pre-commit hook**: [pre-commit 프레임워크](/docs/how-to/recipes/pre-commit-hook)로 커밋 전에 문제를 포착
4. **CI 게이트**: 공유 skill 저장소를 위해 CI 파이프라인에 audit 추가
5. **커스텀 규칙**: 조직의 위협 모델에 맞게 탐지를 조정
6. **보고서 검토**: 컴플라이언스에는 `--format json`, GitHub Code Scanning에는 `--format sarif`, GitHub Issues/PR에는 `--format markdown` 사용

### Threshold 구성

config 파일에서 차단 threshold를 설정합니다:

```yaml
# ~/.config/skillshare/config.yaml
audit:
  block_threshold: HIGH  # HIGH 이상에서 차단 (기본값 CRITICAL보다 엄격)
```

또는 명령별로:

```bash
skillshare audit --threshold medium  # MEDIUM 이상에서 차단
```

### 전체 Audit 구성

모든 audit 설정은 `config.yaml`에 저장할 수 있습니다:

```yaml
# ~/.config/skillshare/config.yaml (또는 project의 경우 .skillshare/config.yaml)
audit:
  block_threshold: HIGH                         # 차단 심각도 게이트
  profile: strict                               # 프로파일 프리셋 (default/strict/permissive)
  dedupe_mode: global                           # Dedup 모드 (global/legacy)
  enabled_analyzers: [static, dataflow, tier]   # 특정 분석기로 제한
```

CLI 플래그가 config 값보다 우선합니다. 전체 해석 순서는 [우선순위](#precedence)를 참조하십시오.

`skillshare status` 명령은 모든 우선순위 계층을 적용한 후의 유효한 프로파일, threshold, dedupe 모드, 분석기 목록을 포함하여 해석된 audit 정책을 표시합니다.

## Web UI

audit 기능은 `/audit` 경로의 web dashboard에서도 사용할 수 있습니다:

```bash
skillshare ui
# Audit 페이지로 이동 → "Run Audit" 클릭
```

![Security Audit page in web dashboard](/img/web-audit-demo.png)

Dashboard 페이지에는 빠른 스캔 요약이 포함된 Security Audit 섹션이 있습니다.

Audit 페이지는 항상 [수락된 findings](#accepted-findings)를 적용합니다. 이전에 승인했다는 안내와 함께 흐리게 표시하고, 심각도 대신 **승인됨**으로 집계하며, 차단으로 집계하지 않습니다. **승인된 항목 표시**를 해제하면 숨겨집니다. skill의 Audit 탭에서는 별도의 펼치기 버튼 뒤에 접혀 있고, 대시보드의 확인 필요 카드는 고위험 개수에서 제외합니다.

Audit 페이지의 **승인**은 해당 skill 또는 agent의 finding 하나만 승인합니다. rule은 모든 곳에서 계속 실행되며, 일치한 텍스트가 바뀌면 다시 집계합니다. **승인 취소**는 `--force`로 기록한 승인을 포함해 승인을 되돌립니다. 한 파일 안에서 같은 텍스트가 여러 번 일치하면 함께 승인되고 함께 취소됩니다(`whitespace-padding`은 일치마다 따로 처리합니다). `tier-stealth`나 `disguised-executable`처럼 텍스트를 인용하지 않는 finding은 나중에 파일이 바뀌어도 승인된 상태로 유지되며, 대화상자에도 그렇게 표시됩니다. `content-*`와 `low-analyzability` finding은 이후의 모든 변경을 숨기게 되므로 여기서 승인할 수 없습니다. `tier-stealth`처럼 skill 전체에 대한 finding은 그 skill에 대해서만 승인됩니다. tracked repo, skill을 모아 둔 폴더, 하위 skill이 있는 skill도 전체로 스캔되며, 거기서 나온 같은 finding은 계속 집계됩니다. 이런 저장소를 업데이트하려면 `--force`(또는 Updates 탭의 **Force Retry**)가 한 번 필요합니다. rule을 전체에서 끄려면 **규칙 무시**를 사용하세요.

### 커스텀 규칙 에디터

web dashboard에는 브라우저에서 직접 커스텀 규칙을 생성하고 편집할 수 있는 전용 **Audit Rules** 페이지가 `/audit/rules`에 있습니다:

- **생성**: `audit-rules.yaml`이 없으면 "Create Rules File"을 클릭하여 새로 생성
- **편집**: 구문 강조와 검증 기능이 있는 YAML 에디터
- **저장**: 저장하기 전에 YAML 형식과 정규식 패턴을 검증
- **내장 규칙**: 규칙 목록 위의 스위치는 확인하는 경고 후에 모든 [내장 규칙](/docs/reference/commands/audit-rules#builtin-rules)을 끄고, 경고 없이 다시 켬. **Settings → General**에도 같은 스위치가 있음

Audit 페이지의 "Custom Rules" 버튼에서 접근할 수 있습니다.

## Exit Codes

| Code | 의미 |
|------|---------|
| `0` | 스캔 오류가 없고 활성 threshold 이상의 findings도 없음 |
| `1` | 활성 threshold 이상의 findings가 하나 이상 있고 스캔 오류는 없음 |
| `2` | 스캔 실패를 포함한 audit 실행, 사용 또는 설정 오류 |

스캔에 실패하면 모든 보고서에 스캔하지 못한 대상과 이유가 표시됩니다. Markdown은 **Not Scanned**, JSON은 `summary.scanFailures`, SARIF는 `executionSuccessful: false`인 invocation에 표시됩니다. 다른 findings로 위험도가 정해지지 않으면 위험도는 `clean`이 아니라 `unknown`입니다.

`--respect-accepted`를 사용하면 이미 수락한 findings는 `1`에 포함되지 않습니다.대규모 스캔 확인을 거절하면 스캔 없이 `0`으로 종료합니다. `list`에서 시작한 audit도 같은 종료 코드를 사용합니다.

스캔 오류는 findings보다 우선합니다. 가능한 경우 부분 구조화 보고서도 출력됩니다.

## 스캔 대상 파일

audit는 skill 디렉터리의 모든 텍스트 파일을 확장자와 관계없이 6단계 깊이까지 읽습니다. 처음 512바이트에 NUL 바이트가 없는 파일은 텍스트로 봅니다. `SKILL.md`, `references/*.md`, `scripts/*.sh`, `.env`, `page.html`, `data.dat`는 모두 검사하며, 이미지, 글꼴, 기타 바이너리는 검사하지 않습니다.

`.notes/`나 `.github/` 같은 skill 내부의 숨김 디렉터리도 skill과 함께 도구에 전달되므로 읽습니다. 다음 세 곳은 텍스트 스캔에서 제외합니다:

- `.git`과 `.skillshare`.
- 저장소 전체 스캔(`install --track`과 tracked repo 업데이트 시의 감사)에서 어느 skill에도 속하지 않는 숨김 디렉터리. 저장소 자체의 `.github/`나 `.claude/skills/`의 타깃 복사본은 skill의 일부가 아닙니다(루트에 `SKILL.md`가 있어 저장소 자체가 skill인 경우는 제외). `.agents/skills/`나 `.curated/` 안의 skill은 skill에 해당합니다.
- 파일이 200개 또는 2 MB를 넘는 숨김 디렉터리(보통 `.venv` 같은 로컬 환경). `skillshare audit`와 대시보드는 내용을 읽는 대신 `hidden-folder-not-scanned`(MEDIUM)로 보고합니다. skill과 함께 온 디렉터리는 설치와 업데이트 때 전부 읽으므로, 디렉터리를 부풀려도 아무것도 숨길 수 없습니다. 1 MB를 넘는 파일은 읽지 않으며 여기에도 세지 않습니다.

텍스트 필터링 전에 audit은 일반 파일마다 처음 512바이트를 읽어 실행 형식, CPython 바이트코드, ZIP/JAR, 위장 shebang 스크립트를 분류합니다. 숨김 디렉터리와 `__pycache__`도 포함하며, 텍스트 스캔이 가지 않는 곳도 마찬가지입니다. 특수 파일이 아닌 대상을 가리키는 링크는 크기와 관계없이 텍스트 스캔합니다. 특수 파일 대상은 건너뛰며 직접 감사하면 오류가 발생합니다. `.git`, `.skillshare`, 내부·OS 메타데이터, 링크 및 특수 파일은 헤더를 읽지 않습니다. 바이너리와 크기 초과 파일은 전체 텍스트 분석을 하지 않습니다. 요약의 `binaryFiles`, `skippedFiles`, `oversizedFiles`는 중복 집계될 수 있습니다. 실행 동작과 아카이브 내부는 분석하지 않습니다. 형식·심각도·제한은 [실행 파일 및 아카이브 헤더](../../understand/audit-engine.md#executable-headers)를 참고하세요. PE 헤더가 범위 밖에 있으면 해당 위치에서 필요한 바이트만 추가로 읽습니다. structure 분석기는 [번들 훅과 설정](../../understand/audit-engine.md#bundled-hooks-and-settings)을 위해 skill의 `.claude/settings.json`과 `.claude/settings.local.json`도 읽습니다.

## 옵션

| Flag | 설명 |
|------|------------|
| `-G`, `--group` `<name>` | 그룹에 속한 모든 skill 스캔 (반복 가능) |
| `-p`, `--project` | project 수준 skill 스캔 |
| `-g`, `--global` | global skill 스캔 |
| `--threshold` `<t>`, `-T` `<t>` | 차단 threshold: `critical`\|`high`\|`medium`\|`low`\|`info` (약어: `c`\|`h`\|`m`\|`l`\|`i`, 그리고 `crit`, `med`) |
| `--min-severity <level>` | 지정 심각도 이상 표시. 점수, 차단 및 기계 판독 출력은 유지 |
| `--profile` `<p>` | Audit 프로파일 프리셋: `default`, `strict`, `permissive` |
| `--dedupe` `<mode>` | Dedup 모드: `legacy`, `global` (기본값) |
| `--analyzer` `<id>` | 지정한 분석기만 실행 (반복 가능). ID: `static`, `dataflow`, `tier`, `integrity`, `metadata`, `structure`, `cross-skill` |
| `--format` `<f>` | 출력 형식: `text` (기본값), `json`, `sarif`, `markdown`. SARIF artifact URI는 스캔 대상 git 저장소의 최상위부터 시작하는 퍼센트 인코딩된 경로(`skills/one/SKILL.md`, `skills/my%20docs/run%20%231.md`)이며, 저장소 밖의 skill은 skill 폴더 안의 경로입니다. [따라간 source 링크](../targets/configuration.md#follow_source_links)를 읽을 수 없을 때 JSON에는 `warnings`와 `incomplete: true`가 추가되어, 부분 스캔이 전체 스캔으로 오인되지 않습니다. Markdown은 해당 링크를 **Source links not followed** 아래에 나열하고, TUI 요약 줄에는 그 개수가 표시됩니다 |
| `--json` | JSON 출력 (**사용 중단 예정**: `--format json` 사용) |
| `--yes`, `-y` | 대규모 스캔 확인 프롬프트 건너뛰기 (자동 확인) |
| `--quiet`, `-q` | findings가 있는 skill과 요약만 표시 (정상 ✓ 줄 숨김) |
| `--no-tui` | 대화형 TUI 비활성화, 일반 텍스트 출력 |
| `--respect-accepted` | `--force`로 또는 대시보드에서 이미 수락한 findings로는 실패하지 않으며, 수락됨으로 표시됩니다. [수락된 Findings](#accepted-findings) 참고 |
| `--init-rules` | 시작용 `audit-rules.yaml` 생성 (`-p`/`-g` 반영) |
| `-h`, `--help` | 도움말 표시 |

### 하위 명령

| 하위 명령 | 설명 |
|-----------|-------------|
| `rules` | audit 규칙 탐색, 활성화, 비활성화 (참조: [`audit rules`](/docs/reference/commands/audit-rules)) |

## Agent 지원

`skillshare audit agents`는 보안 스캔 범위를 agent로만 한정하여, agent 소스 디렉터리 내 `.md` 파일을 스캔합니다:

```bash
skillshare audit agents                    # 모든 agent 스캔
skillshare audit agents --threshold high   # agent에 대해 HIGH 이상에서 차단
skillshare audit agents --format sarif     # agent용 SARIF 출력
skillshare audit agents -p                 # project agent 스캔
```

Agent는 skill과 동일한 audit 규칙, 심각도 수준, threshold 게이팅의 적용을 받습니다. `agents` 인수가 없으면 `audit`는 skill만 스캔합니다(기본 동작). 배경 지식은 [Agents](/docs/understand/agents)를 참조하십시오.

## 참고

- [Audit Engine](/docs/understand/audit-engine) — 엔진의 동작 방식 (위협 모델, 위험 점수, 명령 등급)
- [`audit rules`](/docs/reference/commands/audit-rules) — 규칙 관리 및 커스터마이징
- [install](/docs/reference/commands/install) — skill 설치 (자동 스캔 포함)
- [check](/docs/reference/commands/check) — skill 무결성 및 sync 상태 확인
- [doctor](/docs/reference/commands/doctor) — 설정 문제 진단
- [list](/docs/reference/commands/list) — 설치된 skill 목록 표시
- [Securing Your Skills](/docs/how-to/advanced/security) — 팀과 조직을 위한 보안 가이드
- [CI/CD Skill Validation](/docs/how-to/recipes/ci-cd-skill-validation) — 파이프라인 자동화 레시피
- [Pre-commit Hook](/docs/how-to/recipes/pre-commit-hook) — 모든 커밋마다 자동 audit
- [Agents](/docs/understand/agents) — Agent 개념
