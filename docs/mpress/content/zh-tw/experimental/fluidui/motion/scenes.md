---
title: "在畫面之間移動"
description: "FluidUI 中的場景轉場：頁面切換時，一個頁面上的元件會飛向下一個頁面上對應的元件；系統會提供建議，並可在 Constructor 中微調"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

當使用者在側邊欄選取另一個項目時，畫面會隨之切換。場景轉場會讓這項變化成為一段連貫的動態效果：首頁上的卡片放大為所開啟頁面的頁首，標題在原位變成新標題，而僅出現在其中一個頁面上的內容則淡出或滑開。應用程式中除了顯示的頁面以外，其他內容都不會改變。

@image{src="/assets/guides/motion/scene.gif" alt="側邊欄應用程式：選取 Projects 時，Recent 專案卡片會放大為 Projects 頁面的頁首，同時標題也會改變；選取 Home 時則會縮回原狀" expand}

## 新增場景轉場

為`fluidui.Pages`指定場景。在兩個頁面上代表相同事物的元件會從一頁飛向另一頁：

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

此處兩張卡片具有相同的`SceneKey`，因此會配成一對；標題則依其 ID 配對。從`home-title`和`projects-title`中移除頁面名稱後，兩者都會成為`-title`。統計資料只存在於首頁，因此會隨首頁離開，並按照`Effect`的設定滑出。

## 如何尋找配對

一個配對由兩個元件組成，絕不會只是兩段碰巧內容相同的文字：

1. 各頁面上具有相同的`SceneKey`。
2. 否則，會配對相同類型且從 ID 中移除各自頁面名稱這個單字後 ID 相符的元件：在`home`頁面上，`home-title`會與`projects`上的`projects-title`配對，而`card`不會與任何元件配對。

位於飛行元件內的元件會隨其移動，不會自行成為配對。若某個元件包含頁面的全部內容，例如包住所有內容的欄，該元件就視為頁面，因此會改為配對其內部的元件。`UI.SuggestSceneLinks`會列出找到的配對，`UI.SceneLinks`則會列出套用變更後的配對。

Views 和 Constructor 會將節點命名為`card_1`和`heading_2`；這些名稱不會指出節點所在的頁面，因此 view 會自行建議配對。請參閱[Views 和 Constructor 中的設定](#views--constructor-)。

## 配對如何移動

配對的兩半會繪製在頁面上方，置於一個從其中一半原本的位置移至另一半所在位置的框架中。框架移動時，兩半各自繪製：元件的舊狀態會在行程過半前淡出，新狀態則緊接著淡入；標題則會在整段場景期間交疊轉換為新標題。離開中的頁面會留在原位、脫離版面配置且不接受輸入，直到場景結束；進入中的頁面則會立即啟用，並在進場時接受點擊。

`Fit`指定每一半如何填入移動中的框架：

| 適應方式 | 作用 |
| --- | --- |
| `SceneFitAuto` | 文字維持大小並移動；變化極小的形狀會拉伸；其他內容則縮放至框架寬度 |
| `SceneFitStretch` | 完全填滿框架 |
| `SceneFitWidth` | 縮放至框架寬度並保持形狀 |
| `SceneFitPosition` | 維持大小，只進行移動 |

`Fade`指定兩半如何交接。使用`SceneFadeThrough`時，舊的一半會在行程過半前消失，新的一半緊接著出現，因此卡片的舊內容絕不會疊在新內容上。`SceneFadeAcross`會讓兩者在整段場景中均勻交疊轉換，使其中一個在整段移動期間逐漸變成另一個。預設值`SceneFadeAuto`會先淡出再淡入，並讓一對文字交疊轉換。

## 微調場景轉場

每項建議都可調整。`Links`可停用或新增配對，也可為配對個別設定適應方式、淡化效果、延遲或時間控制。`Parts`可為元件設定個別的進場效果和延遲，讓多個元件依序進場：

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

連結無論以哪一種順序指定配對都可以，且雙向皆適用。離開中頁面上的部分會反向播放其進場效果。`SceneBetween(a, b, scene)`可為指定的兩個頁面設定專屬場景，以取代`Scene`的場景。

`Angle`是新頁面的進場方向，其中0代表右側，90代表下方；返回先前的頁面時方向會反轉，因此側邊欄中較下方的項目會從下方進場，較上方的項目則從上方進場。

## 播放期間

如果在場景結束前選取另一個頁面，下一段場景會從當時畫面上的狀態開始。直接返回時會反向播放，不會有任何內容突然跳動。啟用減少動態效果時，頁面會立即切換。場景結束後不會留下任何執行中的項目，視窗也會進入休眠。

對於任何以頁面為子項目的容器，`UI.ShowScene`可執行與`Pages`相同的操作；`UI.SeekScene`則可將場景停在某個時間點，就像 Constructor 的拖曳列一樣。

## Views 和 Constructor 中的設定

View 中有一個與`pages`節點相同的項目，其`value`繫結會以頁面的 ID 或名稱指定頁面，而其`motion.scene`就是這個場景。系統會根據檔案建議配對：先比對相同的`sceneKey`，再比對相同的專案元件，最後比對各頁面上同類元件中位於相同位置的相同目錄元件，例如各頁面的第一個標題或第二張卡片。檔案只會保留對這些建議所做的變更。請參閱[Views 中的動態效果](/experimental/fluidui/motion/views/#pages-and-scenes)。

在 Constructor 中，選取 pages 節點並開啟**Motion**。其中的**Scene**區段會顯示系統為兩個頁面建議的配對，而**Play**和**Back**會在畫布上執行場景。拖曳列可將場景停在某個時間點。每個配對都有開關、適應方式、淡化效果和延遲；你可以從各頁面上的一個元件新增配對，也可以為任何元件設定個別的進場效果。在頁面上選取元件後，其 Motion 分頁會指出它將飛向哪個元件，並接受場景鍵。

下一篇：[文字動態、粒子與玻璃效果](/experimental/fluidui/motion/text-and-effects/)。
