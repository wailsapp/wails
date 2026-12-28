---
title: "画面間の移動"
description: "FluidUI のシーントランジション：ページが切り替わると、あるページのコンポーネントが次のページの対応するコンポーネントへ飛ぶように移動します。候補は自動的に提示され、Constructor で調整できます"
slug: "experimental/fluidui/motion/scenes"
sourcePath: "experimental/fluidui/motion/scenes.md"
---

サイドバーで別の項目を選ぶと、画面が切り替わります。シーントランジションを使うと、この切り替えが一続きの動きになります。ホームページのカードは、開いたページのヘッダーへと拡大し、タイトルはその場で新しいタイトルに変わり、一方のページにしかない要素はフェードまたはスライドして退きます。アプリケーション内では、表示されるページ以外は何も変わりません。

@image{src="/assets/guides/motion/scene.gif" alt="サイドバーを持つアプリ：Projects を選ぶと、Recent プロジェクトカードが Projects ページのヘッダーへ拡大しながらタイトルが変わり、Home を選ぶと元の大きさに縮小する" expand}

## 追加する

`fluidui.Pages` にシーンを設定します。2 つのページで同じものを表すコンポーネントは、一方からもう一方へ飛ぶように移動します。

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

ここでは、2 つのカードは同じ `SceneKey` を持つためペアになり、タイトルは ID によってペアになります。`home-title` と `projects-title` からページ名を取り除くと、どちらも `-title` になります。統計情報はホームページにしかないため、ホームページとともに退場し、`Effect` の指定どおりにスライドします。

## ペアの見つけ方

ペアになるのは 2 つのコンポーネントであり、たまたま同じ内容を示す 2 つのテキストではありません。

1. 各ページで同じ `SceneKey` を持つもの。
2. それ以外では、各ページの名前を単語として ID から取り除いたときに ID が一致する、同じ種類のコンポーネント。たとえば、ページ `home` 上の `home-title` は `projects` 上の `projects-title` と一致しますが、`card` はどれとも一致しません。

飛ぶように移動するコンポーネント内のコンポーネントは、それと一緒に移動し、独立したペアにはなりません。すべてを囲む列のように、そのページの全内容を保持するコンポーネントはページ自体と見なされるため、代わりにその中のコンポーネントがペアになります。`UI.SuggestSceneLinks` には見つかったペアが表示され、`UI.SceneLinks` には変更を適用したペアが表示されます。

Views と Constructor では、ノードに `card_1` や `heading_2` という名前を付けます。これらの名前からは所属するページが分からないため、ビューは独自にペアを提案します。[ビューと Constructor での使用](#-constructor-)を参照してください。

## ペアの動き方

ペアの両側はページより手前に描画され、一方があった位置からもう一方がある位置へ移動するフレーム内に配置されます。フレームが移動する間、それぞれが自身を描画します。コンポーネントの古い状態は中間点までにフェードアウトし、そのすぐ後から新しい状態が現れます。タイトルはシーン全体を通して新しいタイトルへクロスフェードします。離れるページはシーンが終わるまで元の位置に留まりますが、レイアウトからは外れ、入力を受け付けません。入ってくるページはすぐに操作可能になり、到着しながらクリックを受け付けます。

`Fit` は、それぞれの側が移動するフレームをどのように満たすかを指定します。

| フィット | 動作 |
| --- | --- |
| `SceneFitAuto` | テキストはサイズを保ったまま移動します。形状の変化がごくわずかなものは伸縮し、それ以外はフレームの幅に合わせて拡大縮小します |
| `SceneFitStretch` | フレーム全体を正確に満たします |
| `SceneFitWidth` | 形状を保ったまま、フレームの幅に合わせて拡大縮小します |
| `SceneFitPosition` | サイズを保ったまま移動だけします |

`Fade` は、両側がどのように入れ替わるかを指定します。`SceneFadeThrough` では、古い側が中間点までに消え、そのすぐ後から新しい側が現れるため、カードの古い内容が新しい内容の上に表示されることはありません。`SceneFadeAcross` では、シーン全体を通して両側が均等にクロスフェードするため、移動している間を通して一方がもう一方へ変化します。デフォルトの `SceneFadeAuto` はフェードで切り替え、テキストのペアはクロスフェードします。

## 調整する

提案された設定はすべて変更できます。`Links` では、ペアを無効化または追加したり、ペアごとにフィット、フェード、遅延、タイミングを設定したりできます。`Parts` では、コンポーネントごとに遅延付きの独自の登場動作を設定できるため、複数のコンポーネントを順番に登場させられます。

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

リンクでは、ペアをどちらの順序で指定しても、両方向で機能します。離れるページ上の要素は、その登場動作を逆向きに再生します。`SceneBetween(a, b, scene)` を使うと、特定の 2 ページに `Scene` のシーンとは別の独自シーンを設定できます。

`Angle` は新しいページが入ってくる方向です。0 は右、90 は下を表します。前のページへ戻るときは方向が反転するため、サイドバーの下側の項目は下から、上側の項目は上から入ってきます。

## 再生中の動作

シーンが終わる前に別のページを選ぶと、次のシーンはその時点で画面に表示されている状態から始まります。直前のページへそのまま戻ると動きが反転し、要素が飛ぶように不連続に移動することはありません。視差効果を減らす設定では、ページは即座に切り替わります。終了後に実行中の処理は残らず、ウィンドウは休止状態になります。

`UI.ShowScene` は、子要素がページである任意のコンテナに対して `Pages` と同じ処理を行います。`UI.SeekScene` は、Constructor のスクラブバーと同様に、シーンを特定の時点で停止させます。

## ビューと Constructor での使用

ビューには `pages` ノードに相当するものがあります。その `value` バインディングは ID または名前でページを指定し、`motion.scene` がこのシーンになります。ペアはファイルから提案されます。まず同じ `sceneKey`、次に同じプロジェクトコンポーネント、続いて各ページで同じ種類の要素内の同じ位置にある同じカタログコンポーネントが対象になります。たとえば、各ページの最初の見出しや 2 番目のカードです。ファイルには、提案を変更する内容だけが保持されます。[ビューでのモーション](/experimental/fluidui/motion/views/#pages-and-scenes)を参照してください。

Constructor でページノードを選択し、**モーション**を開きます。その **シーン**セクションには、2 つのページ間で提案されたペアが表示され、**再生**と **戻る**を使ってキャンバス上でシーンを実行できます。スクラブバーを使うと、シーンを特定の時点で停止できます。各ペアにはスイッチ、フィット、フェード、遅延があり、各ページのコンポーネントを 1 つずつ選んでペアを追加できます。また、任意のコンポーネントに独自の登場動作を設定できます。ページ上のコンポーネントを選択すると、その「モーション」タブに移動先が表示され、シーンキーを指定できます。

次へ：[テキストモーション、パーティクル、ガラス](/experimental/fluidui/motion/text-and-effects/)。
