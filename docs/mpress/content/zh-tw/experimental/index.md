---
title: "實驗性功能"
description: "Wails v3 中進行中實驗的集中地——介紹這些實驗是什麼、為何存在，以及如何提供意見回饋。"
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="這裡是實驗區"}
本節中的所有內容顧名思義都是實驗。這裡的大多數功能都需要選擇啟用，且預設為關閉；所有功能都可能在不同版本之間變更形式、重新命名，甚至完全移除。除非已做好因應頻繁變動的準備，否則請勿使用它們建構任何關鍵功能。

@end

## 「實驗性」的含義

Wails 會公開推出實驗。我們認為實驗中的構想很有潛力，值得提早交到你手中，但尚未完全承諾採用。我們之所以*發布*實驗，是因為想從實際使用情況中學習，再決定它是否會成為 Wails 永久且受支援的一部分。

這表示本節中的所有內容都有以下幾項特性：

- <strong>需要選擇啟用。</strong>實驗絕不會變更`wails3`的預設行為。你必須刻意開啟它們（通常使用環境變數或建置旗標）；當它們關閉時，現有工作流程完全不受影響。若要選擇啟用 FluidUI，請使用 FluidUI 範本建立專案，或使用`WAILS_EXP_FLUIDUI=1`。Constructor 是例外：`wails3 constructor`不需要上述任一方式即可運作，執行它本身就表示選擇啟用。請參閱[開啟實驗](/experimental/fluidui/#turn-it-on)。
- <strong>它可能無法延續。</strong>有些實驗會發展為穩定功能，另一些則會徹底改造到面目全非，或遭到捨棄。我們寧可公開嘗試並快速學習，也不願只推出已經完全確定的內容。
- <strong>API 尚未定案。</strong>實驗在逐步成形的過程中，名稱、旗標、預設值和行為都可能在不同版本之間變動。版本資訊會特別說明這些變更，但請勿期待穩定功能所提供的穩定性保證。

## 我們希望收到你的意見回饋

這是最重要的部分。實驗能否延續，取決於實際使用者提供的意見回饋。如果你試用了其中一項，我們確實很想知道：

- 它適用於你的專案嗎？在哪些地方無法滿足需求？
- 它是否更快、更清楚、更好用——還是不值得切換？
- 必須滿足哪些條件，你才會預設使用它？

最有用的是具體的意見回饋：你執行了什麼、預期會發生什麼，以及實際發生了什麼。每項實驗在 GitHub Discussions 的**實驗**類別中都有各自的討論串。

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="實驗討論區" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="找到你所使用實驗的討論串，告訴我們使用結果、發生了哪些問題，或還缺少什麼。"}
@end

## 目前的實驗

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="使用 Go 建構不含網頁前端的原生桌面應用程式。其介面是由 GPU 繪製的單一 Go 檔案，AI 代理程式可查看並操作該介面。"}
@linkcard{title="Constructor" href="/experimental/constructor/" description="在 FluidUI 工具組上以視覺化方式配置檢視、將它們連接至 Go，並建置及封裝應用程式。"}
@linkcard{title="Wake" href="/experimental/wake/" description="試用原生 YAML 建置系統：透過單一精靈建立並設定專案、建置及封裝專案，或檢視從 Taskfile 單向移轉的內容。"}
@linkcard{title="無需 CGO 的建置" href="/experimental/purego/" description="使用 CGO_ENABLED=0 建置 macOS 和 Linux 應用程式：不需要 C 工具鏈，也能在沒有 Docker 的情況下進行交叉編譯。使用 WAILS_PUREGO=1 或 purego 建置標籤啟用。"}
@end
