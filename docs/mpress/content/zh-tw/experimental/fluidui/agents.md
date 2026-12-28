---
title: "螢幕截圖與 AI 代理程式"
description: "AI 代理程式可以檢查執行中的應用程式、擷取其螢幕畫面並操作它，也能在沒有螢幕的情況下繪製視窗。"
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

目前為止的所有內容都在單一 Go 檔案中，因此代理程式也能完成這些工作；每個專案都包含一份`AGENTS.md`，說明如何操作：如何執行、如何尋找小工具，以及元素與繫結的運作方式。試著要求它進行變更，例如「在筆記下方新增字數統計」。
[教學：使用 AI 代理程式建置](/experimental/fluidui/agent-tutorial/)將引導你連接代理程式，從建立應用程式，到新增元件並操作它所建置的內容。

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="代理程式正在工作，且 show_input 已開啟：其指標位於名稱欄位中，而它輸入的字母顯示在視窗下方" expand}

## 擷取螢幕畫面

代理程式能像你一樣查看自己的工作成果：

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="wails3 shot 所繪製的起始應用程式畫面，螢幕上沒有顯示視窗" expand}

`wails3 shot`會建置並執行專案，但不顯示可見視窗；它會繪製第一個視窗後停止，因此可在終端機和虛擬機器中運作。位於螢幕外的真實視窗會依顯示縮放比例，在任何可用的圖形裝置上擷取畫面，包括軟體圖形裝置。建置錯誤會以文字傳回。它顯示第一個影格：屬性保留`main`賦予的值，且尚未按下任何按鈕。請在`app.Run`之前設定屬性，以查看特定狀態。

## 連接代理程式

`wails3 mcp`是由代理程式自行啟動、用於處理專案的 MCP 伺服器。它會從範本建立專案、繪製專案，並編輯檢視與資料檔案。請在代理程式將要工作的資料夾中新增它，因為它只能在該資料夾內運作：

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

另一個代理程式使用`{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`。
伺服器會自行將權杖提供給代理程式。它針對 Go 專案提供的工具包括：列出範本的`wails_project_templates`、從其中一個範本建立專案的`wails_project_init`，以及`wails_project_shot`；後者就是會傳回圖片的`wails3 shot`。其餘工具請參閱[使用 AI 代理程式](/experimental/constructor/agents/)。

## 使用執行中的應用程式

若還要使用執行中的應用程式，代理程式需要一個可用來連線的回送位址。這僅適用於桌面端：iOS 應用程式不會提供此位址。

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

### 新增應用程式伺服器

視窗開啟後，這會在`http://127.0.0.1:8765/mcp`提供[MCP](https://modelcontextprotocol.io)服務，記錄中也會顯示相關訊息。請將它新增至代理程式：

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### 執行中應用程式的工具

伺服器會將下列工具提供給代理程式：

| 工具 | 功能 |
| --- | --- |
| `inspect` | 每個小工具的資訊：你指定的 ID、種類、文字、在螢幕上的位置，以及是否具有焦點、已隱藏或已停用。捲動區域還會提供`scroll_x`、`scroll_y`和`scrolling`；`settled`則指出是否仍有任何平滑捲動正在進行 |
| `input` | 依照使用者操作的順序執行點按、捲動、按鍵和文字輸入。回覆內容很精簡；詳見下文 |
| `screenshot` | 由 GPU 繪製的視窗顯示內容 |
| `view_trace` | 操作造成的結果：事件、動作及每個已變更的屬性 |
| `show_input` | 在視窗中繪製代理程式的指標、點按位置及其輸入的按鍵，讓螢幕截圖和錄影能像上圖一樣顯示這些操作 |
| `logs` | 應用程式記錄的內容，顯示方式與瀏覽器主控台相同。詳見下文 |
| `frame_timing` | 視窗繪製的流暢程度。詳見下文 |
| `start_video`, `stop_video` | 視窗錄影 |
| `list_properties`, `get_property`, `set_property` | 讀取及變更指定名稱的屬性。詳見下文 |
| `windows`, `select_window`, `raise_window` | 已開啟的視窗、其他工具目前操作的視窗，以及要求將該視窗移至最前方。詳見下文 |
| `close_window` | 要求視窗關閉，效果與按下其關閉按鈕相同 |
| `add_components`, `replace_components` | 僅變更記憶體中的小工具以進行實驗，因此重新啟動後這些變更會消失 |

### 輸入回覆

`input`會回覆`ok`、`focused`（具有焦點的小工具 ID）、`viewport`和`settled`，而非整棵樹；整棵樹每次點按約有58 KB。設定`"inspect": "changed"`，還可取得狀態或邊界與上一次`inspect`或`changed`/`full`回覆不同的小工具，並以`removed`列出已消失的 ID；也可使用`"inspect": "full"`取得每個小工具。
`add_components`和`replace_components`接受相同的選項，預設值為`changed`。
平滑捲動會跨多個影格顯示動畫。執行捲動的`input`批次會等待捲動停止後才回覆，最長等待3秒，因此`bounds`會反映小工具當時所在的位置，而`settled`會指出捲動是否已停止。

### 隱藏的視窗

被遮住或最小化的視窗可能停止繪製，因為包括 GNOME 在內的 Wayland 合成器不會向隱藏視窗傳送影格，而視窗只有在繪製時才會更新。
若約2秒未收到影格，`inspect`、`list_properties`、`get_property`和`frame_timing`會根據最後繪製的影格回覆，並包含`"stale": true`和`last_frame_age_ms`。需要影格的工具（例如`input`和`screenshot`）會立即以「the window isn't drawing」失敗，而不會等待30秒。讓視窗不再被遮住後，這些工具便可再次運作。`raise_window`只會要求視窗系統將視窗提升至最前方並使其取得焦點，合成器可能會拒絕。Wayland 上的 GNOME 會忽略程式要求取得焦點的請求，但工具仍會回覆已提出要求。如果視窗沒有移至最前方，請自行將它移至最前方。

在 Linux 上，設為隱藏的視窗（例如由系統匣圖示顯示的視窗）在首次顯示前沒有任何內容，因此在此之前，`windows`不會列出該視窗。

### 位址已被占用

如果另一次執行仍占用該位址，記錄會立即顯示此情況，而視窗會等待它結束，最長30秒；`wails3 dev`在舊建置停止前啟動新建置時需要這項行為。

### 剪貼簿

在`WAILS_FLUIDUI_MCP`下，每個視窗的剪貼簿都只供代理程式工作階段使用，因此測試不會碰觸你的任何內容。在應用程式內複製及貼上可正常運作，但貼上從其他程式複製的文字不會有任何效果。若要改用系統剪貼簿，請設定`WAILS_FLUIDUI_MCP_CLIPBOARD=system`。

### 重新建置

在`wails3 dev`下每次儲存都會在相同位址重新啟動應用程式，並還原其屬性與已輸入的內容。

### 屬性

`list_properties`會列出應用程式中具名的屬性及各自的 Go 型別和值，`get_property`則會讀取其中一個屬性。重新建置時保留的就是這些名稱，例如繫結至欄位`name`之屬性的`name.value`。請參閱[在重新建置期間保留狀態](/experimental/fluidui/rebuild-state/)。`set_property`會在應用程式執行期間變更一個屬性，就像控制項所做的一樣，因此繫結至該屬性的內容也會隨之變更。該值是符合屬性型別的 JSON，例如`"Ada"`或`5`；型別錯誤的值會遭拒絕。`fluidui.Nav`可接受某個位置（例如`"settings"`）或完整歷程記錄`{"entries": ["home", "settings"], "at": 1}`。祕密屬性會列出但不含值，且無法讀取或變更。`view_trace`會將每項變更顯示為`set from outside`。

### 記錄

`logs`會傳回應用程式自第一個視窗開啟後透過 Go 的`log`套件寫入的內容，包括 slog 的預設記錄器和工具組本身的訊息，顯示方式與瀏覽器主控台相同。將上一次回覆的`next`以`since`傳入，即可只讀取新增的內容。它無法看見直接寫入 stderr 的內容，也看不見使用自有處理常式之記錄器寫入的內容，例如 Wails 應用程式記錄器。若也要讀取這些內容，請透過`slog.Default()`記錄。系統會保留最後2000行。

### 影格計時

`frame_timing`會測量視窗繪製的流暢程度。先以`"reset": true`呼叫它，執行要測量的操作（捲動長清單、開啟頁面），再呼叫一次。對於每個使畫面發生變化的影格，它會報告自上一個影格以來的時間與該影格所耗用的 CPU 時間，並以毫秒為單位列出 p50、p95、p99 和最慢值，以及在60、120和144 Hz 下，速度慢於一次重新整理的影格所占比例。代理程式連線期間，視窗也會以不超過顯示器更新率的穩定速率繪製未產生任何變化的影格。這些影格會計入每秒影格數，但不計入時間統計。代理程式本身的輸入會在下一個這類影格處理，因此點擊後的第一次變化必須等待一個影格：請測量會逐個影格持續繪製的捲動和動畫，而非單次點擊。不會測量 GPU 本身的處理時間。

### 存取

直接執行`wails3 dev`會停用此功能，因為電腦上的任何程式都可能連線至該位址，而且建置完成的應用程式完全無法提供此服務。

下一篇：[教學：使用 AI 代理程式建置](/experimental/fluidui/agent-tutorial/)。
