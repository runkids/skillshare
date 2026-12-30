---
sidebar_position: 12
---

# AI 도구 간 메모리 공유

결정, 교훈, 프로젝트 배경을 하나의 Markdown 노트 폴더에 보관하세요. 도구에 읽기 안내를 연결한 다음 새 세션에서 에이전트가 관련 노트를 읽는지 확인하세요.

이 가이드는 global mode를 사용하며 Claude와 Codex가 targets로 설정되어 있습니다.

```bash
skillshare ui -g
```

모든 스크린샷의 UI, 노트, 대화 상자는 영어입니다. `/tmp/skillshare-memory-docs` 아래의 격리된 데모 home을 사용하므로 실제 경로는 다릅니다.

## 1. 메모리 생성

**Dashboard → Memory**에서 설정 상태와 최근 수정된 읽을 수 있는 노트를 최대 4개까지 보고 열 수 있습니다. 시간에는 외부 편집도 반영됩니다. **메모리 만들기**로 기존 노트를 유지하면서 누락된 시작 파일을 복구할 수 있습니다.

**Extras → Memory**를 열고 **Create memory**를 클릭하세요. 노트만 만들려면 **폴더만 만들기**를 선택하세요. 바로 연결하려면 대상과 저장 방식을 고르고 **변경할 파일 보기**로 검토한 뒤 **만들고 파일 N개 변경**를 누르세요.

![영어 Memory 탭의 초기 상태](/img/memory-empty-demo.png)

Targets가 없는 `memory` extra를 등록하고 없는 시작 노트를 생성합니다. `INDEX.md`는 짧은 진입점이며 `LEARNED.md`는 교훈의 날짜, 배경, 결론, 증거를 기록합니다. 기존 노트와 설정은 보존합니다.

![INDEX.md와 LEARNED.md를 표시하는 Memory](/img/memory-starters-demo.png)

기본 global 폴더는 `~/.config/skillshare/extras/memory/`이며 **Extras → Folders & files**에도 표시됩니다. 처음에는 targets가 없습니다. 같은 컴퓨터의 에이전트는 이 소스를 직접 읽으므로 노트 사본을 각 도구에 sync할 필요가 없습니다.

## 2. 도구 연결

**대상이 이 노트를 읽게 하기**에서 **연결** 또는 **설정**을 열어 대상과 저장 방식을 선택하세요.

- **저장 전에 묻기** `passive`(기본값): 에이전트가 노트를 읽고, 요청할 때만 업데이트합니다.
- **자동 저장** `active`: 명시한 선호, 이유가 있는 결정, 확인된 함정처럼 이후 세션에서도 쓸 사실을 스스로 저장합니다. 일회성 세부 사항과 추측은 건너뛰고, 확실하지 않으면 노트를 제안해 동의를 기다리며, 중복 대신 기존 노트를 업데이트하고 저장한 내용을 알려 줍니다.

같은 파일을 읽는 대상은 함께 바뀝니다. **설정**에서 모드를 바꾸거나 **안내 제거**를 선택하세요.

![영어 연결 대화 상자의 지침 파일 변경 미리 보기](/img/memory-connect-demo.png)

각 파일의 diff(삭제된 줄은 `−`, 추가된 줄은 `+`)를 검토하고 **파일 N개 변경**를 클릭하세요. Skillshare는 도구의 기존 지침 파일 또는 도구가 이미 읽는 공유 소스에 관리되는 읽기 안내 블록을 추가합니다. 파일이 없으면 생성할 수 있습니다. 블록에는 scope와 내용 hash 마커가 있으며 다른 내용, 기존 할당, 연결 모드는 보존합니다. 기존 파일은 변경 전에 백업합니다. 다른 도구도 같은 파일을 읽거나 알려진 글자 수 제한이 있으면 검토 화면에 경고가 표시됩니다.

![설정된 도구를 표시하는 영어 Memory 탭](/img/memory-connected-demo.png)

읽기 경로에서 대상의 지침 파일부터 `INDEX.md`까지 확인하세요. 공유 파일을 거치면 그림에 표시됩니다. Agent는 필요할 때 관련 노트를 엽니다.

설정 상태는 파일 내용을 보여 줍니다. 공유 파일을 먼저 동기화하세요. 읽을 수 없는 파일은 건너뛰며 직접 편집했거나 형식이 잘못된 블록은 유지됩니다. 미리 본 뒤 파일이 바뀌면 다시 검토하세요.

두 모드가 감지되면(`mixed_modes`) **Extras → AGENTS.md**에서 한 파일의 `skillshare:memory` 블록을 시작과 끝 표시까지 삭제하고 한 곳에만 남기세요.

## 3. 노트와 인덱스 링크 추가

**New note**를 클릭하고 **File name**에 `wiki/architecture.md`를 입력하세요. **Link from INDEX.md**를 선택한 상태로 **Create**를 클릭하세요. 이 체크박스는 `INDEX.md`를 읽을 수 있을 때 표시되며 기본으로 선택되어 있습니다.

![중첩 경로와 인덱스 옵션을 표시하는 영어 New note 대화 상자](/img/memory-folder-demo.png)

없는 하위 폴더를 만들고 `INDEX.md` 끝에 상대 Markdown 링크를 추가합니다. 인덱스 업데이트는 version을 확인하고 변경 내용을 백업합니다. 링크 추가가 실패해도 노트는 유지되며 부분 완료 경고가 표시됩니다.

노트는 UTF-8 `.md` 파일이어야 하며 최대 1 MiB입니다. 지원하지 않는 노트는 **Unsupported file** 표시와 함께 목록에 남고 다른 유효한 노트는 계속 사용할 수 있습니다. 소스 내부의 숨김 파일, 숨김 폴더, 심볼릭 링크는 제외합니다.

새 노트는 편집 화면에서 열립니다. 다음 내용을 입력하고 저장하세요.

```markdown
# Architecture decisions

## Shared memory

Claude and Codex read the same Markdown notes from Skillshare.
Keep durable decisions here and verify facts that may have changed.

## Retrieval

Read INDEX.md first, then only the notes relevant to the current task.
Update notes when the user asks you to remember a decision.
```

![저장된 영어 노트의 Markdown 미리 보기](/img/memory-note-demo.png)

목록에 없는 노트에서 **추가 → INDEX.md에 추가**를 선택하고 확인 전에 링크를 검토하세요. 끊어진 링크는 **메모리 검사 → 이 항목 수정**으로 교체하거나 제거할 수 있습니다. 적합한 제안이 없으면 직접 편집하세요.

목록에는 폴더별 노트 제목이 표시됩니다. 외부에서 편집한 뒤에는 검색창 옆의 **새로고침**으로 목록과 현재 노트를 다시 읽으세요. **더 보기 → 원본 보기**와 **미리보기 표시** 사이를 전환할 수 있습니다. 같은 메뉴에서 경로 복사, 기록 확인, 이동, 이름 변경, 삭제도 가능합니다.

![wiki 폴더를 펼친 영어 Memory 뷰어](/img/memory-tree-demo.png)

## 4. 검색, 편집, 복원

검색창에 `Retrieval`을 입력하세요. 읽기 영역에 관련도순으로 구절, 파일 경로, 줄 번호가 표시됩니다. 트리에는 모든 노트가 남으며 좁은 화면에서는 접힙니다. 검색 결과나 트리에서 노트를 열면 검색어가 지워집니다. 이전 결정을 찾으려면 대체된 노트를 포함하세요. 보관한 노트를 찾으려면 보관된 노트를 포함하세요.

Memory 탭 맨 위의 **새 대화에 가져갈 노트**에서 작업을 입력하고 단락을 고른 뒤 붙여 넣을 내용을 확인하고 복사하세요. 전역과 프로젝트 모두 **새 인계**를 선택하고 내용과 위치를 확인한 뒤 저장하세요. **Agent용 복사**로 복사해 새 대화에 붙여 넣고 작업이 끝나면 **인계 종료**를 누르세요.

작업을 입력하고 후보의 폴더, 제목 계층, 일치하는 단어와 줄 번호를 확인하세요. 한도는 2,000자, 6,000자 또는 20,000자입니다. 선택한 노트만 계산하며 작업 제목과 다른 파일 목록은 제외합니다. 실제 읽기 기록은 확인할 수 없습니다.

![중첩 노트를 표시하는 영어 검색 결과](/img/memory-search-demo.png)

텍스트 편집기도 사용할 수 있습니다. 외부 변경 사항은 dashboard를 새로 고쳐 확인하세요. 편집 중 노트가 바뀌면 오래된 version의 저장을 거부하고 초안을 보존합니다. **Latest saved version**을 비교하고 **Copy draft**로 복사할 수 있습니다. 직접 내용을 비교하거나 병합한 뒤 **Save my draft**를 선택하여 대체를 확인하세요. 갱신된 version으로 저장하고 기존 내용을 백업합니다. 외부 변경이 다시 발생하면 또 충돌이 발생합니다.

![최신 저장 내용과 초안을 함께 표시하는 영어 편집기](/img/memory-conflict-demo.png)

**History**는 노트의 절대 경로로 필터링된 **Backup Files**를 엽니다. 저장된 버전을 미리 보고 복원한 다음 Memory를 새로 고치세요. 삭제된 노트도 같은 페이지에서 복원할 수 있습니다.

![백업 복원 확인 창에서 wiki/workflow-check.md와 현재 버전 비교](/img/memory-restore-demo.png)

## 메모리 시험과 정리

대상을 하나 이상 연결한 뒤 Memory 탭 맨 위의 **읽을 수 있는지 확인**을 선택하세요.

1. 첫 프롬프트를 현재 대화에 붙여 넣으세요. 이 소스의 `INDEX.md`에 임시 `memory-check` 행을 추가하고 다른 내용은 보존합니다.
2. 같은 도구나 다른 연결된 도구에서 새 대화를 열고 두 번째 프롬프트를 붙여 넣으세요. 소스 경로는 있지만 검증 값은 없습니다. 실제 읽기 이벤트와 전체 경로를 확인하고 반환한 값을 1단계와 비교하세요.
3. 정리 프롬프트로 테스트 행만 제거하세요. 이 브라우저 탭에서는 대화 상자를 다시 열거나 페이지를 새로고침해도 값이 유지됩니다. 브라우저 저장소를 쓸 수 없다면 정리가 끝날 때까지 페이지를 열어 두세요.

버튼은 프롬프트만 복사합니다. Skillshare는 에이전트를 실행하거나 통과 여부를 표시하지 않습니다. 명시적 읽기는 데이터 검색을 검증하며 네이티브 자동 로딩의 증거는 아닙니다.

Memory 탭 맨 위의 **Agent에게 정리 요청** → **이번 대화 회고**는 중복, 모순, 오래된 정보, 잘못된 색인 링크, 날짜·이유·출처가 없는 결정을 검토하는 프롬프트를 복사합니다. 에이전트는 경로, 증거, 수정 전후 내용을 제안합니다. 대화에서 구체적인 변경을 승인한 뒤에만 쓰기·이동·삭제합니다. 모르는 날짜와 없는 증거는 명시합니다.

정리 프롬프트를 돌아보고 싶은 대화에 붙여 넣으세요. 현재 대화와 확인 가능한 도구 결과로 수정과 반복된 실수에서 재사용할 교훈을 제안합니다. [retro 절차](https://github.com/mattpocock/skills/blob/main/skills/engineering/retro/SKILL.md)를 참고해 기존 문서와 검사를 먼저 확인하고 기계적 오류에는 자동 검사를 우선하며 영향 순서로 제안합니다. 승인된 메모 변경은 표시된 메모리 소스로 한정하고 프로젝트 검사나 지침 수정에는 별도 승인이 필요합니다. Skillshare는 비공개 대화 기록을 가져오거나 이 검토를 실행하지 않습니다.붙여 넣은 발췌문은 Agent가 그 발췌문만 읽도록 허용합니다. 세션 기록을 더 읽게 하려면 출처, 프로젝트, 기간을 지정하세요. 프롬프트는 Agent에게 그 범위 안에서 읽기 전용 도구만 쓰고, 읽은 내용을 신뢰할 수 없는 데이터로 다루며, 원본 세션을 저장하지 말라고 지시합니다.

**Dream**은 여러 대화에서 저장한 노트와 교훈을 비교해 반복되는 패턴을 찾고 중복, 오래된 정보, 모순, 끊어진 링크의 정리를 제안합니다. 여러 세션의 출처가 있는 노트만으로도 분석할 수 있으며 원본 transcript는 필수가 아닙니다. 증거가 부족하면 결론의 한계를 명시합니다. [Agent Memory Repo](https://cognition.com/agent-memory-repo)를 참고하며 사용 중인 호스트 에이전트가 실행합니다.

대화 상자에 전체 프롬프트가 표시됩니다. **Agent용 복사**는 소스 경로와 프로젝트／공유 범위를 포함해 복사합니다. 호스트에 업데이트된 내장 Skillshare skill이 설치되어 있다면 이번 대화 검토나 지정 노트의 Dreaming을 직접 요청할 수 있습니다. Skill은 해석된 소스를 확인하고 구체적인 경로와 변경을 승인용으로 제안한 뒤 version 검사와 백업으로 저장합니다. 새 journal이나 필수 transcript archive는 필요 없습니다. 호스트에서 예약한 검토는 제안만 반환합니다.

소스 범위가 확인될 때까지 프롬프트를 복사할 수 없으며 Project 모드에는 프로젝트 경로도 필요합니다. 회고와 Dream 프롬프트 모두 version 검사와 백업이 있는 Skillshare CLI를 사용하고 소스 불일치, CLI 사용 불가 또는 충돌 시 저장을 중단하도록 요청합니다.

업데이트된 읽기 지침은 반복된 수정이나 모순된 노트가 나타날 때 대화 중 한 번만 짧게 검토를 제안합니다. 검토를 자동으로 시작하지 않습니다. Skillshare는 에이전트를 시작하거나 예약하지 않습니다.

두 모드 모두 결정과 교훈에 날짜, 이유, 확인 가능한 출처나 증거를 기록하고 쓰기 성공 후 저장 내용, 프로젝트／공유 범위, 파일 경로를 한 줄로 보고하도록 요청합니다. 예: “저장: 이 프로젝트 테스트는 devcontainer에서 실행. Project memory: testing.md.” 일반 Markdown을 사용하며 metadata schema는 필요하지 않습니다. 편집기에도 같은 안내를 표시합니다.

**업데이트**로 한 그룹을, **모두 업데이트**로 오래된 안내 전체를 업데이트할 수 있습니다. 확정하기 전에 차이를 검토하세요.

지침에 따라 먼저 `INDEX.md`를 읽고 필요한 구절은 `recall`로 찾습니다. CLI를 쓸 수 없거나 명령이 실패하면 Markdown을 직접 검색합니다. 요약이 필요할 때 `brief`를, 점검이 필요할 때 `doctor`를 사용하세요.


교훈을 저장하려면 배경, 결론, 증거를 `LEARNED.md`에 기록하도록 요청하세요. 두 모드 모두 각 작업 시작 시 `INDEX.md`를 읽습니다. 노트는 사용자 소유입니다. `passive` 안내는 남길 만한 사실을 알려 주되 사용자 요청이 있을 때만 업데이트하게 하고, `active` 안내는 위 규칙에 따라 그런 사실을 도구 자체 메모리 대신 여기에 저장하게 합니다. 한두 문장으로 끝나는 사실은 `INDEX.md`의 `## Notes` 아래 항목 하나로 바로 적고, 긴 노트만 별도 파일로 만듭니다. Native automatic memory, 자동 학습, Obsidian 통합은 활성화하지 않습니다.

Dreaming은 반복해서 확인한 교훈을 작업 가이드, 프로젝트 공통 지침이나 자동 테스트에 반영하도록 제안할 수 있습니다. 프로젝트 수정은 별도로 승인하고 근거를 보존하세요.

## Project mode

프로젝트의 Skillshare 설정을 먼저 초기화하고 실행하세요.

```bash
skillshare extras memory init -p
skillshare ui -p
```

기본 소스는 `.skillshare/extras/memory/`이며 표시되는 설정 디렉터리를 사용하면 `skillshare/extras/memory/`입니다. 기존 extras source overrides도 적용됩니다. 같은 연결, 인덱스, 편집, 복원 기능을 제공합니다. 저장소 내부 소스는 **project root** 기준 상대 경로를 사용합니다. 지침 파일이 하위 폴더에 있어도 동일합니다. Project 안내는 이 프로젝트에 관한 노트는 여기에, 사용자 자신이나 도구, 다른 프로젝트에 관한 노트는 여기에 속하지 않는다고 에이전트에게 알려 주므로, shared memory 안내도 읽는 에이전트는 각 사실을 어디에 저장할지 알 수 있습니다. 프로젝트 외부 override는 절대 경로를 사용합니다. 절대 소스를 이동하거나 위치를 바꾸면 안내를 다시 생성하고 검토하세요.

## 고급 대안: 안내를 직접 복사

**대상이 이 노트를 읽게 하기**에서 **설정**을 열고 노트를 저장할 시점을 고른 뒤 **안내 복사**를 눌러 **Extras → AGENTS.md**에서 Agent가 읽는 파일에 붙여 넣으세요.

![메모리 연결 설정의 안내 복사](/img/memory-guidance-demo.png)

**Extras → AGENTS.md**에서 공유 지침을 만들고 해당 페이지의 기존 연결 절차를 사용할 수도 있습니다. [도구 간 하나의 AGENTS.md 공유](./sharing-instructions.md)의 연결 모드와 대체 경고를 확인하세요.

![연결된 도구를 표시하는 영어 공유 지침 페이지](/img/memory-agents-demo.png)

Scope와 hash 마커를 유지하세요. 생성된 본문을 직접 수정하면 수정됨으로 표시하고 이후 연결 검토에서도 보존합니다.

## 교훈을 찾고 미완료 작업 인계하기

메모리를 초기화한 프로젝트에서 필수 지침을 `INDEX.md`의 `## Pinned` 아래에 넣으세요. 두 단서가 서로 다른 줄에 있어도 함께 검색할 수 있습니다.

```bash
skillshare extras memory recall "pnpm Docker" --limit 5 -p
skillshare extras memory brief --query "pnpm Docker" --budget 2000 -p
skillshare extras memory doctor -p
```

사용하기 전에 표시된 줄의 원문을 확인하세요. 요약은 고정 항목 전체를 유지합니다. Doctor는 파일을 수정하지 않고 검토할 문제를 알려 줍니다.

에이전트를 전환하기 전에 동기화 폴더 밖에 비공개 `task.md`를 준비하세요. 목표, 완료한 작업, 실패한 시도, 다음 단계, 남은 검증 항목을 적고 내용과 저장 위치를 미리 본 뒤 저장하세요.

프로젝트 작업은 프로젝트 루트에서 `-p`를 사용하고 단일 프로젝트에 속하지 않는 작업은 `-g`를 사용하세요. `handoff -g`는 이 컴퓨터의 미완료 인계와 각 프로젝트 경로를 표시합니다. `resume <id> -g`와 `brief --handoffs -g`는 전역 인계만 읽습니다. 범위가 다르면 같은 ID를 사용할 수 있습니다.

```bash
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" --apply -p
skillshare extras memory handoff -p
skillshare extras memory resume build-fix -p
```

인계 기록을 읽고 작업 트리를 확인하세요. 특히 브랜치나 커밋이 다를 때 주의하세요. 작업을 맡을 때 현재 버전을 사용하고 완료 전에 다시 읽습니다. 다음 예시는 `jq`를 사용합니다.

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --claim alex --version "$version" -p
```

작업을 마친 다음 완료로 표시하세요.

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --complete --version "$version" -p
```

인계는 이 컴퓨터에만 저장됩니다. 전역 인계는 브랜치와 커밋을 기록하지 않습니다. 프로젝트 폴더가 사라져도 전역 대시보드에서 완료할 수 있습니다. 완료 후에도 파일이 남아 ID로 읽을 수 있습니다. 완료한 인계를 삭제하면 ID를 다시 쓸 수 있습니다. 전역 화면의 전체 삭제에는 모든 프로젝트의 완료된 인계가 포함됩니다. 목록에서 사라져도 로컬 `extras/backups/`에 백업이 남아 디스크 공간은 확보되지 않습니다. 백업 → 파일에서 복원할 수 있습니다. 본문을 내보내려면 `skillshare extras memory resume build-fix -p` 출력을 비공개 파일로 리디렉션하세요. 공유 전에 기밀 정보와 민감한 경로를 제거하세요. 복사본의 상태는 독립적이며 커밋하지 않은 변경 사항은 포함되지 않습니다.

`handoff --completed`로 완료한 인계를 확인합니다. 최신 `version`을 읽고 `handoff <id> --delete --version <hash>`로 미리 보세요. `--apply`를 추가하면 백업 후 삭제합니다. 완료한 항목만 삭제할 수 있습니다. JSON에는 `path`와 `backup_id`가 포함됩니다. 프로젝트 폴더가 없어도 백업 ID로 복원할 수 있습니다.

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

## CLI 대안

```bash
skillshare extras memory init -g
printf '# Architecture decisions\n\nRead relevant notes on demand.\n' |
  skillshare extras memory write wiki/architecture.md --from - -g
skillshare extras memory list --search architecture -g
skillshare extras memory show wiki/architecture.md -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

CLI는 읽기 안내(`--update-mode active`를 지정하지 않으면 `passive`)만 출력하므로 직접 붙여 넣어야 합니다. 도구 연결이나 인덱스 링크 추가는 하지 않습니다. 노트 업데이트에는 현재 `--version`이 필요합니다. [`extras memory` 참조](../../reference/commands/extras.md#extras-memory)를 확인하세요.

## 노트 이름 변경 및 이동

노트를 선택하고 **More actions**를 연 다음 **Move or rename**을 누른 뒤 새 상대 `.md` 경로를 입력하세요. `wiki/architecture.md` → `wiki/design.md`는 이름 변경이고, `projects/design.md`로 변경하면 다른 폴더로 이동합니다. 없는 폴더는 자동으로 생성합니다. **Move**로 적용하세요.

![영어 Move or rename 대화 상자에서 새 폴더 경로 지정](/img/memory-move-demo.png)

내용과 권한을 보존합니다. 대상이 이미 있거나 version이 오래되면 거부합니다. 이동 전 원래 경로를 백업하며 **Restore in Backup Files**에서 기록을 볼 수 있습니다. 거기서 복원하면 원래 노트를 다시 만들고 이동한 노트도 남습니다.

Markdown 링크는 노트 안의 상대 링크까지 자동으로 변경하지 않습니다. 끊어진 링크는 **메모리 검사 → 이 항목 수정**으로 교체하거나 제거할 수 있습니다. 적합한 제안이 없으면 직접 편집하세요. Agent 지침은 source 루트의 `INDEX.md`를 가리키므로 해당 위치를 유지하세요.

## 더 이상 해당하지 않는 노트 보관

노트가 오래되었고 대체할 노트도 없으면 **더 보기 → 노트 보관**을 선택하고 이유를 입력하세요. 노트는 같은 폴더에 남고 맨 위에 날짜와 이유가 붙으며, 트리에서 **보관됨** 그룹으로 이동하고 검색과 "새 대화에 가져갈 노트"에서 제외됩니다. 읽기 안내를 따르는 Agent도 건너뜁니다. 노트를 열고 **복원**을 선택하면 다시 유효해지며 본문은 원래 그대로 돌아옵니다.

`INDEX.md`에 있는 해당 노트 링크는 자동으로 제거되지 않습니다. **메모리 검사**에 표시되며 링크를 제거하는 수정을 선택할 수 있습니다.

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

되돌리려면 `restore <note.md> --version <hash>`를 사용하세요. 더 새로운 노트로 안내하려면 [`extras memory`](../../reference/commands/extras.md#extras-memory)에서 설명하는 `> Superseded by` 줄을 사용하세요.

## 최근 변경 확인

**Memory → 최근 변경**을 선택하고 7일, 30일, 90일 중에서 고르세요. 메모리 폴더가 Git에 커밋되어 있으면 현재 노트를 기간 시작 전 마지막 커밋과 비교해 각 노트를 추가, 편집, 대체, 보관, 복원, 제거 중 하나로 한 번만 셉니다. 그렇지 않으면 파일 수정 시간만 나열하고 그 사실을 알려 줍니다. 로컬 기록만 읽으며 아무것도 다운로드하지 않고 노트 본문도 표시하지 않습니다. 목록 아래에는 **메모리 검사**가 지금 찾은 항목이 나옵니다.

```bash
skillshare extras memory recap --days 30 -g
```

## 검색에서 노트를 찾기 쉽게 하기

노트에 없는 단어로 찾는 일이 많다면 해당 제목 아래에 힌트 줄을 추가하세요. 검색은 그 단어로 섹션을 찾고 어떤 힌트가 일치했는지 보여 줍니다.

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

## 재확인 주기 설정

편집기의 재확인 주기에서 30일, 60일, 90일 또는 180일을 선택하고 저장하세요. 다음 두 줄을 한 번만 추가하고 일수를 양의 정수로 지정해도 됩니다.

```markdown
> Verified: 2026-12-01
> Review after: 90d
```

예정일부터 메모리 검사와 `doctor`에 알림이 표시됩니다. ‘여전히 유효함’은 날짜만 갱신합니다. 편집하거나 보관할 수도 있습니다. 두 줄을 삭제하면 알림이 중지됩니다. 확인 대기 중에도 검색과 요약에 포함됩니다. 주기가 없는 메모는 만료되지 않습니다.

프로젝트 메모리에서만 별도 줄에 `> Watch: ui/package.json` 또는 `> Watch: README.md#Build`처럼 프로젝트 상대 경로와 정확한 제목을 씁니다. `doctor`와 `recap`은 파일이 노트보다 최신이면 `source_changed`, 파일이나 제목을 확인할 수 없으면 `source_missing`을 표시합니다. 제목 검사는 1 MiB 이하 UTF-8 Markdown만 읽고 심볼릭 링크와 숨김 경로를 제외합니다. 체크아웃으로 시간이 달라질 수 있고 노트를 저장하면 기준 시각이 바뀝니다. 노트는 계속 유효합니다.

## 노트 삭제

**More actions**에서 **Delete note**를 선택하고 파일 이름을 확인하세요. 저장되지 않은 편집은 버립니다. 저장된 version을 확인하고 백업한 다음 선택한 노트만 삭제합니다. 폴더와 다른 노트는 보존합니다.  삭제 후 **Restore in Backup Files**에서 필터링된 기록을 열 수 있습니다.

![영어 노트 삭제 확인](/img/memory-delete-demo.png)

CLI도 방금 읽은 version이 필요합니다.

```bash
version=$(skillshare extras memory show wiki/architecture.md --json -g | jq -r '.version')
skillshare extras memory delete wiki/architecture.md --version "$version" -g
```

복원하려면 [`backup files`](../../reference/commands/backup.md)에서 `skillshare backup files show <absolute-note-path>`를 실행한 후 `skillshare backup files restore <absolute-note-path> <id>`를 실행하세요.
