---
title: "Constructor 命令"
description: "用於 Constructor 及其所編輯 JSON 檢視的 wails3 命令。"
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

以下是用於 Constructor 及其所編輯檢視的命令。每個 FluidUI 專案都會使用的命令（例如`wails3 dev`和`wails3 build`）請參閱[命令參考](/experimental/fluidui/reference/)。

## 開啟 Constructor

| 命令 | 功能 |
| --- | --- |
| `wails3 constructor [path] [--start]` | 在此處開啟專案，或開啟「開始」畫面以建立專案。使用`--start`時，此路徑是「新增專案」的起始位置 |
| `wails3 init -n <name> -t fluid-views` | 建立專案。加入`--look australis`可使用另一種外觀，或加入`--no-git`以略過儲存庫 |
| `wails3 edit` | 開啟 Constructor。加入`--view <file>`可選擇檢視 |

## 新增檢視和屬性

| 命令 | 功能 |
| --- | --- |
| `wails3 edit sync` | 變更 Go 程式碼後重新產生繫結；`wails3 dev`會代為執行此操作 |
| `wails3 edit new view\|component\|theme <name>` | 新增起始檔案 |
| `wails3 edit add property <model>.<Name> <type>` | 將屬性新增至檢視的 Go 程式碼，並進行同步。`<type>`可以是`string`、`bool`、`float64`、`[]string`，也可以是以`Note`或`[]Note`表示的 struct；如果該 struct 不存在，則會連同`ID`和`Title`一起寫入 |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | 新增`func() error`方法，並進行同步。`--trigger`會補完其註解。`--takes Note`會將其設為`func(row Note) error`，讓清單的資料列以該列作為引數呼叫它 |

## 讀取及變更 Go 程式碼

| 命令 | 功能 |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | 以 JSON 輸出動作的 Go 程式碼，以及`set`所需的雜湊值 |
| `wails3 edit code set --hash <hash> <model>.<Name>` | 使用 stdin 的內容取代動作的 Go 程式碼。如果檔案在執行`get`後已變更，則拒絕操作 |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | 以 JSON 輸出整個 Go 檔案，即使該檔案無法解析 |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | 使用 stdin 的內容取代整個 Go 檔案。無法解析的文字仍會寫入，結果則會指出錯誤 |
| `wails3 edit code where <model>.<Name>` | 輸出屬性或動作的宣告位置 |
| `wails3 edit code uses <name.view.json>` | 輸出檢視模型的每個成員是否可移除；若不可移除，則說明原因 |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | 移除專案中未被任何項目使用的屬性，並進行同步。如果檢視或任何 Go 程式碼使用該屬性，或該屬性附有註解，則拒絕操作並說明原因 |
| `wails3 edit remove action <model>.<Name>` | 移除仍是`add action`所寫存根的動作，並進行同步。已含程式碼的動作會保留 |

## 使用資料物件

| 命令 | 功能 |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | 建立資料物件及其產生的 struct。欄位以`title!,body:text,done:bool`表示，其中`!`會將欄位設為必填；型別包括`string`、`text`、`bool`、`int`、`float64`、`time`和`[]string`。結果為 JSON |
| `wails3 edit data list\|show` | 列出物件，或輸出一個資料檔案 |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | 新增欄位，或復原已移除的欄位 |
| `wails3 edit data rename-field <object> <field> <name>` | 重新命名欄位，同時保留其 ID 和值，並變更使用該欄位的檢視 |
| `wails3 edit data remove-field [--force] <object> <field>` | 移除欄位。如果檢視使用該欄位，或記錄中存有值，則拒絕操作。其資料行會保留 |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | 寫入包含清單、表單、「新增」、「儲存」和「刪除」的檢視 |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | 在手寫的 Go 程式碼中新增掛鉤的存根 |

## 檢查及預覽專案

| 命令 | 功能 |
| --- | --- |
| `wails3 edit toolkit` | 移動專案後，修復專案與 FluidUI 的連結 |
| `wails3 edit eject [--view <file>]` | 以其中一種方式將檢視寫成`views/<name>_view.go`中的 Go 程式碼 |
| `wails3 edit check --json` | 驗證檢視、元件和佈景主題 |
| `wails3 edit list --json` | 列出元件、屬性和佈景主題權杖 |
| `wails3 edit shot --out <file>` | 將檢視繪製為 PNG。繫結文字會顯示其屬性名稱。`--view`、`--dark`、`--width`和`--height`皆為選用項目 |

## 匯入佈景主題

| 命令 | 功能 |
| --- | --- |
| `wails3 edit import theme <css> <name>` | 轉換 shadcn 樣式表 |
| `wails3 edit import shadcn <directory>` | 產生轉換工作清單 |
