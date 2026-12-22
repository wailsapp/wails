---
title: "教學：使用 AI 代理程式建置"
description: "將程式設計代理程式連線至 Wails，讓它建立應用程式、加入元件，並操作它所建置的內容。"
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

在本教學中，程式設計代理程式負責工作，而您在旁觀看。它會建立應用程式、查看繪製的內容、加入一個元件並使用三次，接著按下執行中應用程式裡的按鈕。後半段中，它會先以檔案形式，再於您觀看 Constructor 操作的同時，將元件加入由檢視組成的專案。

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="代理程式在本教學中建置的應用程式：三個圖塊上方有一個問候表單，三個圖塊均由同一元件建立" expand}

大約需要 20 分鐘。您需要：

- 依照[啟用方式](/experimental/fluidui/#turn-it-on)的說明，安裝並啟用 FluidUI 的`wails3`。`wails3 doctor`應能通過。
- 支援[MCP](https://modelcontextprotocol.io)的代理程式。此處的命令適用於[Claude Code](https://claude.com/claude-code)，並提供 Codex 以及任何讀取一般 JSON 設定之代理程式的對應命令。

## 三個伺服器

代理程式透過三個 MCP 伺服器存取 Wails。您將會用到這三個伺服器：

| 伺服器 | 啟動方式 | 代理程式透過它執行的工作 |
| --- | --- | --- |
| `wails3 mcp` | 由代理程式啟動 | 建立專案、繪製介面、編輯檢視、元件及資料檔案，以及進行建置 |
| 執行中的應用程式 | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | 查看小工具、點按和輸入、擷取螢幕截圖，以及讀取所發生的情況 |
| Constructor | 依序選擇**新增元件**和**要求代理程式建置元件** | 在您觀看時，於元件編輯器中逐步建置元件，每次只需一步即可復原 |

代理程式也會讀取每個新專案都具備的`AGENTS.md`。這是該類專案的指南，說明如何執行專案、小工具、狀態和元件的運作方式，以及各項工具的用途。旁邊的`CLAUDE.md`會將 Claude Code 導向該指南。

這些伺服器並非[LLM Control (MCP)](/guides/mcp-service/)伺服器；後者適用於使用`mcp`標記建置的 Web 應用程式。

## 1. 連線至`wails3 mcp`

### 新增伺服器

建立一個供代理程式使用的資料夾，並在其中新增伺服器：

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### 其他代理程式

若使用 Codex，請執行`codex mcp add wails -- wails3 mcp`。其他代理程式則使用以下設定：

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### 檢查連線

檢查是否能成功連線：

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### 運作範圍與權杖

代理程式會在其工作資料夾中啟動伺服器，而伺服器只能在該資料夾內運作。代理程式連線時所讀取的伺服器指示中包含權杖。代理程式每次使用會變更內容或啟動程序的工具時，都會以`token`傳送此權杖；僅讀取或繪製的工具則不需要。您不必複製權杖。

`claude mcp add`只會為目前資料夾保留伺服器。使用`--scope project`時，則會改為寫入`.mcp.json`，讓開啟該資料夾的所有人都能使用；之後 Claude Code 會將其列為「待核准」，直到您在該處啟動`claude`並核准為止。

## 2. 讓代理程式建立應用程式

### 要求建立應用程式

在`agent-apps`中啟動代理程式，並提出要求：

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### 代理程式呼叫的項目

觀察它呼叫的項目：

1. `wails_project_templates`會列出範本。標有`native`的範本由 GPU 繪製，不含 Web 前端。`fluid-starter`是空白範本，而六種版面配置（例如`fluid-sidebar`和`fluid-tray`）則會以已完成基本版面配置的應用程式架構開始。
2. 使用`name: pulse`和`template: fluid-starter`呼叫`wails_project_init`會建立`agent-apps/pulse`，並傳回其中的內容。
3. 它會讀取`pulse/AGENTS.md`和`main.go`，並使用自己的檔案工具變更`main.go`。整個介面都位於這一個檔案中。
4. `wails_project_shot`會建置應用程式並繪製第一個視窗，但不在螢幕上顯示視窗，然後傳回圖片。如果建置失敗，則改為傳回編譯器訊息，每則訊息都包含檔案與行號；代理程式會修正程式碼並重試。

### 視窗大小與圖片

起始範本的視窗大小為420乘220，快照只會顯示視窗容納得下的內容。代理程式在第一張圖片中可能會看到圖塊遭裁切或擠壓，並依照`AGENTS.md`的指示，提高`FluidUIWindowOptions`中的`Width`和`Height`。560乘300可容納表單和一列圖塊。圖片會依顯示器的縮放比例繪製：在 Retina Mac 上為1120乘600，在縮放比例為100% 的顯示器上則為560乘300。

如果它建立了 Web 應用程式，表示它選擇了預設範本。請明確指定`fluid-starter`。

## 3. 新增元件

### 要求進行變更

要求進行一項需要多次使用同一介面區塊的變更：

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Go 中的元件

在 Go 中，元件是傳回`Element`的函式。由於`AGENTS.md`示範了做法，代理程式會撰寫如下的函式：

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).ID(id+"-caption").FontSize(12).Muted(),
		fluidui.Text("").ID(id+"-value").BindText(value).FontSize(28).Weight(700),
	).ID(id).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).ID("tiles").Gap(12)
```

### 可重複使用的關鍵

它有兩項特性可供重複使用。由於 ID 在視窗中不得重複，內部的每個 ID 都會以傳入的 ID 開頭，因此第二個圖塊的數字 ID 是`signups-value`。此外，它會以`fluidui.Ref`接收值，因此可由屬性驅動。透過動作設定`revenue`後，圖塊便會隨之變更。`Grow(1).Basis(fluidui.Px(0))`讓三個圖塊平均分配該列的空間。

`wails_project_shot`會在寬度為560的視窗中顯示結果，也就是本頁頂端的圖片。在較窄的視窗中，「£3,420」會換行，代理程式因而會再次加寬視窗。

## 4. 讓代理程式操作執行中的應用程式

快照只是第一個影格。若要按下按鈕，代理程式需要讓應用程式持續執行，並具備可連線的回送位址。請在您自己的終端機中，於`agent-apps/pulse`內執行：

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### 連線至執行中的應用程式

視窗開啟後，日誌會顯示`View automation: http://127.0.0.1:8765/mcp`。請從`agent-apps`將該伺服器新增至代理程式：

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

若使用 Codex，請執行`codex mcp add app --url http://127.0.0.1:8765/mcp`。重新啟動代理程式，讓它看到新的伺服器，然後提出要求：

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### 代理程式執行的操作

它會呼叫`inspect`取得每個小工具的 ID 和位置，接著呼叫`input`，像使用者一樣點按欄位、輸入文字，再點按**問候**。`view_trace`會顯示這些操作所造成的結果：欄位的變更、按鈕的動作，以及問候語從「Who are you?」變為「Hello, Ada」。`screenshot`會傳回視窗顯示於螢幕上的目前狀態。

### 儲存時重新建置

每次儲存`main.go`時，都會在相同位址重新建置並啟動應用程式，且先前輸入的內容會恢復。如果工具在重新啟動期間失敗，代理程式會重試。若要查看代理程式的操作，請要求它先呼叫`show_input`；之後的螢幕截圖便會顯示其指標、點按位置及輸入的內容。

除非設定`WAILS_FLUIDUI_MCP`，否則不會有任何服務監聽，而且建置完成的應用程式無法提供此服務。

## 5. views 專案中的元件

由 views 組成的專案會在 JSON 檔案中描述其介面；Constructor 會編輯這些檔案，而執行中的應用程式會在檔案變更時重新繪製介面。在這類專案中，元件是`views/components/`中的檔案，並會列在 Constructor 的元件庫中。請提出以下要求：

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### 撰寫元件檔案

代理程式以`template: views-blank`呼叫`wails_project_init`、讀取說明元件檔案的新`AGENTS.md`，再使用`wails_view_write`寫入`views/components/stat-tile.component.json`：

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### 在 view 中使用元件

檔名就是新的型別，因此 view 會以`"type": "stat-tile"`使用它。代理程式在`views/home.view.json`中，將一列兩個元件加入頁面的`children`；這些項目位於`windows[0].root.children`，而具有零`flex-basis`的`flex-grow`會讓兩者平均分配該列：

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### 檢查結果

`wails_view_catalog`會列出 view 可使用的每一種型別，其中也包括新型別。每次寫入都會傳回`ok`及所有`problems`，指出發生問題的檔案、節點和屬性，代理程式會依其內容修正問題。`wails_view_shot`會繪製單一 view，並顯示繫結屬性的名稱。`wails_project_shot`則會使用實際值繪製整個應用程式。不需要重新建置；檔案一寫入，執行中的應用程式就會取得該元件。

## 6. 在觀看過程中讓代理程式於 Constructor 建置元件

如果想即時查看每項變更，並復原不滿意的變更，請讓代理程式在 Constructor 中工作：

1. 開啟專案：`wails3 constructor stats`。
2. 在元件庫中選擇**新增元件…**，接著選擇**請代理程式建置**，再選擇**下一步**。
3. 為元件命名（例如`trend-badge`），並說明用途：「以小型徽章顯示數字增加或減少的變化」。選擇**下一步**。

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="由代理程式建置新元件時的最後一個步驟：將 Constructor 加入 Claude Code 的命令、供其他代理程式使用的 MCP 伺服器，以及應向代理程式提出的要求" expand}

### 連接代理程式

最後一個步驟中有三項內容可供複製：

- **命令**：在系統開啟的 shell 中，將 Constructor 加入 Claude Code。其格式如下：

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  權杖會保存在這台電腦上，因此只需新增伺服器一次。
- 供任何其他代理程式使用、採 JSON 格式的**MCP 伺服器**。
- **要提出的要求**：以明確提及工具的文字，說明元件名稱、專案及其用途。

執行命令，在專案中啟動代理程式，然後貼上要提出的要求。代理程式連線後，下方的圓點會變成綠色，並顯示**已連線**。此時可以選擇**開啟編輯器**，也可以等代理程式的第一次變更將其開啟。

### 代理程式使用的工具

代理程式會使用以下工具進行建置。每項變更對您而言都是一個可復原的步驟，而且在執行`component_save`之前，不會有任何內容寫入專案：

| 工具 | 作用 |
| --- | --- |
| `component_get` | 開啟中的元件：其屬性、事件、樹狀結構及所有問題 |
| `component_create`, `component_open` | 開始建立新元件，或開啟專案中已有的元件 |
| `component_catalog` | 可用來建置元件的項目；若指定`type`，則也包含該項目的屬性 |
| `component_set_tree`, `component_set_node` | 取代整個樹狀結構，或變更單一節點 |
| `component_set_props` | 元件的標籤、說明、元件庫區段、屬性和事件 |
| `component_expose` | 讓每個使用處都能設定內部節點的屬性，或引發元件本身的事件 |
| `component_preview` | 畫布及各種狀態在淺色與深色模式下的圖片 |
| `component_save`, `component_delete` | 寫入`views/components/<name>.component.json`，或刪除一個 |

對於這個徽章，代理程式會將`badge`和淡化的`text`放在同一列，並將徽章文字公開為`change`、其變體公開為`tone`，文字則公開為`period`。這樣，每個使用處都可以指定`{ "change": "-3%", "tone": "danger" }`。

### 存取限制

Constructor 只在這台電腦上監聽，而且僅在精靈或元件開啟時監聽。它只提供元件工具，不提供其他功能。代理程式無法控制您的滑鼠、鍵盤或關閉按鈕。

## 如果發生問題

- <strong>伺服器顯示「等待核准」。</strong>它是使用`--scope project`新增的。請在該資料夾中啟動`claude`並核准，或在不使用`--scope`的情況下重新新增。
- **「位於允許的 MCP 根目錄之外」。**`wails3 mcp`只能在代理程式啟動時所在的資料夾內運作。請在包含這些專案的資料夾中啟動代理程式。
- <strong>應用程式的工具停止回應。</strong>每次儲存都會重新啟動應用程式。請等到記錄中出現`View automation`，再重試。
- **虛擬機器中沒有畫面。** `wails3 shot`不需要 GPU。在 Windows 或 Linux 上使用`wails3 dev`時，請設定`WAILS_FLUIDUI_SOFTWARE=1`。
- <strong>Constructor 的命令使用的連接埠不是8766。</strong>已有其他程式占用8766，因此 Constructor 改用可用的連接埠。請執行它所顯示的命令，其中包含正確的連接埠。

前兩個伺服器的所有工具都列在[螢幕擷取畫面與 AI 代理程式](/experimental/fluidui/agents/)中，而 view 工具則列在[與 AI 代理程式協作](/experimental/constructor/agents/)中。

下一步：[建置與封裝](/experimental/fluidui/build/)。
