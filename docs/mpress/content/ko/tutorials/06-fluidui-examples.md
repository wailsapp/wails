---
title: "FluidUI 예제"
description: "읽고 실행하고 보관할 수 있는 여섯 가지 소규모 네이티브 애플리케이션: 메모, 작업 보드, 대시보드, 채팅, 갤러리, 테마 설정"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

각 예제는 자체 샘플 데이터를 갖춘 작지만 완성된 FluidUI 애플리케이션이므로, 계정이나 네트워크 없이 처음 실행해도 실제로 작동하는 듯한 모습을 보여 줍니다. 각 예제는 한 번에 읽을 수 있을 만큼 짧으며, 각 프로젝트의 `README.md`에는 살펴볼 부분이 설명되어 있습니다.

@note{type="caution" title="실험적 기능"}
FluidUI는 사용자가 직접 활성화해야 하는 실험적 기능입니다. 이 페이지를 따라 하기 전에 [활성화하세요](/experimental/fluidui/#turn-it-on).

@end

## 예제 가져오기

Constructor의 시작 화면에서 **예제** 탭을 열고 예제를 하나 선택한 다음, 이름과 폴더를 지정하세요. 터미널에서는 다음과 같이 실행합니다.

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

FluidUI가 [활성화되면](/experimental/fluidui/#turn-it-on) `wails3 init -l`에 모든 예제가 표시되며, `wails3 constructor`을 사용하면 무엇이 어디에 연결되어 있는지 보여 주는 Connections 그래프가 포함된 프로젝트가 열립니다.

## 예제

| 템플릿 | 개요 | 보여 주는 기능 |
| --- | --- | --- |
| `demo-notes` | 검색, 편집기, 저장 기능이 있는 메모 | 목록, 텍스트, `{row.title}` 행, 컴파일이 필요 없는 사용자 정의 컴포넌트, 디스크의 파일 |
| `demo-tasks` | 3열 작업 보드 | 마우스 또는 키보드를 이용한 드래그 앤 드롭, 순서 변경, 폼이 있는 대화 상자, 뷰 내부의 Go 코드, 창 없이 드래그를 수행하는 테스트 |
| `demo-dashboard` | 실시간 수치를 표시하는 영업 대시보드 | Go에 바인딩된 차트, 속성에 데이터를 공급하는 goroutine, 바인딩된 값이 있는 컴포넌트, 자체적으로 렌더링하는 사용자 정의 요소 |
| `demo-chat` | 번들로 제공되는 조류 안내서를 바탕으로 답변하는 채팅 | 내용이 늘어날 때 자동으로 따라가는 대화, 한 번에 한 단어씩 도착하는 답변, 폼, 모션 |
| `demo-gallery` | 즐겨찾기 기능이 있는 이미지 갤러리 | 이미지, 가상 그리드, 세부 정보 패널, 전체 크기 대화 상자, 키보드 탐색 |
| `demo-settings` | 실시간 스킨, 밝은 테마와 어두운 테마, 강조 색상을 지원하는 설정 | 유효성 검사가 있는 폼, 컴파일이 필요 없는 테마 파일, `SetFamily` 및 `SetAppearance`, 디스크에 저장 |

각 예제는 `pkg/fluidui`의 공개 API를 사용해 뷰 파일과 그 옆의 Go 코드로 작성되어 있으므로, 유용한 부분은 자유롭게 복사해 사용하세요.
