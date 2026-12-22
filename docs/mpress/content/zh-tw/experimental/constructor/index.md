---
title: "Constructor"
description: "使用 Constructor 以視覺化方式配置檢視、將其連接至 Go，並以 FluidUI 工具組建置及封裝應用程式。"
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="實驗性功能"}
Constructor 是一項須自行啟用的實驗性功能。請先[將其開啟](/experimental/fluidui/#turn-it-on)，並預期檔案格式會隨版本變更。

@end

Constructor 是檢視畫面的視覺化編輯器：這些畫面以純 JSON 檔案描述，並使用與以 Go 撰寫的[FluidUI](/experimental/fluidui/)應用程式相同的元件。
Constructor 可在 macOS、Windows 和 Linux 上執行，因為它會使用您電腦上的 Go、gopls 和偵錯工具。它建立的應用程式也能在[手機和平板電腦](/experimental/fluidui/mobile/)上執行。

開始之前，請依照 FluidUI 頁面中的[將其開啟](/experimental/fluidui/#turn-it-on)操作。本頁假設你已備妥[建立應用程式](/experimental/fluidui/#create-an-application)中的`hello`專案；該頁的[命令](/experimental/constructor/commands/)和[預期結果](/experimental/fluidui/what-to-expect/)也適用於此處。

## 開啟 Constructor

Constructor 是檢視的視覺化編輯器；檢視就是[檢視檔案](/experimental/constructor/views/)中所述的 JSON 檔案。你可以用它快速配置畫面，所用的工具組和小工具與 Go 程式碼相同。它不會編輯以 Go 建置的 UI，因此在`hello`中沒有任何可開啟的內容，並會明確告知你。

### 編譯所需項目

Constructor 是 Wails 應用程式，首次執行時會在你的電腦上編譯。若缺少所需項目，它會告知你。

@tabs{sync-key="platform"}
[macOS]
它需要 Xcode Command Line Tools：

```sh
xcode-select --install
```

[Windows]
不需要其他項目，也不需要編譯器。

[Linux]
它不需要編譯器，只需要 GTK 4，不需要 WebKitGTK。

@end

### 啟動 Constructor

離開`hello`，然後啟動 Constructor：

```sh
cd ..
wails3 constructor
```

如果`wails3`反而印出命令清單，表示你的`PATH`中有較舊的`wails3`排在前面。`wails3 version`會指出實際執行的是哪一個，而`which -a wails3`（PowerShell 中為`where.exe wails3`）會列出每一份副本。

### 「開始」畫面

首次使用時會編譯 Constructor，約需一分鐘。之後會開啟「開始」畫面。第一次開啟時，上方會顯示教學課程，下方則是範本，每個範本都以其視窗圖片呈現。建立專案後，專案會顯示在最前面，範本則列在旁邊。

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="首次開啟的「開始」畫面：歡迎訊息、六篇教學課程，以及以視窗圖片呈現的範本" expand}

範本分成三個分頁：作為起點的**入門範本**、**版面配置**和**範例**。

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="已開啟「範例」分頁的「開始」畫面，其中顯示每個範例的視窗圖片" expand}

### 建立專案

選擇**設定**，將專案命名為`prefs`，然後按下**建立專案**。確認建立前，你可以查看將使用的路徑並選擇外觀；對話方塊會以所選外觀顯示範本圖片。系統會建立專案及其 Git 儲存庫和第一個提交，並立即在 Constructor 中開啟。

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="「新增專案」對話方塊：以所選外觀呈現的範本圖片，旁邊列有名稱、存放資料夾、範本、外觀及 Git 儲存庫" expand}

### 執行應用程式

執行應用程式不需要終端機。按下 Constructor 工具列中的**執行**。

名為 Preferences 的視窗會在 Constructor 後方開啟，讓你能留在目前的工作位置。
切換至**Test**，然後按下**Show app**將它移到最前方。第一次建置會多花一點時間。在本教學的其餘過程中，請讓它繼續執行。如果程式碼無法編譯，錯誤會顯示在 Console 中，並附有一個按鈕，可在 Constructor 的 Code 工作區中開啟檔案並跳至該行；應用程式會保持開啟，修正錯誤後便會重新建置。關閉視窗會結束執行。

### 視窗位置與大小

第一次之後的每次「執行」，以及在終端機中執行`wails3 dev`，都會將視窗以原有大小放回你上次留下的位置。重新建置時也是如此，而且只有視窗原本具有焦點時才會取得焦點。第一次在終端機中執行`wails3 dev`時，視窗會像任何應用程式一樣在最前方開啟。在「專案」分頁中變更視窗的**寬度**或**高度**後，一旦應用程式取得該設定，就會以這個大小為準；儲存的狀態只會保留你拖曳調整的部分。

### Constructor 的功能

Constructor 可以為你完成以下工作：

| Constructor 中的項目 | 功能 |
| --- | --- |
| **執行**和**停止** | 儲存所有內容，然後以即時重新載入模式啟動應用程式，或將其停止。等同於`wails3 dev`。重新建置會保留應用程式所持有的內容。請參閱[跨重新建置保留狀態](/experimental/fluidui/rebuild-state/) |
| **全新重新啟動** | 在應用程式執行期間將其停止，再重新啟動，且不保留任何內容 |
| **建置** | 在`bin/`中建立應用程式。等同於`wails3 build` |
| **封裝** | 建立要交付給他人的內容，逐項列出並提供**開啟**和**顯示位置**。等同於`wails3 package` |
| **顯示應用程式** | 在應用程式執行期間，將其視窗移到最前方。如果 Windows 拒絕執行，狀態會加以說明，且工作列按鈕會閃爍 |
| **程式碼** | Go 的工作區：包含編輯器，以及可存取專案內每個 Go 檔案的清單，其中也包括`main.go` |
| **主控台** | 執行中應用程式的輸出、記錄和編譯錯誤。**開啟已建置的應用程式**會執行「建置」或「封裝」產生的內容，而**顯示位置**會在檔案管理員中選取該項目 |
| **時間軸** | 執行中的應用程式做了什麼以及原因：在時間軸上顯示事件、動作和屬性變更。請參閱[使用時間軸進行偵錯](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **狀態** | 執行中應用程式的具名屬性及其值。若要在執行期間變更屬性，請輸入新值並按 Enter。請參閱[「狀態」面板](/experimental/constructor/visual-editor/#the-state-panel) |
| **預覽** | 在畫布上試用介面，而不是編輯介面。你的 Go 程式碼只會在按下**執行**後執行 |
| **部署** | 應用程式的名稱、版本、識別碼和圖示、「封裝」產生的內容，以及逐步執行「建置」和「封裝」的**管線**。按一下已完成的步驟可顯示其產生的內容；按一下失敗的步驟則可查看主控台。以雙指撥動或按住 Ctrl 捲動即可縮放 |
| 偵測器中的**專案**分頁 | 外觀、視窗的標題與大小，以及新的檢視、元件和佈景主題。選擇專案佈景主題作為外觀後，可在此編輯其主要色彩、背景和圓角半徑；變更會寫入佈景主題檔案，並隨著調整即時顯示在畫布上 |
| 在元件庫中的專案元件上按一下滑鼠右鍵 | 對它執行**編輯**、**複製…**或**刪除…**。刪除前會先說明將執行的動作，而「設計」中的「復原」可將元件還原。每列的資訊按鈕會顯示其預覽，其中也有「編輯」和「刪除」 |
| 在畫布或「圖層」中，以滑鼠右鍵按一下控制項 | 不必修改 JSON 即可連接控制項：**按一下時…**可選擇或建立動作，**繫結文字…**可選擇或建立屬性。同一個選單也包含**編輯程式碼**、**移至定義**和**建立元件…**。最後一項會以新元件取代該控制項，將其文字設為屬性，並保持其事件與繫結的連接。「復原」會還原控制項，而元件仍會保留在「元件庫」中 |
| **編輯程式碼** | 在**程式碼**工作區中開啟動作的 Go 程式碼。程式碼會儲存至`views/`，並告知你能否編譯成功 |

請使用「執行」或`wails3 dev`，不要同時使用兩者，因為一個專案只能執行一次。如果`wails3 dev`已在執行該專案，「執行」會說明此情況並讓你選擇停止，而第二個`wails3 dev`會拒絕啟動。關閉 Constructor 時，它會先詢問，然後停止由它啟動的項目。

### 從終端機執行相同操作

Constructor 能做的事都能透過命令列完成。在底層，「開始」畫面執行了：

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

如果你偏好命令列，也可以自行執行該命令，或在指令碼中使用。`wails3 init -l`會列出範本：`fluid-views`是「設定」，`views-blank`是包含一個 Go 屬性和一個動作的單頁專案，`fluid-starter`則是「空白 Go」。在包含專案的資料夾中，`wails3 constructor`會開啟專案，效果與`wails3 edit`相同。若要改為開啟「開始」畫面，請加上`--start`；若要在該處開始建立「新專案」，請再提供路徑。

### 範例專案

「開始」畫面的**範例**分頁包含六個小型的完整應用程式，每個都附有範例資料和說明重點的 README。在終端機中，它們與其他範本的用法相同：

| 範本 | 內容 | 展示項目 |
| --- | --- | --- |
| `demo-notes` | 具備搜尋、編輯器和儲存功能的筆記應用程式 | 清單、文字、自訂元件、儲存至磁碟 |
| `demo-tasks` | 三欄式工作看板 | 拖放、重新排序、包含表單的對話方塊、檢視中的 Go 程式碼 |
| `demo-dashboard` | 顯示即時數據的銷售儀表板 | 繫結至 Go 的圖表、由 goroutine 提供屬性資料、自訂元素 |
| `demo-chat` | 根據隨附鳥類指南回答的聊天應用程式 | 隨內容增加自動跟隨的對話、串流文字、動態效果 |
| `demo-gallery` | 具備收藏功能的圖片庫 | 圖片、虛擬網格、詳細資料面板、全尺寸對話方塊 |
| `demo-settings` | 具有即時外觀、明暗模式和強調色的設定 | 經驗證的表單、佈景主題檔案、儲存至磁碟 |

### 空白 Go 與版面配置

**起始範本**下的**空白 Go**，就是[建立應用程式](/experimental/fluidui/#create-an-application)中的專案。Constructor 建立專案後會停留在「開始」畫面，並告訴你接下來該前往何處，因為此專案沒有可供繪製的檢視。

**版面配置**分頁另外提供六個以 Go 編寫的專案，每個都已配置成常見的應用程式形式：半透明側邊欄、系統匣應用程式、位於側邊欄上方的導覽列、清單與相鄰的詳細資料、逐步設定，以及命令啟動器。選擇其中一個，Constructor 便會像建立「空白 Go」一樣建立該專案。[從版面配置開始](/experimental/fluidui/#start-from-a-layout)會說明每個版面配置的內容。

## 新功能

更新後首次啟動 Constructor 時，**FluidUI 的新功能**視窗會列出變更內容。每組版本說明只會顯示一次。若要再次閱讀，請依序選擇**說明**、**FluidUI 的新功能**。

## 下一步

1. [使用編輯器](/experimental/constructor/visual-editor/)：四個階段、在應用程式執行時變更檢視，以及時間軸。
2. [Constructor 視窗](/experimental/constructor/window/)：每個面板、各項內容的儲存位置，以及鍵盤快速鍵。
3. [檢視檔案](/experimental/constructor/views/)：檢視的定義，以及如何手動編輯檢視。
4. [將檢視連接至 Go](/experimental/constructor/go/)：屬性、動作、表單、清單與資料，以及混合使用 Go 和檢視。
5. [從資料檔案建立筆記應用程式](/experimental/constructor/notes-app/)。
6. [建立自己的元件與佈景主題](/experimental/constructor/components-themes/)。
7. [與 AI 代理程式合作](/experimental/constructor/agents/)。
8. [測試與偵錯](/experimental/constructor/test/)：「執行」、主控台、中斷點和逐步執行。
9. [建置、封裝與簽署](/experimental/constructor/deploy/)：應用程式的身分識別、各系統適用的套件、簽署與管線。
10. [背景、shadcn 匯入、動態效果、視窗與建置](/experimental/constructor/more/)：背景、shadcn/ui、動態效果、更多視窗與建置。
11. [設定、教學課程與「開始」畫面](/experimental/constructor/settings/)。

## 告訴我們你的發現

Constructor 是一項實驗，因此我們希望瞭解你的使用情況。請在[GitHub Discussions 的 Experiments 類別](https://github.com/wailsapp/wails/discussions/categories/experiments)中發文，說明你嘗試了什麼、結果如何，以及你使用的平台。附上螢幕擷取畫面會很有幫助。我們尤其想知道本指南在哪裡開始無法適用，以及你曾嘗試建置卻無法完成的內容。
