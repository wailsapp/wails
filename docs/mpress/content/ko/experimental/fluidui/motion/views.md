---
title: "뷰의 모션"
description: "FluidUI JSON 뷰에 등장, 퇴장, 호버, 프리셋, 효과 및 모프 상태 추가하기"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

뷰 파일만으로 이 가이드의 내용 대부분을 Go 없이 구현할 수 있습니다. 모든 노드에는 `motion` 키를 지정할 수 있으며, 이 키는 동일한 위젯에서 Go와 같은 `MotionSpec`, 컴포넌트 전환 및 모프 상태로 변환됩니다. 파일의 나머지 부분과 마찬가지로 애플리케이션 실행 중에 다시 로드됩니다.

## 등장 및 퇴장

`enter`은 노드가 뷰에 나타나는 방식을, `exit`은 사라지는 방식을 지정합니다. 각각 `preset`에 있는 97 애니메이션 중 하나를 지정하며, 자체 `duration` 및 `delay` 값은 초 단위로 설정합니다:

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`visible` 바인딩이 노드를 숨기면 `exit`이 재생되고, 노드를 다시 표시하면 등장 애니메이션이 다시 재생됩니다.

시간을 생략하면 `transition`의 값이 사용되며, 여기에도 값이 없으면 프리셋 자체의 값이 사용됩니다. 퇴장은 `exit.delay`에서 지정한 경우에만 기다립니다.

프리셋 대신 `enter`으로 노드의 시작 상태를, `exit`으로 종료 상태를 지정할 수 있습니다. 지정한 상태와 노드가 배치된 상태 사이에 애니메이션이 적용됩니다:

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`, `tap` 및 `focus`은 값이 참인 동안 적용됩니다.

다음 속성에 애니메이션을 적용할 수 있습니다: `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`, `rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale` 및 `sepia`.

파일에서 `enter` 및 `exit` 옆에 `"preset": "fadeInUp"` 및 `"exitPreset": "fadeOutDown"`을 지정할 수도 있습니다. 이는 같은 내용을 작성하는 이전 방식입니다. 이 방식은 여전히 작동하며, Constructor에서 다음에 편집하면 해당 값이 이동됩니다.

## 전환

`transition`에는 초 단위의 `duration` 및 `delay`, `ease`, 그리고 `repeat`을 지정합니다. 여기서 -1은 영원히 반복됩니다. 이 값은 `enter` 및 `exit`에서 생략한 시간과 호버, 누르기, 효과 및 상태의 시간을 결정합니다. 스프링에는 `spring`만 사용합니다: `default`, `gentle`, `wobbly`, `stiff`, `slow`, `snappy` 또는 `molasses`.

`ease`은 `linear`, `easeIn`, `easeOut`, `easeInOut`, `sineOut`, `sineInOut`, `cubicOut`, `cubicInOut`, `expoOut`, `circOut`, `backOut`, `elasticOut` 또는 `bounceOut` 중 하나입니다. 효과나 상태는 `linear`, `easeOut`, `easeInOut` 또는 스프링에 따라 움직입니다.

## 효과

`effect`은 [컴포넌트 전환](/experimental/fluidui/motion/transitions/)입니다. `visible` 바인딩이 변경될 때 재생되며, 노드는 레이아웃에서 원래 위치를 유지합니다. `fade`, `slide`, `scale`, `blur`, `wipe`, `iris`, `dissolve`, `pixelate`, `ripple` 또는 `none` 중 하나입니다:

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

사용자 정의 셰이더는 Go의 `fluidui.TransitionShader`에서만 사용할 수 있습니다. 셰이더는 프로그램이지만 `wails3 edit check`에는 이를 컴파일할 GPU가 없으며, 뷰 파일은 파일을 쓸 수 있는 어떤 도구로든 작성할 수 있기 때문입니다.

## 상태

`states`은 노드의 외형에 이름을 지정하고, `state`은 노드가 시작할 상태를 지정합니다. `state` 바인딩이 상태 하나를 선택하며, 상태 변경은 [모프](/experimental/fluidui/motion/morphing/)로 이루어집니다. 상태의 `style`은 파일의 나머지 부분과 동일한 스타일 속성을 사용하여 노드 자체의 속성과 다른 부분을 지정하며, `parts`은 그 안의 노드에 같은 작업을 수행합니다:

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="두 상태 사이에서 모프되는 뷰" expand}

뷰를 지원하는 Go 타입에 `Look fluidui.Property[string]`을 추가한 뒤 이를 `large`로 설정하면 모프가 실행됩니다. 빈 값은 시작 상태입니다. 컴포넌트 파일 내부에서는 상태가 컴포넌트 자체의 루트 스타일만 변경할 수 있습니다. 내부 노드의 이름이 컴포넌트를 사용할 때마다 바뀌기 때문입니다.

## 페이지 및 장면

`pages` 노드는 애플리케이션의 화면처럼 한 번에 자식 하나만 표시합니다. `value` 바인딩은 표시할 페이지를 ID나 이름으로 지정하므로, 같은 속성에 바인딩된 토글 그룹이나 탐색 메뉴의 최상위 항목을 사용해 페이지 사이를 이동할 수 있습니다. `motion.scene`은 [장면 전환](/experimental/fluidui/motion/scenes/)으로, 페이지가 동작하는 방식과 두 페이지에서 서로 대응하는 노드가 한 페이지에서 다른 페이지로 날아가는 방식을 지정합니다:

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

쌍은 노드의 지정 내용이 아니라 파일을 바탕으로 제안됩니다. 먼저 `motion.sceneKey`이 같은 노드 두 개, 다음으로 동일한 프로젝트 컴포넌트의 인스턴스 두 개, 마지막으로 각 페이지에서 같은 종류 중 동일한 위치에 있는 동일한 카탈로그 컴포넌트 두 개가 쌍을 이룹니다. 여기서는 각 페이지의 첫 번째 요소이므로 제목끼리 쌍을 이루며 카드도 마찬가지입니다. 제목, 카드, 이미지, 아바타, 통계, 차트, 표, 목록, 진행률 표시줄, 배지 및 아이콘은 위치에 따라 쌍을 이루지만, 레이아웃과 본문 텍스트는 그렇지 않습니다. 쌍 내부의 노드는 해당 쌍과 함께 이동합니다.

파일은 제안을 변경하는 내용만 유지합니다. `"off": true`이 있는 링크는 쌍 하나를 제외하고, 원래 쌍을 이루지 않을 두 노드 사이의 링크는 쌍을 추가합니다. 링크에는 `fit`(`stretch`, `width` 또는 `position`), `fade`(`through` 또는 장면 전체를 가로지르는 `across`, 텍스트는 기본적으로 가로지름), `delay` 및 `transition`도 지정할 수 있습니다. 파트는 노드에 자체 등장 효과를 부여합니다. `effect`, `delay` 및 `transition`을 사용하며, 효과와 마찬가지로 `distance`, `angle`, `scale` 및 `blur`을 함께 사용합니다. 장면의 `effect`은 `fade`, `slide`, `scale`, `blur` 또는 `none` 중 하나이며, `noMorph`은 제안을 제외합니다.

Constructor에서 페이지 노드를 선택하고 **모션**을 열면 이 모든 설정을 확인하고 변경하며 캔버스에서 재생할 수 있습니다.

## 검사하기

`wails3 edit check`은 파일의 나머지 부분과 마찬가지로 모션을 검증하며, 잘못된 부분과 의도했을 가능성이 있는 내용을 알려 줍니다:

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list`은 `motion` 아래에 `motion`에서 사용할 수 있는 항목을 출력합니다. 여기에는 키, 속성, 프리셋, 일반적인 등장 및 퇴장, 이징, 스프링, 효과가 포함됩니다. `wails3 mcp`의 `wails_view_catalog` 도구는 에이전트에 동일한 정보를 제공하고, `wails_view_check`은 이를 검증합니다.

Constructor의 캔버스는 노드를 정지 상태로 표시하므로 모션이 편집을 방해하지 않으며, 저장할 때 `motion` 키를 유지합니다. Inspector에는 Enter와 Exit가 있는 Motion 탭이 있으며, Play를 사용하면 파일을 변경하지 않고 캔버스에서 두 모션을 모두 확인할 수 있습니다. `wails3 shot`와 `wails_view_shot`는 모션이 끝나는 위치를 보여 줍니다. 모션 줄이기는 [Go에서](/experimental/fluidui/motion/#reduced-motion)와 동일하게 작동합니다.

`wails3 edit eject`은 모션을 `WithMotion` 및 `WithAnimationPreset` 형태의 Go 코드로 작성하고, 페이지 노드는 장면의 쌍을 명시한 `fluidui.Pages` 형태로 작성합니다. 모프 상태에는 무엇이 변경되는지 지정하는 Go 코드가 필요하므로, 상태 이름이 적힌 `TODO`을 남깁니다.

뷰에서는 `blur` 및 `brightness` 같은 필터에 애니메이션을 적용할 수 있으며, 위에서 설명한 `wipe` 효과도 사용할 수 있습니다. 텍스트 모션, `WithWipe`, variants, dragging, timelines, particles, glass, shaders는 Go에서만 사용할 수 있습니다. `go-element` 노드를 사용하면 이 중 무엇이든 뷰에 넣을 수 있습니다. 프로젝트의 `AGENTS.md`에 있는 뷰 가이드를 참조하세요.

다음: [스크린샷 및 AI 에이전트](/experimental/fluidui/agents/).
