---
title: "與 AI 代理程式協作"
description: "讓 AI 代理程式編輯、檢查及查看檢視畫面，並操作它建置的內容。"
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

檢視畫面、元件、佈景主題和資料都是一般檔案，因此代理程式也能完成本指南中的所有操作；每個專案都包含一份`AGENTS.md`，說明如何操作。讓應用程式持續執行，以便觀察變化，並試著要求它進行修改，例如「使用新元件新增通知區段」。
[教學課程：使用 AI 代理程式建置](/experimental/fluidui/agent-tutorial/)會逐步說明整個流程，包括在你觀看時於 Constructor 中建置元件。

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="代理程式建置新元件時的最後一步：將 Constructor 加入 Claude Code 的命令、供其他代理程式使用的 MCP 伺服器，以及要提出的要求" expand}

## 代理程式可使用的工具

代理程式使用的工具與你相同：

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

支援 MCP 的代理程式可直接透過`wails3 mcp`執行此操作。代理程式會啟動它，而它只能在啟動所在的資料夾內運作，因此請將它新增至該處：

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

其他代理程式會使用`{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`。
若在終端機中手動執行，`wails3 mcp`會改在可用的連接埠上提供 Streamable HTTP，並印出位址和權杖。`--stdio`和`--http`用來選擇，`--port`設定連接埠，而`--root`則設定它可在其中運作的資料夾。

它有34個工具。其中十四個用於檢視畫面：`wails_view_catalog`、`wails_view_files`、`wails_view_read`、`wails_view_write`、`wails_view_check`、`wails_view_shot`、`wails_view_add_property`、`wails_view_add_action`、`wails_view_method_read`、`wails_view_method_write`、`wails_view_file_read`、`wails_view_file_write`、`wails_view_remove_property`和`wails_view_remove_action`。八個用於資料物件，而且不會編譯任何內容：`wails_data_list`、`wails_data_read`、`wails_data_new`、`wails_data_add_field`、`wails_data_rename_field`、`wails_data_remove_field`、`wails_data_scaffold`和`wails_data_add_hook`。十二個用於建立及執行專案：`wails_project_templates`、`wails_project_init`、`wails_project_inspect`、`wails_project_shot`、`wails_project_doctor`、`wails_project_task_list`、`wails_project_task_run`、`wails_project_build`、`wails_project_dev_start`、`wails_project_generate_bindings`、`wails_job_status`和`wails_job_stop`。`wails_project_shot`會使用實際值繪製整個應用程式，而`wails_view_shot`則繪製單一檢視畫面，並顯示繫結屬性的名稱。

每次寫入都會存入`views/`，因此執行中的應用程式會重新繪製，而且工作成果已經儲存。`wails_view_write`可寫入未通過驗證的檔案，因為代理程式通常會經歷這種中間狀態；它會傳回`ok`和`problems`，與`wails_view_check`相同。寫入需要工作階段權杖，`wails3 mcp`會在給代理程式的指示中提供此權杖。設定`WAILS_MCP_TOKEN`即可自行指定。

## 讓代理程式使用執行中的應用程式

若也要讓代理程式查看及使用執行中的應用程式，請使用回送位址啟動它：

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

接著，代理程式可連線至`http://127.0.0.1:8765/mcp`以使用`inspect`、`screenshot`和`input`，操作它剛建置的內容，並觀察元件事件送達。如[螢幕擷取畫面與 AI 代理程式](/experimental/fluidui/agents/)所示，這也適用於從 Go 建立的視窗。

### 連接埠何時會開啟

一般的`wails3 dev`不會啟用此功能，除非你設定該位址，因為電腦上的任何程式都可能存取它。在 Constructor 中執行時，會針對該次執行啟用此功能，因為「預覽」和檢查功能需要使用它：它只會在`127.0.0.1`上的可用連接埠接聽，而主控台會印出位址。建置完成的應用程式絕不會包含此功能。

## 在你觀看時建置元件

代理程式可使用`wails_view_write`寫入元件檔案，就像寫入檢視畫面一樣。若要改為觀看它建置元件，並復原你不喜歡的內容，請在元件庫中選擇**新增元件…**，再選擇**要求代理程式建置**。最後一步會提供將 Constructor 加入 Claude Code 的命令、以 JSON 表示且供其他代理程式使用的同一部伺服器，以及要向代理程式提出的要求。在元件編輯器中選擇**詢問代理程式…**，即可針對目前開啟的元件再次顯示該步驟。

### 代理程式取得的工具

接著，只要精靈或元件仍開啟，Constructor 就只會在這部電腦上的`http://127.0.0.1:8766/mcp`接聽；若該連接埠已被占用，則改用可用的連接埠。它需要命令所攜帶的權杖；該權杖會保留，因此只需執行命令一次。代理程式會取得以下工具，但無法使用你的滑鼠、鍵盤或關閉按鈕：

| 工具 | 功能 |
| --- | --- |
| `component_get` | 目前開啟的元件：其名稱、檔案、是否已儲存、屬性、事件、樹狀結構、`ok`和`problems` |
| `component_create`, `component_open` | 開始建立新元件；可使用`clone`從某個類型開始，或開啟專案中的元件 |
| `component_catalog` | 元件可由哪些項目建置；搭配`type`時，還會提供該項目的屬性、選項和事件 |
| `component_set_tree`, `component_set_node` | 取代整個樹狀結構，或變更單一節點的`props`、`style`或`children` |
| `component_set_props` | 其標籤、說明、元件庫區段、屬性和事件 |
| `component_expose` | 讓每個使用處以自己的名稱設定節點的屬性，或將節點的事件轉換為元件的其中一個事件 |
| `component_preview` | 畫布及每個狀態在淺色與深色模式下的圖片 |
| `component_save` | 寫入`views/components/<name>.component.json`，並拒絕無法載入的內容 |
| `component_delete` | 刪除元件；若仍有任何項目使用它，則會拒絕刪除，除非`inline_uses`為 true |

每項變更都是一次復原步驟，而且在`component_save`之前，不會有任何內容寫入專案。

下一篇：[背景、shadcn 匯入、動態效果、視窗與建置](/experimental/constructor/more/)。
