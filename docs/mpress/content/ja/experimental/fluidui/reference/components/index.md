---
title: "コンポーネント"
description: "すべての FluidUI コンポーネントを、画像、例、API とともに紹介します。"
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

すべてのコンポーネントはパッケージ `github.com/wailsapp/wails/v3/pkg/fluidui` に含まれており、
どのスキンでも正しく表示されます。各ページには、動作中のコンポーネント、それを作った Go コード、そして API が掲載されています。
すべてを一度に見るには、[コンポーネントギャラリー](/experimental/fluidui/components/)を作成してください。

## アクション

@cards{cols="3"}
[ボタン](/experimental/fluidui/reference/components/button/)
![七つのボタン(Default、Secondary、Outline、Ghost、Destructive、色付きの文字で描かれた Link、淡く表示された Disabled)と、アイコン付きボタンの行、そして何回押されたかを示す行](/assets/fluidui/reference/button-dark.webp?theme=dark)
![七つのボタン(Default、Secondary、Outline、Ghost、Destructive、色付きの文字で描かれた Link、淡く表示された Disabled)と、アイコン付きボタンの行、そして何回押されたかを示す行](/assets/fluidui/reference/button-light.webp?theme=light)
---
[ボタングループ](/experimental/fluidui/reference/components/button-group/)
![List、Grid、Board の三つのセカンダリボタンを細い区切り線でつないだ行と、Zoom というラベルとアイコンだけのボタン二つを持つ、もう一つのつながったグループ、そして Choose a layout という行](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![List、Grid、Board の三つのセカンダリボタンを細い区切り線でつないだ行と、Zoom というラベルとアイコンだけのボタン二つを持つ、もう一つのつながったグループ、そして Choose a layout という行](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[トグル](/experimental/fluidui/reference/components/toggle/)
![Bold、Italic(押された状態)、アイコンだけの Underline という三つのアウトライン付きトグルボタンの行と、その上の Bold is off という行](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Bold、Italic(押された状態)、アイコンだけの Underline という三つのアウトライン付きトグルボタンの行と、その上の Bold is off という行](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[トグルグループ](/experimental/fluidui/reference/components/toggle-group/)
![アイコン付きの三つのアウトライン付きトグル(押されて色が付いた Left、Centre、Right)をつないだ行と、その上の Alignment: left という行、さらに Bold、Italic、Underline の行で Bold と Italic が押された状態](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![アイコン付きの三つのアウトライン付きトグル(押されて色が付いた Left、Centre、Right)をつないだ行と、その上の Alignment: left という行、さらに Bold、Italic、Underline の行で Bold と Italic が押された状態](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[長押しで確認](/experimental/fluidui/reference/components/hold-to-confirm/)
![赤い Delete project ボタンと、その上の Press and hold to delete という行](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![赤い Delete project ボタンと、その上の Press and hold to delete という行](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## フォーム

@cards{cols="3"}
[入力](/experimental/fluidui/reference/components/input/)
![Your name というラベルと Ada Lovelace というプレースホルダーを持つテキスト入力、その下の挨拶の行、そして ada@example が入力され、無効として赤く囲まれた Email ラベル付き入力](/assets/fluidui/reference/input-dark.webp?theme=dark)
![Your name というラベルと Ada Lovelace というプレースホルダーを持つテキスト入力、その下の挨拶の行、そして ada@example が入力され、無効として赤く囲まれた Email ラベル付き入力](/assets/fluidui/reference/input-light.webp?theme=light)
---
[ラベル](/experimental/fluidui/reference/components/label/)
![Email address というラベルと、その下の name@example.com というプレースホルダーを持つ空のテキスト入力](/assets/fluidui/reference/label-dark.webp?theme=dark)
![Email address というラベルと、その下の name@example.com というプレースホルダーを持つ空のテキスト入力](/assets/fluidui/reference/label-light.webp?theme=light)
---
[フィールド](/experimental/fluidui/reference/components/field/)
![三つのフィールド。必須の星印、入力、その下の説明を持つ Email。赤く囲まれた入力とその下の赤いメッセージを持つ Username。ラベルの横にスイッチがある Notifications](/assets/fluidui/reference/field-dark.webp?theme=dark)
![三つのフィールド。必須の星印、入力、その下の説明を持つ Email。赤く囲まれた入力とその下の赤いメッセージを持つ Username。ラベルの横にスイッチがある Notifications](/assets/fluidui/reference/field-light.webp?theme=light)
---
[テキストエリア](/experimental/fluidui/reference/components/textarea/)
![Message というラベルとプレースホルダーテキスト、リサイズ用の角を持つテキストエリアと、その下の 0 characters という行](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![Message というラベルとプレースホルダーテキスト、リサイズ用の角を持つテキストエリアと、その下の 0 characters という行](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[入力グループ](/experimental/fluidui/reference/components/input-group/)
![左側にテキスト https:// 、example.com というプレースホルダーを持つ入力、右側に Go ボタンを並べた一つにつながったコントロールと、その上の Type an address という行](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![左側にテキスト https:// 、example.com というプレースホルダーを持つ入力、右側に Go ボタンを並べた一つにつながったコントロールと、その上の Type an address という行](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[数値入力](/experimental/fluidui/reference/components/number-input/)
![二つの数値入力。一つ目は 240 と px の単位ドロップダウン、二つ目は 0.3 と s の接尾辞を表示し、その上に Width: 240px という行](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![二つの数値入力。一つ目は 240 と px の単位ドロップダウン、二つ目は 0.3 と s の接尾辞を表示し、その上に Width: 240px という行](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[検索フィールド](/experimental/fluidui/reference/components/search-field/)
![虫眼鏡アイコンと Find a file というプレースホルダーを持ち、右側に前へ・次への山形矢印がある検索フィールドと、その上の 5 files と書かれたステータス行](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![虫眼鏡アイコンと Find a file というプレースホルダーを持ち、右側に前へ・次への山形矢印がある検索フィールドと、その上の 5 files と書かれたステータス行](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[OTP 入力](/experimental/fluidui/reference/components/input-otp/)
![三つずつ二つのグループに分かれた六つのコードセルで、最初の三つには 4、2、8 が入っており、その上に Enter the six-digit code という行](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![三つずつ二つのグループに分かれた六つのコードセルで、最初の三つには 4、2、8 が入っており、その上に Enter the six-digit code という行](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[タグ入力](/experimental/fluidui/reference/components/tag-input/)
![ラベルの下に説明がある Topics フィールドと、それぞれ削除ボタンを持つ三つのタグ(go、gpu、desktop)、そして別のタグを追加するための空のボックス](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![ラベルの下に説明がある Topics フィールドと、それぞれ削除ボタンを持つ三つのタグ(go、gpu、desktop)、そして別のタグを追加するための空のボックス](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[チェックボックス](/experimental/fluidui/reference/components/checkbox/)
![ラベル付きの三つのチェックボックス。オフの Accept the terms and conditions、オンの Send me product news、不確定を示すダッシュの Select all。その上に淡く表示された Continue ボタン](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![ラベル付きの三つのチェックボックス。オフの Accept the terms and conditions、オンの Send me product news、不確定を示すダッシュの Select all。その上に淡く表示された Continue ボタン](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[スイッチ](/experimental/fluidui/reference/components/switch/)
![オフの Airplane mode というラベルのスイッチ、Airplane mode is off という行、そしてオンの Wi-Fi というラベルの二つ目のスイッチ](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![オフの Airplane mode というラベルのスイッチ、Airplane mode is off という行、そしてオンの Wi-Fi というラベルの二つ目のスイッチ](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[ラジオグループ](/experimental/fluidui/reference/components/radio-group/)
![四つのラジオ選択肢(選択された Starter、Pro、Team、淡く表示された Enterprise)と、その上の Plan: Starter という行](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![四つのラジオ選択肢(選択された Starter、Pro、Team、淡く表示された Enterprise)と、その上の Plan: Starter という行](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[選択](/experimental/fluidui/reference/components/select/)
![Banana を表示する選択と、その下に開いたポップアップに Apple、チェックの付いた Banana、Cherry、Grape が並んでいる様子](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Banana を表示する選択と、その下に開いたポップアップに Apple、チェックの付いた Banana、Cherry、Grape が並んでいる様子](/assets/fluidui/reference/select-light.webp?theme=light)
---
[ネイティブ選択](/experimental/fluidui/reference/components/native-select/)
![Choose a language というプレースホルダーと山形矢印を持つドロップダウンボックスと、その上の Pick a language という行](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![Choose a language というプレースホルダーと山形矢印を持つドロップダウンボックスと、その上の Pick a language という行](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[コンボボックス](/experimental/fluidui/reference/components/combobox/)
![Search a framework というプレースホルダーを持つコンボボックスと、その下に開いたリストに Wails、Gio、Ebitengine、Fyne が表示されている様子](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![Search a framework というプレースホルダーを持つコンボボックスと、その下に開いたリストに Wails、Gio、Ebitengine、Fyne が表示されている様子](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[スライダー](/experimental/fluidui/reference/components/slider/)
![二つの水平スライダー。一つ目は 100 のうち 40 の位置で、その下に Volume: 40 という行があり、二つ目はトラックの三分の一より少し手前](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![二つの水平スライダー。一つ目は 100 のうち 40 の位置で、その下に Volume: 40 という行があり、二つ目はトラックの三分の一より少し手前](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[ダイヤル](/experimental/fluidui/reference/components/dial/)
![中央に設定された丸いダイヤルと、その横の Brush size: 50 というテキスト](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![中央に設定された丸いダイヤルと、その横の Brush size: 50 というテキスト](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[日付ピッカー](/experimental/fluidui/reference/components/date-picker/)
![Pick a due date と書かれたボタンと、その下に開いた 2026 年 10 月を表示するカレンダーのポップアップ、その上の No date chosen という行](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![Pick a due date と書かれたボタンと、その下に開いた 2026 年 10 月を表示するカレンダーのポップアップ、その上の No date chosen という行](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[カレンダー](/experimental/fluidui/reference/components/calendar/)
![月と年のドロップダウンを持つ 2026 年 10 月のカレンダーで、12 日から 16 日が範囲として強調されており、その上に Pick a range という行](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![月と年のドロップダウンを持つ 2026 年 10 月のカレンダーで、12 日から 16 日が範囲として強調されており、その上に Pick a range という行](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[時刻ピッカー](/experimental/fluidui/reference/components/time-picker/)
![時刻 07:30 を表示する時刻入力フィールド。「アラーム時刻 07:30」という行の上に配置](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![時刻 07:30 を表示する時刻入力フィールド。「アラーム時刻 07:30」という行の上に配置](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[カラーピッカー](/experimental/fluidui/reference/components/color-picker/)
![紫の彩度の四角形、色相スライダー、7C3AED を表示する 16 進フィールドを持つカラーピッカーと、その上の Accent #7C3AED という行](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![紫の彩度の四角形、色相スライダー、7C3AED を表示する 16 進フィールドを持つカラーピッカーと、その上の Accent #7C3AED という行](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## 表示

@cards{cols="3"}
[テキスト](/experimental/fluidui/reference/components/text/)
![三行のテキスト。通常の文、大きな太字の行、省略記号で切り詰められた長い行](/assets/fluidui/reference/text-dark.webp?theme=dark)
![三行のテキスト。通常の文、大きな太字の行、省略記号で切り詰められた長い行](/assets/fluidui/reference/text-light.webp?theme=light)
---
[タイポグラフィ](/experimental/fluidui/reference/components/typography/)
![大きな見出し、小さめのセクション見出し、リード段落、本文、インデントされた引用、控えめな注記が、大きいものから小さいものの順に並んでいる様子](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![大きな見出し、小さめのセクション見出し、リード段落、本文、インデントされた引用、控えめな注記が、大きいものから小さいものの順に並んでいる様子](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[バッジ](/experimental/fluidui/reference/components/badge/)
![四つのバッジ(Default、Secondary、Outline、Destructive)の行と、その下の三つの色付きバッジの行。緑の Shipped、琥珀色の In review、紫の Beta](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![四つのバッジ(Default、Secondary、Outline、Destructive)の行と、その下の三つの色付きバッジの行。緑の Shipped、琥珀色の In review、紫の Beta](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[アバター](/experimental/fluidui/reference/components/avatar/)
![イニシャル MK、AL、JR を表示する、だんだん大きくなる三つの丸いアバター](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![イニシャル MK、AL、JR を表示する、だんだん大きくなる三つの丸いアバター](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[アバターグループ](/experimental/fluidui/reference/components/avatar-group/)
![重なり合った四つの円のスタック(三つはイニシャル入り、四つ目は +3 と表示)と、その下の、より大きな三つの独立したアバターの行](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![重なり合った四つの円のスタック(三つはイニシャル入り、四つ目は +3 と表示)と、その下の、より大きな三つの独立したアバターの行](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[キーボードのキー](/experimental/fluidui/reference/components/kbd/)
![それぞれの後ろにキーキャップが付いた二行のテキスト。Ctrl と S の Save、command、shift、P の各キーの Command palette](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![それぞれの後ろにキーキャップが付いた二行のテキスト。Ctrl と S の Save、command、shift、P の各キーの Command palette](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[アイコン](/experimental/fluidui/reference/components/icon/)
![一列に並んだ四つのアイコン。虫眼鏡、赤いハート、細い線の歯車、より大きな星](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![一列に並んだ四つのアイコン。虫眼鏡、赤いハート、細い線の歯車、より大きな星](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[画像](/experimental/fluidui/reference/components/image/)
![青、紫、青緑のグラデーション画像を角丸で二回描いたもので、一つは横長の 16:9 の長方形、もう一つは正方形で、どちらも切り抜いて埋められており、その横に白いチェックマークの入った紫の円の SVG](/assets/fluidui/reference/image-dark.webp?theme=dark)
![青、紫、青緑のグラデーション画像を角丸で二回描いたもので、一つは横長の 16:9 の長方形、もう一つは正方形で、どちらも切り抜いて埋められており、その横に白いチェックマークの入った紫の円の SVG](/assets/fluidui/reference/image-light.webp?theme=light)
---
[カスタム描画](/experimental/fluidui/reference/components/custom/)
![「ストレージ、72% 使用済み」「メモリ、35% 使用済み」「バッテリー、残り 90%」というラベルが付いた3本のバー。それぞれ、丸みを帯びたグレーのトラックが割合に応じてアクセントカラーで塗りつぶされている](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![「ストレージ、72% 使用済み」「メモリ、35% 使用済み」「バッテリー、残り 90%」というラベルが付いた3本のバー。それぞれ、丸みを帯びたグレーのトラックが割合に応じてアクセントカラーで塗りつぶされている](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[セパレーター](/experimental/fluidui/reference/components/separator/)
![見出しとキャッチコピー、水平線、その下に短い縦線で区切られた三つのリンク(Docs、Source、Blog)](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![見出しとキャッチコピー、水平線、その下に短い縦線で区切られた三つのリンク(Docs、Source、Blog)](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[スケルトン](/experimental/fluidui/reference/components/skeleton/)
![灰色の円と、その横の長さの異なる二本の灰色のバーで、タイトルとサブタイトルを持つアバターの輪郭を表している](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![灰色の円と、その横の長さの異なる二本の灰色のバーで、タイトルとサブタイトルを持つアバターの輪郭を表している](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[スピナー](/experimental/fluidui/reference/components/spinner/)
![Syncing your library というテキストの横にある小さなスピナー](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![Syncing your library というテキストの横にある小さなスピナー](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[進捗](/experimental/fluidui/reference/components/progress/)
![キャプション付きの二つの進捗バー。60 パーセントで一部が埋まった Uploading photos と、最後まで埋まった Backup complete](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![キャプション付きの二つの進捗バー。60 パーセントで一部が埋まった Uploading photos と、最後まで埋まった Backup complete](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[ステータスドット](/experimental/fluidui/reference/components/status-dot/)
![それぞれ色付きの点とラベルを持つ四行。Build running は琥珀色、Tests passed は緑、Deploy failed は赤、Agent offline は灰色](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![それぞれ色付きの点とラベルを持つ四行。Build running は琥珀色、Tests passed は緑、Deploy failed は赤、Agent offline は灰色](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[アラート](/experimental/fluidui/reference/components/alert/)
![枠線付きの二つのバナー。説明付きの Changes saved と、赤い destructive スタイルの Could not connect](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![枠線付きの二つのバナー。説明付きの Changes saved と、赤い destructive スタイルの Could not connect](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[通知](/experimental/fluidui/reference/components/notification/)
![積み重ねられた三つの通知カード。情報の Update ready、成功の Upload finished、警告の Storage almost full で、それぞれにシンボルと閉じるボタンがある](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![積み重ねられた三つの通知カード。情報の Update ready、成功の Upload finished、警告の Storage almost full で、それぞれにシンボルと閉じるボタンがある](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[空の状態](/experimental/fluidui/reference/components/empty/)
![フォルダーアイコンの下に、No projects yet というタイトル、説明の一行、Create project ボタンが中央に配置されている](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![フォルダーアイコンの下に、No projects yet というタイトル、説明の一行、Create project ボタンが中央に配置されている](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[カード](/experimental/fluidui/reference/components/card/)
![右側に Popular バッジが付いた Team plan というタイトル、説明、価格、席数についての行、Choose plan ボタンを持つカード](/assets/fluidui/reference/card-dark.webp?theme=dark)
![右側に Popular バッジが付いた Team plan というタイトル、説明、価格、席数についての行、Choose plan ボタンを持つカード](/assets/fluidui/reference/card-light.webp?theme=light)
---
[項目](/experimental/fluidui/reference/components/item/)
![二つのリスト行。アイコンとアウトラインのある Documentation と、アイコンもアウトラインもない Release notes](/assets/fluidui/reference/item-dark.webp?theme=dark)
![二つのリスト行。アイコンとアウトラインのある Documentation と、アイコンもアウトラインもない Release notes](/assets/fluidui/reference/item-light.webp?theme=light)
---
[アスペクト比](/experimental/fluidui/reference/components/aspect-ratio/)
![16 : 9 というテキストを持つ、縦より横が長いカードで、比率は 16 対 9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![16 : 9 というテキストを持つ、縦より横が長いカードで、比率は 16 対 9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## オーバーレイとメニュー

@cards{cols="3"}
[ダイアログ](/experimental/fluidui/reference/components/dialog/)
![Edit profile というタイトル、説明、テキスト入力、Done ボタンを持つ開いたダイアログと、暗くなったウィンドウの上にそれを開いた Open dialog ボタン](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![Edit profile というタイトル、説明、テキスト入力、Done ボタンを持つ開いたダイアログと、暗くなったウィンドウの上にそれを開いた Open dialog ボタン](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[アラートダイアログ](/experimental/fluidui/reference/components/alert-dialog/)
![Delete this project? と尋ね、元に戻せないという警告と Cancel、Delete ボタンを持つ開いたアラートダイアログと、暗くなったウィンドウの上の Delete project ボタン](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![Delete this project? と尋ね、元に戻せないという警告と Cancel、Delete ボタンを持つ開いたアラートダイアログと、暗くなったウィンドウの上の Delete project ボタン](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[シート](/experimental/fluidui/reference/components/sheet/)
![右端に開いた Settings というタイトルのシートで、説明、表示名の入力、オンの Email notifications スイッチ、Save changes ボタンがあり、背後のウィンドウは暗くなっている](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![右端に開いた Settings というタイトルのシートで、説明、表示名の入力、オンの Email notifications スイッチ、Save changes ボタンがあり、背後のウィンドウは暗くなっている](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[ドロワー](/experimental/fluidui/reference/components/drawer/)
![暗く表示されたウィンドウの下部に開いているドロワー。ドラッグハンドル、「Daily move goal」というタイトル、説明、スライダー、Done ボタンが表示されている](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![暗く表示されたウィンドウの下部に開いているドロワー。ドラッグハンドル、「Daily move goal」というタイトル、説明、スライダー、Done ボタンが表示されている](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[ポップオーバー](/experimental/fluidui/reference/components/popover/)
![Dimensions ボタンの下に開いたポップオーバーで、Dimensions という見出し、控えめなヒント、幅と高さの二つの入力がある](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![Dimensions ボタンの下に開いたポップオーバーで、Dimensions という見出し、控えめなヒント、幅と高さの二つの入力がある](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[ツールチップ](/experimental/fluidui/reference/components/tooltip/)
![Save ボタンの下にその左端に揃えて表示された Save the document (Ctrl+S) という小さなヒントと、その隣の Share ボタン](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![Save ボタンの下にその左端に揃えて表示された Save the document (Ctrl+S) という小さなヒントと、その隣の Share ボタン](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[ホバーカード](/experimental/fluidui/reference/components/hover-card/)
![Released by という文と @wails というリンクの行と、リンクの下に開いた、The Wails team というタイトルと短い説明を持つカード](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![Released by という文と @wails というリンクの行と、リンクの下に開いた、The Wails team というタイトルと短い説明を持つカード](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[トースト](/experimental/fluidui/reference/components/toast/)
![Save と Fail のボタンを持つウィンドウと、その右下隅の二つのトーストカード。Undo と Dismiss のボタンが付いた Changes saved と、赤い Could not save](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![Save と Fail のボタンを持つウィンドウと、その右下隅の二つのトーストカード。Undo と Dismiss のボタンが付いた Changes saved と、赤い Could not save](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[ドロップダウンメニュー](/experimental/fluidui/reference/components/dropdown-menu/)
![My account ボタンの下に開いたメニューで、ショートカット付きの Profile、Billing、区切り線、チェック付きの Compact view、サブメニュー矢印付きの Help が並んでいる](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![My account ボタンの下に開いたメニューで、ショートカット付きの Profile、Billing、区切り線、チェック付きの Compact view、サブメニュー矢印付きの Help が並んでいる](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[コンテキストメニュー](/experimental/fluidui/reference/components/context-menu/)
![Quarterly report.pdf というファイル行と、その横に開いたメニューに Open、Rename、区切り線、赤い Move to trash が並んでいる](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Quarterly report.pdf というファイル行と、その横に開いたメニューに Open、Rename、区切り線、赤い Move to trash が並んでいる](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[コマンド](/experimental/fluidui/reference/components/command/)
![Type a command or search と書かれた検索ボックスと、File と View の二つのアクショングループがあり、各アクションにキーボードショートカットが付いたコマンドパレット](/assets/fluidui/reference/command-dark.webp?theme=dark)
![Type a command or search と書かれた検索ボックスと、File と View の二つのアクショングループがあり、各アクションにキーボードショートカットが付いたコマンドパレット](/assets/fluidui/reference/command-light.webp?theme=light)
---
[メニューバー](/experimental/fluidui/reference/components/menubar/)
![Last action: none という行の下に File、Edit、View を持つメニューバーがあり、その下に開いた File メニューに New window、Open、区切り線、Quit が並び、それぞれにショートカットが付いている](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![Last action: none という行の下に File、Edit、View を持つメニューバーがあり、その下に開いた File メニューに New window、Open、区切り線、Quit が並び、それぞれにショートカットが付いている](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## ナビゲーション

@cards{cols="3"}
[タブ](/experimental/fluidui/reference/components/tabs/)
![Account、Password、淡く表示された Billing の三つのタブの行で、Account タブが選択されており、その下に表示名フィールドを持つカードがある](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![Account、Password、淡く表示された Billing の三つのタブの行で、Account タブが選択されており、その下に表示名フィールドを持つカードがある](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[アコーディオン](/experimental/fluidui/reference/components/accordion/)
![展開用の山形矢印が付いた三つの質問のリスト。配送についての最初の質問は開いて答えが表示され、残りの二つは閉じている](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![展開用の山形矢印が付いた三つの質問のリスト。配送についての最初の質問は開いて答えが表示され、残りの二つは閉じている](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[折りたたみ](/experimental/fluidui/reference/components/collapsible/)
![展開アイコン付きの Show changed files というアウトライン付きボタンと、その下に開いた三つのファイル名のリスト](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![展開アイコン付きの Show changed files というアウトライン付きボタンと、その下に開いた三つのファイル名のリスト](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[パンくずリスト](/experimental/fluidui/reference/components/breadcrumb/)
![Home、Components、Breadcrumb が山形矢印で区切られ、最後のものが強調テキストになっているパスと、その上のパンくずをクリックするよう促す行](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![Home、Components、Breadcrumb が山形矢印で区切られ、最後のものが強調テキストになっているパスと、その上のパンくずをクリックするよう促す行](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[パスバー](/experimental/fluidui/reference/components/path-bar/)
![Home、Projects、website、assets、images の五つのステップが山形矢印で区切られ、最後のステップが強調されたパスと、その上のフォルダーをクリックするよう促す行](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![Home、Projects、website、assets、images の五つのステップが山形矢印で区切られ、最後のステップが強調されたパスと、その上のフォルダーをクリックするよう促す行](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[ページネーション](/experimental/fluidui/reference/components/pagination/)
![1 から 12 までのページ番号の行で、4 ページ目が現在のページとして枠線で囲まれており、その上に Page 4 of 12 という行](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![1 から 12 までのページ番号の行で、4 ページ目が現在のページとして枠線で囲まれており、その上に Page 4 of 12 という行](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[ナビゲーションメニュー](/experimental/fluidui/reference/components/navigation-menu/)
![Guides、Components、Changelog を持つメニューバーで、その下に Guides のポップアップが開き、Learn the toolkit という見出しと、Installation と First app の二つのゴーストボタンがある](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![Guides、Components、Changelog を持つメニューバーで、その下に Guides のポップアップが開き、Learn the toolkit という見出しと、Installation と First app の二つのゴーストボタンがある](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[サイドバー](/experimental/fluidui/reference/components/sidebar/)
![Acme という見出しの縦長のサイドバーに Inbox、Projects、Calendar、Settings が並び、Inbox がアクティブで、フッターに Signed in as Alex とあり、その横に移動先を選ぶよう促すテキスト行がある](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![Acme という見出しの縦長のサイドバーに Inbox、Projects、Calendar、Settings が並び、Inbox がアクティブで、フッターに Signed in as Alex とあり、その横に移動先を選ぶよう促すテキスト行がある](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[ソースリスト](/experimental/fluidui/reference/components/source-list/)
![Recents、Documents、Downloads を持つ Favourites セクションと、Macintosh HD と Cloud を持つ Locations セクションがある色付きのサイドバーで、Recents が選択されており、その横に選択項目の名前がある](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Recents、Documents、Downloads を持つ Favourites セクションと、Macintosh HD と Cloud を持つ Locations セクションがある色付きのサイドバーで、Recents が選択されており、その横に選択項目の名前がある](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[カルーセル](/experimental/fluidui/reference/components/carousel/)
![Mountains、Photo 1 of 4 というタイトルのカードがカルーセルの中にあり、その両側に丸い前へ・次への矢印ボタンがある](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![Mountains、Photo 1 of 4 というタイトルのカードがカルーセルの中にあり、その両側に丸い前へ・次への矢印ボタンがある](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[カードスタック](/experimental/fluidui/reference/components/card-stack/)
![Create an account、Step 1 of 3 というタイトルのカードと、その背後に見える二枚のカードの縁、右下の前へ・次への矢印付きの 1 / 3 のカウンター](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Create an account、Step 1 of 3 というタイトルのカードと、その背後に見える二枚のカードの縁、右下の前へ・次への矢印付きの 1 / 3 のカウンター](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## レイアウト

@cards{cols="3"}
[Flex](/experimental/fluidui/reference/components/flex/)
![リリースカード。Release 2.4 というタイトルと右側の Share と Publish ボタンを持つ行、折り返すタグの行、罫線、左に日付、右にサイズを置いたフッター](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![リリースカード。Release 2.4 というタイトルと右側の Share と Publish ボタンを持つ行、折り返すタグの行、罫線、左に日付、右にサイズを置いたフッター](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[グリッド](/experimental/fluidui/reference/components/grid/)
![それぞれ大きな数字を持つ、Visitors、Orders、Revenue の三つの同じ大きさのカードが一行に並び、その下に、テキスト行を持つ四つ目のカード Summary が全幅に広がっている](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![それぞれ大きな数字を持つ、Visitors、Orders、Revenue の三つの同じ大きさのカードが一行に並び、その下に、テキスト行を持つ四つ目のカード Summary が全幅に広がっている](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[スクロール領域](/experimental/fluidui/reference/components/scroll-area/)
![2.30.0 から下へ続くバージョンのリストを表示する枠線付きのボックスで、ボックスの下端で切れてスクロールバーがあり、その上にリストをスクロールするよう促す行](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![2.30.0 から下へ続くバージョンのリストを表示する枠線付きのボックスで、ボックスの下端で切れてスクロールバーがあり、その上にリストをスクロールするよう促す行](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[サイズ変更可能](/experimental/fluidui/reference/components/resizable/)
![左の Folders と右の Message という二つのカードが並び、その間にグリップハンドル付きの仕切りがある](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![左の Folders と右の Message という二つのカードが並び、その間にグリップハンドル付きの仕切りがある](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[ドックワークスペース](/experimental/fluidui/reference/components/dock-workspace/)
![左に Files のタブグループ、右上に main.go と notes.md のエディターグループ、その下に Console グループがあり、それぞれにタブストリップがあるワークスペース](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![左に Files のタブグループ、右上に main.go と notes.md のエディターグループ、その下に Console グループがあり、それぞれにタブストリップがあるワークスペース](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[方向](/experimental/fluidui/reference/components/direction/)
![右から左へ書くフォーム。右側にユーザー名を意味するアラビア語のラベル、アラビア語のプレースホルダーテキストを持つテキストフィールド、右端から始まるアラビア語の Save と Cancel の二つのボタン](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![右から左へ書くフォーム。右側にユーザー名を意味するアラビア語のラベル、アラビア語のプレースホルダーテキストを持つテキストフィールド、右端から始まるアラビア語の Save と Cancel の二つのボタン](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[パンとズーム](/experimental/fluidui/reference/components/pan-zoom/)
![Launch poster というタイトルのカードを載せた点線のキャンバスと、スクロールでズーム、背景のドラッグでパンするよう読者に伝えるテキスト行](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Launch poster というタイトルのカードを載せた点線のキャンバスと、スクロールでズーム、背景のドラッグでパンするよう読者に伝えるテキスト行](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## データ

@cards{cols="3"}
[データグリッド](/experimental/fluidui/reference/components/data-grid/)
![Name、Kind、Size、Modified の列を持つファイルのデータグリッドで、ヘッダーには並べ替えとサイズ変更のハンドルがあり、フッターには行数、ページサイズ、ページコントロールがある](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Name、Kind、Size、Modified の列を持つファイルのデータグリッドで、ヘッダーには並べ替えとサイズ変更のハンドルがあり、フッターには行数、ページサイズ、ページコントロールがある](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[テーブル](/experimental/fluidui/reference/components/table/)
![Invoice、Customer、Status、Amount の列を持つ四つの請求書のテーブルで、金額は右揃え](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Invoice、Customer、Status、Amount の列を持つ四つの請求書のテーブルで、金額は右揃え](/assets/fluidui/reference/table-light.webp?theme=light)
---
[データテーブル](/experimental/fluidui/reference/components/data-table/)
![検索ボックス、Columns ボタン、並べ替え可能な列ヘッダー、各行のチェックボックス、ページコントロールと選択数を表示するフッターを持つ請求書のデータテーブル](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![検索ボックス、Columns ボタン、並べ替え可能な列ヘッダー、各行のチェックボックス、ページコントロールと選択数を表示するフッターを持つ請求書のデータテーブル](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[ツリービュー](/experimental/fluidui/reference/components/tree-view/)
![cmd と internal フォルダーが開いた Go プロジェクトのツリーで、ファイルアイコン、各名前の後ろのファイルサイズがあり、server ファイルが選択されている](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![cmd と internal フォルダーが開いた Go プロジェクトのツリーで、ファイルアイコン、各名前の後ろのファイルサイズがあり、server ファイルが選択されている](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[仮想リスト](/experimental/fluidui/reference/components/virtual-list/)
![等幅フォントで番号付きのログ行をスクロールするリストと、その下のどの行かを示す行](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![等幅フォントで番号付きのログ行をスクロールするリストと、その下のどの行かを示す行](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[仮想グリッド](/experimental/fluidui/reference/components/virtual-grid/)
![それぞれ色付きのプレビューとファイル名を持つ写真カードのグリッドで、一枚のカードが選択されており、その下にどれかを示す行がある](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![それぞれ色付きのプレビューとファイル名を持つ写真カードのグリッドで、一枚のカードが選択されており、その下にどれかを示す行がある](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[チャート](/experimental/fluidui/reference/components/chart/)
![六か月分の月間訪問数の棒グラフで、各月に青い Web の棒と二つ目の Mobile の棒があり、凡例とその下に一行ある](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![六か月分の月間訪問数の棒グラフで、各月に青い Web の棒と二つ目の Mobile の棒があり、凡例とその下に一行ある](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[ハニカム](/experimental/fluidui/reference/components/honeycomb/)
![タイトル付きの六角形タイルのグリッド。都市ごとに1つのタイルがあり、それぞれに注文数が表示され、その数に応じて薄紫から濃紫までの色で塗り分けられています。下部には18から95までの凡例があります](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![タイトル付きの六角形タイルのグリッド。都市ごとに1つのタイルがあり、それぞれに注文数が表示され、その数に応じて薄紫から濃紫までの色で塗り分けられています。下部には18から95までの凡例があります](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[インスペクターリスト](/experimental/fluidui/reference/components/inspector-list/)
![button.primary の CSS 宣言のリストで、それぞれにチェックボックス、名前、値、ソース行があり、一つの色には青いスウォッチ、一つの宣言には取り消し線が付いている](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![button.primary の CSS 宣言のリストで、それぞれにチェックボックス、名前、値、ソース行があり、一つの色には青いスウォッチ、一つの宣言には取り消し線が付いている](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[アウトラインビュー](/experimental/fluidui/reference/components/outline-view/)
![html、body、main が開いた HTML ドキュメントのアウトラインで、各要素がタグとして描かれ、その下にどの要素が選択されているかを示す行がある](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![html、body、main が開いた HTML ドキュメントのアウトラインで、各要素がタグとして描かれ、その下にどの要素が選択されているかを示す行がある](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[ボックスモデル](/experimental/fluidui/reference/components/box-model/)
![320 × 96 のコンテンツボックスを囲む、margin、border、padding とラベルの付いた入れ子のボックス](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![320 × 96 のコンテンツボックスを囲む、margin、border、padding とラベルの付いた入れ子のボックス](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[ピクセルグリッド](/experimental/fluidui/reference/components/pixel-grid/)
![赤いセルがハートを形作るセルのグリッドと、その下にポインターの下にある行と列を示す行](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![赤いセルがハートを形作るセルのグリッドと、その下にポインターの下にある行と列を示す行](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[フォースグラフ](/experimental/fluidui/reference/components/force-graph/)
![七つの Go パッケージを線でつないだ色付きの円のグラフで、server パッケージが選択されており、その下にその名前を示す行がある](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![七つの Go パッケージを線でつないだ色付きの円のグラフで、server パッケージが選択されており、その下にその名前を示す行がある](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[フロー](/experimental/fluidui/reference/components/flow/)
![点線の背景のワークフローキャンバスで、Webhook ノードが Validate と Save ノードにつながり、その両方が Notify ノードにつながっており、矢印と、一本の線上のラベルがある](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![点線の背景のワークフローキャンバスで、Webhook ノードが Validate と Save ノードにつながり、その両方が Notify ノードにつながっており、矢印と、一本の線上のラベルがある](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## ドキュメント

@cards{cols="3"}
[Markdown ビュー](/experimental/fluidui/reference/components/markdown-view/)
![Getting started の見出し、リンク、二列のコマンド表、Go のコードブロックを持つ Markdown ドキュメントと、その下の最後のリンクの行](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Getting started の見出し、リンク、二列のコマンド表、Go のコードブロックを持つ Markdown ドキュメントと、その下の最後のリンクの行](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[テキストビュー](/experimental/fluidui/reference/components/text-view/)
![行番号と、構文で色分けされたキーワード、文字列、関数呼び出しを持つ Go のソースファイル](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![行番号と、構文で色分けされたキーワード、文字列、関数呼び出しを持つ Go のソースファイル](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[リッチテキストエディター](/experimental/fluidui/reference/components/rich-text-editor/)
![見出し、太字と斜体の語を含む段落、箇条書きリストを持つリリースノートを表示し、その下に文字数があるエディター](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![見出し、太字と斜体の語を含む段落、箇条書きリストを持つリリースノートを表示し、その下に文字数があるエディター](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[差分ビュー](/experimental/fluidui/reference/components/diff-view/)
![Go 関数の統合差分で、一行が赤で削除され、二行が緑で追加されており、左側に行番号がある](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Go 関数の統合差分で、一行が赤で削除され、二行が緑で追加されており、左側に行番号がある](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[ターミナル](/experimental/fluidui/reference/components/terminal/)
![Run tests ボタンと、その下に緑のプロンプト、go test コマンド、成功したパッケージ行一つ、赤い FAIL の行一つ、新しいプロンプトを持つターミナル](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![Run tests ボタンと、その下に緑のプロンプト、go test コマンド、成功したパッケージ行一つ、赤い FAIL の行一つ、新しいプロンプトを持つターミナル](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## メディア

@cards{cols="3"}
[マップ](/experimental/fluidui/reference/components/map/)
![London、Paris、Berlin の三つのマーカーを持つ西ヨーロッパの地図で、角にズームボタン、下部にクレジット表記があり、その上にドラッグ、スクロール、マーカーのクリックを促す行](/assets/fluidui/reference/map-dark.webp?theme=dark)
![London、Paris、Berlin の三つのマーカーを持つ西ヨーロッパの地図で、角にズームボタン、下部にクレジット表記があり、その上にドラッグ、スクロール、マーカーのクリックを促す行](/assets/fluidui/reference/map-light.webp?theme=light)
---
[PDF ビューアー](/experimental/fluidui/reference/components/pdf-viewer/)
![ページ矢印、ページボックス、ズームボタンのツールバー、左側のページサムネイルの列、その横にパンフレット This is Wales の表紙があり、教会の尖塔の下に色とりどりの家が並ぶ港町が描かれている](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![ページ矢印、ページボックス、ズームボタンのツールバー、左側のページサムネイルの列、その横にパンフレット This is Wales の表紙があり、教会の尖塔の下に色とりどりの家が並ぶ港町が描かれている](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[画像比較](/experimental/fluidui/reference/components/image-comparison/)
![同じ風景を二回描いたもので、縦の仕切りの左側は寒色、右側は暖色で、角に Original と Graded のラベルがあり、仕切りに丸いハンドルがある](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![同じ風景を二回描いたもので、縦の仕切りの左側は寒色、右側は暖色で、角に Original と Graded のラベルがあり、仕切りに丸いハンドルがある](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[動画](/experimental/fluidui/reference/components/video/)
![Casi のミュージックビデオ Lion が再生中で、その下に一時停止、タイムライン、時間、ミュート、音量、全画面のコントロールの行がある](/assets/fluidui/reference/video-dark.webp?theme=dark)
![Casi のミュージックビデオ Lion が再生中で、その下に一時停止、タイムライン、時間、ミュート、音量、全画面のコントロールの行がある](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## 会話

@cards{cols="3"}
[会話](/experimental/fluidui/reference/components/conversation/)
![ユーザーとアシスタントのチャット。二つのユーザーメッセージと、完了とマークされた Read config.go の行と実行中とマークされた Run go test の行を持つアシスタントの返信](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![ユーザーとアシスタントのチャット。二つのユーザーメッセージと、完了とマークされた Read config.go の行と実行中とマークされた Run go test の行を持つアシスタントの返信](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[メッセージスクローラー](/experimental/fluidui/reference/components/message-scroller/)
![Today のマーカーに続いて、ユーザーと CI からのメッセージが交互に並ぶスクロール履歴と、右側のスクロールバー](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Today のマーカーに続いて、ユーザーと CI からのメッセージが交互に並ぶスクロール履歴と、右側のスクロールバー](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[メッセージ](/experimental/fluidui/reference/components/message/)
![三つのメッセージ。右側のユーザーメッセージ、左側の Seen ステータスと Reply と Copy のアクションを持つ Riley からのメッセージ、Riley が参加したというシステム通知](/assets/fluidui/reference/message-dark.webp?theme=dark)
![三つのメッセージ。右側のユーザーメッセージ、左側の Seen ステータスと Reply と Copy のアクションを持つ Riley からのメッセージ、Riley が参加したというシステム通知](/assets/fluidui/reference/message-light.webp?theme=light)
---
[バブル](/experimental/fluidui/reference/components/bubble/)
![Lunch at noon と書かれた受信バブルと、右側の、数 2 の Like リアクションが付いた送信バブル](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Lunch at noon と書かれた受信バブルと、右側の、数 2 の Like リアクションが付いた送信バブル](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[コンポーザー](/experimental/fluidui/reference/components/composer/)
![Write a reply というプレースホルダー、Enter と Shift+Enter についてのヒント、Send ボタンを持つメッセージボックスと、その下のステータス行](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Write a reply というプレースホルダー、Enter と Shift+Enter についてのヒント、Send ボタンを持つメッセージボックスと、その下のステータス行](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[プロンプト入力](/experimental/fluidui/reference/components/prompt-input/)
![Ask the assistant to change something というプレースホルダー、下部のヒント、Send ボタンを持つ複数行のプロンプトボックスと、その下のステータス行](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Ask the assistant to change something というプレースホルダー、下部のヒント、Send ボタンを持つ複数行のプロンプトボックスと、その下のステータス行](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[添付ファイル](/experimental/fluidui/reference/components/attachment/)
![三つのファイルチップ。削除ボタン付きで完了した report.pdf、60 パーセントでアップロード中の design-assets.zip、エラー状態の contract.docx](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![三つのファイルチップ。削除ボタン付きで完了した report.pdf、60 パーセントでアップロード中の design-assets.zip、エラー状態の contract.docx](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[マーカー](/experimental/fluidui/reference/components/marker/)
![メッセージの上の Today マーカーと、その下の、新しいアクティビティがここから始まるという注記付きの Unread messages マーカー](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![メッセージの上の Today マーカーと、その下の、新しいアクティビティがここから始まるという注記付きの Unread messages マーカー](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[推論](/experimental/fluidui/reference/components/reasoning/)
![二つの推論行。Markdown の二段落を持つ開いた Thought の行と、まだ実行中の Thinking の行](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![二つの推論行。Markdown の二段落を持つ開いた Thought の行と、まだ実行中の Thinking の行](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[ツール呼び出し](/experimental/fluidui/reference/components/tool-call/)
![四つのツール呼び出し行。完了した Read、色付きの差分を持つ開いた Edit、実行中の Bash の行、失敗した Bash の行](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![四つのツール呼び出し行。完了した Read、色付きの差分を持つ開いた Edit、実行中の Bash の行、失敗した Bash の行](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[ワークグループ](/experimental/fluidui/reference/components/work-group/)
![Ran 2 commands and read 2 files と書かれた折りたたまれたワークグループと、その上の、完了した Read と実行中の go test を表示する開いた実行中のグループ](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![Ran 2 commands and read 2 files と書かれた折りたたまれたワークグループと、その上の、完了した Read と実行中の go test を表示する開いた実行中のグループ](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[タスクリスト](/experimental/fluidui/reference/components/task-list/)
![四つのステップのリスト。最初はチェック済み、二つ目は実行中とマークされ、残りの二つは待機中](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![四つのステップのリスト。最初はチェック済み、二つ目は実行中とマークされ、残りの二つは待機中](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[プランカード](/experimental/fluidui/reference/components/plan-card/)
![見出し、三つの番号付きステップ、ヘッダーのメニューボタン、Keep planning と Implement plan ボタンを持つプランカードと、その下のステータス行](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![見出し、三つの番号付きステップ、ヘッダーのメニューボタン、Keep planning と Implement plan ボタンを持つプランカードと、その下のステータス行](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[承認リクエスト](/experimental/fluidui/reference/components/approval-request/)
![コマンドの承認カードで、等幅の go test コマンド、理由、Waiting for approval の行と Decline と Approve ボタン、More メニューがあり、その下にステータス行がある](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![コマンドの承認カードで、等幅の go test コマンド、理由、Waiting for approval の行と Decline と Approve ボタン、More メニューがあり、その下にステータス行がある](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[アンケート](/experimental/fluidui/reference/components/questionnaire/)
![最初の質問 Choose your workspace を表示するアンケートで、Personal と Team の選択肢、進捗バー、Back と Continue ボタンがあり、その下にステータス行がある](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![最初の質問 Choose your workspace を表示するアンケートで、Personal と Team の選択肢、進捗バー、Back と Continue ボタンがあり、その下にステータス行がある](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
