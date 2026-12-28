<p align="center" style="text-align: center">
  <img src="./assets/images/logo-universal.png" width="55%"><br/>
</p>

<p align="center">
  أنشئ تطبيقات سطح المكتب باستخدام Go وتقنيات الويب.
  <br/>
  <br/>
  <a href="https://github.com/wailsapp/wails/blob/master/LICENSE">
    <img alt="GitHub" src="https://img.shields.io/github/license/wailsapp/wails"/>
  </a>
  <a href="https://goreportcard.com/report/github.com/wailsapp/wails">
    <img alt="تقرير Go Report Card" src="https://goreportcard.com/badge/github.com/wailsapp/wails" />
  </a>
  <a href="https://pkg.go.dev/github.com/wailsapp/wails">
    <img src="https://pkg.go.dev/badge/github.com/wailsapp/wails.svg" alt="Go Reference"/>
  </a>
  <a href="https://github.com/wailsapp/wails/issues">
    <img src="https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=flat" alt="CodeFactor" />
  </a>
  <a href="https://app.fossa.com/projects/git%2Bgithub.com%2Fwailsapp%2Fwails?ref=badge_shield" alt="FOSSA Status">
    <img alt="حالة FOSSA" src="https://app.fossa.com/api/projects/git%2Bgithub.com%2Fwailsapp%2Fwails.svg?type=shield" />
  </a>
  <a href="https://github.com/avelino/awesome-go" rel="nofollow">
    <img src="https://cdn.rawgit.com/sindresorhus/awesome/d7305f38d29fed78fa85652e3a63e154dd8e8829/media/badge.svg" alt="Awesome" />
  </a>
  <a href="https://discord.gg/BrRSWTaxVK">
    <img alt="Discord" src="https://img.shields.io/discord/1042734330029547630?logo=discord"/>
  </a>
  <br/>
  <a href="https://github.com/wailsapp/wails/actions/workflows/build-and-test.yml" rel="nofollow">
    <img src="https://img.shields.io/github/actions/workflow/status/wailsapp/wails/build-and-test.yml?branch=master&logo=Github" alt="Build" />
  </a>
  <a href="https://github.com/wailsapp/wails/tags" rel="nofollow">
    <img alt="Wails v3.0.0" src="https://img.shields.io/badge/version-v3.0.0-blue"/>
  </a>
</p>

<div align="center">
<strong>
<samp>

[English](README.md) · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) ·
[한국어](README.ko.md) · [Español](README.es.md) · [Português](README.pt-br.md) ·
[Русский](README.ru.md) · [Francais](README.fr.md) · [Uzbek](README.uz.md) · [Deutsch](README.de.md) ·
[Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [العربية](README.ar.md)

</samp>
</strong>
</div>

<div dir="rtl">

## جدول المحتويات

- [جدول المحتويات](#جدول-المحتويات)
- [المقدمة](#المقدمة)
- [الميزات](#الميزات)
  - [خارطة الطريق](#خارطة-الطريق)
- [البدء](#البدء)
- [الرعاة](#الرعاة)
- [الأسئلة الشائعة](#الأسئلة-الشائعة)
- [عدد النجوم عبر الزمن](#عدد-النجوم-عبر-الزمن)
- [المساهمون](#المساهمون)
- [الترخيص](#الترخيص)
- [مصدر الإلهام](#مصدر-الإلهام)

## المقدمة

الطريقة التقليدية لتوفير واجهات ويب لبرامج Go هي استخدام خادم ويب مدمج. أما Wails فتقدّم نهجًا مختلفًا:
فهي تتيح تجميع الكود المكتوب بلغة Go والواجهة الأمامية (frontend) المبنية بتقنيات الويب في ملف تنفيذي واحد (single binary). وتوفّر أدوات
تُسهّل ذلك عليك، إذ تتولى إنشاء المشروع وترجمته (compilation) وحزمه (bundling). كل ما عليك هو أن تُبدع!

## الميزات

- استخدام Go القياسية للواجهة الخلفية (backend)
- استخدام أي تقنية للواجهة الأمامية تعرفها بالفعل لبناء واجهة المستخدم
- إنشاء واجهات أمامية غنية لبرامج Go بسرعة باستخدام قوالب جاهزة (templates)
- استدعاء توابع (methods) Go من Javascript بسهولة
- توليد تعريفات Typescript تلقائيًا لهياكل (structs) Go وتوابعها
- مربعات حوار (dialogs) وقوائم أصلية (native)
- دعم أصلي للوضعين الداكن والفاتح
- دعم تأثيرات الشفافية الجزئية (translucency) الحديثة وتأثير «النافذة المصنفرة» (frosted window)
- نظام أحداث (events) موحّد بين Go و Javascript
- أداة سطر أوامر (CLI) قوية لإنشاء مشاريعك وبنائها بسرعة
- متعددة المنصات
- تستخدم محركات العرض الأصلية في النظام، _دون متصفح مدمج_!

### خارطة الطريق

تجد خارطة طريق المشروع [هنا](https://github.com/wailsapp/wails/discussions/1484). تُقدَّم الوظائف الجديدة والتغييرات في السلوك العام (public behaviour) عبر [WEP (Wails Enhancement Proposal)](v3/wep/README.md)، أي مقترح تحسين لـ Wails، يُرسَل في صورة طلب سحب (pull request) بحالة مسودة (draft) بدلًا من مشكلة (issue) لطلب ميزة.

## البدء

لـ Wails إصداران نشطان:

| الإصدار | الحالة | التثبيت | التوثيق |
|---|---|---|---|
| v2 | مستقر | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` | [v2.wails.io](https://v2.wails.io/) |
| v3.0.0 | مستقر | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` | [wails.io](https://wails.io/) |

تعليمات التثبيت الكاملة متاحة لـ [v2](https://v2.wails.io/docs/gettingstarted/installation) و [v3](https://wails.io).

## الرعاة

يحظى هذا المشروع بدعم هؤلاء الأشخاص والشركات الكرام:
<img alt="رعاة Wails" src="website/static/img/sponsors.svg" style="width:100%;max-width:800px;"/>

## بدعم من

[![JetBrains logo.](https://resources.jetbrains.com/storage/products/company/brand/logos/jetbrains.svg)](https://jb.gg/OpenSource)

شكرًا لـ [CodeRabbit](https://www.coderabbit.ai/oss) على دعم Wails بمراجعات الكود بالذكاء الاصطناعي.

## الأسئلة الشائعة

- هل هذا بديل عن Electron؟

  يعتمد ذلك على متطلباتك. صُمّمت Wails لتسهّل على مبرمجي Go إنشاء تطبيقات سطح مكتب خفيفة
  أو إضافة واجهة أمامية إلى تطبيقاتهم الحالية. وتوفّر Wails عناصر أصلية مثل القوائم
  ومربعات الحوار، لذا يمكن عدّها بديلًا خفيفًا عن Electron.

- لمن هذا المشروع؟

  لمبرمجي Go الذين يريدون حزم واجهة أمامية مبنية بـ HTML/JS/CSS مع تطبيقاتهم، دون اللجوء إلى إنشاء
  خادم وفتح متصفح لعرضها.

- ما قصة الاسم؟

  عندما رأيت WebView قلت لنفسي: «ما أريده حقًا هو أدوات لبناء تطبيق WebView، تشبه إلى حد ما ما تمثّله Rails
  لـ Ruby». لذلك كان الاسم في البداية تلاعبًا بالألفاظ (Webview on Rails). ثم تصادف أنه يُنطق مثل
  الاسم الإنجليزي [للبلد](https://en.wikipedia.org/wiki/Wales) الذي أنتمي إليه. فبقي الاسم.

## عدد النجوم عبر الزمن

<a href="https://github.com/wailsapp/wails/stargazers">
  <img alt="Wails star history chart" src="website/static/img/star-history.svg" width="800" />
</a>

## المساهمون

لتحسين توثيق v3، اتّبع دليل [Write documentation with M-Press](docs/mpress/content/contributing/documentation.md) لمعرفة خطوات التنزيل والتثبيت والمعاينة وإرسال طلب سحب.

أصبحت قائمة المساهمين أكبر من أن يتسع لها هذا الملف! كل الرائعين الذين ساهموا في هذا
المشروع لهم صفحتهم الخاصة [هنا](https://wails.io/credits/).

## الترخيص

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fwailsapp%2Fwails.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2Fwailsapp%2Fwails?ref=badge_large)

## مصدر الإلهام

كُتب معظم كود هذا المشروع على أنغام الألبومات التالية:

- [Manic Street Preachers - Resistance Is Futile](https://open.spotify.com/album/1R2rsEUqXjIvAbzM0yHrxA)
- [Manic Street Preachers - This Is My Truth, Tell Me Yours](https://open.spotify.com/album/4VzCL9kjhgGQeKCiojK1YN)
- [The Midnight - Endless Summer](https://open.spotify.com/album/4Krg8zvprquh7TVn9OxZn8)
- [Gary Newman - Savage (Songs from a Broken World)](https://open.spotify.com/album/3kMfsD07Q32HRWKRrpcexr)
- [Steve Vai - Passion & Warfare](https://open.spotify.com/album/0oL0OhrE2rYVns4IGj8h2m)
- [Ben Howard - Every Kingdom](https://open.spotify.com/album/1nJsbWm3Yy2DW1KIc1OKle)
- [Ben Howard - Noonday Dream](https://open.spotify.com/album/6astw05cTiXEc2OvyByaPs)
- [Adwaith - Melyn](https://open.spotify.com/album/2vBE40Rp60tl7rNqIZjaXM)
- [Gwidaith Hen Fran - Cedors Hen Wrach](https://open.spotify.com/album/3v2hrfNGINPLuDP0YDTOjm)
- [Metallica - Metallica](https://open.spotify.com/album/2Kh43m04B1UkVcpcRa1Zug)
- [Bloc Party - Silent Alarm](https://open.spotify.com/album/6SsIdN05HQg2GwYLfXuzLB)
- [Maxthor - Another World](https://open.spotify.com/album/3tklE2Fgw1hCIUstIwPBJF)
- [Alun Tan Lan - Y Distawrwydd](https://open.spotify.com/album/0c32OywcLpdJCWWMC6vB8v)

</div>
