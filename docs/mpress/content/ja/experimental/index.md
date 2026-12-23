---
title: "実験的機能"
description: "Wails v3 で進行中の実験をまとめた場所です。実験とは何か、なぜ存在するのか、フィードバックを送る方法を説明します。"
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="ここは実験の場です"}
このセクションにあるものは、定義上すべて実験です。ここにある機能の大半は明示的に有効化する必要があり、デフォルトでは無効です。また、どの機能もリリース間で形が変わったり、名前が変更されたり、完全に削除されたりする可能性があります。変更への対応を覚悟できない場合は、重要な部分をこれらの機能に依存させないでください。

@end

## 「実験的」の意味

Wails は実験を公開した状態で提供します。実験とは、早い段階で皆さんに試してもらう価値があるほど有望だと考えているものの、まだ正式採用を確約していないアイデアです。Wails の恒久的かつサポート対象の一部にするかどうかを決める前に、実際の利用から学びたい*ため*、公開しています。

つまり、このセクションにあるすべての機能には、次の点が当てはまります。

- <strong>明示的な有効化が必要です。</strong>実験によって `wails3` のデフォルト動作が変わることはありません。意図的に有効化し（通常は環境変数またはビルドフラグを使用します）、無効のままなら既存のワークフローは何も変わりません。FluidUI は、FluidUI テンプレートからプロジェクトを作成するか、`WAILS_EXP_FLUIDUI=1` を使用すると有効になります。Constructor は例外です。`wails3 constructor` はどちらがなくても動作し、実行すること自体が有効化に当たります。[有効化する](/experimental/fluidui/#turn-it-on)を参照してください。
- <strong>存続するとは限りません。</strong>安定版の機能に昇格する実験もあれば、原形をとどめないほど作り直されたり、廃止されたりするものもあります。確信できるものだけを提供するより、公開の場で試して素早く学ぶ方を選びます。
- <strong>API はまだ確定していません。</strong>実験が形を整えている間は、リリース間で名前、フラグ、デフォルト値、動作が変わる可能性があります。変更はリリースノートに明記しますが、安定版の機能と同じ安定性は保証されません。

## フィードバックをお寄せください

ここが重要です。実験が存続するかどうかは、実際に利用した方々から寄せられる声に左右されます。これらの実験を試した場合は、次の点をぜひお知らせください。

- プロジェクトで機能しましたか？どこでうまくいかなくなりましたか？
- より速く、分かりやすく、使いやすくなりましたか？それとも、切り替える価値はありませんでしたか？
- デフォルトで使用するには、何が満たされる必要がありますか？

最も役立つのは、実行したもの、期待した結果、実際に起きたことを具体的に記したフィードバックです。各実験には、GitHub Discussions の **Experiments** カテゴリーに専用のスレッドがあります。

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="実験に関するディスカッション" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="使用している実験のスレッドを探し、結果がどうだったか、何が壊れたか、何が不足しているかをお知らせください。"}
@end

## 現在の実験

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="Web フロントエンドを使わず、Go でネイティブデスクトップアプリケーションを構築します。インターフェースは GPU で描画される単一の Go ファイルで構成され、AI エージェントが認識して操作できます。"}
@linkcard{title="Constructor" href="/experimental/constructor/" description="FluidUI ツールキット上でビューを視覚的にレイアウトし、Go に接続して、アプリケーションをビルドおよびパッケージ化します。"}
@linkcard{title="Wake" href="/experimental/wake/" description="ネイティブの YAML ビルドシステムを試せます。1 つのウィザードでプロジェクトを作成・構成し、ビルドしてパッケージ化するほか、Taskfile からの一方向の移行内容を確認できます。"}
@linkcard{title="CGO を使用しないビルド" href="/experimental/purego/" description="CGO_ENABLED=0 で macOS および Linux アプリをビルドできます。C ツールチェーンは不要で、Docker を使わずにクロスコンパイルできます。WAILS_PUREGO=1 または purego ビルドタグで有効化します。"}
@end
