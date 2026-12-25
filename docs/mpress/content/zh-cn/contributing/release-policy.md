---
title: "发布策略"
description: "Wails v3 如何为每夜版和双周版发布确定版本号、维护者如何发布它们，以及用户为何应固定版本。"
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## 用一张表说明模型

Wails v3按**时间表而非功能**发布。在`v3.0.0`基线之后：

| 发布类型 | 标签 | 发布频率 | GitHub 发布版 | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| 每夜版 | `v3.<next>.0-nightly.<YYYYMMDD>`（UTC 日期；若在同一天重新运行，则追加`.N`） | 自动执行，每日运行，仅当已合并的 PR 在经过测试的发布范围内产生面向用户的说明时运行 | 预发布版，**不**标记为 Latest | 相同版本，但不含`v`，dist-tag 为`nightly` |
| 双周版 | `v3.<next>.0` | 自动，每隔一个周日 20:00 Australia/Sydney **（具体日期未确认）** | 常规发布版，标记为 Latest | 相同版本，dist-tag 为`latest` |
| 热修复版 | `v3.<current>.<N>`, `N > 0` | 很少发布，手动操作 | 正常发布，Latest | 相同版本，dist-tag 为`latest` |
| 主版本 | `v4.0.0` | 仅用于破坏性变更 | 常规发布版 | `latest` |

`<next>`等于**已发布**的最高v3次版本号加一。每夜版是**下一次双周版发布**的预览，因此它以最高的发布标签为基准（忽略预发布版本）：在热修复`v3.1.1`之后，下一个每夜版仍然是`v3.2.0-nightly.*`。它必须使用更高的版本号，因为预发布版本排在其对应的正式版本之前：`v3.0.0-nightly.<date>`会排在`v3.0.0`之前。

**次版本号递增并不代表功能里程碑。**`v3.4.0`只是“`v3.3.0`之后的那次双周版发布”。要了解有哪些变更，请阅读发布说明，而不是看版本号。

策略由版本号的**形式**决定：带`-nightly.`后缀的是每夜版；带任何其他后缀（`-alpha`、`-beta`、`-rc`）的是 GA 之前的旧式构建；不带后缀的是发布版。

### 版本同步一致

CLI、Go 模块和 npm 包`@wailsio/runtime`使用取自`v3/internal/version/version.txt`的**相同版本**（对于标签`v3.2.0-nightly.20261102`，npm 上为`3.2.0-nightly.20261102`）。使用`wails3 init`创建的项目会将`@wailsio/runtime`固定为 CLI 自身的版本；CLI 的开发构建则回退到`latest`。

## 完整示例

| 日期 | 事件 | 标签 | `go install ...@latest`解析为 |
| --- | --- | --- | --- |
| 10月25日（星期日） | GA，手动发布 | `v3.0.0` | `v3.0.0` |
| 10月26日（星期一）至10月31日（星期六） | 每夜版 | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| 11月1日（星期日）20:00（悉尼时间） | 次版本发布 | `v3.1.0` | `v3.1.0` |
| 11月2日（星期一） | 每夜版（预览下一次双周版发布） | `v3.2.0-nightly.20261102` | `v3.1.0` |
| 11月4日（星期三） | 热修复版，从发布分支手动发布 | `v3.1.1` | `v3.1.1` |
| 12月6日（周日）20:00（悉尼时间） | 每两周一次（首次为`FORTNIGHTLY_ANCHOR_SYDNEY`） | `v3.2.0` | `v3.2.0` |
| 12月13日（周日） | 空档周：不进行双周发布，每夜构建照常进行 | | `v3.2.0` |
| 12月20日（周日）20:00（悉尼时间） | 双周版 | `v3.3.0` | `v3.3.0` |

双周版发布的排序始终高于同一版本号的所有每夜版，而每夜版永远不会变成`@latest`。

## 用户应运行什么

| 目标 | 命令 |
| --- | --- |
| 最新发布（双周版或热修复） | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`或`wails3 update cli` |
| **可复现（推荐）** | 固定到确切标签：在`go.mod`、CI 和文档中使用`v3.1.0` |
| 某个每夜版 | 其确切标签（`@v3.2.0-nightly.20261102`）、`wails3 update cli -nightly` |
| 任意类型的最新构建 | `wails3 update cli -pre` |
| 运行时 npm 包 | `@wailsio/runtime`（`latest` = 双周版/热修复，`nightly` = 每夜版） |

其工作原理是：Go 会将`@latest`解析为**不带预发布后缀**的最高标签，并且仅在不存在发布版时才考虑预发布版。GitHub 的“pre-release”复选框对 Go 代理不可见，因此每夜版使用 semver 预发布后缀，而不依赖该复选框。生产环境中务必固定版本。

## 分支

| 分支 | 用途 |
| --- | --- |
| `master` | 用于开发和每夜版。 |
| `releases/**` | 用于一次性发布的短期分支：`v3.0.0` GA 和热修复版。所需 CI 与`master`相同。 |

双周版从`master`发布，但**并非取自其最新提交**：工作流会选取自上一次双周版发布以来、所有必需检查（`v3 Build Results`、`Run Go Tests`、`Bundled runtime matches source`）均已通过的最新提交，并准确地为该提交打标签。如果没有任何提交全部通过检查，则不发布任何内容。每夜版从`master`发布，HEAD 未通过检查时仅发出警告。

## 如何发布版本

发布权限仅限项目负责人（参见治理文档）。贡献者绝不创建标签或发布版本；他们应在 PR 标题或 `## Release notes` 描述章节中说明面向用户的变更。发布自动化会根据精确覆盖已测试提交范围的已合并 PR 生成发布说明；`v3/UNRELEASED_CHANGELOG.md` 已被移除。

所有操作都通过**Nightly + Fortnightly Release v3**（`.github/workflows/nightly-release-v3.yml`）运行：

- <strong>每夜版（自动）</strong>于 UTC 15:00运行。未发布的变更日志为空时跳过。
- **每两周（自动）**：每隔一个星期日，在悉尼时间20:00运行。GitHub cron 仅支持 UTC，且无法表达“每隔一周”，因此两个 cron（UTC 09:00和10:00）每个星期日都会运行。一个守卫作业只在两个条件同时满足时才继续执行：悉尼当地时间（已考虑夏令时）为20:00；当天是星期日，且距`FORTNIGHTLY_ANCHOR_SYDNEY`（2026年12月6日）恰好相隔整数个双周。每两周发布须先通过发布门禁，然后选择最新的 CI 全绿提交，递增次版本号，并为该提交打标签，不改动变更日志。之后，它只更新`master`上的版本字段（`version.txt`和各运行时包的版本），因此所选提交之后合并的依赖和锁文件更新都会保留。npm 从该标签发布，而不是从`master`发布。
- <strong>手动。</strong>使用`channel`、`dry_run`（默认启用）以及可选的`release_version`运行工作流。试运行会输出版本、类型、GitHub 标志、npm dist-tag 和说明，而不会改动 GitHub 或 npm。
- <strong>GA 或热修复。</strong>设置 `release_version`（`v3.0.0`、`v3.1.1`）。针对旧发布线的热修复还可以设置 `ref: releases/...`；其发布提交会被 cherry-pick 回 `master`。
- <strong>从`master`发布`release_version`。</strong>同时还要设置`channel: fortnightly`。版本号决定发布类型及其 GitHub 和 npm 标志，而渠道决定发布方式：`fortnightly`为经过测试的提交打标签，然后将版本字段同步到`master`；默认的`nightly`则先向`master`推送一个版本号递增提交，再为该提交打标签。

本地试运行：`cd v3/tasks/release && go run release.go --dry-run --channel fortnightly`；`go run release.go --print-policy v3.2.0-nightly.20261102`会显示推导出的标志。

### 安全保障

- 自动生成的版本必须严格高于所有现有标签（按语义化版本顺序，预发布版本低于正式版本），否则工具会拒绝执行。
- 同一时间只能运行一个发布作业（使用共享并发组）。
- npm 发布由发布**标签**触发，并构建该标签所指向的提交。
- 试运行会在任何提交、推送或打标签之前停止，因此无法表明正式运行时的推送是否会被接受。

**向`master`推送。**`master`仅通过合并队列接受更改，因此该工作流向它执行的每次推送都会被拒绝：

- 在`nightly`上，推送发生在打标签之前，因此运行会在 CI 之后失败，且没有打任何标签。这同样适用于自动每夜发布。
- 在`fortnightly`上，推送是最后一步，位于打标签和创建 GitHub release 之后。请改为通过拉取请求合入版本同步：在基于`master`创建的分支上，运行工作流中“Sync release commit back to master”步骤里的命令，并使用提交消息`chore(v3): sync version to vX.Y.0`进行提交。

在工作流能够通过合并队列更新`master`之前，无法发布任何 nightly 版本，无论自动还是手动。从`master`执行手动发布时，如果设置了`release_version`，则必须使用`channel: fortnightly`。如果没有`release_version`，`fortnightly`会自行递增次版本号，因此不要用它来代替 nightly 版本。

## 发布门禁

只要存在以下任意一项，**双周版发布**（绝不包括每夜版）就会拒绝打标签：

1. 带有`P0`或`release-blocker`标签的未关闭议题或拉取请求；
2. 自上一次双周版发布以来创建、带有`regression`标签且仍处于打开状态的 issue；
3. 严重级别为严重或高且处于开启状态的 Dependabot 警报、严重级别为严重或高且处于开启状态的代码扫描警报，以及任何处于开启状态的机密扫描警报，**仅针对已发布的代码**。仅位于 `v2/internal/staticanalysis/test/`（静态分析固件）、`v3/examples/`、`v2/examples/`、`website/`、`docs/`、`.github/` 或任何 `examples/` 目录下的警报将被忽略（`v3/tasks/releasegate/main.go` 中的 `SHIPPED_ALERT_IGNORE`，**由所有者审核**）；
4. 仍处于`triage`状态的仓库安全公告。

**谁可以设置阻塞项。**只有当某标签最近一次 `labeled` 事件（之后没有 `unlabeled`）由 `wailsapp/maintainers` 团队成员或拥有 `maintain`/`admin` 权限的协作者执行时，该标签才有效。其他任何人应用的同一标签都会被忽略并记录到日志中，因此外部人员无法阻塞发布或解除发布阻塞。自动应用的 `high-priority` 标签特意**不**用于此目的。`taliesin-ai`等机器人账户只要拥有 `maintain`，即可通过允许列表检查；这是有意为之，分类代理可以在提供证据的情况下应用阻塞标签。

**失败时的行为。**该门禁采用**失败即关闭**策略：如果无法读取某个告警 API 或允许列表，双周发布就会停止。失败时，它不会创建任何标签，而是将列表（附链接）写入作业摘要。如果设置了仓库变量`FORTNIGHTLY_STATUS_ISSUE`，它还会更新唯一的“Fortnightly release status”议题中的一条评论。

**所有者必须在 GitHub 上完成的设置**（这些内容都不会自动创建）：创建标签`P0`、`release-blocker`和`regression`；创建“Fortnightly release status”议题，并将`FORTNIGHTLY_STATUS_ISSUE`设置为该议题的编号；为`WAILS_REPO_TOKEN`授予以下各项的读取权限：Issues、Pull requests、Administration（协作者权限）、Dependabot alerts、Code scanning alerts、Secret scanning alerts、Repository security advisories 以及组织的 Members。此外还需授予 Issues 写入权限，用于发布状态评论。默认的`GITHUB_TOKEN`无法读取这些内容。

**绕过。**`override_reason`（工作流手动触发输入）会跳过门禁。绕过原因、执行者和所有被跳过的阻止项都会写入摘要和状态议题。只有发布负责人才能使用此选项。GitHub 无法将某个输入限制为仅一人可用，因此应在设有必需审核人的环境中运行发布作业（推荐），确保绕过操作必须获得明确批准。

## 相关内容

- [测试与持续集成](/contributing/testing-ci/)
- [维护者分诊](/contributing/maintainer-triage/)
