---
title: "在屏幕之间切换"
description: "FluidUI 中的场景过渡：页面切换时，一个页面上的组件飞向下一页中与之对应的组件；系统会为你提供建议，也可在 Constructor 中进行调整"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

当用户在侧边栏中选择另一项时，屏幕会随之变化。场景过渡会将这种变化连成一个动作：首页上的卡片放大为所打开页面的页眉，标题在原位变为新标题，而只存在于其中一个页面上的内容则淡出或滑开。应用中除了显示的页面以外，其他内容都不会改变。

@image{src="/assets/guides/motion/scene.gif" alt="一个带侧边栏的应用：选择 Projects 时，Recent 项目卡片放大为 Projects 页面的页眉，同时标题发生变化；选择 Home 时，它又缩回原状" expand}

## 添加场景过渡

为`fluidui.Pages`设置场景。同一事物在两个页面上的组件会从一个页面飞向另一个页面：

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

这里，两张卡片具有相同的`SceneKey`，因此配成一对；两个标题则通过 ID 配对。从`home-title`和`projects-title`中去掉页面名称后，两者都会变为`-title`。统计信息只存在于首页，因此会随首页一起离开，并按`Effect`的设置滑出。

## 如何查找配对

一个配对由两个组件组成，而绝不是恰好显示相同文本的两段文字：

1. 每个页面上具有相同的`SceneKey`。
2. 否则，组件类型必须相同，并且以单词为单位从各自 ID 中去掉所在页面的名称后，两个 ID 必须匹配：在`home`页面上，`home-title`与`projects`页面上的`projects-title`匹配，而`card`没有匹配项。

位于飞行组件内部的组件会随其一起移动，不会自行形成配对。如果某个组件容纳了页面上的全部内容，例如包围所有内容的一列，则该组件就是页面本身，因此改由其内部组件进行配对。`UI.SuggestSceneLinks`会列出找到的配对，`UI.SceneLinks`则会列出应用你的更改后的配对。

Views 和 Constructor 会将节点命名为`card_1`和`heading_2`，这些名称不包含所在页面的信息，因此视图会自行建议配对。请参阅[在视图和 Constructor 中使用](#-constructor-)。

## 配对如何移动

配对的两半会绘制在页面上方，位于一个从前者原来的位置移动到后者所在位置的框架中。框架移动时，两半各自进行绘制：组件的旧形态会在过渡进行到一半时淡出，其新形态紧随其后淡入；标题则会在整个场景期间交叉过渡为新标题。离开的页面会保持原位、脱离布局且不接收输入，直至场景结束；进入的页面会立即激活，并在移入时即可接收点击。

`Fit`指定每一半如何填充移动框架：

| 适配方式 | 作用 |
| --- | --- |
| `SceneFitAuto` | 文本保持大小并移动；变化很小的形状会拉伸；其他内容均缩放至框架宽度 |
| `SceneFitStretch` | 精确填满框架 |
| `SceneFitWidth` | 缩放至框架宽度并保持形状 |
| `SceneFitPosition` | 保持大小，仅进行移动 |

`Fade`指定两半如何交替。使用`SceneFadeThrough`时，旧形态会在过渡进行到一半时消失，新形态紧随其后出现，因此卡片的旧内容绝不会显示在新内容之上。`SceneFadeAcross`会在整个场景期间让两者均匀交叉过渡，使一个在整个移动过程中逐渐变为另一个。默认值`SceneFadeAuto`会通过淡出再淡入来过渡，并对一对文本使用交叉过渡。

## 调整场景过渡

每项建议都可以更改。`Links`可以关闭或添加配对，也可以为配对单独设置适配方式、淡化效果、延迟或时序。`Parts`可以为组件单独设置带延迟的入场效果，让多个组件依次进入：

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

链接可按任一顺序指定配对，并同时用于两个方向。离开页面上的元素会反向播放其入场效果。`SceneBetween(a, b, scene)`可为两个特定页面单独设置场景，以取代`Scene`的场景。

`Angle`表示新页面进入的方向，其中0表示右侧，90表示下方；返回较早的页面时方向会反转，因此侧边栏中位置较低的项目从下方进入，位置较高的项目从上方进入。

## 播放期间

如果在场景结束前选择另一个页面，下一个场景会从屏幕上的当前状态开始。直接返回时，场景会反向播放，不会发生任何跳变。启用减少动态效果后，页面会立即切换。场景结束后，不会有任何内容继续运行，窗口会进入休眠。

对于子项为页面的任意容器，`UI.ShowScene`的作用与`Pages`相同；`UI.SeekScene`可将场景停留在某一时刻，就像 Constructor 的拖动条一样。

## 在视图和 Constructor 中使用

视图中有一个与`pages`节点相同的对象，其`value`绑定通过页面的 ID 或名称指定页面，其`motion.scene`则是此场景。系统会根据文件建议配对：首先匹配相同的`sceneKey`，然后匹配相同的项目组件，最后匹配在每个页面上同类组件中处于相同位置的同一目录组件，例如每个页面的第一个标题或第二张卡片。文件只保留对这些建议所做的更改。请参阅[视图中的动态效果](/experimental/fluidui/motion/views/#pages-and-scenes)。

在 Constructor 中，选择页面节点并打开**动态效果**。其中的**场景**部分会显示系统为两个页面建议的配对；**播放**和**返回**会在画布上运行场景。拖动条可将场景停留在某一时刻。每个配对都有开关、适配方式、淡化效果和延迟；你可以从每个页面各选一个组件来添加配对，也可以为任意组件单独设置入场效果。在页面上选择一个组件后，其“动态效果”选项卡会显示它将飞向哪个组件，并可接收场景键。

下一篇：[文本动态效果、粒子与玻璃效果](/experimental/fluidui/motion/text-and-effects/)。
