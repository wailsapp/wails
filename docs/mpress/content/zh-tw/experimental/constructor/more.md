---
title: "背景、shadcn 匯入、動態效果、視窗與建置"
description: "背景、轉換 shadcn/ui 前端、動態效果、更多視窗，以及建置含有檢視的專案。"
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## 檢視中的背景

`background` 接受 CSS 所支援的項目：色彩、`linear-gradient(...)`、`radial-gradient(...)`、`url(file)`及其圖層，還可搭配`background-size`、`background-repeat`和`background-position`。`var(--w-accent)`權杖可作為色標，並會隨佈景主題變更：

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

系統會像處理`image`元件的`src`一樣，尋找、封裝並追蹤影像檔案；若檔案遺失，則會在`background`上回報。影像的呈現方式與 CSS 相同，因此若沒有`background-size`，就會以原始尺寸重複顯示。控制項會填滿自身，因此漸層或影像應放在其外圍的容器上，檢視也會如此提示。在`card`或`dialog`上，`background`只會取代填滿效果。外觀樣式會保留其框線、陰影與圓角。`"overflow": "hidden"`會將子項目限制在圓角方框內。

## 轉換 shadcn/ui 前端

FluidUI 最初是[shadcn/ui](https://ui.shadcn.com)的移植版本，因此可以直接轉換大部分 shadcn 前端。如果你已有一個 shadcn 前端，只需兩個命令即可完成機械式轉換。這些命令使用`../my-app`中的專案，因此請將它們指向你的專案：

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

接著，使用`AGENTS.md`將`conversion.json`交給代理程式。它在`missing`下列出的所有項目都尚無對應功能，而`useState`、`useEffect`和處理常式則必須改寫成 Go。

## 讓內容在檢視中動起來

任何節點都可以有`motion`鍵，其動態效果與 Go 相同，並適用於相同的小工具：

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="檢查器中「儲存」按鈕的「動態效果」分頁：它如何進入與離開、游標停留及按下時的行為，以及其時間設定" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

它也接受`enter`、`tap`、`focus`、`exitPreset`、`effect`（例如`iris`），以及帶有`state`繫結的`states`，以便在不同外觀之間變形。`wails3 edit check`會加以驗證，而`wails3 edit list`會在`motion`下列印其接受的內容。自訂著色器只能使用 Go。

### 在畫面之間移動

程式庫「版面配置」群組中的**頁面**節點，一次只會顯示其中一個頁面。將其值繫結至導覽選單或切換群組所使用的同一個屬性，選取項目時就會切換頁面。在「圖層」中選取頁面節點，然後開啟**動態效果**。其**場景**區段會在畫布上播放切換效果，讓兩個頁面中相符的項目從一頁飛到另一頁。

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="頁面節點的「場景」區段：從「首頁」到「專案」、「播放」與「返回」、拖曳列、從下方滑入的頁面，以及它建議的兩組配對——標題與卡片" expand}

它會根據元件的種類與位置建議配對，而且在你變更內容之前不會寫入任何資料。你可以關閉某組配對、為其設定符合、淡化或延遲效果、從每個頁面的元件各選一個來新增配對，或為任何元件設定專屬的進入效果。拖曳拖曳列可將場景停在某個時刻。選取頁面上的元件後，其「動態效果」分頁會指出它將飛往何處，並接受場景鍵，以便依名稱配對。請參閱[在畫面之間移動](/experimental/fluidui/motion/scenes/)。

## 新增另一個視窗

每個檢視都是一個視窗。在 Constructor 的「專案」分頁中選擇**新增檢視…**，或執行`wails3 edit new view billing`。兩種方式都會建立`views/billing.view.json`和`views/billing.go`，而`main.go`無須變更。新類型需要編譯，因此執行中的應用程式會重新建置。

若要顯示它，請將按鈕連接至內建動作`open:billing`。按鈕的<strong>按一下時…</strong>會列出其他所有檢視，你也可以直接在檔案中編寫：

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

它會在自己的視窗中開啟；若已顯示，則會移至最前方。若要從 Go 開啟，請對位於視窗中的檢視呼叫`OpenView("billing")`。`main.go`會像顯示任何視窗一樣顯示第一個檢視，並在`app.Window.NewFluidUIWindow`中使用`Content: view.Content(page)`。此處省略的標題或尺寸會取自檢視檔案。

`wails3 edit --view billing.view.json`會在 Constructor 中開啟它。

## 建置含有檢視的專案

「部署」面板底部的「建置」與「封裝」分別是`wails3 build`和`wails3 package`。你的檢視、元件和佈景主題都會嵌入應用程式，因此不需要其他檔案，也不會監看變更。「部署」頁面的「管線」會依照[Wake](/experimental/wake/)計畫繪製各個步驟；Wake 是由`wails.yaml`設定的建置系統。管線也會隨執行進度追蹤這些步驟：按一下已完成的步驟可查看其產出，按一下失敗的步驟則可查看原因。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="「部署」頁面：「封裝」所產生的內容、面板底部的「建置」與「封裝」，以及「管線」" expand}

其中一項完成後，主控台會提供**開啟建置完成的應用程式**來執行它，狀態列則會指出該檔案為何：Package 完成後，在 Linux 上是 AppImage，在 macOS 上是`.app`，在 Windows 上則是`.exe`。如果這個工作階段使用軟體算繪，應用程式也會使用它，因此已知沒有 GPU 的電腦不會再次詢問。否則，它的執行方式會與客戶取得的副本相同。**顯示所在位置**會在檔案管理員中選取該檔案。Package 也會列出它建立的所有項目，且每個項目都有**開啟**和**顯示所在位置**。對`.deb`或`.rpm`執行「開啟」時，會將它交給負責安裝該類檔案的程式處理。Run 建置的內容會留在`.wails/`中，不會出現在清單裡。同一時間只能執行一個命令，因此應用程式執行期間，Build 和 Package 會先詢問是否要停止它。

下一篇：[Constructor 命令](/experimental/constructor/commands/)。
