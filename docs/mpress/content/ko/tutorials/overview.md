---
title: "튜토리얼"
description: "애플리케이션을 만들며 Wails 알아보기"
slug: "tutorials/overview"
sourcePath: "tutorials/overview.md"
---

직접 무언가를 만들며 Wails를 배우려면 단계별 강의를 선택하세요. 각 강의에서는 하나의 프로젝트를 따라가며 구체적인 결과물을 완성합니다.

처음 방문하셨다면 먼저 [설치](/quick-start/installation/)와 [첫 번째 앱](/quick-start/first-app/)을 완료하세요.

## 튜토리얼 선택

첫 번째 앱을 만든 후 다음 순서대로 데스크톱 강의를 진행하세요.

| 강의 | 연습할 내용 |
| --- | --- |
| [QR 코드 서비스](/tutorials/01-creating-a-service/) | 서비스를 통해 Go 로직을 노출하고 프런트엔드에서 호출하기 |
| [TODO 목록](/tutorials/02-todo-vanilla/) | 애플리케이션 데이터 생성, 업데이트 및 삭제하기 |
| [메모 앱](/tutorials/03-notes-vanilla/) | 네이티브 대화 상자를 사용하고 데이터를 파일에 저장하기 |
| [자동 업데이트 앱](/tutorials/04-self-update-a-wails-app/) | GitHub Releases에서 업데이트를 확인하고 적용하기 |
| [FluidUI를 사용한 Go 메모 앱](/tutorials/05-notes-fluidui/) | 웹 프런트엔드 없이 전체 애플리케이션을 Go로 작성하고, GPU로 렌더링하며, SQLite에 데이터를 저장합니다(실험적 기능). |

선택적으로 모바일 강의를 진행하려면 [첫 번째 모바일 앱](/guides/mobile/first-mobile-app/)을 따라 하세요. 모바일 지원은 실험적 기능입니다.

기존 앱에서 특정 작업을 완료해야 한다면 대신 [방법 가이드](/quick-start/next-steps/#features)를 선택하세요. 설계 배경을 알아보려면 [핵심 개념](/concepts/architecture/)을 참고하세요.

@note{type="tip" title="Go가 처음이신가요?"}
튜토리얼을 시작하기 전에 [Go Tour](https://go.dev/tour/)를 완료하세요.

@end

## QR 코드 서비스

![QR 코드 예제](/assets/qr1.png)

QR 코드 생성기를 만들며 Wails 서비스의 기초를 익히세요. 이 튜토리얼에서는 애플리케이션 로직을 재사용 가능한 서비스로 구성하는 핵심 개념을 소개합니다.

**학습 내용:**

- Wails 서비스를 생성하고 구조화하는 방법
- 외부 Go 종속성 관리
- Go 메서드를 프런트엔드에 바인딩하기
- Go와 JavaScript 간에 데이터 전달하기
- 유지보수하기 쉽도록 코드 구성하기

**추천 대상:** 서비스 아키텍처를 이해하려는 Wails 초보 사용자

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/01-creating-a-service/"><span>시작하기</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>

---

### TODO 목록

![TODO 목록 애플리케이션](/assets/todo-app.png)

세련된 최신 인터페이스를 갖춘 완전한 TODO 목록 애플리케이션을 만들어 보세요. 이 실습형 튜토리얼에서는 바닐라 JavaScript를 사용하는 실용적인 실제 애플리케이션을 통해 Wails의 핵심 패턴을 설명합니다.

**학습 내용:**

- 스레드 안전 상태 관리를 사용하는 서비스 기반 아키텍처
- CRUD 작업(생성, 읽기, 업데이트, 삭제)
- Go와 JavaScript 간의 타입 안전 바인딩
- 프레임워크의 복잡성 없이 최신 UI 구축하기
- 적절한 오류 처리 및 유효성 검사 패턴

**완료 예상 시간:** 약 20분

**추천 대상:** 첫 번째 완전한 Wails 애플리케이션을 만들려는 사용자 — 프레임워크의 복잡성을 더하기 전에 기본 원리를 이해하기에 적합합니다.

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/02-todo-vanilla/"><span>시작하기</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>

---

### 메모

![메모 애플리케이션](/assets/notes-app.png)

네이티브 파일 대화 상자와 자동 저장 기능을 갖춘 Apple Notes 스타일의 애플리케이션을 만들어 보세요. 이 튜토리얼에서는 파일 작업, 네이티브 대화 상자, 전문적인 UI 패턴과 같은 데스크톱 전용 기능을 보여 줍니다.

**학습 내용:**

- 네이티브 파일 대화 상자(저장, 열기, 정보)
- JSON 기반 데이터 영속성
- 디바운스를 적용한 자동 저장 패턴
- 전문적인 2열 데스크톱 레이아웃
- Go에서 파일 시스템 작업 다루기

**완료 예상 시간:** 약 30분

**추천 대상:** 파일 작업과 네이티브 OS 대화 상자 같은 데스크톱 전용 기능을 배우려는 사용자

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/03-notes-vanilla/"><span>시작하기</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>

---

### 자동 업데이트 Wails 앱

새 `wails3 init`에서 시작해 서명된 릴리스 검증과 헬퍼 모드 바이너리 교체까지 구현하여 Wails 애플리케이션에 인앱 자동 업데이트를 추가하세요. 업데이트 소스로 GitHub Releases를 사용합니다.

**학습 내용:**

- `app.Updater`이 Wails 앱에 통합되는 방식
- GitHub Releases 공급자 구성하기
- 다이제스트 검증을 위해 `SHA256SUMS`을 사용하여 릴리스 게시하기
- 변조 방지를 위한 Ed25519 서명 추가하기
- CSS, 사용자 지정 HTML 또는 BYO를 통해 기본 창 맞춤 설정하기
- `CheckInterval`을 사용한 주기적인 백그라운드 확인

**완료 예상 시간:** 약 25분

**추천 대상:** 업데이트 가능한 데스크톱 앱을 배포하려는 사용자 — API뿐 아니라 전체 릴리스 파이프라인을 다룹니다.

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/04-self-update-a-wails-app/"><span>시작하기</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>
