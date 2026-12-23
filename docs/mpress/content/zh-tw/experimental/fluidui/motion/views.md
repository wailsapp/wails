---
title: "檢視中的動態效果"
description: "為 FluidUI JSON 檢視加入進場、退場、懸停、預設、特效與變形狀態"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

檢視檔案不需要 Go，就能完成本指南中的大部分操作。任何節點都可以有 `motion` 鍵，讓同一批小工具獲得與 Go 相同的 `MotionSpec`、元件轉場與變形狀態。它會像檔案的其餘部分一樣，在應用程式執行時重新載入。

## 進場與退場

`enter` 指定節點如何進入檢視，`exit` 則指定如何離開。兩者都可指定 `preset` 中任一個 97 動畫，並分別設定以秒為單位的 `duration` 和 `delay`：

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

當 `visible` 繫結隱藏節點時，會播放 `exit`；再次顯示節點時，會重新播放進場動畫。

若省略時間，便由 `transition` 提供；若其中也未指定，則使用預設本身的時間。只有 `exit.delay` 指定時，退場才會等待。

除了使用預設，也可以用 `enter` 指定節點的起始狀態，並以 `exit` 指定結束狀態。動畫會在該狀態與節點的版面配置狀態之間播放：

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

`hover`、`tap` 和 `focus` 會在其值為 true 時套用。

下列屬性可以產生動畫：`opacity`、`x`、`y`、`xPercent`、`yPercent`、`scale`、`scaleX`、`scaleY`、`rotate`、`blur`、`brightness`、`saturation`、`contrast`、`grayscale` 和 `sepia`。

檔案也可以在 `enter` 和 `exit` 旁指定 `"preset": "fadeInUp"` 與 `"exitPreset": "fadeOutDown"`。這是表達相同內容的舊式寫法，目前仍然有效；下次在 Constructor 中編輯時，系統會將它移至新位置。

## 轉場

`transition` 接受以秒為單位的 `duration` 和 `delay`、`ease`，以及 `repeat`；其中 -1 會無限持續。它會為 `enter` 和 `exit` 未指定的部分，以及懸停、按壓、特效和狀態設定時間。若要使用彈簧，只需單獨設定 `spring`：`default`、`gentle`、`wobbly`、`stiff`、`slow`、`snappy` 或 `molasses`。

`ease` 可為 `linear`、`easeIn`、`easeOut`、`easeInOut`、`sineOut`、`sineInOut`、`cubicOut`、`cubicInOut`、`expoOut`、`circOut`、`backOut`、`elasticOut` 或 `bounceOut`。特效或狀態可使用 `linear`、`easeOut`、`easeInOut` 或彈簧來變化。

## 特效

`effect` 是[元件轉場](/experimental/fluidui/motion/transitions/)，會在 `visible` 繫結變更時播放，而節點仍會保留在版面配置中的位置。它可為 `fade`、`slide`、`scale`、`blur`、`wipe`、`iris`、`dissolve`、`pixelate`、`ripple` 或 `none`：

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

自訂著色器只能透過 Go 中的 `fluidui.TransitionShader` 使用。它是一段程式，而 `wails3 edit check` 沒有 GPU 可供編譯；此外，任何能寫入檔案的工具都能寫入檢視檔案。

## 狀態

`states` 為節點的各種外觀命名，`state` 則指定初始外觀。`state` 繫結會選擇其中一個，而變更會呈現為[變形](/experimental/fluidui/motion/morphing/)。狀態的 `style` 指定它與節點本身不同之處，使用與檔案其餘部分相同的樣式屬性；`parts` 則以相同方式設定其中的節點：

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

@image{src="/assets/guides/motion/view-morph.gif" alt="在兩個狀態之間變形的檢視" expand}

將 `Look fluidui.Property[string]` 加到檢視背後的 Go 型別，並將其設為 `large`，即可執行變形。空值代表起始狀態。在元件檔案內，狀態只能重新設定元件本身根節點的樣式，因為每次使用元件時，其中的節點都會重新命名。

## 頁面與場景

`pages` 節點每次只會顯示其中一個子節點，作為應用程式的各個畫面。它的 `value` 繫結會透過頁面的 ID 或名稱指定要顯示的頁面，因此繫結至相同屬性的切換群組或導覽選單頂層項目可在頁面之間切換。`motion.scene` 是[場景轉場](/experimental/fluidui/motion/scenes/)：它指定頁面的動作，以及兩個頁面上相符的節點如何從一頁飛往另一頁：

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

配對只會依據檔案內容推定，絕不依據節點本身的設定：先配對兩個具有相同 `motion.sceneKey` 的節點，再配對同一專案元件的兩個執行個體，最後配對兩個相同的目錄元件，前提是它們在各頁同類元件中的位置相同。此處的標題會配對，因為它們都是各頁的第一個標題；卡片也是如此。標題、卡片、影像、頭像、統計資料、圖表、表格、清單、進度列、徽章和圖示會依位置配對；版面配置和連續文字則不會。配對內的節點會隨配對一同移動。

檔案只保留會變更推定結果的內容。帶有 `"off": true` 的連結會排除一組配對，而連結兩個原本不會配對之節點的連結則會新增配對。連結也可以指定 `fit`（`stretch`、`width` 或 `position`）、`fade`（`through`，或使用 `across` 橫跨整個場景；文字預設會橫跨）、`delay` 和 `transition`。部件可為節點提供專屬進場效果：`effect`、`delay` 和 `transition`，並可像特效一樣設定 `distance`、`angle`、`scale` 和 `blur`。場景的 `effect` 可為 `fade`、`slide`、`scale`、`blur` 或 `none`；`noMorph` 則會排除推定的配對。

在 Constructor 中選取頁面節點，然後開啟**動態效果**，即可檢視及變更所有這些設定，並在畫布上播放。

## 檢查

`wails3 edit check` 會像驗證檔案其餘部分一樣驗證動態效果，並指出錯誤內容及您可能想表達的內容：

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` 會在 `motion` 下列印 `motion` 接受的內容：其鍵、屬性、預設、常用進場與退場效果、緩動、彈簧和特效。`wails3 mcp` 中的 `wails_view_catalog` 工具會向代理程式提供相同資訊，而 `wails_view_check` 會進行驗證。

Constructor 的畫布會顯示靜止狀態的節點，因此動態效果不會妨礙編輯，且儲存時會保留 `motion` 鍵。其 Inspector 中有一個 Motion 分頁，包含 Enter 和 Exit；Play 則會在不變更檔案的情況下，於畫布上同時顯示兩者。`wails3 shot` 和 `wails_view_shot` 會顯示動態效果結束的位置。減少動態效果的運作方式與[Go 中的方式](/experimental/fluidui/motion/#reduced-motion)相同。

`wails3 edit eject` 會將動態效果以 Go 寫成 `WithMotion` 和 `WithAnimationPreset`，並將頁面節點寫成 `fluidui.Pages`，其中會明確列出場景的配對。變形狀態需要以 Go 指定變更內容，因此它會留下列出這些狀態名稱的 `TODO`。

檢視可以為 `blur` 和 `brightness` 等濾鏡加上動畫，也支援上述的 `wipe` 效果。有些功能僅在 Go 中提供：文字動態效果、`WithWipe`、變體、拖曳、時間軸、粒子、玻璃和著色器。`go-element` 節點可以將其中任何一項放入檢視中：請參閱專案 `AGENTS.md` 中的檢視指南。

下一步：[螢幕截圖與 AI 代理程式](/experimental/fluidui/agents/)。
