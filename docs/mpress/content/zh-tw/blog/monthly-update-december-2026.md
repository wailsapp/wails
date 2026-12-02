---
title: "每月更新：2026年12月"
description: "次要版本改為每兩週發布一次，GPU 算繪的 UI 正在測試中，Wails v2進入維護模式。"
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
sourcePath: "blog/monthly-update-december-2026.md"
---

歡迎閱讀第一期 Wails 每月更新。每個月，我們都會分享 Wails 發布方式的變化、我們正在進行的工作，以及您需要預先規劃的事項。

## 次要版本改為每兩週發布一次

發布v3.0.0時，我們原本計畫每週推出一個新的次要版本。但實際上並沒有做到：v3.1.0於11月1日推出，此後就再也沒有發布過次要版本。

等待一個非 nightly 版本長達一個月，實在太久了。修正和新功能一直陸續進入 nightly 版本，但如果您固定使用穩定版本，就還沒看到這些變更。

因此，我們要調整發布節奏。<strong>今後次要版本將每兩週發布一次。</strong>每兩週一次是我們能夠維持的時程，而且您收到變更的速度仍會比過去快得多。

其他一切維持不變：

- **Nightly 版本**照常提供，適合想在變更合併後立即取得最新內容的使用者。
- 當有緊急問題需要修正時，**緊急修正**仍會以修補版本的形式發布。
- <strong>`@latest`</strong>仍會解析為最新的穩定版本，我們也仍建議在正式環境中固定使用確切的版本。

請參閱[發布政策](/contributing/release-policy/)，了解版本、標籤和發布管道的運作方式。

## GPU 算繪的 UI 正在測試中

我們一直在為 Wails 開發 GPU 算繪的 UI，目前正在進行測試。初步結果看起來不錯。等到可以讓您試用時，我們會再分享更多資訊。

## Wails v2進入維護模式

發布v3.0.0時，我們曾表示v2不會消失，並會持續獲得關鍵更新。以下明確說明從現在起這代表什麼：

- <strong>不再新增功能。</strong>我們不會再為v2新增功能，也不會再接受新功能的 pull request。新功能應該加入v3。在v3.0.0於2026年10月26日發布之前開啟的功能 pull request，仍會針對v2進行審查。
- <strong>錯誤修正持續到2027年2月28日。</strong>在2027年2月底之前，我們將繼續修正v2的錯誤，並接受錯誤修正的 pull request。
- <strong>安全性更新將持續提供。</strong>我們會繼續為v2發布安全性修正。

如果您仍在使用v2，現在正是規劃遷移的好時機。[v3遷移指南](/migration/v2-to-v3/)說明了所有變更，您也可以在[Discord](https://discord.gg/JDdSxwjhGf)或[GitHub Discussions](https://github.com/wailsapp/wails/discussions)中提問。

感謝您使用 Wails 進行開發。我們下個月見！
