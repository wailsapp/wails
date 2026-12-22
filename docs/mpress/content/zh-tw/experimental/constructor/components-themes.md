---
title: "元件與主題"
description: "從檢視建立自己的元件與主題。"
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## 建立自己的元件

元件是組合其他元件的檔案。若要在 Constructor 中建立元件，請開啟 Inspector 的**Project**分頁，然後選擇**New component…**。元件會在設計旁開啟；之後可在同一分頁中使用**Edit stat-tile**再次開啟。或者，在終端機中執行：

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="New component 的第一步：從空白開始、複製現有元件，或請代理程式建立元件" expand}

```sh
wails3 edit new component stat-tile
```

### 編寫元件檔案

將`views/components/stat-tile.component.json`中的所有內容替換為以下內容，然後儲存：

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### 在檢視中使用元件

像加入任何其他元件一樣，將它加入檢視的`children`清單。你可以直接設定`value`或將其繫結；該繫結會套用至每個名稱恰好為`{value}`的內部屬性：

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

儲存後，它會立即出現，並加入 Constructor 的 Library 中的 Project 類別。由於它只使用標準控制項，因此適用於所有主題。`{ "type": "slot" }`節點會標示子項目的放置位置。若要在另一個專案中重複使用，請複製該檔案。

### 元件事件

即使還沒有任何 Go 程式碼，元件事件也能運作。`events`會宣告`press`，按鈕則透過`{press}`引發該事件。按下 Open 後，Console 中會出現`component event`。準備好後，使用`"events": { "press": "preferences.tap" }`將它連接至動作；或者在`main.go`中的`LoadView`之後加入以下內容，以監聽每個元件：

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### 在執行期間加入元件

元件是資料，因此應用程式在執行期間也能從任何來源接收元件，例如使用者選擇的檔案或伺服器的回應。在`main.go`中，假設已有`bindings`，且`data`以`[]byte`形式保存元件檔案的內容：

```go
err := bindings.RegisterComponent("stat-tile", data)
```

此後，它就會像任何其他元件一樣運作，使用它的已開啟檢視也會重新繪製。這也適用於已建置的應用程式，外掛程式或 LLM 正是以此方式為應用程式加入元件。

## 建立自己的主題

### 比較內建外觀

有兩種內建外觀：`borealis`和`australis`。若要比較兩者，請在 Inspector 的**Project**分頁中，從**Look**下方選擇其中一種。畫布會立即變更，而 Constructor 本身的面板會維持原樣。按下**Save all**，將設定寫入檢視檔案，執行中的應用程式也會隨之變更。若要手動設定，請在檢視頂端使用`theme.family`。淺色與深色外觀會平順轉換：請在執行中的應用程式中試用**Appearance**。

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="Inspector 的 Project 分頁：外觀、主題的主要色彩與圓角半徑，以及新增檢視、元件和主題的功能" expand}

### 編寫自己的主題

若要建立自訂主題，請在「專案」分頁中選擇**新增主題…**，這會開啟設計旁的檔案；您也可以自行建立主題檔案。在 Go 中，`skins.ParseTheme`會讀取相同的格式，而`window.Theme`則接受其傳回的內容。若要從終端機建立檔案：

```sh
wails3 edit new theme brand
```

將`views/themes/brand.theme.json`中的所有內容替換為以下內容：

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### 套用主題

在 Look 下方選擇**Brand**，或在檢視中設定`"theme": { "family": "brand" }`，然後儲存。每個控制項都會套用該主題，因為主題會變更相同的小工具，而不是將其替換。若權杖拼寫錯誤，系統會回報錯誤，並列出可用的名稱。

應用程式也可以在執行期間變更主題，例如在設定畫面中，對已載入的檢視使用`page.SetFamily("brand")`。控制項會保留其狀態。

下一步：[與 AI 代理程式協作](/experimental/constructor/agents/)。
