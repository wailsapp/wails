---
title: "배경, shadcn 가져오기, 모션, 창 및 빌드"
description: "배경, shadcn/ui 프런트엔드 변환, 모션, 창 추가 및 뷰가 있는 프로젝트 빌드."
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## 뷰의 배경

`background`은 CSS와 마찬가지로 색상, `linear-gradient(...)`, `radial-gradient(...)`,
`url(file)` 및 이러한 요소의 레이어를 사용하며, `background-size`, `background-repeat`, `background-position`도 함께 사용할 수 있습니다. `var(--w-accent)` 토큰은 중지점으로 작동하며 테마 변경을 따릅니다:

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

이미지 파일은 `image` 컴포넌트의 `src`와 같은 방식으로 찾아 번들에 포함하고 추적하며, 파일이 없으면 `background`에 보고합니다. 이미지는 CSS에서와 같은 방식으로 배치되므로 `background-size`이 없으면 원래 크기로 반복됩니다. 컨트롤은 자체 영역을 채우므로 그라데이션이나 이미지는 컨트롤을 둘러싼 컨테이너에 적용하며, 뷰에도 이를 명시합니다. `card` 또는 `dialog`에서는 `background`이 채우기만 대체합니다. 스킨의 테두리, 그림자, 모서리는 유지됩니다. `"overflow": "hidden"`은 자식 요소가 둥근 상자 안에 머물도록 합니다.

## shadcn/ui 프런트엔드 변환

FluidUI는 [shadcn/ui](https://ui.shadcn.com)의 포팅으로 시작되었으므로 shadcn 프런트엔드를 거의 그대로 변환할 수 있습니다. 기존 프런트엔드가 있다면 두 명령으로 기계적인 작업을 처리할 수 있습니다. 이 명령은 `../my-app`의 프로젝트를 사용하므로 자신의 프로젝트를 가리키도록 하세요:

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

그런 다음 `AGENTS.md`을 사용해 `conversion.json`을 에이전트에 제공하세요. `missing` 아래에 나열된 항목에는 아직 대응 요소가 없으며, `useState`, `useEffect` 및 핸들러는 Go로 변환해야 합니다.

## 뷰에 움직임 추가

모든 노드는 `motion` 키를 가질 수 있으며, 같은 위젯에서 Go와 동일한 모션을 사용합니다:

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="Save 버튼에 대한 Inspector의 Motion 탭: 버튼이 나타나고 사라지는 방식, 마우스를 올리거나 누를 때의 동작 및 타이밍" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

또한 `enter`, `tap`, `focus`, `exitPreset`, `iris` 같은 `effect`, 그리고 모양 사이를 모핑하기 위한 `state` 바인딩이 있는 `states`도 사용할 수 있습니다. `wails3 edit check`은 이를 검증하고, `wails3 edit list`은 허용되는 값을 `motion` 아래에 출력합니다. 사용자 지정 셰이더는 Go에서만 사용할 수 있습니다.

### 화면 간 이동

Library의 Layout 그룹에 있는 **Pages** 노드는 한 번에 페이지 하나를 표시합니다. 이 노드의 값을 탐색 메뉴나 토글 그룹과 같은 속성에 바인딩하면 항목을 선택할 때 페이지가 바뀝니다. Layers에서 pages 노드를 선택하고 **Motion**을 여세요. **Scene** 섹션에서는 두 페이지에서 서로 대응하는 요소가 한 페이지에서 다른 페이지로 날아가는 전환을 캔버스에서 재생합니다.

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="pages 노드의 Scene 섹션: From Home to Projects, Play와 Back, 스크럽 막대, 아래에서 슬라이드해 들어오는 페이지, 그리고 제안된 두 쌍인 제목과 카드" expand}

컴포넌트의 종류와 위치를 바탕으로 쌍을 제안하며, 사용자가 무언가를 변경하기 전에는 아무것도 기록하지 않습니다. 쌍을 끄거나 fit, fade 또는 delay를 지정하고, 각 페이지의 컴포넌트로 새 쌍을 추가하거나, 원하는 컴포넌트에 개별 진입 효과를 지정할 수 있습니다. 스크럽 막대를 드래그하면 장면을 특정 순간에 고정할 수 있습니다. 페이지에서 컴포넌트를 선택하면 해당 Motion 탭에 어디로 날아가는지가 표시되고, 이름으로 쌍을 지정할 수 있도록 scene key를 설정할 수 있습니다. [화면 간 이동](/experimental/fluidui/motion/scenes/)을 참조하세요.

## 창 추가

각 뷰는 하나의 창입니다. Constructor의 Project 탭에서 <strong>New view…</strong>를 선택하거나 `wails3 edit new view billing`을 실행하세요. 어느 방법이든 `views/billing.view.json`과 `views/billing.go`가 생성되며 `main.go`은 변경할 필요가 없습니다. 새 타입은 컴파일 대상이므로 실행 중인 애플리케이션이 다시 빌드됩니다.

이를 표시하려면 버튼을 기본 제공 액션 `open:billing`에 연결하세요. 버튼의 <strong>On click…</strong>에는 다른 모든 뷰가 표시되며, 파일에 직접 작성할 수도 있습니다:

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

해당 뷰는 자체 창에서 열리며, 이미 표시 중이면 앞으로 가져옵니다. Go에서는 창에 있는 뷰에서 `OpenView("billing")`을 호출하세요. `main.go`은 모든 창을 표시하는 방식과 동일하게 첫 번째 뷰를 표시하며, `app.Window.NewFluidUIWindow`에서 `Content: view.Content(page)`을 사용합니다. 여기서 생략한 제목이나 크기는 뷰 파일에서 가져옵니다.

`wails3 edit --view billing.view.json`은 Constructor에서 해당 뷰를 엽니다.

## 뷰가 있는 프로젝트 빌드

Deploy 패널 아래쪽의 Build와 Package는 각각 `wails3 build`과 `wails3 package`입니다. 뷰, 컴포넌트, 테마는 애플리케이션에 포함되므로 다른 파일이 필요하지 않으며 변경 사항을 감시하지도 않습니다. Deploy 페이지의 Pipeline은 `wails.yaml`에서 구성하는 빌드 시스템인 [Wake](/experimental/wake/)의 계획에 따라 단계를 그려 내고 진행 상황을 추적합니다. 완료된 단계를 클릭하면 생성된 결과를 확인할 수 있고, 실패한 단계를 클릭하면 실패 이유를 읽을 수 있습니다.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy 페이지: Package가 생성하는 항목, 패널 아래쪽의 Build와 Package, 그리고 Pipeline" expand}

작업 하나가 완료되면 Console에 이를 실행할 수 있는 **빌드된 앱 열기**가 표시되고, 상태 표시줄에는 해당 파일이 무엇인지 나타납니다. Package 실행 후에는 Linux의 AppImage, macOS의 `.app`, Windows의 `.exe`입니다. 이 세션에서 소프트웨어 렌더링을 사용하면 애플리케이션에도 같은 설정이 적용되므로, GPU가 없는 것으로 이미 확인된 컴퓨터에서는 다시 묻지 않습니다. 그렇지 않으면 고객에게 배포된 사본과 동일하게 실행됩니다. **표시**를 누르면 파일 관리자에서 해당 파일이 선택됩니다. Package는 생성한 모든 항목도 나열하며, 각 항목에 **열기**와 **표시**를 제공합니다. `.deb` 또는 `.rpm`에서 열기를 선택하면 해당 형식을 설치하는 프로그램으로 전달됩니다. Run이 빌드한 결과물은 목록에 포함되지 않고 `.wails/`에 유지됩니다. 한 번에 하나의 명령만 실행되므로 애플리케이션이 실행 중일 때 Build와 Package를 선택하면 먼저 애플리케이션을 중지할지 묻습니다.

다음: [Constructor 명령](/experimental/constructor/commands/).
