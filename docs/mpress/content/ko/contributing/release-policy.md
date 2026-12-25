---
title: "릴리스 정책"
description: "Wails v3의 나이틀리 릴리스와 격주 릴리스의 버전 관리 방식, 메인테이너가 릴리스를 생성하는 방법, 그리고 사용자가 버전을 고정해야 하는 이유를 설명합니다."
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## 표 하나로 보는 모델

Wails v3 릴리스는 **기능이 아닌 일정에 따라** 진행됩니다. `v3.0.0` 기준 버전 이후에는 다음과 같습니다.

| 릴리스 | 태그 | 주기 | GitHub 릴리스 | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| 나이틀리 | `v3.<next>.0-nightly.<YYYYMMDD>`(UTC 날짜, 같은 날 다시 실행하면 `.N` 추가) | 자동화 방식으로 매일 실행되며, 테스트한 릴리스 범위에 병합된 PR이 사용자에게 표시되는 릴리스 노트를 생성하는 경우에만 해당 | 시험판 릴리스, Latest가 **아님** | `v`을 제외하면 같은 버전, dist-tag `nightly` |
| 격주 | `v3.<next>.0` | 자동, 격주 일요일 20:00 Australia/Sydney **(요일 미확정)** | 정식 릴리스, Latest | 같은 버전, dist-tag `latest` |
| 핫픽스 | `v3.<current>.<N>`, `N > 0` | 드물게 수동으로 실행 | 정식 릴리스, Latest | 같은 버전, dist-tag `latest` |
| 메이저 | `v4.0.0` | 호환성을 깨는 변경이 있을 때만 실행 | 정식 릴리스 | `latest` |

`<next>`은(는) 가장 높은 **릴리스된** v3 마이너 버전에 1을 더한 값입니다. 나이틀리는 **다음 격주 릴리스**의 미리보기이므로 가장 높은 릴리스 태그를 기준으로 합니다(프리릴리스는 무시됨). 따라서 핫픽스 `v3.1.1` 이후에도 다음 나이틀리는 여전히 `v3.2.0-nightly.*`입니다. 프리릴리스는 자신의 릴리스보다 낮게 정렬되므로 나이틀리는 더 높은 버전을 지정해야 합니다. 그렇지 않으면 `v3.0.0-nightly.<date>`이(가) `v3.0.0`보다 앞에 정렬됩니다.

**마이너 버전 증가는 기능 마일스톤이 아닙니다.** `v3.4.0`은(는) "`v3.3.0` 다음의 격주 릴리스"를 의미합니다. 무엇이 변경되었는지는 버전 번호가 아니라 릴리스 노트를 읽어 확인하세요.

정책은 버전의 **형식**에 따라 결정됩니다. `-nightly.` 접미사가 있으면 나이틀리이고, 그 밖의 접미사(`-alpha`, `-beta`, `-rc`)가 있으면 GA 이전의 레거시 빌드이며, 접미사가 없으면 릴리스입니다.

### 동일하게 맞춘 버전

CLI, Go 모듈 및 npm 패키지 `@wailsio/runtime`에는 `v3/internal/version/version.txt`에서 가져온 **동일한 버전**이 지정됩니다(태그가 `v3.2.0-nightly.20261102`이면 npm에서는 `3.2.0-nightly.20261102`). `wails3 init`으로 생성한 프로젝트는 `@wailsio/runtime`을 CLI 자체 버전에 고정하며, CLI 개발 빌드는 `latest`을 대체 값으로 사용합니다.

## 실제 예시

| 날짜 | 이벤트 | 태그 | `go install ...@latest`의 해석 결과 |
| --- | --- | --- | --- |
| 25 10월 일요일 | GA, 수동 릴리스 | `v3.0.0` | `v3.0.0` |
| 10월 26 월요일~31 토요일 | 나이틀리 | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| Sydney 기준 11월 1 일요일 20:00 | 마이너 릴리스 | `v3.1.0` | `v3.1.0` |
| 11월 2 월요일 | 나이틀리(다음 격주 릴리스의 미리보기) | `v3.2.0-nightly.20261102` | `v3.1.0` |
| 11월 4 수요일 | 릴리스 브랜치에서 수동으로 진행하는 핫픽스 | `v3.1.1` | `v3.1.1` |
| 12월 6일(일) 시드니 시간 20:00 | 격주(첫 릴리스는 `FORTNIGHTLY_ANCHOR_SYDNEY`) | `v3.2.0` | `v3.2.0` |
| 12월 13일(일) | 휴식 주간: 격주 릴리스는 없으며 나이틀리 빌드는 계속됩니다 | | `v3.2.0` |
| 12월 20일(일) 시드니 시간 20:00 | 격주 | `v3.3.0` | `v3.3.0` |

격주 릴리스는 항상 같은 번호의 모든 나이틀리보다 높게 정렬되며, 나이틀리는 절대 `@latest`이(가) 되지 않습니다.

## 사용자가 실행할 명령

| 목표 | 명령 |
| --- | --- |
| 최신 릴리스(격주 또는 핫픽스) | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` 또는 `wails3 update cli` |
| **재현 가능(권장)** | `go.mod`, CI 및 문서에서 정확한 태그 `v3.1.0`으로 고정 |
| 나이틀리 | 정확한 태그(`@v3.2.0-nightly.20261102`), `wails3 update cli -nightly` |
| 종류와 관계없이 최신 빌드 | `wails3 update cli -pre` |
| 런타임 npm 패키지 | `@wailsio/runtime` (`latest` = 격주/핫픽스, `nightly` = 나이틀리) |

이 방식이 작동하는 이유는 Go가 `@latest`을 **시험판 접미사가 없는** 가장 높은 태그로 해석하고, 릴리스가 없을 때만 시험판 릴리스를 고려하기 때문입니다. GitHub의 "pre-release" 체크박스는 Go 프록시에서 확인할 수 없으므로, 나이틀리는 이 체크박스에 의존하지 않고 semver 시험판 접미사를 사용합니다. 프로덕션에서는 항상 버전을 고정하십시오.

## 브랜치

| 브랜치 | 용도 |
| --- | --- |
| `master` | 개발 및 나이틀리용입니다. |
| `releases/**` | `v3.0.0` GA 및 핫픽스 같은 일회성 릴리스를 위한 단기 브랜치입니다. `master`과 동일한 CI가 필수입니다. |

격주 릴리스는 `master`에서 생성되지만 **최신 커밋(tip)에서 생성되지는 않습니다**. 워크플로는 이전 격주 릴리스 이후의 커밋 중 필수 검사(`v3 Build Results`, `Run Go Tests`, `Bundled runtime matches source`)를 모두 통과한 가장 최신 커밋을 선택하고, 정확히 그 커밋에 태그를 지정합니다. 통과한 커밋이 없으면 아무것도 릴리스되지 않습니다. 나이틀리는 `master`에서 생성되며, HEAD가 통과 상태가 아니면 경고만 표시합니다.

## 릴리스 방법

릴리스 권한은 프로젝트 리드로 제한됩니다(거버넌스 문서 참조). 기여자는 태그를 지정하거나 게시하지 않으며, PR 제목이나 `## Release notes` 설명 섹션에 사용자에게 표시되는 변경 사항을 기술합니다. 릴리스 자동화는 정확히 테스트한 커밋 범위에 병합된 PR을 바탕으로 릴리스 노트를 생성합니다. `v3/UNRELEASED_CHANGELOG.md`은(는) 제거되었습니다.

모든 작업은 **Nightly + Fortnightly Release v3**(`.github/workflows/nightly-release-v3.yml`)에서 실행됩니다:

- <strong>나이틀리(자동)</strong>는 UTC 15:00에 실행됩니다. 미릴리스 변경 로그가 비어 있으면 건너뜁니다.
- **격주(자동)**: 격주 일요일 시드니 시간 20:00에 실행됩니다. GitHub cron은 UTC만 지원하며 "격주"를 표현할 수 없습니다. 그래서 두 개의 cron(UTC 09:00 및 10:00)이 매주 일요일에 실행되고, 가드 작업은 시드니 시간(일광 절약 시간 반영)으로 20:00이면서 `FORTNIGHTLY_ANCHOR_SYDNEY`(2026년 12월 6일)로부터 2주의 정수배만큼 지난 일요일인 경우에만 진행됩니다. 격주 릴리스는 릴리스 게이트를 통과한 뒤 CI를 통과한 가장 최신 커밋을 선택하고 마이너 버전을 올립니다. 이어서 변경 로그를 건드리지 않고 해당 커밋에 태그를 지정한 다음, `master`에서 버전 필드(`version.txt` 및 런타임 패키지 버전)만 업데이트합니다. 따라서 선택된 커밋 이후에 병합된 의존성 및 lockfile 업데이트는 그대로 유지됩니다. npm 패키지는 `master`이 아니라 태그에서 게시됩니다.
- **수동.** `channel`, `dry_run`(기본적으로 켜짐), 선택적으로 `release_version`을 지정해 워크플로를 실행합니다. 시험 실행은 GitHub 또는 npm을 변경하지 않고 버전, 종류, GitHub 플래그, npm dist-tag 및 노트를 출력합니다.
- **GA 또는 핫픽스.** `release_version`(`v3.0.0`, `v3.1.1`)을 설정합니다. 이전 릴리스 계열의 핫픽스에는 `ref: releases/...`도 설정할 수 있으며, 해당 릴리스 커밋은 `master`에 다시 체리픽됩니다.
- **`master`에서 `release_version`.** `channel: fortnightly`도 설정하세요. 버전은 릴리스 종류와 해당 GitHub 및 npm 플래그를 결정하지만, 릴리스 게시 방식은 채널이 결정합니다. `fortnightly`는 테스트를 거친 커밋에 태그를 지정한 다음 버전 필드를 `master`에 동기화합니다. 기본값인 `nightly`는 먼저 버전 올림 커밋을 `master`에 푸시한 다음 그 커밋에 태그를 지정합니다.

로컬 드라이 런: `cd v3/tasks/release && go run release.go --dry-run --channel fortnightly`. `go run release.go --print-policy v3.2.0-nightly.20261102` 명령은 도출된 플래그를 표시합니다.

### 안전장치

- 자동으로 정한 버전은 기존의 모든 태그보다 반드시 커야 하며(유의적 버전 순서에서 시험판 < 정식 릴리스), 그렇지 않으면 도구가 실행을 거부합니다.
- 한 번에 하나의 릴리스 작업만 실행됩니다(공유 동시 실행 그룹).
- npm 게시는 릴리스의 **태그**에 의해 트리거되며, 태그가 지정된 커밋을 빌드합니다.
- 드라이 런은 커밋, 푸시, 태그 지정 전에 중단되므로, 실제 실행의 푸시가 수락될지는 보여 줄 수 없습니다.

**`master`에 대한 푸시.** `master`는 병합 대기열을 통해서만 변경 사항을 수락하므로, 워크플로가 이 브랜치에 수행하는 모든 푸시는 거부됩니다.

- `nightly`에서는 푸시가 태그 지정보다 먼저 이루어지므로, 실행은 CI를 마친 후 아무것도 태그 지정되지 않은 상태로 실패합니다. 이는 자동 nightly에도 적용됩니다.
- `fortnightly`에서는 태그와 GitHub 릴리스를 만든 후 마지막 단계에서 푸시합니다. 대신 버전 동기화는 풀 리퀘스트로 반영하세요. `master`에서 만든 브랜치에서 워크플로의 "Sync release commit back to master" 단계에 있는 명령을 실행하고, `chore(v3): sync version to vX.Y.0` 메시지로 커밋하세요.

워크플로가 병합 대기열을 통해 `master` 브랜치를 업데이트할 수 있게 되기 전까지는 자동이든 수동이든 어떤 nightly도 게시할 수 없습니다. `master`에서 `release_version` 값을 설정하는 수동 릴리스는 반드시 `channel: fortnightly` 설정을 사용해야 합니다. `release_version` 값이 없으면 `fortnightly` 쪽에서 마이너 버전을 자체적으로 올리므로, 이를 nightly 대용으로 사용하지 마십시오.

## 릴리스 게이트

**격주 릴리스**(나이틀리는 해당하지 않음)는 다음 항목이 하나라도 존재하면 태그 지정을 거부합니다.

1. `P0` 또는 `release-blocker` 레이블이 지정된 열린 이슈나 풀 리퀘스트;
2. 마지막 격주 릴리스 이후 생성되었으며 `regression` 레이블이 지정된 열린 이슈
3. 심각도가 critical 또는 high인 미해결 Dependabot 알림, 심각도가 critical 또는 high인 미해결 코드 스캔 알림, 그리고 모든 미해결 비밀 스캔 알림(**배포되는 코드에만 해당**). `v2/internal/staticanalysis/test/`(정적 분석 픽스처), `v3/examples/`, `v2/examples/`, `website/`, `docs/`, `.github/` 또는 임의의 `examples/` 디렉터리에만 있는 알림은 무시됩니다(`v3/tasks/releasegate/main.go`의 `SHIPPED_ALERT_IGNORE`, **소유자가 검토**).
4. 아직 `triage` 상태인 저장소 보안 권고.

**차단자를 설정할 수 있는 사람.** 레이블은 가장 최근의 `labeled` 이벤트(그 이후에 `unlabeled` 이벤트가 없는 경우)를 `wailsapp/maintainers` 팀의 구성원이나 `maintain`/`admin` 권한을 가진 협업자가 수행한 경우에만 차단자로 인정됩니다. 다른 사람이 같은 레이블을 적용하면 무시되고 로그에 기록되므로 외부인은 릴리스를 차단하거나 차단을 해제할 수 없습니다. 자동으로 적용되는 `high-priority` 레이블은 의도적으로 사용하지 **않습니다**. `taliesin-ai` 같은 봇 계정도 `maintain` 권한이 있으면 허용 목록 검사를 통과합니다. 이는 의도된 동작이며, 트리아지 에이전트는 근거와 함께 차단 레이블을 적용할 수 있습니다.

**실패 시 동작.** 게이트는 실패 시 **차단** 방식으로 동작합니다. 알림 API나 허용 목록을 읽을 수 없으면 격주 릴리스가 중단됩니다. 실패하면 아무것도 태그하지 않고, 목록을 링크와 함께 작업 요약에 기록하며, `FORTNIGHTLY_STATUS_ISSUE` 저장소 변수가 설정되어 있으면 단일 "Fortnightly release status" 이슈의 댓글을 업데이트합니다.

**소유자가 GitHub에서 직접 해야 하는 설정**(자동으로 생성되는 항목은 없습니다): `P0`, `release-blocker`, `regression` 레이블을 만듭니다. "Fortnightly release status" 이슈를 만들고 `FORTNIGHTLY_STATUS_ISSUE` 값을 해당 이슈 번호로 설정합니다. `WAILS_REPO_TOKEN`에 Issues, Pull requests, Administration(협업자 권한), Dependabot alerts, Code scanning alerts, Secret scanning alerts, Repository security advisories 및 조직 Members에 대한 읽기 권한을 부여하고, 상태 댓글 작성을 위해 Issues 쓰기 권한도 부여합니다. 기본 `GITHUB_TOKEN`은(는) 이 항목들을 읽을 수 없습니다.

**재정의.** `override_reason`(workflow-dispatch 입력)은 게이트를 건너뜁니다. 사유, 실행자 및 건너뛴 모든 차단 항목은 요약과 상태 이슈에 기록됩니다. 릴리스 책임자만 이를 사용해야 합니다. GitHub에서는 입력 사용자를 한 사람으로 제한할 수 없으므로, 재정의에 명시적 승인이 필요하도록 필수 검토자가 지정된 환경에서 릴리스 작업을 실행하는 것이 좋습니다.

## 관련 항목

- [테스트 및 지속적 통합](/contributing/testing-ci/)
- [유지관리자 트리아지](/contributing/maintainer-triage/)
