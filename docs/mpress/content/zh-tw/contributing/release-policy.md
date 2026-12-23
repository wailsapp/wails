---
title: "發布政策"
description: "說明 Wails v3 如何為每夜版本與雙週發行版本編排版本號、維護者如何發行這些版本，以及使用者為何應固定版本。"
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## 以一張表說明整套模型

Wails v3依**固定時程，而非依功能**發布版本。在`v3.0.0`基準版本之後：

| 版本類型 | 標籤 | 發布頻率 | GitHub 發布版本 | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| 夜間版 | `v3.<next>.0-nightly.<YYYYMMDD>`（UTC 日期；若同一天重新執行，則附加`.N`） | 自動執行、每日執行，且僅在測試的發布範圍內已合併的 PR 產生使用者可見的版本說明時執行 | 預發布版本，**不會**標為 Latest | 相同版本但不含`v`，dist-tag 為`nightly` |
| 雙週 | `v3.<next>.0` | 自動執行，每隔一個星期日 Australia/Sydney 時間20:00<strong>（日期未確認）</strong> | 一般發布版本，標為 Latest | 相同版本，dist-tag 為`latest` |
| 緊急修補版 | `v3.<current>.<N>`, `N > 0` | 很少發布，手動執行 | 一般版本、Latest | 相同版本，dist-tag 為`latest` |
| 主要版本 | `v4.0.0` | 僅用於破壞性變更 | 一般發布版本 | `latest` |

`<next>`是最高的**已發行**v3次版本號加一。每夜版本是**下一個雙週發行版本**的預覽，因此其基準是最高的發行標籤（預發行版本不列入計算）：在熱修復`v3.1.1`之後，下一個每夜版本仍然是`v3.2.0-nightly.*`。每夜版本必須使用更高的版本號，因為預發行版本的排序會低於其對應的正式版本：`v3.0.0-nightly.<date>`會排在`v3.0.0`之前。

**次版本號遞增並不代表功能里程碑。**`v3.4.0`的意思是「`v3.3.0`之後的那次雙週發行」。要了解變更內容，請閱讀發行說明，而不是看版本號。

政策依版本的**格式**決定：帶有`-nightly.`尾碼的是夜間版；帶有任何其他尾碼（`-alpha`、`-beta`、`-rc`）的是正式發布前的舊版建置；沒有尾碼的則是發布版本。

### 同步版本

CLI、Go 模組與 npm 套件`@wailsio/runtime`採用**相同版本**，取自`v3/internal/version/version.txt`（標籤`v3.2.0-nightly.20261102`在 npm 上為`3.2.0-nightly.20261102`）。以`wails3 init`建立的專案會將`@wailsio/runtime`固定為 CLI 本身的版本；CLI 的開發建置則會退回使用`latest`。

## 完整範例

| 日期 | 事件 | 標籤 | `go install ...@latest`解析為 |
| --- | --- | --- | --- |
| 10月25日（星期日） | 正式版，手動發布 | `v3.0.0` | `v3.0.0` |
| 10月26日（星期一）至10月31日（星期六） | 夜間版 | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| 11月1日（星期日）20:00（雪梨時間） | 次要版本發布 | `v3.1.0` | `v3.1.0` |
| 11月2日（星期一） | 每夜版本（預覽下一個雙週發行版本） | `v3.2.0-nightly.20261102` | `v3.1.0` |
| 11月4日（星期三） | 從發布分支手動發布緊急修補版 | `v3.1.1` | `v3.1.1` |
| 雪梨時間 12 月6日（週日）20:00 | 每兩週一次（首次於`FORTNIGHTLY_ANCHOR_SYDNEY`） | `v3.2.0` | `v3.2.0` |
| 12 月13日（週日） | 休息週：不發行雙週版本，每夜建置版本照常發行 | | `v3.2.0` |
| 雪梨時間 12 月20日（週日）20:00 | 雙週 | `v3.3.0` | `v3.3.0` |

雙週發行版本的排序一律高於同版本號的所有每夜版本，而每夜版本永遠不會成為`@latest`。

## 使用者執行方式

| 目標 | 命令 |
| --- | --- |
| 最新發行版本（雙週或熱修復） | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`或`wails3 update cli` |
| **可重現（建議）** | 固定確切標籤：在`go.mod`、CI 與文件中使用`v3.1.0` |
| 夜間版 | 使用其確切標籤（`@v3.2.0-nightly.20261102`）、`wails3 update cli -nightly` |
| 任何類型的最新建置 | `wails3 update cli -pre` |
| Runtime npm 套件 | `@wailsio/runtime`（`latest` = 雙週/熱修復，`nightly` = 每夜版本） |

其原理如下：Go 會將`@latest`解析為**不含預發布尾碼**的最高標籤，而且只有在不存在發布版本時才會考慮預發布版本。Go Proxy 無法辨識 GitHub 的「pre-release」核取方塊，因此夜間版使用 semver 預發布尾碼，而不依賴該核取方塊。在正式環境中一律固定版本。

## 分支

| 分支 | 用途 |
| --- | --- |
| `master` | 開發與夜間版。 |
| `releases/**` | 用於一次性發布的短期分支：`v3.0.0`正式版與緊急修補版。必須執行與`master`相同的 CI。 |

雙週發行版本從`master`發行，但**不是從其最新提交發行**：工作流程會挑選自上一次雙週發行以來，所有必要檢查（`v3 Build Results`、`Run Go Tests`、`Bundled runtime matches source`）都已通過的最新提交，並且只為該提交加上標籤。如果沒有任何提交通過檢查，就不會發行任何版本。每夜版本從`master`發行，HEAD 未通過檢查時只會發出警告。

## 如何發布版本

發布權限僅限專案負責人（請參閱治理文件）。貢獻者絕不建立標籤或發布版本；他們應在 PR 標題或 `## Release notes` 說明區段中描述使用者可見的變更。發布自動化會根據精確涵蓋已測試提交的範圍，從已合併的 PR 產生版本說明；`v3/UNRELEASED_CHANGELOG.md` 已移除。

所有作業皆由**Nightly + Fortnightly Release v3**（`.github/workflows/nightly-release-v3.yml`）執行：

- <strong>夜間版（自動）</strong>於 UTC 15:00執行。未發布的變更記錄為空時會略過。
- **雙週（自動）**：雪梨時間每隔一個星期日的20:00。GitHub cron 僅支援 UTC，且無法表達「每隔一週」，因此兩個 cron（UTC 09:00與10:00）每個星期日都會執行。只有當雪梨時間為20:00（已考量夏令時間），且當天星期日距離`FORTNIGHTLY_ANCHOR_SYDNEY`（2026年12月6日）恰為整數個雙週時，守衛作業才會繼續執行。雙週發布會通過發布閘門，選取最新的綠燈提交，遞增次版本號，並在不修改變更日誌的情況下為該提交建立標籤。接著它只更新`master`上的版本欄位（`version.txt`與執行階段套件版本），因此所選提交之後才合併的相依套件與鎖定檔更新都會保留。npm 從標籤發布，而不是從`master`發布。
- <strong>手動。</strong>執行工作流程時使用`channel`、`dry_run`（預設開啟），並可選擇使用`release_version`。試執行會輸出版本、類型、GitHub 旗標、npm dist-tag 與版本資訊，而不會變更 GitHub 或 npm。
- <strong>GA 或修補版本。</strong>設定`release_version`（`v3.0.0`、`v3.1.1`）。較舊版本線的修補版本也可以設定`ref: releases/...`；其發布提交會以 cherry-pick 方式帶回`master`。
- <strong>從 `master` 使用 `release_version`。</strong>也要設定 `channel: fortnightly`。版本決定發行類型及其 GitHub 和 npm 旗標，但頻道決定發行版本的發布方式：`fortnightly` 會為經過測試的提交加上標籤，然後將版本欄位同步到 `master`；`nightly`（預設值）會先將版本號遞增提交推送到 `master`，再為該提交加上標籤。

本機試執行：`cd v3/tasks/release && go run release.go --dry-run --channel fortnightly`；`go run release.go --print-policy v3.2.0-nightly.20261102`會顯示推導出的旗標。

### 安全防護機制

- 自動產生的版本必須嚴格大於所有現有標籤（依語意化版本順序，預發行版小於正式版），否則工具會拒絕執行。
- 同一時間只能執行一個發行作業（共用並行群組）。
- npm 發布由發行**標籤**觸發，並建置該標籤所指向的提交。
- 試執行會在任何提交、推送或加上標籤之前停止，因此無法得知正式執行時的推送是否會被接受。

**推送到 `master`。**`master` 僅接受透過合併佇列進行的變更，因此工作流程對它的每一次推送都會遭到拒絕：

- 使用 `nightly` 時，推送發生在加上標籤之前，因此執行會在其 CI 之後失敗，且不會加上任何標籤。這也適用於自動執行的每夜版。
- 在`fortnightly`上，推送是最後一個步驟，排在建立標籤和 GitHub release 之後。請改以 pull request 的方式合併版本同步：在從`master`建立的分支上，執行工作流程「Sync release commit back to master」步驟中的指令，並以訊息`chore(v3): sync version to vX.Y.0`提交。

在此工作流程能透過合併佇列更新`master`之前，無法發布任何每夜版（nightly），不論是自動還是手動。從`master`進行手動發布時，若設定了`release_version`，就必須使用`channel: fortnightly`。若未使用`release_version`，`fortnightly`會自行遞增次版本號，因此請勿用它來代替每夜版。

## 發行閘門

只要下列任一項存在，**雙週發行**（絕不包括每夜版本）就會拒絕加上標籤：

1. 具有`P0`或`release-blocker`標籤的未結問題或提取要求；
2. 自上一次雙週發行以來建立、且標記為`regression`的未關閉 issue；
3. 嚴重性為重大或高的未解決 Dependabot 警示、嚴重性為重大或高的未解決程式碼掃描警示，以及任何未解決的密鑰掃描警示，**僅限已發布的程式碼**。僅位於 `v2/internal/staticanalysis/test/`（靜態分析測試資料）、`v3/examples/`、`v2/examples/`、`website/`、`docs/`、`.github/` 或任何 `examples/` 目錄下的警示會被忽略（`v3/tasks/releasegate/main.go` 中的 `SHIPPED_ALERT_IGNORE`，**由擁有者審查**）；
4. 仍處於`triage`狀態的儲存庫安全公告。

**誰可以設定阻擋項目。**只有在某標籤最近一次的`labeled`事件（之後沒有`unlabeled`事件）是由`wailsapp/maintainers`團隊成員，或具有`maintain`／`admin`權限的協作者執行時，該標籤才會生效。其他任何人套用的相同標籤都會被忽略並記錄，因此外部人員無法阻擋或解除阻擋版本發布。自動套用的`high-priority`標籤刻意**不**採用。`taliesin-ai`等機器人帳號若具備`maintain`，即可通過允許清單；這是預期行為，分流代理程式可在提供佐證的情況下套用阻擋標籤。

**失敗時的行為。**此關卡採**失敗即封鎖**原則：若無法讀取警示 API 或允許清單，雙週發布就會停止。失敗時，它不會建立任何標籤，而是將清單（附連結）寫入工作摘要；若已設定儲存庫變數`FORTNIGHTLY_STATUS_ISSUE`，還會更新唯一一個「Fortnightly release status」issue 上的留言。

**擁有者必須在 GitHub 上完成的設定**（不會自動建立任何項目）：建立標籤`P0`、`release-blocker`和`regression`；建立「Fortnightly release status」issue，並將`FORTNIGHTLY_STATUS_ISSUE`設為該 issue 的編號；授予`WAILS_REPO_TOKEN`以下項目的讀取權限：Issues、Pull requests、Administration（協作者權限）、Dependabot alerts、Code scanning alerts、Secret scanning alerts、Repository security advisories 及組織的 Members，另外還需要 Issues 寫入權限，用於狀態留言。預設的`GITHUB_TOKEN`無法讀取這些項目。

**略過。**`override_reason`（工作流程手動派送輸入）會略過閘門。略過原因、執行者及每個被略過的阻擋項目都會寫入摘要和狀態問題。只有發行負責人應使用此功能。GitHub 無法將某項輸入限制為僅供一人使用，因此請在設有必要審核者的環境中執行發行作業（建議），讓略過閘門必須獲得明確核准。

## 相關內容

- [測試與持續整合](/contributing/testing-ci/)
- [維護者分流處理](/contributing/maintainer-triage/)
