---
title: "로드맵"
description: "Wails v3 프로젝트 상태, 계획된 기능 및 기여 방법"
slug: "status"
sourcePath: "status.md"
---

## Wails v3.0.0 — 안정 버전

최신 상태는 [변경 로그](/changelog/)에서 확인하세요.

이 문서의 대상은 Wails v3.0.0입니다. v3.0.0 이후에는 수정 사항과 개선 사항이 2주마다 릴리스됩니다. 그 사이에는 날짜가 표시된 나이틀리 미리 보기가 제공되며, 긴급한 문제는 핫픽스로 해결합니다. 자세한 내용은 [릴리스 정책](/contributing/release-policy/)을 참조하세요.

## 데스크톱 호환성

v3.0.0 호환성 계약은 데스크톱 애플리케이션에 적용됩니다.

| 플랫폼 | 지원 대상 | 요구 사항 및 참고 사항 |
| --- | --- | --- |
| Windows | amd64 및 arm64 | WebView2 런타임 |
| macOS | Intel 및 Apple Silicon | 설치 가이드에 명시된 macOS 및 WebKit 버전 |
| Linux | amd64 및 arm64 | 기본값은 GTK4 + WebKitGTK 6.0입니다. GTK3 + WebKit2GTK 4.1는 v3.0.x까지 `-tags gtk3` 레거시 옵션으로 유지되며 v3.1에서 제거됩니다. |

모든 대상 플랫폼에서 개발하려면 Go 1.26 이상이 필요합니다. Android와 iOS는 v3.2.0부터 지원됩니다.

## 기여 방법

- Wails v3.0.0을 테스트하고 재현 가능한 버그를 보고하세요.
- 문서와 예제에 기여하세요.
- 토론에 참여하고 WEP 초안에 대한 피드백을 제공하세요.
- 버그 수정, 문서 또는 승인된 WEP에 대한 풀 리퀘스트를 제출하세요.

커뮤니티의 기여를 환영합니다. 이러한 목표 달성을 돕고 싶다면 커뮤니티 토론에 참여하세요. 새로운 기능 제안은 기능 요청 이슈가 아니라 WEP PR로 제출해야 합니다.

## 피드백 및 업데이트

이 로드맵은 커뮤니티 피드백과 프로젝트 우선순위에 따라 변경될 수 있습니다. 진행 상황과 방향 변경을 반영하도록 정기적으로 업데이트하겠습니다. 재현 가능한 문제는 이슈로 보고하고, 새로운 기능은 [WEP(Wails Enhancement Proposal)](https://github.com/wailsapp/wails/blob/v3.0.0/v3/wep/README.md) PR을 통해 제안해 주세요.
