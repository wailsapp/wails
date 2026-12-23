---
title: "화면 간 이동"
description: "FluidUI의 장면 전환: 페이지가 바뀔 때 한 페이지의 컴포넌트가 다음 페이지의 대응 컴포넌트로 날아가며, 자동으로 제안되고 Constructor에서 조정할 수 있습니다"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

사용자가 사이드바에서 다른 항목을 선택하면 화면이 바뀝니다. 장면 전환은 이 변화를 하나의 움직임으로 만듭니다. 홈 페이지의 카드는 열리는 페이지의 헤더로 커지고, 제목은 그 자리에서 새 제목으로 바뀌며, 한쪽 페이지에만 있는 요소는 페이드되거나 미끄러져 사라집니다. 애플리케이션에서는 표시되는 페이지만 바뀝니다.

@image{src="/assets/guides/motion/scene.gif" alt="사이드바가 있는 앱: Projects를 선택하면 Recent 프로젝트 카드가 Projects 페이지의 헤더로 커지면서 제목이 바뀌고, Home을 선택하면 다시 원래 크기로 줄어듭니다" expand}

## 장면 전환 추가하기

`fluidui.Pages`에 장면을 지정하세요. 두 페이지에서 같은 대상을 나타내는 컴포넌트는 한쪽에서 다른 쪽으로 날아갑니다.

<!-- compile: scenes -->
```go
func scenes() fluidui.Element {
	nav := fluidui.NewNav("home")
	stat := func(id, caption, value string) fluidui.Element {
		return fluidui.Card(fluidui.Text(caption).ID(id+"-caption").Muted(), fluidui.Text(value).ID(id+"-value").FontSize(26).Weight(700)).ID(id).Grow(1)
	}
	home := fluidui.FlexColumn(
		fluidui.Text("Good morning").ID("home-title").FontSize(28).Weight(700),
		fluidui.FlexRow(stat("visits", "Visits", "1,204"), stat("signups", "Sign-ups", "87")).ID("home-stats").Gap(12),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("recent-name").Weight(600)).ID("recent").Width(fluidui.Px(280)).SceneKey("project"),
	).ID("home-body").Gap(16)
	projects := fluidui.FlexColumn(
		fluidui.Text("Projects").ID("projects-title").FontSize(28).Weight(700),
		fluidui.Card(fluidui.Text("FluidUI redesign").ID("open-name").FontSize(24).Weight(700)).ID("open").SceneKey("project"),
	).ID("projects-body").Gap(16)
	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items:  []fluidui.SidebarItem{{Value: "home", Text: "Home"}, {Value: "projects", Text: "Projects"}},
			Active: "home",
		}).ID("sidebar").BindValue(nav),
		fluidui.Pages(nav).ID("pages").
			Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide, Angle: 90, Timing: fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut}}).
			Page("home", home).
			Page("projects", projects),
	).ID("scene-app").Fill()
}
```

여기서는 두 카드의 `SceneKey`이 같으므로 서로 짝을 이루고, 제목은 ID를 기준으로 짝을 이룹니다. `home-title`과 `projects-title`에서 페이지 이름을 제거하면 둘 다 `-title`이 됩니다. 통계는 홈 페이지에만 있으므로 홈 페이지와 함께 사라지며, `Effect`에 지정된 방식으로 미끄러집니다.

## 짝을 찾는 방법

짝은 두 컴포넌트로 구성됩니다. 우연히 같은 내용을 표시하는 두 텍스트 조각은 짝이 아닙니다.

1. 각 페이지에서 `SceneKey`이 같은 컴포넌트입니다.
2. 그렇지 않으면, 각 ID에서 페이지 이름을 하나의 단어로 제거했을 때 ID가 일치하는 같은 종류의 컴포넌트가 짝을 이룹니다. `home` 페이지의 `home-title`은 `projects`의 `projects-title`과 일치하지만, `card`과 일치하는 것은 없습니다.

날아가는 컴포넌트 안의 컴포넌트는 함께 이동하며, 별도의 짝을 이루지 않습니다. 모든 요소를 둘러싼 열처럼 페이지의 모든 내용을 담는 컴포넌트는 페이지 자체로 간주되므로 그 안의 요소가 대신 짝을 이룹니다. `UI.SuggestSceneLinks`에는 찾은 결과가 표시되고, `UI.SceneLinks`에는 변경 사항을 적용한 결과가 표시됩니다.

Views와 Constructor에서는 노드 이름을 `card_1` 및 `heading_2`으로 지정하는데, 이 이름에는 노드가 속한 페이지에 관한 정보가 없으므로 view가 자체적으로 짝을 제안합니다. [Views와 Constructor에서](#views-constructor)를 참조하세요.

## 짝이 움직이는 방법

짝의 두 부분은 페이지 위에 그려지며, 한쪽이 있던 위치에서 다른 쪽이 있는 위치로 이동하는 프레임 안에 배치됩니다. 프레임이 이동하는 동안 각 부분이 자체적으로 그려집니다. 컴포넌트의 이전 모습은 절반 지점까지 페이드 아웃되고 새 모습은 바로 뒤이어 나타나며, 제목은 장면 전체에 걸쳐 새 제목으로 전환됩니다. 떠나는 페이지는 장면이 끝날 때까지 기존 위치에 유지되지만 레이아웃에서는 제외되고 입력을 받지 않습니다. 들어오는 페이지는 즉시 활성화되며 나타나는 동안에도 클릭을 받습니다.

`Fit`은 각 부분이 움직이는 프레임을 채우는 방식을 지정합니다.

| 맞춤 | 동작 |
| --- | --- |
| `SceneFitAuto` | 텍스트는 크기를 유지한 채 이동하고, 거의 변하지 않는 도형은 늘어나며, 그 밖의 요소는 프레임 너비에 맞게 크기가 조정됩니다 |
| `SceneFitStretch` | 프레임을 정확히 채웁니다 |
| `SceneFitWidth` | 형태를 유지하면서 프레임 너비에 맞게 크기가 조정됩니다 |
| `SceneFitPosition` | 크기를 유지한 채 이동만 합니다 |

`Fade`은 두 부분이 교체되는 방식을 지정합니다. `SceneFadeThrough`에서는 이전 부분이 절반 지점까지 사라지고 새 부분이 바로 뒤이어 나타나므로, 카드의 이전 내용이 새 내용 위에 표시되지 않습니다. `SceneFadeAcross`에서는 장면 전체에 걸쳐 두 부분이 균등하게 교차하므로 이동하는 동안 한쪽이 다른 쪽으로 바뀝니다. 기본값인 `SceneFadeAuto`은 중간에 페이드 전환하며, 텍스트 짝은 서로 교차시킵니다.

## 조정하기

제안된 모든 항목을 변경할 수 있습니다. `Links`으로 짝을 끄거나 추가하고, 짝마다 자체 맞춤, 페이드, 지연 또는 타이밍을 지정할 수 있습니다. `Parts`으로 컴포넌트에 지연이 포함된 자체 등장 효과를 지정하여 여러 컴포넌트가 차례로 나타나게 할 수 있습니다.

<!-- compile: tuned -->
```go
func tuned() fluidui.Element {
	nav := fluidui.NewNav("list")
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Button("List").ID("show-list").OnClick(func() { nav.Set("list") }),
			fluidui.Button("Detail").ID("show-detail").OnClick(func() { nav.Set("detail") }),
		).ID("tuned-switch").Gap(8),
		fluidui.Pages(nav).ID("tuned").
			Scene(fluidui.SceneTransition{
				Effect: fluidui.TransitionFade,
				Links: []fluidui.SceneLink{
					{From: "list-title", To: "detail-title", Off: true},
					{From: "row-photo", To: "hero", Fit: fluidui.SceneFitStretch, Fade: fluidui.SceneFadeThrough},
				},
				Parts: []fluidui.ScenePart{
					{ID: "detail-text", Effect: fluidui.TransitionSlide, Delay: .1},
					{ID: "detail-actions", Effect: fluidui.TransitionSlide, Delay: .2},
				},
			}).
			Page("list", fluidui.FlexColumn(
				fluidui.Text("Photos").ID("list-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("row-caption")).ID("row-photo").Size(160, 90),
			).ID("list-body").Gap(12)).
			Page("detail", fluidui.FlexColumn(
				fluidui.Text("Harbour at dawn").ID("detail-title").FontSize(24),
				fluidui.Card(fluidui.Text("Harbour at dawn").ID("hero-caption")).ID("hero").Height(fluidui.Px(240)),
				fluidui.Text("Taken on the first morning.").ID("detail-text"),
				fluidui.Button("Share").ID("detail-actions"),
			).ID("detail-body").Gap(12)),
	).ID("tuned-app").Gap(12)
}
```

링크에는 짝을 어느 방향으로든 지정할 수 있으며, 하나의 링크가 양방향에 모두 사용됩니다. 떠나는 페이지의 요소는 등장 효과를 역방향으로 재생합니다. `SceneBetween(a, b, scene)`은 두 특정 페이지에 `Scene`의 장면 대신 사용할 별도의 장면을 지정합니다.

`Angle`은 새 페이지가 들어오는 방향입니다. 0은 오른쪽, 90은 아래쪽을 나타냅니다. 이전 페이지로 돌아갈 때는 방향이 반전되므로 사이드바의 아래쪽 항목은 아래에서, 위쪽 항목은 위에서 들어옵니다.

## 재생 중 동작

장면이 끝나기 전에 다른 페이지를 선택하면 다음 장면은 현재 화면에 표시된 상태에서 시작합니다. 곧바로 이전 페이지로 돌아가면 움직임이 반전되며, 어떤 요소도 갑자기 이동하지 않습니다. 동작 줄이기를 사용하면 페이지가 즉시 바뀝니다. 장면이 끝나면 실행 중인 작업이 남지 않으며 창은 절전 상태가 됩니다.

`UI.ShowScene`은 자식이 페이지인 모든 컨테이너에서 `Pages`과 같은 작업을 수행하며, `UI.SeekScene`은 Constructor의 스크럽 막대처럼 장면을 특정 시점에 고정합니다.

## Views와 Constructor에서

view에는 `pages` 노드와 동일한 요소가 있습니다. 이 요소의 `value` 바인딩은 ID 또는 이름으로 페이지를 지정하고, `motion.scene`은 이 장면을 나타냅니다. 파일을 바탕으로 먼저 `sceneKey`이 같은 컴포넌트, 그다음 동일한 프로젝트 컴포넌트, 마지막으로 각 페이지에서 같은 종류 중 동일한 위치에 있는 동일한 카탈로그 컴포넌트가 짝으로 제안됩니다. 예를 들면 각 페이지의 첫 번째 제목이나 두 번째 카드입니다. 파일에는 이러한 제안을 변경하는 내용만 저장됩니다. [Views의 모션](/experimental/fluidui/motion/views/#pages-and-scenes)을 참조하세요.

Constructor에서 pages 노드를 선택하고 **Motion**을 여세요. **Scene** 섹션에는 두 페이지 사이에서 제안된 짝이 표시되며, **Play**와 **Back**을 사용하면 캔버스에서 장면이 실행됩니다. 스크럽 막대는 장면을 특정 시점에 고정합니다. 각 짝에는 스위치, 맞춤, 페이드 및 지연이 있습니다. 각 페이지의 컴포넌트를 하나씩 선택하여 짝을 추가할 수 있고, 모든 컴포넌트에 자체 등장 효과를 지정할 수 있습니다. 페이지에서 컴포넌트를 선택하면 해당 컴포넌트의 Motion 탭에 어느 컴포넌트로 날아가는지가 표시되며, 장면 키를 입력할 수 있습니다.

다음: [텍스트 모션, 파티클 및 글라스](/experimental/fluidui/motion/text-and-effects/).
