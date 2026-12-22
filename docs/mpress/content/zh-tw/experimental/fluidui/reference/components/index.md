---
title: "元件"
description: "每個 FluidUI 元件都附有圖片、範例及其 API。"
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

每個元件都位於 `github.com/wailsapp/wails/v3/pkg/fluidui` 套件中，並能在每種外觀主題下正確顯示。每個頁面都會展示實際執行的元件、建立該元件的 Go 程式碼及其 API。若要一次查看所有元件，請建立[元件展示庫](/experimental/fluidui/components/)。

## 動作

@cards{cols="3"}
[按鈕](/experimental/fluidui/reference/components/button/)
![七個按鈕：預設、次要、外框、幽靈、破壞性、以彩色文字呈現的連結，以及淡化的停用按鈕；接著是一列含圖示的按鈕，以及一行顯示其中一個按鈕被按下多少次的文字](/assets/fluidui/reference/button-dark.webp?theme=dark)
![七個按鈕：預設、次要、外框、幽靈、破壞性、以彩色文字呈現的連結，以及淡化的停用按鈕；接著是一列含圖示的按鈕，以及一行顯示其中一個按鈕被按下多少次的文字](/assets/fluidui/reference/button-light.webp?theme=light)
---
[按鈕群組](/experimental/fluidui/reference/components/button-group/)
![一列相連的三個次要按鈕「清單」、「格線」和「看板」，按鈕間以細分隔線區隔；第二個相連群組包含「縮放」標籤和兩個僅含圖示的按鈕，另有一行「選擇版面配置」文字](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![一列相連的三個次要按鈕「清單」、「格線」和「看板」，按鈕間以細分隔線區隔；第二個相連群組包含「縮放」標籤和兩個僅含圖示的按鈕，另有一行「選擇版面配置」文字](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[切換按鈕](/experimental/fluidui/reference/components/toggle/)
![一列三個有外框的切換按鈕：「粗體」、「斜體」（已按下），以及僅含圖示的「底線」；下方有一行「粗體已關閉」文字](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![一列三個有外框的切換按鈕：「粗體」、「斜體」（已按下），以及僅含圖示的「底線」；下方有一行「粗體已關閉」文字](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[切換按鈕群組](/experimental/fluidui/reference/components/toggle-group/)
![一列相連且有外框的三個圖示切換按鈕：「靠左」（已按下並著色）、「置中」和「靠右」；下方有一行「對齊：靠左」文字，另有第二列「粗體」、「斜體」和「底線」按鈕，其中「粗體」和「斜體」已按下](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![一列相連且有外框的三個圖示切換按鈕：「靠左」（已按下並著色）、「置中」和「靠右」；下方有一行「對齊：靠左」文字，另有第二列「粗體」、「斜體」和「底線」按鈕，其中「粗體」和「斜體」已按下](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[按住以確認](/experimental/fluidui/reference/components/hold-to-confirm/)
![一個紅色的「刪除專案」按鈕，下方有一行「按住以刪除」文字](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![一個紅色的「刪除專案」按鈕，下方有一行「按住以刪除」文字](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## 表單

@cards{cols="3"}
[輸入欄位](/experimental/fluidui/reference/components/input/)
![一個標示為「您的姓名」的文字輸入欄位，預留位置文字為 Ada Lovelace，下方有一行問候語；另有一個標示為「電子郵件」的輸入欄位，內容為 ada@example，並以紅色外框表示無效](/assets/fluidui/reference/input-dark.webp?theme=dark)
![一個標示為「您的姓名」的文字輸入欄位，預留位置文字為 Ada Lovelace，下方有一行問候語；另有一個標示為「電子郵件」的輸入欄位，內容為 ada@example，並以紅色外框表示無效](/assets/fluidui/reference/input-light.webp?theme=light)
---
[標籤](/experimental/fluidui/reference/components/label/)
![「電子郵件地址」標籤位於空白文字輸入欄位上方，欄位的預留位置文字為 name@example.com](/assets/fluidui/reference/label-dark.webp?theme=dark)
![「電子郵件地址」標籤位於空白文字輸入欄位上方，欄位的預留位置文字為 name@example.com](/assets/fluidui/reference/label-light.webp?theme=light)
---
[欄位](/experimental/fluidui/reference/components/field/)
![三個欄位：「電子郵件」含必填星號、輸入欄位及其下方的說明；「使用者名稱」含紅色外框的輸入欄位及其下方的紅色訊息；「通知」的標籤旁則有一個開關](/assets/fluidui/reference/field-dark.webp?theme=dark)
![三個欄位：「電子郵件」含必填星號、輸入欄位及其下方的說明；「使用者名稱」含紅色外框的輸入欄位及其下方的紅色訊息；「通知」的標籤旁則有一個開關](/assets/fluidui/reference/field-light.webp?theme=light)
---
[多行文字輸入區](/experimental/fluidui/reference/components/textarea/)
![一個標示為「訊息」的多行文字輸入區，含預留位置文字和調整大小用的角落控點，下方有一行顯示 0 個字元的文字](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![一個標示為「訊息」的多行文字輸入區，含預留位置文字和調整大小用的角落控點，下方有一行顯示 0 個字元的文字](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[輸入群組](/experimental/fluidui/reference/components/input-group/)
![一個相連的控制項，左側為文字 https://，中間是預留位置文字為 example.com 的輸入欄位，右側為「前往」按鈕；下方有一行「輸入地址」文字](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![一個相連的控制項，左側為文字 https://，中間是預留位置文字為 example.com 的輸入欄位，右側為「前往」按鈕；下方有一行「輸入地址」文字](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[數字輸入欄位](/experimental/fluidui/reference/components/number-input/)
![兩個數字輸入欄位：第一個顯示 240，並附有 px 單位下拉式選單；第二個顯示 0.3，並附有 s 後綴；下方有一行「寬度：240px」文字](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![兩個數字輸入欄位：第一個顯示 240，並附有 px 單位下拉式選單；第二個顯示 0.3，並附有 s 後綴；下方有一行「寬度：240px」文字](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[搜尋欄位](/experimental/fluidui/reference/components/search-field/)
![一個含放大鏡圖示的搜尋欄位，預留位置文字為「尋找檔案」，右側有上一個和下一個的 V 形箭頭；下方的狀態列顯示「5 個檔案」](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![一個含放大鏡圖示的搜尋欄位，預留位置文字為「尋找檔案」，右側有上一個和下一個的 V 形箭頭；下方的狀態列顯示「5 個檔案」](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[一次性密碼輸入欄位](/experimental/fluidui/reference/components/input-otp/)
![六個代碼輸入格，分成兩組，每組三格；前三格分別包含 4、2 和 8，下方有一行「輸入六位數代碼」文字](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![六個代碼輸入格，分成兩組，每組三格；前三格分別包含 4、2 和 8，下方有一行「輸入六位數代碼」文字](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[標籤輸入欄位](/experimental/fluidui/reference/components/tag-input/)
![一個「主題」欄位，標籤下方有說明，並包含 go、gpu 和 desktop 三個標籤；每個標籤都有移除按鈕，後方還有一個可新增其他標籤的空白方框](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![一個「主題」欄位，標籤下方有說明，並包含 go、gpu 和 desktop 三個標籤；每個標籤都有移除按鈕，後方還有一個可新增其他標籤的空白方框](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[核取方塊](/experimental/fluidui/reference/components/checkbox/)
![三個有標籤的核取方塊：「接受條款與條件」未勾選、「傳送產品消息給我」已勾選，而「全選」以短橫線表示不確定狀態；下方有一個淡化的「繼續」按鈕](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![三個有標籤的核取方塊：「接受條款與條件」未勾選、「傳送產品消息給我」已勾選，而「全選」以短橫線表示不確定狀態；下方有一個淡化的「繼續」按鈕](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[開關](/experimental/fluidui/reference/components/switch/)
![一個標示為「飛航模式」且處於關閉狀態的開關、一行「飛航模式已關閉」文字，以及第二個標示為「Wi-Fi」且處於開啟狀態的開關](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![一個標示為「飛航模式」且處於關閉狀態的開關、一行「飛航模式已關閉」文字，以及第二個標示為「Wi-Fi」且處於開啟狀態的開關](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[選項按鈕群組](/experimental/fluidui/reference/components/radio-group/)
![四個選項按鈕：「入門」（已選取）、「專業」、「團隊」和淡化的「企業」；下方有一行「方案：入門」文字](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![四個選項按鈕：「入門」（已選取）、「專業」、「團隊」和淡化的「企業」；下方有一行「方案：入門」文字](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[選取選單](/experimental/fluidui/reference/components/select/)
![一個顯示「香蕉」的選取選單，其快顯選單已在下方展開，列出「蘋果」、「香蕉」（已勾選）、「櫻桃」和「葡萄」](/assets/fluidui/reference/select-dark.webp?theme=dark)
![一個顯示「香蕉」的選取選單，其快顯選單已在下方展開，列出「蘋果」、「香蕉」（已勾選）、「櫻桃」和「葡萄」](/assets/fluidui/reference/select-light.webp?theme=light)
---
[原生選取選單](/experimental/fluidui/reference/components/native-select/)
![一個下拉式方框，預留位置文字為「選擇語言」，並帶有 V 形箭頭；下方有一行「選取語言」文字](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![一個下拉式方框，預留位置文字為「選擇語言」，並帶有 V 形箭頭；下方有一行「選取語言」文字](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[組合方塊](/experimental/fluidui/reference/components/combobox/)
![一個預留位置文字為「搜尋框架」的組合方塊，其清單已在下方展開，顯示 Wails、Gio、Ebitengine 和 Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![一個預留位置文字為「搜尋框架」的組合方塊，其清單已在下方展開，顯示 Wails、Gio、Ebitengine 和 Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[滑桿](/experimental/fluidui/reference/components/slider/)
![兩個水平滑桿，第一個位於 40／100，下方顯示「音量：40」；第二個位於滑軌前三分之一處稍前的位置](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![兩個水平滑桿，第一個位於 40／100，下方顯示「音量：40」；第二個位於滑軌前三分之一處稍前的位置](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[旋鈕](/experimental/fluidui/reference/components/dial/)
![一個設在中間值的圓形旋鈕，旁邊顯示「筆刷大小：50」](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![一個設在中間值的圓形旋鈕，旁邊顯示「筆刷大小：50」](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[日期選擇器](/experimental/fluidui/reference/components/date-picker/)
![一個標示「選擇到期日」的按鈕，下方開啟顯示 2026 年 10 月的日曆彈出視窗，再下方顯示「尚未選擇日期」](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![一個標示「選擇到期日」的按鈕，下方開啟顯示 2026 年 10 月的日曆彈出視窗，再下方顯示「尚未選擇日期」](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[日曆](/experimental/fluidui/reference/components/calendar/)
![2026 年 10 月的日曆，含月份與年份下拉式選單，並將 12 日至 16 日醒目標示為一個範圍；下方顯示「選擇範圍」](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![2026 年 10 月的日曆，含月份與年份下拉式選單，並將 12 日至 16 日醒目標示為一個範圍；下方顯示「選擇範圍」](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[時間選擇器](/experimental/fluidui/reference/components/time-picker/)
![一個顯示07:30的時間欄位，位於「鬧鐘設定於07:30」這行文字的上方](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![一個顯示07:30的時間欄位，位於「鬧鐘設定於07:30」這行文字的上方](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[色彩選擇器](/experimental/fluidui/reference/components/color-picker/)
![一個色彩選擇器，包含紫色飽和度方塊、色相滑桿，以及顯示 7C3AED 的十六進位欄位；下方顯示「強調色 #7C3AED」](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![一個色彩選擇器，包含紫色飽和度方塊、色相滑桿，以及顯示 7C3AED 的十六進位欄位；下方顯示「強調色 #7C3AED」](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## 顯示

@cards{cols="3"}
[文字](/experimental/fluidui/reference/components/text/)
![三行文字：一般句子、較大的粗體文字，以及以刪節號截短的長文字](/assets/fluidui/reference/text-dark.webp?theme=dark)
![三行文字：一般句子、較大的粗體文字，以及以刪節號截短的長文字](/assets/fluidui/reference/text-light.webp?theme=light)
---
[排版](/experimental/fluidui/reference/components/typography/)
![由大至小依序為大型標題、較小的章節標題、導言段落、內文、縮排引文，以及弱化顯示的附註](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![由大至小依序為大型標題、較小的章節標題、導言段落、內文、縮排引文，以及弱化顯示的附註](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[徽章](/experimental/fluidui/reference/components/badge/)
![上排有四個徽章：「預設」、「次要」、「外框」和「破壞性」；下排有三個帶色調的徽章：綠色的「已發布」、琥珀色的「審查中」，以及紫色的「Beta」](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![上排有四個徽章：「預設」、「次要」、「外框」和「破壞性」；下排有三個帶色調的徽章：綠色的「已發布」、琥珀色的「審查中」，以及紫色的「Beta」](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[頭像](/experimental/fluidui/reference/components/avatar/)
![三個尺寸依序增大的圓形頭像，分別顯示姓名縮寫 MK、AL 和 JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![三個尺寸依序增大的圓形頭像，分別顯示姓名縮寫 MK、AL 和 JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[頭像群組](/experimental/fluidui/reference/components/avatar-group/)
![上方是一疊相互重疊的四個圓形，其中三個顯示姓名縮寫，第四個顯示 +3；下方是一排三個各自分開的較大頭像](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![上方是一疊相互重疊的四個圓形，其中三個顯示姓名縮寫，第四個顯示 +3；下方是一排三個各自分開的較大頭像](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[鍵盤按鍵](/experimental/fluidui/reference/components/kbd/)
![兩行文字，每行後方都有按鍵圖示：「儲存」後方是 Ctrl 和 S；「命令選擇區」後方是 Command、Shift 和 P 鍵](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![兩行文字，每行後方都有按鍵圖示：「儲存」後方是 Ctrl 和 S；「命令選擇區」後方是 Command、Shift 和 P 鍵](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[圖示](/experimental/fluidui/reference/components/icon/)
![一排四個圖示：放大鏡、紅色愛心、細線條齒輪，以及較大的星形](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![一排四個圖示：放大鏡、紅色愛心、細線條齒輪，以及較大的星形](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[圖片](/experimental/fluidui/reference/components/image/)
![一張藍色、紫色與藍綠色漸層圖片，以圓角繪製兩次：一次是寬幅 16:9 矩形，一次是正方形，兩者都經裁切以填滿區域；旁邊是一個 SVG，呈現帶有白色勾號的紫色圓形](/assets/fluidui/reference/image-dark.webp?theme=dark)
![一張藍色、紫色與藍綠色漸層圖片，以圓角繪製兩次：一次是寬幅 16:9 矩形，一次是正方形，兩者都經裁切以填滿區域；旁邊是一個 SVG，呈現帶有白色勾號的紫色圓形](/assets/fluidui/reference/image-light.webp?theme=light)
---
[自訂繪圖](/experimental/fluidui/reference/components/custom/)
![三個帶有標籤的長條：儲存空間，已使用 72%；記憶體，已使用 35%；以及電池，剩餘 90%。每個長條都是圓角灰色軌道，並依相應比例填入強調色](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![三個帶有標籤的長條：儲存空間，已使用 72%；記憶體，已使用 35%；以及電池，剩餘 90%。每個長條都是圓角灰色軌道，並依相應比例填入強調色](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[分隔線](/experimental/fluidui/reference/components/separator/)
![一個標題和一句標語，下方是一條水平線，再下方是「文件」、「原始碼」和「部落格」三個連結，以短垂直線分隔](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![一個標題和一句標語，下方是一條水平線，再下方是「文件」、「原始碼」和「部落格」三個連結，以短垂直線分隔](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[骨架畫面](/experimental/fluidui/reference/components/skeleton/)
![一個灰色圓形，旁邊有兩條長度不同的灰色橫條，構成帶有標題和副標題的頭像版面輪廓](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![一個灰色圓形，旁邊有兩條長度不同的灰色橫條，構成帶有標題和副標題的頭像版面輪廓](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[載入指示器](/experimental/fluidui/reference/components/spinner/)
![「正在同步您的資料庫」文字旁有一個小型載入指示器](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![「正在同步您的資料庫」文字旁有一個小型載入指示器](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[進度](/experimental/fluidui/reference/components/progress/)
![兩個附有說明文字的進度列：「正在上傳相片：60%」的進度列已填滿一部分；「備份完成」的進度列已填滿至末端](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![兩個附有說明文字的進度列：「正在上傳相片：60%」的進度列已填滿一部分；「備份完成」的進度列已填滿至末端](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[狀態圓點](/experimental/fluidui/reference/components/status-dot/)
![四列內容，每列都有一個彩色圓點和一個標籤：琥珀色代表「建置執行中」、綠色代表「測試通過」、紅色代表「部署失敗」，灰色代表「代理程式離線」](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![四列內容，每列都有一個彩色圓點和一個標籤：琥珀色代表「建置執行中」、綠色代表「測試通過」、紅色代表「部署失敗」，灰色代表「代理程式離線」](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[警示](/experimental/fluidui/reference/components/alert/)
![兩個帶有框線的橫幅：「變更已儲存」附有說明，而「無法連線」採用紅色破壞性樣式](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![兩個帶有框線的橫幅：「變更已儲存」附有說明，而「無法連線」採用紅色破壞性樣式](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[通知](/experimental/fluidui/reference/components/notification/)
![三張堆疊的通知卡片：「更新已就緒」是資訊通知、「上傳完成」是成功通知，而「儲存空間即將用盡」是警告通知；每張卡片都有一個符號和一個關閉按鈕](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![三張堆疊的通知卡片：「更新已就緒」是資訊通知、「上傳完成」是成功通知，而「儲存空間即將用盡」是警告通知；每張卡片都有一個符號和一個關閉按鈕](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[空白狀態](/experimental/fluidui/reference/components/empty/)
![置中的內容：資料夾圖示位於「尚無專案」標題上方，下方有一行說明和一個「建立專案」按鈕](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![置中的內容：資料夾圖示位於「尚無專案」標題上方，下方有一行說明和一個「建立專案」按鈕](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[卡片](/experimental/fluidui/reference/components/card/)
![一張標題為「團隊方案」的卡片，標題右側有「熱門」徽章，並包含說明、價格、關於席次的一行文字，以及「選擇方案」按鈕](/assets/fluidui/reference/card-dark.webp?theme=dark)
![一張標題為「團隊方案」的卡片，標題右側有「熱門」徽章，並包含說明、價格、關於席次的一行文字，以及「選擇方案」按鈕](/assets/fluidui/reference/card-light.webp?theme=light)
---
[項目](/experimental/fluidui/reference/components/item/)
![兩個清單列：Documentation 列有圖示和外框，Release notes 列沒有圖示和外框](/assets/fluidui/reference/item-dark.webp?theme=dark)
![兩個清單列：Documentation 列有圖示和外框，Release notes 列沒有圖示和外框](/assets/fluidui/reference/item-light.webp?theme=light)
---
[長寬比](/experimental/fluidui/reference/components/aspect-ratio/)
![一張顯示文字16：9的卡片，寬度大於高度，比例為16比9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![一張顯示文字16：9的卡片，寬度大於高度，比例為16比9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## 疊加層與選單

@cards{cols="3"}
[對話方塊](/experimental/fluidui/reference/components/dialog/)
![已開啟、標題為「Edit profile」的對話方塊，其中包含說明、文字輸入欄位和「Done」按鈕；下方是已變暗的視窗，其中有用來開啟此對話方塊的「Open dialog」按鈕](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![已開啟、標題為「Edit profile」的對話方塊，其中包含說明、文字輸入欄位和「Done」按鈕；下方是已變暗的視窗，其中有用來開啟此對話方塊的「Open dialog」按鈕](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[警示對話方塊](/experimental/fluidui/reference/components/alert-dialog/)
![已開啟、詢問「Delete this project?」的警示對話方塊，其中有無法復原的警告，以及「Cancel」和「Delete」按鈕；下方是已變暗且含有「Delete project」按鈕的視窗](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![已開啟、詢問「Delete this project?」的警示對話方塊，其中有無法復原的警告，以及「Cancel」和「Delete」按鈕；下方是已變暗且含有「Delete project」按鈕的視窗](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[側邊面板](/experimental/fluidui/reference/components/sheet/)
![視窗右側已開啟、標題為「Settings」的面板，其中包含說明、顯示名稱輸入欄位、已開啟的「Email notifications」開關和「Save changes」按鈕；下方是已變暗的視窗](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![視窗右側已開啟、標題為「Settings」的面板，其中包含說明、顯示名稱輸入欄位、已開啟的「Email notifications」開關和「Save changes」按鈕；下方是已變暗的視窗](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[抽屜](/experimental/fluidui/reference/components/drawer/)
![視窗底部開啟的抽屜，包含拖曳控點、「每日活動目標」標題、說明、滑桿和「完成」按鈕，背景視窗已變暗](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![視窗底部開啟的抽屜，包含拖曳控點、「每日活動目標」標題、說明、滑桿和「完成」按鈕，背景視窗已變暗](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[彈出框](/experimental/fluidui/reference/components/popover/)
![「Dimensions」按鈕下方已開啟的彈出框，其中有標題「Dimensions」、淡色提示，以及寬度和高度兩個輸入欄位](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![「Dimensions」按鈕下方已開啟的彈出框，其中有標題「Dimensions」、淡色提示，以及寬度和高度兩個輸入欄位](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[工具提示](/experimental/fluidui/reference/components/tooltip/)
![「Save」按鈕下方有一個與其左側邊緣對齊的小型提示，內容為「Save the document (Ctrl+S)」，旁邊是「Share」按鈕](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![「Save」按鈕下方有一個與其左側邊緣對齊的小型提示，內容為「Save the document (Ctrl+S)」，旁邊是「Share」按鈕](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[懸停卡片](/experimental/fluidui/reference/components/hover-card/)
![一行「Released by」文字和一個「@wails」連結，連結下方開啟了標題為「The Wails team」並附有簡短說明的卡片](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![一行「Released by」文字和一個「@wails」連結，連結下方開啟了標題為「The Wails team」並附有簡短說明的卡片](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[快顯通知](/experimental/fluidui/reference/components/toast/)
![一個含有「Save」和「Fail」按鈕的視窗，右下角有兩張快顯通知卡片：一張顯示「Changes saved」，並含有「Undo」和「Dismiss」按鈕；另一張以紅色顯示「Could not save」](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![一個含有「Save」和「Fail」按鈕的視窗，右下角有兩張快顯通知卡片：一張顯示「Changes saved」，並含有「Undo」和「Dismiss」按鈕；另一張以紅色顯示「Could not save」](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[下拉式選單](/experimental/fluidui/reference/components/dropdown-menu/)
![「My account」按鈕下方已開啟的選單，其中依序列出附有快速鍵的「Profile」、「Billing」、分隔線、已勾選的「Compact view」，以及附有子選單箭頭的「Help」](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![「My account」按鈕下方已開啟的選單，其中依序列出附有快速鍵的「Profile」、「Billing」、分隔線、已勾選的「Compact view」，以及附有子選單箭頭的「Help」](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[快顯功能表](/experimental/fluidui/reference/components/context-menu/)
![名為「Quarterly report.pdf」的檔案列，旁邊開啟了選單，其中依序列出「Open」、「Rename」、分隔線，以及紅色的「Move to trash」](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![名為「Quarterly report.pdf」的檔案列，旁邊開啟了選單，其中依序列出「Open」、「Rename」、分隔線，以及紅色的「Move to trash」](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[命令面板](/experimental/fluidui/reference/components/command/)
![命令面板中有顯示「Type a command or search」的搜尋框，以及「File」和「View」兩組操作，每個操作都附有鍵盤快速鍵](/assets/fluidui/reference/command-dark.webp?theme=dark)
![命令面板中有顯示「Type a command or search」的搜尋框，以及「File」和「View」兩組操作，每個操作都附有鍵盤快速鍵](/assets/fluidui/reference/command-light.webp?theme=light)
---
[選單列](/experimental/fluidui/reference/components/menubar/)
![選單列上方有一行「Last action: none」，選單列包含「File」、「Edit」和「View」；其下方開啟了「File」選單，列出「New window」、「Open」、分隔線和「Quit」，每個項目都附有快速鍵](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![選單列上方有一行「Last action: none」，選單列包含「File」、「Edit」和「View」；其下方開啟了「File」選單，列出「New window」、「Open」、分隔線和「Quit」，每個項目都附有快速鍵](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## 導覽

@cards{cols="3"}
[分頁標籤](/experimental/fluidui/reference/components/tabs/)
![一列包含「Account」、「Password」和淡色「Billing」的三個分頁標籤；「Account」分頁已選取，下方是包含顯示名稱欄位的對應卡片](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![一列包含「Account」、「Password」和淡色「Billing」的三個分頁標籤；「Account」分頁已選取，下方是包含顯示名稱欄位的對應卡片](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[手風琴式選單](/experimental/fluidui/reference/components/accordion/)
![含有展開箭頭的三個問題清單；第一個關於運送的問題已展開並顯示答案，另外兩個則為收合狀態](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![含有展開箭頭的三個問題清單；第一個關於運送的問題已展開並顯示答案，另外兩個則為收合狀態](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[可收合區塊](/experimental/fluidui/reference/components/collapsible/)
![標示「Show changed files」且附有展開圖示的外框按鈕，下方是已展開的三個檔名清單](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![標示「Show changed files」且附有展開圖示的外框按鈕，下方是已展開的三個檔名清單](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[麵包屑導覽](/experimental/fluidui/reference/components/breadcrumb/)
![依序顯示「Home」、「Components」和「Breadcrumb」的路徑，各項之間以箭頭分隔，最後一項以粗體顯示；下方有一行提示點選麵包屑項目](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![依序顯示「Home」、「Components」和「Breadcrumb」的路徑，各項之間以箭頭分隔，最後一項以粗體顯示；下方有一行提示點選麵包屑項目](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[路徑列](/experimental/fluidui/reference/components/path-bar/)
![由「Home」、「Projects」、「website」、「assets」和「images」組成的五階段路徑，各階段之間以箭頭分隔，最後一個階段醒目顯示；下方有一行提示點選資料夾](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![由「Home」、「Projects」、「website」、「assets」和「images」組成的五階段路徑，各階段之間以箭頭分隔，最後一個階段醒目顯示；下方有一行提示點選資料夾](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[分頁導覽](/experimental/fluidui/reference/components/pagination/)
![一列從1到12的頁碼，其中第4頁以外框標示為目前頁面；下方一行顯示「第4頁，共12頁」](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![一列從1到12的頁碼，其中第4頁以外框標示為目前頁面；下方一行顯示「第4頁，共12頁」](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[導覽選單](/experimental/fluidui/reference/components/navigation-menu/)
![包含「Guides」、「Components」和「Changelog」的選單列；其下方已開啟「Guides」彈出式選單，其中有標題「Learn the toolkit」，以及「Installation」和「First app」兩個無邊框按鈕](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![包含「Guides」、「Components」和「Changelog」的選單列；其下方已開啟「Guides」彈出式選單，其中有標題「Learn the toolkit」，以及「Installation」和「First app」兩個無邊框按鈕](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[側邊欄](/experimental/fluidui/reference/components/sidebar/)
![一個標題為 Acme 的直式側邊欄，列出收件匣、專案、行事曆與設定，其中收件匣為啟用狀態，頁尾顯示「已以 Alex 身分登入」；旁邊有一行文字提示選擇目的地](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![一個標題為 Acme 的直式側邊欄，列出收件匣、專案、行事曆與設定，其中收件匣為啟用狀態，頁尾顯示「已以 Alex 身分登入」；旁邊有一行文字提示選擇目的地](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[來源列表](/experimental/fluidui/reference/components/source-list/)
![一個帶有底色的側邊欄，其中「喜好項目」區段包含「最近使用」、「文件」與「下載項目」，「位置」區段包含 Macintosh HD 與 Cloud；目前選取「最近使用」，旁邊顯示所選項目的名稱](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![一個帶有底色的側邊欄，其中「喜好項目」區段包含「最近使用」、「文件」與「下載項目」，「位置」區段包含 Macintosh HD 與 Cloud；目前選取「最近使用」，旁邊顯示所選項目的名稱](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[輪播](/experimental/fluidui/reference/components/carousel/)
![輪播中一張標題為「山脈」的卡片，顯示第 1 張相片，共 4 張，兩側分別有圓形的上一張與下一張箭頭按鈕](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![輪播中一張標題為「山脈」的卡片，顯示第 1 張相片，共 4 張，兩側分別有圓形的上一張與下一張箭頭按鈕](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[卡片堆疊](/experimental/fluidui/reference/components/card-stack/)
![一張標題為「建立帳號」的卡片，顯示第 1 步，共 3 步，後方露出另外兩張卡片的邊緣，右下角有 1 / 3 計數器以及上一張與下一張箭頭](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![一張標題為「建立帳號」的卡片，顯示第 1 步，共 3 步，後方露出另外兩張卡片的邊緣，右下角有 1 / 3 計數器以及上一張與下一張箭頭](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## 版面配置

@cards{cols="3"}
[彈性盒](/experimental/fluidui/reference/components/flex/)
![一張發行卡片：第一列顯示標題「發行 2.4」，右側有「分享」與「發佈」按鈕；下方是一列自動換行的標籤，接著是分隔線，頁尾左側顯示日期、右側顯示大小](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![一張發行卡片：第一列顯示標題「發行 2.4」，右側有「分享」與「發佈」按鈕；下方是一列自動換行的標籤，接著是分隔線，頁尾左側顯示日期、右側顯示大小](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[網格](/experimental/fluidui/reference/components/grid/)
![同一列有三張等寬卡片，分別為「訪客」、「訂單」與「營收」，每張都顯示一個大型數字；下方另有第四張「摘要」卡片，其中包含一行文字並橫跨整個寬度](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![同一列有三張等寬卡片，分別為「訪客」、「訂單」與「營收」，每張都顯示一個大型數字；下方另有第四張「摘要」卡片，其中包含一行文字並橫跨整個寬度](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[捲動區域](/experimental/fluidui/reference/components/scroll-area/)
![一個帶外框的方塊，顯示從 2.30.0 開始往下排列的版本清單；清單在方塊底部被截斷並附有捲軸，上方有一行文字提示捲動清單](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![一個帶外框的方塊，顯示從 2.30.0 開始往下排列的版本清單；清單在方塊底部被截斷並附有捲軸，上方有一行文字提示捲動清單](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[可調整大小](/experimental/fluidui/reference/components/resizable/)
![兩張並排的卡片，左側為「資料夾」，右側為「訊息」，中間有一條附拖曳控點的分隔線](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![兩張並排的卡片，左側為「資料夾」，右側為「訊息」，中間有一條附拖曳控點的分隔線](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[停駐式工作區](/experimental/fluidui/reference/components/dock-workspace/)
![一個工作區，左側為「檔案」分頁群組，右上方為 main.go 與 notes.md 編輯器群組，其下方為「主控台」群組；每個群組都有分頁列](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![一個工作區，左側為「檔案」分頁群組，右上方為 main.go 與 notes.md 編輯器群組，其下方為「主控台」群組；每個群組都有分頁列](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[方向](/experimental/fluidui/reference/components/direction/)
![一份由右至左排列的表單：右側有阿拉伯文的使用者名稱標籤、一個含阿拉伯文預留位置文字的文字欄位，以及兩個從右側邊緣開始排列、以阿拉伯文標示的「儲存」與「取消」按鈕](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![一份由右至左排列的表單：右側有阿拉伯文的使用者名稱標籤、一個含阿拉伯文預留位置文字的文字欄位，以及兩個從右側邊緣開始排列、以阿拉伯文標示的「儲存」與「取消」按鈕](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[平移與縮放](/experimental/fluidui/reference/components/pan-zoom/)
![一個點狀畫布，其中有一張標題為「發佈海報」的卡片，並有一行文字提示讀者捲動以縮放、拖曳背景以平移](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![一個點狀畫布，其中有一張標題為「發佈海報」的卡片，並有一行文字提示讀者捲動以縮放、拖曳背景以平移](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## 資料

@cards{cols="3"}
[資料網格](/experimental/fluidui/reference/components/data-grid/)
![一個檔案資料網格，包含「名稱」、「種類」、「大小」與「修改時間」欄；表頭附有排序與調整大小控點，頁尾則有資料列總數、每頁筆數與分頁控制項](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![一個檔案資料網格，包含「名稱」、「種類」、「大小」與「修改時間」欄；表頭附有排序與調整大小控點，頁尾則有資料列總數、每頁筆數與分頁控制項](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[表格](/experimental/fluidui/reference/components/table/)
![一個包含四張發票的表格，欄位為「發票」、「客戶」、「狀態」與「金額」，其中金額靠右對齊](/assets/fluidui/reference/table-dark.webp?theme=dark)
![一個包含四張發票的表格，欄位為「發票」、「客戶」、「狀態」與「金額」，其中金額靠右對齊](/assets/fluidui/reference/table-light.webp?theme=light)
---
[資料表格](/experimental/fluidui/reference/components/data-table/)
![一個發票資料表格，包含搜尋方塊、「欄」按鈕、可排序的欄標題、每列各一個核取方塊，以及含分頁控制項與所選項目數量的頁尾](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![一個發票資料表格，包含搜尋方塊、「欄」按鈕、可排序的欄標題、每列各一個核取方塊，以及含分頁控制項與所選項目數量的頁尾](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[樹狀檢視](/experimental/fluidui/reference/components/tree-view/)
![一個 Go 專案的樹狀結構，其中 cmd 與 internal 資料夾已展開，並顯示檔案圖示及各名稱後方的檔案大小；目前選取 server 檔案](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![一個 Go 專案的樹狀結構，其中 cmd 與 internal 資料夾已展開，並顯示檔案圖示及各名稱後方的檔案大小；目前選取 server 檔案](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[虛擬清單](/experimental/fluidui/reference/components/virtual-list/)
![一個可捲動的清單，以等寬字型顯示帶編號的記錄行，下方有一行文字指出目前是哪一行](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![一個可捲動的清單，以等寬字型顯示帶編號的記錄行，下方有一行文字指出目前是哪一行](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[虛擬網格](/experimental/fluidui/reference/components/virtual-grid/)
![一個相片卡片網格，每張卡片都有彩色預覽與檔案名稱；其中一張卡片已選取，下方有一行文字指出所選的是哪一張](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![一個相片卡片網格，每張卡片都有彩色預覽與檔案名稱；其中一張卡片已選取，下方有一行文字指出所選的是哪一張](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[圖表](/experimental/fluidui/reference/components/chart/)
![一張顯示六個月每月造訪次數的長條圖，每個月份都有一根藍色的 Web 長條與另一根 Mobile 長條，並附有圖例及下方的一行文字](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![一張顯示六個月每月造訪次數的長條圖，每個月份都有一根藍色的 Web 長條與另一根 Mobile 長條，並附有圖例及下方的一行文字](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[蜂巢圖](/experimental/fluidui/reference/components/honeycomb/)
![一個帶有標題的六角形圖塊網格，每座城市各有一個圖塊；每個圖塊顯示該城市的訂單數量，並依數量以淺紫至深紫色呈現，下方附有從18到95的圖例](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![一個帶有標題的六角形圖塊網格，每座城市各有一個圖塊；每個圖塊顯示該城市的訂單數量，並依數量以淺紫至深紫色呈現，下方附有從18到95的圖例](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[檢查器清單](/experimental/fluidui/reference/components/inspector-list/)
![button.primary 的 CSS 宣告清單，每個宣告都有核取方塊、名稱、值與來源行；其中一個色彩值附有藍色色票，另有一個宣告被刪除線劃掉](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![button.primary 的 CSS 宣告清單，每個宣告都有核取方塊、名稱、值與來源行；其中一個色彩值附有藍色色票，另有一個宣告被刪除線劃掉](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[大綱檢視](/experimental/fluidui/reference/components/outline-view/)
![一份 HTML 文件的大綱，其中 html、body 與 main 均已展開，每個元素都以標籤形式繪製，下方有一行文字指出目前選取的元素](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![一份 HTML 文件的大綱，其中 html、body 與 main 均已展開，每個元素都以標籤形式繪製，下方有一行文字指出目前選取的元素](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[盒模型](/experimental/fluidui/reference/components/box-model/)
![一組巢狀方塊，依序標示 margin、border 與 padding，包圍一個尺寸為 320 × 96 的內容方塊](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![一組巢狀方塊，依序標示 margin、border 與 padding，包圍一個尺寸為 320 × 96 的內容方塊](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[像素網格](/experimental/fluidui/reference/components/pixel-grid/)
![由方格組成的網格，紅色方格排列成愛心，下方一行顯示指標目前位於哪一列和哪一欄](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![由方格組成的網格，紅色方格排列成愛心，下方一行顯示指標目前位於哪一列和哪一欄](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[力導向圖](/experimental/fluidui/reference/components/force-graph/)
![以彩色圓形和連線呈現七個 Go 套件的關聯圖，其中已選取 server 套件，下方一行顯示其名稱](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![以彩色圓形和連線呈現七個 Go 套件的關聯圖，其中已選取 server 套件，下方一行顯示其名稱](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[流程圖](/experimental/fluidui/reference/components/flow/)
![點狀背景上的工作流程畫布，Webhook 節點連接至 Validate 和 Save 節點，兩者再連接至 Notify 節點，並以箭頭及單行標籤呈現](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![點狀背景上的工作流程畫布，Webhook 節點連接至 Validate 和 Save 節點，兩者再連接至 Notify 節點，並以箭頭及單行標籤呈現](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## 文件

@cards{cols="3"}
[Markdown 檢視器](/experimental/fluidui/reference/components/markdown-view/)
![一份 Markdown 文件，包含「開始使用」標題、一個連結、兩欄的命令表格、一個 Go 程式碼區塊，以及下方顯示最後一個連結的一行文字](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![一份 Markdown 文件，包含「開始使用」標題、一個連結、兩欄的命令表格、一個 Go 程式碼區塊，以及下方顯示最後一個連結的一行文字](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[文字檢視器](/experimental/fluidui/reference/components/text-view/)
![一份 Go 原始碼檔案，包含行號，以及以語法色彩標示的關鍵字、字串和函式呼叫](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![一份 Go 原始碼檔案，包含行號，以及以語法色彩標示的關鍵字、字串和函式呼叫](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[RTF 編輯器](/experimental/fluidui/reference/components/rich-text-editor/)
![編輯器中顯示版本資訊，包含標題、一段含粗體和斜體文字的段落，以及項目符號清單，下方顯示字元數](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![編輯器中顯示版本資訊，包含標題、一段含粗體和斜體文字的段落，以及項目符號清單，下方顯示字元數](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[差異檢視器](/experimental/fluidui/reference/components/diff-view/)
![Go 函式的統一格式差異，其中一行以紅色標示為刪除，兩行以綠色標示為新增，左側顯示行號](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Go 函式的統一格式差異，其中一行以紅色標示為刪除，兩行以綠色標示為新增，左側顯示行號](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[終端機](/experimental/fluidui/reference/components/terminal/)
![終端機上方有「執行測試」按鈕；終端機內有綠色提示字元、命令 go test、一行通過測試的套件資訊、一行紅色的 FAIL，以及新的提示字元](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![終端機上方有「執行測試」按鈕；終端機內有綠色提示字元、命令 go test、一行通過測試的套件資訊、一行紅色的 FAIL，以及新的提示字元](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## 媒體

@cards{cols="3"}
[地圖](/experimental/fluidui/reference/components/map/)
![西歐地圖上有倫敦、巴黎和柏林三個標記，其中一角有縮放按鈕，底部有來源標示；地圖上方一行文字提示讀者拖曳、捲動並按一下標記](/assets/fluidui/reference/map-dark.webp?theme=dark)
![西歐地圖上有倫敦、巴黎和柏林三個標記，其中一角有縮放按鈕，底部有來源標示；地圖上方一行文字提示讀者拖曳、捲動並按一下標記](/assets/fluidui/reference/map-light.webp?theme=light)
---
[PDF 檢視器](/experimental/fluidui/reference/components/pdf-viewer/)
![PDF 檢視器的工具列包含翻頁箭頭、頁碼方塊和縮放按鈕，左側有一欄頁面縮圖，旁邊顯示《This is Wales》手冊封面，畫面是一座教堂尖塔下方有彩色房屋的港口城鎮](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![PDF 檢視器的工具列包含翻頁箭頭、頁碼方塊和縮放按鈕，左側有一欄頁面縮圖，旁邊顯示《This is Wales》手冊封面，畫面是一座教堂尖塔下方有彩色房屋的港口城鎮](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[影像比較](/experimental/fluidui/reference/components/image-comparison/)
![同一幅風景繪製兩次，垂直分隔線左側採用冷色調，右側採用暖色調，角落分別有「原始」和「調色後」標籤，分隔線上有圓形控點](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![同一幅風景繪製兩次，垂直分隔線左側採用冷色調，右側採用暖色調，角落分別有「原始」和「調色後」標籤，分隔線上有圓形控點](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[影片](/experimental/fluidui/reference/components/video/)
![正在播放 Casi 的音樂錄影帶《Lion》，下方一列控制項依序為暫停、時間軸、時間、靜音、音量和全螢幕](/assets/fluidui/reference/video-dark.webp?theme=dark)
![正在播放 Casi 的音樂錄影帶《Lion》，下方一列控制項依序為暫停、時間軸、時間、靜音、音量和全螢幕](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## 對話

@cards{cols="3"}
[對話](/experimental/fluidui/reference/components/conversation/)
![使用者與助理之間的對話：兩則使用者訊息，以及一則助理回覆，其中「讀取 config.go」列標示為已完成，「執行 go test」列標示為執行中](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![使用者與助理之間的對話：兩則使用者訊息，以及一則助理回覆，其中「讀取 config.go」列標示為已完成，「執行 go test」列標示為執行中](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[訊息捲動器](/experimental/fluidui/reference/components/message-scroller/)
![可捲動的歷史記錄，先顯示「今天」標記，接著交替顯示使用者與 CI 的訊息，右側有捲軸](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![可捲動的歷史記錄，先顯示「今天」標記，接著交替顯示使用者與 CI 的訊息，右側有捲軸](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[訊息](/experimental/fluidui/reference/components/message/)
![三則訊息：右側是一則使用者訊息，左側是一則 Riley 的訊息，包含「已讀」狀態以及「回覆」和「複製」動作，另有一則 Riley 已加入的系統通知](/assets/fluidui/reference/message-dark.webp?theme=dark)
![三則訊息：右側是一則使用者訊息，左側是一則 Riley 的訊息，包含「已讀」狀態以及「回覆」和「複製」動作，另有一則 Riley 已加入的系統通知](/assets/fluidui/reference/message-light.webp?theme=light)
---
[對話泡泡](/experimental/fluidui/reference/components/bubble/)
![一個內容為「中午吃午餐」的已接收對話泡泡，以及右側一個已傳送的對話泡泡，其「讚」回應顯示計數 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![一個內容為「中午吃午餐」的已接收對話泡泡，以及右側一個已傳送的對話泡泡，其「讚」回應顯示計數 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[訊息編輯器](/experimental/fluidui/reference/components/composer/)
![訊息方塊的預留位置文字為「撰寫回覆」，並有關於 Enter 和 Shift+Enter 的提示及「傳送」按鈕，下方另有一行狀態資訊](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![訊息方塊的預留位置文字為「撰寫回覆」，並有關於 Enter 和 Shift+Enter 的提示及「傳送」按鈕，下方另有一行狀態資訊](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[提示詞輸入框](/experimental/fluidui/reference/components/prompt-input/)
![多行提示詞方塊的預留位置文字為「要求助理變更某項內容」，底部有提示和「傳送」按鈕，下方另有一行狀態資訊](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![多行提示詞方塊的預留位置文字為「要求助理變更某項內容」，底部有提示和「傳送」按鈕，下方另有一行狀態資訊](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[附件](/experimental/fluidui/reference/components/attachment/)
![三個檔案標籤：已完成且附有移除按鈕的 report.pdf、上傳進度為 60% 的 design-assets.zip，以及處於錯誤狀態的 contract.docx](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![三個檔案標籤：已完成且附有移除按鈕的 report.pdf、上傳進度為 60% 的 design-assets.zip，以及處於錯誤狀態的 contract.docx](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[標記](/experimental/fluidui/reference/components/marker/)
![訊息上方有「今天」標記，下方則有「未讀訊息」標記，並附註新活動從這裡開始](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![訊息上方有「今天」標記，下方則有「未讀訊息」標記，並附註新活動從這裡開始](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[推理](/experimental/fluidui/reference/components/reasoning/)
![兩個推理列：一個展開的「思考」列，內含兩段 Markdown；另一個「思考中」列仍在執行](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![兩個推理列：一個展開的「思考」列，內含兩段 Markdown；另一個「思考中」列仍在執行](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[工具呼叫](/experimental/fluidui/reference/components/tool-call/)
![四列工具呼叫：已完成的「讀取」、已展開且顯示彩色差異的「編輯」、執行中的 Bash，以及執行失敗的 Bash](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![四列工具呼叫：已完成的「讀取」、已展開且顯示彩色差異的「編輯」、執行中的 Bash，以及執行失敗的 Bash](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[工作群組](/experimental/fluidui/reference/components/work-group/)
![一個已摺疊的工作群組，顯示已執行2個命令並讀取2個檔案；其下方是一個已展開且仍在執行的群組，其中顯示已完成的「讀取」和執行中的 go test](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![一個已摺疊的工作群組，顯示已執行2個命令並讀取2個檔案；其下方是一個已展開且仍在執行的群組，其中顯示已完成的「讀取」和執行中的 go test](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[工作清單](/experimental/fluidui/reference/components/task-list/)
![包含四個步驟的清單：第一個已勾選，第二個標示為執行中，另外兩個正在等待](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![包含四個步驟的清單：第一個已勾選，第二個標示為執行中，另外兩個正在等待](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[計畫卡片](/experimental/fluidui/reference/components/plan-card/)
![一張計畫卡片，包含標題、三個編號步驟、標頭中的選單按鈕，以及「繼續規劃」和「實作計畫」按鈕，下方另有一列狀態資訊](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![一張計畫卡片，包含標題、三個編號步驟、標頭中的選單按鈕，以及「繼續規劃」和「實作計畫」按鈕，下方另有一列狀態資訊](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[核准要求](/experimental/fluidui/reference/components/approval-request/)
![一張命令核准卡片，以等寬字型顯示 go test 命令及其原因，並顯示「正在等待核准」這一列，其中包含「拒絕」和「核准」按鈕及「更多」選單，下方另有一列狀態資訊](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![一張命令核准卡片，以等寬字型顯示 go test 命令及其原因，並顯示「正在等待核准」這一列，其中包含「拒絕」和「核准」按鈕及「更多」選單，下方另有一列狀態資訊](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[問卷](/experimental/fluidui/reference/components/questionnaire/)
![一份顯示第一個問題「選擇您的工作區」的問卷，提供「個人」和「團隊」選項，並包含進度列、「返回」和「繼續」按鈕，下方另有一列狀態資訊](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![一份顯示第一個問題「選擇您的工作區」的問卷，提供「個人」和「團隊」選項，並包含進度列、「返回」和「繼續」按鈕，下方另有一列狀態資訊](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
