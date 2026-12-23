---
title: "컴포넌트 갤러리"
description: "버튼, 차트, 지도, PDF 뷰어를 비롯한 FluidUI 컴포넌트의 라이브 갤러리가 포함된 프로젝트를 만들고, 원하는 컴포넌트의 Go 코드를 복사하세요."
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

한 템플릿에서 여러 컴포넌트가 실제로 작동하는 모습을 볼 수 있습니다. 이 템플릿으로 프로젝트를 만드세요:

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## 갤러리 둘러보기

@carousel{label="컴포넌트 갤러리"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="위쪽에 검색 상자가 있는 섹션 사이드바와 통계 타일, 차트, 달력, 작업 표가 있는 대시보드로 구성된 컴포넌트 갤러리" expand}

**대시보드.** 사이드바에는 각 섹션이 나열됩니다. **컴포넌트 찾기**에 입력하여 목록을 좁히고, 이동할 섹션을 선택하세요.
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="네 가지 변형의 버튼, 길게 눌러 확인하는 버튼, 아바타 그룹, 구분선이 있는 이미지 비교, 입력 필드, 태그 입력, 날짜 및 시간 선택기, 슬라이더와 다이얼" expand}

**컨트롤.** 버튼, 길게 눌러야 확인되는 버튼, 아바타, 이미지 비교, 입력 필드, 태그, 날짜 및 시간, 슬라이더와 다이얼입니다.
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="지역별 주간 활동을 나타내는 막대 차트, 합계를 표시하는 도넛 차트, 워크스페이스 저장 공간을 나타내는 트리맵" expand}

**차트.** 가리키기, 선택, 범례를 지원하는 막대 차트, 도넛 차트, 트리맵입니다.
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="열 크기 조절과 페이지 나누기를 지원하는 800개 파일의 데이터 그리드, 하트를 그린 픽셀 그리드, 도구 모음이 있는 리치 텍스트 편집기" expand}

**데이터 그리드와 리치 텍스트.** 정렬, 크기 조절, 순서 변경, 페이지 나누기, 픽셀 그리드, 편집 가능한 리치 텍스트를 제공합니다.
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="관계 그래프, 연결된 노드와 미니맵이 있는 워크플로 빌더, 카드 가상 그리드와 편집 가능한 그리드" expand}

**그래프와 그리드.** 관계 그래프, 워크플로 빌더, 1,200개 카드의 가상 그리드, 셀을 편집할 수 있는 그리드입니다.
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="검색 상자, 경로 표시줄, 개요, 속성 목록, 박스 모델이 있고 그 아래에 도킹 가능한 작업 영역이 있는 검사기" expand}

**검사기와 도킹.** 검색, 개요, 속성 목록, 박스 모델과 떼어 냈다가 다시 붙일 수 있는 패널을 제공합니다.
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="ANSI 색상을 지원하는 터미널, 아이콘 버튼과 토글, 대화 상자 실행기, 세 가지 톤의 알림, 진행률 표시와 카드 스택" expand}

**터미널과 피드백.** 터미널, 아이콘 도구, 대화 상자, 알림, 진행률 표시와 카드 스택입니다.
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="알림, 진행률 표시, 카드 스택, 타이포그래피 예시와 메시지, 활동 행, 작성기로 구성된 대화" expand}

**대화.** 아바타와 활동이 표시되는 메시지와 다음 메시지를 작성하는 작성기입니다.
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="지도 섹션: Sydney의 OpenStreetMap 타일 위에 도시 검색 상자가 있고, 지도에는 도시 마커와 확대/축소 버튼이 표시됨" expand}

**지도.** 지도를 이동하면 OpenStreetMap 타일을 불러오며, 검색 상자에서 도시를 찾을 수 있습니다.
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="This is Wales 브로슈어를 표시하는 PDF 뷰어: 왼쪽에는 아래에 번호가 표시된 세로 방향 페이지 썸네일이 있고, 그 옆에는 페이지 및 확대/축소 컨트롤 아래에 173%로 표시된 표지가 있음" expand}

**PDF 뷰어.** Go에서 문서를 읽고 그리며, 페이지 썸네일과 페이지 및 확대/축소 컨트롤을 제공합니다.
@end

### 라이트 모드와 다크 모드 전환하기

헤더의 스위치로 라이트 모드와 다크 모드를 전환할 수 있으며, 창은 데스크톱의 설정을 따릅니다. 스위치를 한 번 사용하면 데스크톱 설정이 다음에 변경될 때까지 선택한 모드가 유지됩니다.

## 포함된 항목

- 컨트롤: 버튼, 길게 눌러야 확인되는 버튼, 토글, 슬라이더, 다이얼, 입력 필드, 태그, 날짜 및 시간, 색상, 메뉴와 컨텍스트 메뉴.
- 데이터: 정렬, 크기 조절, 순서 변경 및 페이지 이동을 지원하는 데이터 그리드와 셀을 편집할 수 있는 데이터 그리드, 1,200개의 카드가 있는 가상 그리드, 트리, 속성 목록 및 개요.
- 차트: 막대 차트, 도넛 차트, 트리맵, 톤 곡선과 관계 그래프.
- 문서: 편집 가능한 리치 텍스트, Markdown, 통합 diff, 터미널과 PDF 뷰어.
- 레이아웃: 떼어 냈다가 다시 붙일 수 있는 도킹 패널, 그리드 레이아웃, 카드 스택과 대화 상자.
- 대화: 아바타와 활동이 표시되는 메시지와 다음 메시지를 작성하는 작성기.
- 미디어: 슬라이더가 있는 이미지 비교, 아바타와 아이콘.

## 코드 찾기

`main.go`에서 창을 엽니다. 창의 모든 요소는 `github.com/wailsapp/wails/v3/pkg/fluidui`만으로 빌드된 `gallery` 패키지이며, Wails의 다른 요소는 사용하지 않습니다. 각 섹션은 해당 창 부분을 반환하는 `Demo`의 메서드입니다. 컴포넌트가 어떻게 만들어졌는지 확인하려면 `gallery/maps.go`의 `func (d *Demo) maps()` 같은 해당 메서드를 찾아 필요한 코드를 자신의 프로젝트에 복사하세요.

갤러리 전체에서 툴킷 자체 위젯을 사용하므로, 여기에 보이는 위젯을 그대로 사용할 수 있습니다. `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` 등에서 각 위젯을 설명합니다.

다음: [컴포넌트](/experimental/fluidui/reference/components/). 각 컴포넌트의 이미지, 예제, API를 확인할 수 있습니다.
