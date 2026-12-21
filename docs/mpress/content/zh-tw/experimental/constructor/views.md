---
title: "檢視檔案"
description: "檢視畫面是以純 JSON 檔案描述的畫面，由與 Go 中 FluidUI 相同的元件構成，並可在應用程式執行時變更。"
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

檢視畫面是描述畫面的純文字檔案。它會編譯為與 Go 程式碼相同的元件；儲存時，執行中的應用程式不必編譯就會重新繪製畫面。本節使用您透過 Constructor 建立的專案。

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="在 Constructor 的 Code 階段開啟 preferences.view.json：畫面中顯示檢視畫面的 JSON，旁邊列出專案檔案" expand}

## 專案中的檔案

瀏覽一下專案。您將使用以下檔案：

| 檔案 | 用途 |
| --- | --- |
| `views/preferences.view.json` | 使用者介面 |
| `views/preferences.go` | 介面背後的狀態與動作 |
| `main.go` | 啟動應用程式並開啟視窗 |
| `AGENTS.md` | 供處理此專案的 AI 代理程式使用的指示 |

`views/`中的其他所有內容都是產生的。

## 在執行時進行變更

讓應用程式保持執行。在編輯器中開啟`views/preferences.view.json`，找到標題並變更其文字：

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

儲存檔案。視窗會立即更新，無須編譯；您在表單中輸入的內容也會保留，因為狀態存放在 Go 中，只有檢視畫面被重新繪製。變更 Go 程式碼會重新啟動應用程式，而應用程式原先保存的大部分內容都會恢復，如[在重新建置後保留狀態](/experimental/fluidui/rebuild-state/)所述。

### 故意製造錯誤

現在故意製造一個錯誤：將`"heading"`改為`"headng"`，然後儲存。視窗會保留上一個正常的版本，並顯示發生了什麼問題。修正錯誤後再次儲存。

下一步：[將檢視畫面連接至 Go](/experimental/constructor/go/)。
