---
title: "组件"
description: "每个 FluidUI 组件及其图片、示例和 API。"
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

所有组件都位于`github.com/wailsapp/wails/v3/pkg/fluidui`包中，并且在每款皮肤下都能正确显示。每个页面都会展示组件的运行效果、生成该组件的 Go 代码及其 API。要同时查看所有组件，请创建[组件库](/experimental/fluidui/components/)。

## 操作

@cards{cols="3"}
[按钮](/experimental/fluidui/reference/components/button/)
![七个按钮：默认、次要、轮廓、幽灵、破坏性、以彩色文本显示的链接，以及一个变暗的禁用按钮；其后是一排带图标的按钮和一行说明某个按钮被按下次数的文字](/assets/fluidui/reference/button-dark.webp?theme=dark)
![七个按钮：默认、次要、轮廓、幽灵、破坏性、以彩色文本显示的链接，以及一个变暗的禁用按钮；其后是一排带图标的按钮和一行说明某个按钮被按下次数的文字](/assets/fluidui/reference/button-light.webp?theme=light)
---
[按钮组](/experimental/fluidui/reference/components/button-group/)
![由细分隔线隔开的三个相连次要按钮“列表”“网格”和“看板”；第二个相连按钮组包含“缩放”标签和两个纯图标按钮；下方还有一行“选择布局”文字](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![由细分隔线隔开的三个相连次要按钮“列表”“网格”和“看板”；第二个相连按钮组包含“缩放”标签和两个纯图标按钮；下方还有一行“选择布局”文字](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[切换按钮](/experimental/fluidui/reference/components/toggle/)
![一排三个轮廓样式的切换按钮：“粗体”“斜体”（已按下）和纯图标的“下划线”；下方显示“粗体已关闭”](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![一排三个轮廓样式的切换按钮：“粗体”“斜体”（已按下）和纯图标的“下划线”；下方显示“粗体已关闭”](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[切换按钮组](/experimental/fluidui/reference/components/toggle-group/)
![一排三个相连且带图标的轮廓样式切换按钮：“左对齐”（已按下并着色）、“居中对齐”和“右对齐”；下方显示“对齐方式：左对齐”；第二排包含“粗体”“斜体”和“下划线”，其中“粗体”和“斜体”已按下](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![一排三个相连且带图标的轮廓样式切换按钮：“左对齐”（已按下并着色）、“居中对齐”和“右对齐”；下方显示“对齐方式：左对齐”；第二排包含“粗体”“斜体”和“下划线”，其中“粗体”和“斜体”已按下](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[长按确认](/experimental/fluidui/reference/components/hold-to-confirm/)
![一个红色的“删除项目”按钮，下方显示“长按即可删除”](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![一个红色的“删除项目”按钮，下方显示“长按即可删除”](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## 表单

@cards{cols="3"}
[输入框](/experimental/fluidui/reference/components/input/)
![一个标有“你的姓名”的文本输入框，占位文本为“Ada Lovelace”，下方有一行问候语；另有一个标有“电子邮件”的输入框，其中填写了 ada@example，并以红色轮廓表示内容无效](/assets/fluidui/reference/input-dark.webp?theme=dark)
![一个标有“你的姓名”的文本输入框，占位文本为“Ada Lovelace”，下方有一行问候语；另有一个标有“电子邮件”的输入框，其中填写了 ada@example，并以红色轮廓表示内容无效](/assets/fluidui/reference/input-light.webp?theme=light)
---
[标签](/experimental/fluidui/reference/components/label/)
![“电子邮件地址”标签，下方是一个占位文本为 name@example.com 的空文本输入框](/assets/fluidui/reference/label-dark.webp?theme=dark)
![“电子邮件地址”标签，下方是一个占位文本为 name@example.com 的空文本输入框](/assets/fluidui/reference/label-light.webp?theme=light)
---
[字段](/experimental/fluidui/reference/components/field/)
![三个字段：“电子邮件”带有必填星号、输入框及其下方的说明；“用户名”带有红色轮廓的输入框及其下方的红色消息；“通知”的标签旁有一个开关](/assets/fluidui/reference/field-dark.webp?theme=dark)
![三个字段：“电子邮件”带有必填星号、输入框及其下方的说明；“用户名”带有红色轮廓的输入框及其下方的红色消息；“通知”的标签旁有一个开关](/assets/fluidui/reference/field-light.webp?theme=light)
---
[多行文本框](/experimental/fluidui/reference/components/textarea/)
![一个标有“消息”的多行文本框，带有占位文本和调整大小的角标；下方显示一行“0 个字符”](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![一个标有“消息”的多行文本框，带有占位文本和调整大小的角标；下方显示一行“0 个字符”](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[输入框组](/experimental/fluidui/reference/components/input-group/)
![一个相连的控件，左侧是文本 https://，中间是占位文本为 example.com 的输入框，右侧是“前往”按钮；下方显示“输入地址”](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![一个相连的控件，左侧是文本 https://，中间是占位文本为 example.com 的输入框，右侧是“前往”按钮；下方显示“输入地址”](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[数字输入框](/experimental/fluidui/reference/components/number-input/)
![两个数字输入框：第一个显示240并带有 px 单位下拉菜单，第二个显示0.3并带有 s 后缀；下方显示“宽度：240px”](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![两个数字输入框：第一个显示240并带有 px 单位下拉菜单，第二个显示0.3并带有 s 后缀；下方显示“宽度：240px”](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[搜索字段](/experimental/fluidui/reference/components/search-field/)
![一个带放大镜图标的搜索字段，占位文本为“查找文件”，右侧有上一个和下一个的 V 形箭头；下方状态行显示“5 个文件”](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![一个带放大镜图标的搜索字段，占位文本为“查找文件”，右侧有上一个和下一个的 V 形箭头；下方状态行显示“5 个文件”](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[一次性密码输入框](/experimental/fluidui/reference/components/input-otp/)
![六个验证码单元格，每三个为一组，前三个分别填有4、2和8；下方显示“输入六位数验证码”](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![六个验证码单元格，每三个为一组，前三个分别填有4、2和8；下方显示“输入六位数验证码”](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[标签输入框](/experimental/fluidui/reference/components/tag-input/)
![一个“主题”字段，标签下方有说明，并包含 go、gpu 和 desktop 三个标签，每个标签都有移除按钮，末尾还有一个用于添加新标签的空框](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![一个“主题”字段，标签下方有说明，并包含 go、gpu 和 desktop 三个标签，每个标签都有移除按钮，末尾还有一个用于添加新标签的空框](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[复选框](/experimental/fluidui/reference/components/checkbox/)
![三个带标签的复选框：“接受条款和条件”未选中，“向我发送产品动态”已选中，“全选”显示短横线，表示不确定状态；下方是一个变暗的“继续”按钮](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![三个带标签的复选框：“接受条款和条件”未选中，“向我发送产品动态”已选中，“全选”显示短横线，表示不确定状态；下方是一个变暗的“继续”按钮](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[开关](/experimental/fluidui/reference/components/switch/)
![一个标有“飞行模式”且处于关闭状态的开关，一行“飞行模式已关闭”文字，以及另一个标有“Wi-Fi”且处于开启状态的开关](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![一个标有“飞行模式”且处于关闭状态的开关，一行“飞行模式已关闭”文字，以及另一个标有“Wi-Fi”且处于开启状态的开关](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[单选按钮组](/experimental/fluidui/reference/components/radio-group/)
![四个单选选项：“入门版”（已选中）、“专业版”、“团队版”和变暗的“企业版”；下方显示“方案：入门版”](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![四个单选选项：“入门版”（已选中）、“专业版”、“团队版”和变暗的“企业版”；下方显示“方案：入门版”](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[选择器](/experimental/fluidui/reference/components/select/)
![一个显示“香蕉”的选择器，下方的弹出菜单处于打开状态，其中列出“苹果”“香蕉”（已勾选）、“樱桃”和“葡萄”](/assets/fluidui/reference/select-dark.webp?theme=dark)
![一个显示“香蕉”的选择器，下方的弹出菜单处于打开状态，其中列出“苹果”“香蕉”（已勾选）、“樱桃”和“葡萄”](/assets/fluidui/reference/select-light.webp?theme=light)
---
[原生选择器](/experimental/fluidui/reference/components/native-select/)
![一个带有“选择语言”占位文本和 V 形箭头的下拉框；下方显示“选择一种语言”](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![一个带有“选择语言”占位文本和 V 形箭头的下拉框；下方显示“选择一种语言”](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[组合框](/experimental/fluidui/reference/components/combobox/)
![一个占位文本为“搜索框架”的组合框，其列表在下方打开，显示 Wails、Gio、Ebitengine 和 Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![一个占位文本为“搜索框架”的组合框，其列表在下方打开，显示 Wails、Gio、Ebitengine 和 Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[滑块](/experimental/fluidui/reference/components/slider/)
![两个水平滑块：第一个位于100中的40处，下方显示“音量：40”；第二个位于其轨道前三分之一处稍偏前的位置](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![两个水平滑块：第一个位于100中的40处，下方显示“音量：40”；第二个位于其轨道前三分之一处稍偏前的位置](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[旋钮](/experimental/fluidui/reference/components/dial/)
![一个设在中间位置的圆形旋钮，旁边显示“画笔大小：50”](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![一个设在中间位置的圆形旋钮，旁边显示“画笔大小：50”](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[日期选择器](/experimental/fluidui/reference/components/date-picker/)
![一个写有“选择截止日期”的按钮，其下方打开了日历弹出框，显示2026年 10 月；再下方显示“未选择日期”](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![一个写有“选择截止日期”的按钮，其下方打开了日历弹出框，显示2026年 10 月；再下方显示“未选择日期”](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[日历](/experimental/fluidui/reference/components/calendar/)
![2026年 10 月的日历，带有月份和年份下拉菜单，并将12日至16日突出显示为一个范围；下方显示“选择范围”](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![2026年 10 月的日历，带有月份和年份下拉菜单，并将12日至16日突出显示为一个范围；下方显示“选择范围”](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[时间选择器](/experimental/fluidui/reference/components/time-picker/)
![一个显示07:30的时间字段，位于“Alarm at 07:30”文本上方](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![一个显示07:30的时间字段，位于“Alarm at 07:30”文本上方](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[颜色选择器](/experimental/fluidui/reference/components/color-picker/)
![一个颜色选择器，包含紫色饱和度方块、色相滑块，以及显示7C3AED 的十六进制字段；下方显示“强调色 #7C3AED”](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![一个颜色选择器，包含紫色饱和度方块、色相滑块，以及显示7C3AED 的十六进制字段；下方显示“强调色 #7C3AED”](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## 显示

@cards{cols="3"}
[文本](/experimental/fluidui/reference/components/text/)
![三行文本：一个普通句子、一行字号更大的粗体文本，以及一行以省略号截断的长文本](/assets/fluidui/reference/text-dark.webp?theme=dark)
![三行文本：一个普通句子、一行字号更大的粗体文本，以及一行以省略号截断的长文本](/assets/fluidui/reference/text-light.webp?theme=light)
---
[排版](/experimental/fluidui/reference/components/typography/)
![从大到小依次为大标题、较小的节标题、导语段落、正文、缩进引用和弱化显示的注释](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![从大到小依次为大标题、较小的节标题、导语段落、正文、缩进引用和弱化显示的注释](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[徽章](/experimental/fluidui/reference/components/badge/)
![上方一行有四个徽章：“默认”“次要”“轮廓”和“破坏性”；下方一行有三个带色调的徽章：绿色的“已发布”、琥珀色的“审核中”和紫色的“测试版”](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![上方一行有四个徽章：“默认”“次要”“轮廓”和“破坏性”；下方一行有三个带色调的徽章：绿色的“已发布”、琥珀色的“审核中”和紫色的“测试版”](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[头像](/experimental/fluidui/reference/components/avatar/)
![三个尺寸依次增大的圆形头像，分别显示姓名首字母 MK、AL 和 JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![三个尺寸依次增大的圆形头像，分别显示姓名首字母 MK、AL 和 JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[头像组](/experimental/fluidui/reference/components/avatar-group/)
![上方是四个相互重叠的圆形，其中三个显示姓名首字母，第四个显示 +3；下方一行是三个彼此分开的较大头像](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![上方是四个相互重叠的圆形，其中三个显示姓名首字母，第四个显示 +3；下方一行是三个彼此分开的较大头像](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[键盘按键](/experimental/fluidui/reference/components/kbd/)
![两行文本，每行后面都有键帽：“保存”后是 Ctrl 和 S 键，“命令面板”后是 Command、Shift 和 P 键](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![两行文本，每行后面都有键帽：“保存”后是 Ctrl 和 S 键，“命令面板”后是 Command、Shift 和 P 键](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[图标](/experimental/fluidui/reference/components/icon/)
![一行四个图标：放大镜、红心、细线条齿轮和一个较大的星形](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![一行四个图标：放大镜、红心、细线条齿轮和一个较大的星形](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[图像](/experimental/fluidui/reference/components/image/)
![一张蓝色、紫色和青绿色的渐变图片以圆角形式绘制两次：一次为宽16:9矩形，一次为正方形，两者都经过裁剪以填满区域；旁边是一个紫色圆形内含白色对勾的 SVG](/assets/fluidui/reference/image-dark.webp?theme=dark)
![一张蓝色、紫色和青绿色的渐变图片以圆角形式绘制两次：一次为宽16:9矩形，一次为正方形，两者都经过裁剪以填满区域；旁边是一个紫色圆形内含白色对勾的 SVG](/assets/fluidui/reference/image-light.webp?theme=light)
---
[自定义绘制](/experimental/fluidui/reference/components/custom/)
![三个带标签的条形指示器：存储空间已使用 72%，内存已使用 35%，电池剩余 90%；每个指示器都有圆角灰色轨道，并按相应比例填充强调色](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![三个带标签的条形指示器：存储空间已使用 72%，内存已使用 35%，电池剩余 90%；每个指示器都有圆角灰色轨道，并按相应比例填充强调色](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[分隔线](/experimental/fluidui/reference/components/separator/)
![一个标题和一行标语，下方是一条水平线；再下方是“文档”“源代码”和“博客”三个链接，并以短竖线分隔](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![一个标题和一行标语，下方是一条水平线；再下方是“文档”“源代码”和“博客”三个链接，并以短竖线分隔](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[骨架屏](/experimental/fluidui/reference/components/skeleton/)
![一个灰色圆形，旁边有两个长度不同的灰色条块，勾勒出带标题和副标题的头像占位布局](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![一个灰色圆形，旁边有两个长度不同的灰色条块，勾勒出带标题和副标题的头像占位布局](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[加载指示器](/experimental/fluidui/reference/components/spinner/)
![一个小型加载指示器，旁边显示“正在同步资料库”](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![一个小型加载指示器，旁边显示“正在同步资料库”](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[进度条](/experimental/fluidui/reference/components/progress/)
![两个带说明文字的进度条：“正在上传照片：60%”的进度条已填充一部分，“备份完成”的进度条已填满](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![两个带说明文字的进度条：“正在上传照片：60%”的进度条已填充一部分，“备份完成”的进度条已填满](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[状态圆点](/experimental/fluidui/reference/components/status-dot/)
![四行内容，每行都有一个彩色圆点和一个标签：琥珀色表示“构建正在运行”，绿色表示“测试已通过”，红色表示“部署失败”，灰色表示“代理离线”](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![四行内容，每行都有一个彩色圆点和一个标签：琥珀色表示“构建正在运行”，绿色表示“测试已通过”，红色表示“部署失败”，灰色表示“代理离线”](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[警告框](/experimental/fluidui/reference/components/alert/)
![两个带边框的横幅：一个是附有说明的“更改已保存”，另一个是采用红色破坏性样式的“无法连接”](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![两个带边框的横幅：一个是附有说明的“更改已保存”，另一个是采用红色破坏性样式的“无法连接”](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[通知](/experimental/fluidui/reference/components/notification/)
![三个上下堆叠的通知卡片：“更新已就绪”为信息通知，“上传完成”为成功通知，“存储空间即将用尽”为警告通知；每个卡片都有一个符号和一个关闭按钮](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![三个上下堆叠的通知卡片：“更新已就绪”为信息通知，“上传完成”为成功通知，“存储空间即将用尽”为警告通知；每个卡片都有一个符号和一个关闭按钮](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[空状态](/experimental/fluidui/reference/components/empty/)
![居中显示的文件夹图标，下方依次是标题“还没有项目”、一行说明文字和“创建项目”按钮](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![居中显示的文件夹图标，下方依次是标题“还没有项目”、一行说明文字和“创建项目”按钮](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[卡片](/experimental/fluidui/reference/components/card/)
![一个标题为“团队方案”的卡片，标题右侧有“热门”徽章，下面依次是说明、价格、关于席位的一行文字和“选择方案”按钮](/assets/fluidui/reference/card-dark.webp?theme=dark)
![一个标题为“团队方案”的卡片，标题右侧有“热门”徽章，下面依次是说明、价格、关于席位的一行文字和“选择方案”按钮](/assets/fluidui/reference/card-light.webp?theme=light)
---
[项目](/experimental/fluidui/reference/components/item/)
![两个列表行：“文档”行带图标和轮廓，“发行说明”行不带图标和轮廓](/assets/fluidui/reference/item-dark.webp?theme=dark)
![两个列表行：“文档”行带图标和轮廓，“发行说明”行不带图标和轮廓](/assets/fluidui/reference/item-light.webp?theme=light)
---
[宽高比](/experimental/fluidui/reference/components/aspect-ratio/)
![一张显示文本16 : 9的卡片，宽度大于高度，比例为16比9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![一张显示文本16 : 9的卡片，宽度大于高度，比例为16比9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## 浮层和菜单

@cards{cols="3"}
[对话框](/experimental/fluidui/reference/components/dialog/)
![一个已打开的“编辑个人资料”对话框，其中包含说明、文本输入框和“完成”按钮；对话框覆盖在变暗的窗口上，该窗口中有用于打开它的“打开对话框”按钮](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![一个已打开的“编辑个人资料”对话框，其中包含说明、文本输入框和“完成”按钮；对话框覆盖在变暗的窗口上，该窗口中有用于打开它的“打开对话框”按钮](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[警告对话框](/experimental/fluidui/reference/components/alert-dialog/)
![一个已打开的警告对话框，询问“删除此项目？”，并警告此操作无法撤销，其中有“取消”和“删除”按钮；对话框覆盖在带有“删除项目”按钮的变暗窗口上](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![一个已打开的警告对话框，询问“删除此项目？”，并警告此操作无法撤销，其中有“取消”和“删除”按钮；对话框覆盖在带有“删除项目”按钮的变暗窗口上](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[侧边面板](/experimental/fluidui/reference/components/sheet/)
![窗口右侧边缘已打开一个标题为“设置”的侧边面板，其中包含说明、显示名称输入框、已开启的“电子邮件通知”开关和“保存更改”按钮；面板覆盖在变暗的窗口上](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![窗口右侧边缘已打开一个标题为“设置”的侧边面板，其中包含说明、显示名称输入框、已开启的“电子邮件通知”开关和“保存更改”按钮；面板覆盖在变暗的窗口上](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[抽屉](/experimental/fluidui/reference/components/drawer/)
![窗口底部打开的抽屉，带有拖动手柄、标题“每日活动目标”、说明、滑块和“完成”按钮，背景窗口已变暗](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![窗口底部打开的抽屉，带有拖动手柄、标题“每日活动目标”、说明、滑块和“完成”按钮，背景窗口已变暗](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[弹出框](/experimental/fluidui/reference/components/popover/)
![“尺寸”按钮下方已打开一个弹出框，其中有“尺寸”标题、弱化显示的提示，以及宽度和高度两个输入框](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![“尺寸”按钮下方已打开一个弹出框，其中有“尺寸”标题、弱化显示的提示，以及宽度和高度两个输入框](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[工具提示](/experimental/fluidui/reference/components/tooltip/)
![一个“保存”按钮，其下方有一个与按钮左边缘对齐的小提示，内容为“保存文档 (Ctrl+S)”；旁边是“共享”按钮](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![一个“保存”按钮，其下方有一个与按钮左边缘对齐的小提示，内容为“保存文档 (Ctrl+S)”；旁边是“共享”按钮](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[悬停卡片](/experimental/fluidui/reference/components/hover-card/)
![一行“发布者”文本和一个 @wails 链接，链接下方已打开一张标题为“Wails 团队”的卡片，其中有一段简短说明](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![一行“发布者”文本和一个 @wails 链接，链接下方已打开一张标题为“Wails 团队”的卡片，其中有一段简短说明](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[消息提示](/experimental/fluidui/reference/components/toast/)
![一个带有“保存”和“失败”按钮的窗口，其右下角有两张消息提示卡片：一张显示“更改已保存”并带有“撤销”和“关闭”按钮，另一张以红色显示“无法保存”](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![一个带有“保存”和“失败”按钮的窗口，其右下角有两张消息提示卡片：一张显示“更改已保存”并带有“撤销”和“关闭”按钮，另一张以红色显示“无法保存”](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[下拉菜单](/experimental/fluidui/reference/components/dropdown-menu/)
![“我的账户”按钮下方已打开一个菜单，依次列出带快捷键的“个人资料”、“账单”、分隔线、已勾选的“紧凑视图”，以及带子菜单箭头的“帮助”](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![“我的账户”按钮下方已打开一个菜单，依次列出带快捷键的“个人资料”、“账单”、分隔线、已勾选的“紧凑视图”，以及带子菜单箭头的“帮助”](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[上下文菜单](/experimental/fluidui/reference/components/context-menu/)
![一个名为 Quarterly report.pdf 的文件行，旁边已打开一个菜单，其中依次列出“打开”、“重命名”、分隔线和红色的“移至废纸篓”](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![一个名为 Quarterly report.pdf 的文件行，旁边已打开一个菜单，其中依次列出“打开”、“重命名”、分隔线和红色的“移至废纸篓”](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[命令面板](/experimental/fluidui/reference/components/command/)
![一个命令面板，其中有内容为“输入命令或搜索”的搜索框，以及“文件”和“视图”两组操作，每项操作都带有对应的键盘快捷键](/assets/fluidui/reference/command-dark.webp?theme=dark)
![一个命令面板，其中有内容为“输入命令或搜索”的搜索框，以及“文件”和“视图”两组操作，每项操作都带有对应的键盘快捷键](/assets/fluidui/reference/command-light.webp?theme=light)
---
[菜单栏](/experimental/fluidui/reference/components/menubar/)
![一行“上次操作：无”文本，下方是包含“文件”、“编辑”和“视图”的菜单栏；“文件”菜单在菜单栏下方展开，其中依次列出“新建窗口”、“打开”、分隔线和“退出”，各项均带有快捷键](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![一行“上次操作：无”文本，下方是包含“文件”、“编辑”和“视图”的菜单栏；“文件”菜单在菜单栏下方展开，其中依次列出“新建窗口”、“打开”、分隔线和“退出”，各项均带有快捷键](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## 导航

@cards{cols="3"}
[选项卡](/experimental/fluidui/reference/components/tabs/)
![一行三个选项卡：“账户”、“密码”和弱化显示的“账单”；“账户”选项卡已选中，其下方的卡片中有一个显示名称字段](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![一行三个选项卡：“账户”、“密码”和弱化显示的“账单”；“账户”选项卡已选中，其下方的卡片中有一个显示名称字段](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[手风琴](/experimental/fluidui/reference/components/accordion/)
![三个带展开箭头的问题；第一个关于配送的问题已展开并显示答案，另外两个处于折叠状态](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![三个带展开箭头的问题；第一个关于配送的问题已展开并显示答案，另外两个处于折叠状态](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[折叠面板](/experimental/fluidui/reference/components/collapsible/)
![一个带轮廓样式的“显示已更改文件”按钮，其中有展开图标；按钮下方是已展开的三个文件名列表](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![一个带轮廓样式的“显示已更改文件”按钮，其中有展开图标；按钮下方是已展开的三个文件名列表](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[面包屑导航](/experimental/fluidui/reference/components/breadcrumb/)
![一条由箭头分隔的路径，依次为“首页”、“组件”和“面包屑导航”，最后一项以粗体显示；下方一行文字提示单击某个路径项](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![一条由箭头分隔的路径，依次为“首页”、“组件”和“面包屑导航”，最后一项以粗体显示；下方一行文字提示单击某个路径项](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[路径栏](/experimental/fluidui/reference/components/path-bar/)
![一条由箭头分隔的五级路径，依次为“首页”、“项目”、website、assets 和 images，最后一级突出显示；下方一行文字提示单击某个文件夹](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![一条由箭头分隔的五级路径，依次为“首页”、“项目”、website、assets 和 images，最后一级突出显示；下方一行文字提示单击某个文件夹](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[分页](/experimental/fluidui/reference/components/pagination/)
![一行从1到12的页码，其中第4页以轮廓标示为当前页；上方一行文字显示“第4页，共12页”](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![一行从1到12的页码，其中第4页以轮廓标示为当前页；上方一行文字显示“第4页，共12页”](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[导航菜单](/experimental/fluidui/reference/components/navigation-menu/)
![一个包含“指南”、“组件”和“变更日志”的菜单栏；“指南”弹出菜单在其下方展开，其中有“了解工具包”标题，以及“安装”和“第一个应用”两个幽灵按钮](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![一个包含“指南”、“组件”和“变更日志”的菜单栏；“指南”弹出菜单在其下方展开，其中有“了解工具包”标题，以及“安装”和“第一个应用”两个幽灵按钮](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[侧边栏](/experimental/fluidui/reference/components/sidebar/)
![一个标题为 Acme 的高侧边栏，其中列出了收件箱、项目、日历和设置；收件箱处于活动状态，页脚显示“以 Alex 身份登录”；侧边栏旁有一行提示选择目标位置的文本](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![一个标题为 Acme 的高侧边栏，其中列出了收件箱、项目、日历和设置；收件箱处于活动状态，页脚显示“以 Alex 身份登录”；侧边栏旁有一行提示选择目标位置的文本](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[源列表](/experimental/fluidui/reference/components/source-list/)
![一个带底色的侧边栏，其中“个人收藏”部分包含“最近使用”“文稿”和“下载”，“位置”部分包含 Macintosh HD 和 Cloud；“最近使用”已选中，侧边栏旁显示所选项的名称](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![一个带底色的侧边栏，其中“个人收藏”部分包含“最近使用”“文稿”和“下载”，“位置”部分包含 Macintosh HD 和 Cloud；“最近使用”已选中，侧边栏旁显示所选项的名称](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[轮播](/experimental/fluidui/reference/components/carousel/)
![轮播中一张标题为“山脉”的卡片，显示“照片 1，共 4 张”，卡片两侧分别有圆形的上一张和下一张箭头按钮](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![轮播中一张标题为“山脉”的卡片，显示“照片 1，共 4 张”，卡片两侧分别有圆形的上一张和下一张箭头按钮](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[卡片堆叠](/experimental/fluidui/reference/components/card-stack/)
![一张标题为“创建账户”的卡片，显示“第 1 步，共 3 步”，其后露出另外两张卡片的边缘；右下角有一个 1 / 3 计数器以及上一张和下一张箭头](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![一张标题为“创建账户”的卡片，显示“第 1 步，共 3 步”，其后露出另外两张卡片的边缘；右下角有一个 1 / 3 计数器以及上一张和下一张箭头](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## 布局

@cards{cols="3"}
[弹性布局](/experimental/fluidui/reference/components/flex/)
![一张发布卡片：一行标题“版本 2.4”，右侧有“共享”和“发布”按钮；其下是一行自动换行的标签、一条分隔线，以及左侧显示日期、右侧显示大小的页脚](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![一张发布卡片：一行标题“版本 2.4”，右侧有“共享”和“发布”按钮；其下是一行自动换行的标签、一条分隔线，以及左侧显示日期、右侧显示大小的页脚](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[网格](/experimental/fluidui/reference/components/grid/)
![一行三个等宽卡片，分别为“访客”“订单”和“收入”，每张卡片都显示一个大号数字；下方是第四张“摘要”卡片，其中有一行文本并占据整个宽度](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![一行三个等宽卡片，分别为“访客”“订单”和“收入”，每张卡片都显示一个大号数字；下方是第四张“摘要”卡片，其中有一行文本并占据整个宽度](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[滚动区域](/experimental/fluidui/reference/components/scroll-area/)
![一个带边框的框，其中显示从 2.30.0 开始向下排列的版本列表；列表在框底部被截断并带有滚动条，框下方有一行提示滚动列表的文本](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![一个带边框的框，其中显示从 2.30.0 开始向下排列的版本列表；列表在框底部被截断并带有滚动条，框下方有一行提示滚动列表的文本](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[可调整大小区域](/experimental/fluidui/reference/components/resizable/)
![两张并排的卡片，左侧为“文件夹”，右侧为“消息”，两者之间有一条带拖动手柄的分隔线](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![两张并排的卡片，左侧为“文件夹”，右侧为“消息”，两者之间有一条带拖动手柄的分隔线](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[停靠工作区](/experimental/fluidui/reference/components/dock-workspace/)
![一个工作区，左侧是“文件”选项卡组，右上方是 main.go 和 notes.md 编辑器组，其下方是“控制台”组，每组都带有选项卡栏](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![一个工作区，左侧是“文件”选项卡组，右上方是 main.go 和 notes.md 编辑器组，其下方是“控制台”组，每组都带有选项卡栏](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[方向](/experimental/fluidui/reference/components/direction/)
![一个从右向左排列的表单：右侧有阿拉伯语的用户名标签，一个带阿拉伯语占位文本的文本字段，以及两个从右边缘开始排列、以阿拉伯语显示“保存”和“取消”的按钮](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![一个从右向左排列的表单：右侧有阿拉伯语的用户名标签，一个带阿拉伯语占位文本的文本字段，以及两个从右边缘开始排列、以阿拉伯语显示“保存”和“取消”的按钮](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[平移和缩放](/experimental/fluidui/reference/components/pan-zoom/)
![一个点阵画布，其中有一张标题为“发布海报”的卡片，以及一行提示读者滚动以缩放、拖动背景以平移的文本](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![一个点阵画布，其中有一张标题为“发布海报”的卡片，以及一行提示读者滚动以缩放、拖动背景以平移的文本](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## 数据

@cards{cols="3"}
[数据网格](/experimental/fluidui/reference/components/data-grid/)
![一个文件数据网格，包含“名称”“类型”“大小”和“修改时间”列；表头带有排序和调整大小手柄，页脚包含行数、每页行数和翻页控件](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![一个文件数据网格，包含“名称”“类型”“大小”和“修改时间”列；表头带有排序和调整大小手柄，页脚包含行数、每页行数和翻页控件](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[表格](/experimental/fluidui/reference/components/table/)
![一个包含四张发票的表格，设有“发票”“客户”“状态”和“金额”列，其中金额右对齐](/assets/fluidui/reference/table-dark.webp?theme=dark)
![一个包含四张发票的表格，设有“发票”“客户”“状态”和“金额”列，其中金额右对齐](/assets/fluidui/reference/table-light.webp?theme=light)
---
[数据表](/experimental/fluidui/reference/components/data-table/)
![一个发票数据表，包含搜索框、“列”按钮、可排序的列标题和每行一个复选框；页脚包含翻页控件和已选项数量](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![一个发票数据表，包含搜索框、“列”按钮、可排序的列标题和每行一个复选框；页脚包含翻页控件和已选项数量](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[树视图](/experimental/fluidui/reference/components/tree-view/)
![一个 Go 项目的树状结构，其中 cmd 和 internal 文件夹已展开，带有文件图标，每个名称后均显示文件大小，并且 server 文件已选中](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![一个 Go 项目的树状结构，其中 cmd 和 internal 文件夹已展开，带有文件图标，每个名称后均显示文件大小，并且 server 文件已选中](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[虚拟列表](/experimental/fluidui/reference/components/virtual-list/)
![一个可滚动的日志行列表，日志行带有编号并使用等宽字体，下方一行文本显示当前是哪一行](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![一个可滚动的日志行列表，日志行带有编号并使用等宽字体，下方一行文本显示当前是哪一行](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[虚拟网格](/experimental/fluidui/reference/components/virtual-grid/)
![一个照片卡片网格，每张卡片都带有彩色预览和文件名，其中一张卡片已选中，下方一行文本显示所选卡片](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![一个照片卡片网格，每张卡片都带有彩色预览和文件名，其中一张卡片已选中，下方一行文本显示所选卡片](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[图表](/experimental/fluidui/reference/components/chart/)
![一个展示六个月月度访问量的条形图，每个月都有一个蓝色的 Web 条形和另一个 Mobile 条形，并配有图例，图表下方还有一行文本](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![一个展示六个月月度访问量的条形图，每个月都有一个蓝色的 Web 条形和另一个 Mobile 条形，并配有图例，图表下方还有一行文本](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[蜂窝图](/experimental/fluidui/reference/components/honeycomb/)
![带标题的六边形图块网格，每个城市对应一个图块；各图块显示该城市的订单数，并根据该数值以由浅到深的紫色着色，下方带有从18到95的图例](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![带标题的六边形图块网格，每个城市对应一个图块；各图块显示该城市的订单数，并根据该数值以由浅到深的紫色着色，下方带有从18到95的图例](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[检查器列表](/experimental/fluidui/reference/components/inspector-list/)
![button.primary 的 CSS 声明列表，每条声明都包含一个复选框、名称、值和源代码行；其中一种颜色带有蓝色色块，并且有一条声明被划掉](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![button.primary 的 CSS 声明列表，每条声明都包含一个复选框、名称、值和源代码行；其中一种颜色带有蓝色色块，并且有一条声明被划掉](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[大纲视图](/experimental/fluidui/reference/components/outline-view/)
![一个 HTML 文档的大纲，其中 html、body 和 main 均已展开，每个元素都显示为标签，下方一行文本说明所选元素](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![一个 HTML 文档的大纲，其中 html、body 和 main 均已展开，每个元素都显示为标签，下方一行文本说明所选元素](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[盒模型](/experimental/fluidui/reference/components/box-model/)
![围绕一个 320 × 96 内容框的嵌套框，分别标注为外边距、边框和内边距](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![围绕一个 320 × 96 内容框的嵌套框，分别标注为外边距、边框和内边距](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[像素网格](/experimental/fluidui/reference/components/pixel-grid/)
![一个单元格网格，其中红色单元格组成心形，下方一行显示指针所在的行和列](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![一个单元格网格，其中红色单元格组成心形，下方一行显示指针所在的行和列](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[力导向图](/experimental/fluidui/reference/components/force-graph/)
![由彩色圆圈表示的七个 Go 包组成的图，各圆圈以线相连，其中 server 包已选中，下方一行显示其名称](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![由彩色圆圈表示的七个 Go 包组成的图，各圆圈以线相连，其中 server 包已选中，下方一行显示其名称](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[流程图](/experimental/fluidui/reference/components/flow/)
![一个以点状图案为背景的工作流画布，其中 Webhook 节点连接到 Validate 和 Save 节点，二者又都连接到 Notify 节点，并带有箭头和一行标签](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![一个以点状图案为背景的工作流画布，其中 Webhook 节点连接到 Validate 和 Save 节点，二者又都连接到 Notify 节点，并带有箭头和一行标签](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## 文档

@cards{cols="3"}
[Markdown 视图](/experimental/fluidui/reference/components/markdown-view/)
![一个 Markdown 文档，包含“入门”标题、一个链接、一个两列命令表格、一个 Go 代码块，以及下方用于显示最后一个链接的一行](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![一个 Markdown 文档，包含“入门”标题、一个链接、一个两列命令表格、一个 Go 代码块，以及下方用于显示最后一个链接的一行](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[文本视图](/experimental/fluidui/reference/components/text-view/)
![一个带行号的 Go 源文件，其中关键字、字符串和函数调用以不同语法颜色显示](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![一个带行号的 Go 源文件，其中关键字、字符串和函数调用以不同语法颜色显示](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[富文本编辑器](/experimental/fluidui/reference/components/rich-text-editor/)
![一个显示发布说明的编辑器，其中包含标题、一段带有粗体和斜体文字的段落以及项目符号列表，下方显示字符数](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![一个显示发布说明的编辑器，其中包含标题、一段带有粗体和斜体文字的段落以及项目符号列表，下方显示字符数](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[差异视图](/experimental/fluidui/reference/components/diff-view/)
![一个 Go 函数的统一差异视图，其中一行以红色标示为删除，两行以绿色标示为新增，左侧显示行号](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![一个 Go 函数的统一差异视图，其中一行以红色标示为删除，两行以绿色标示为新增，左侧显示行号](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[终端](/experimental/fluidui/reference/components/terminal/)
![终端上方有一个“运行测试”按钮；终端中显示绿色提示符、命令 go test、一行通过的包结果、一行红色的 FAIL，以及一个新的提示符](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![终端上方有一个“运行测试”按钮；终端中显示绿色提示符、命令 go test、一行通过的包结果、一行红色的 FAIL，以及一个新的提示符](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## 媒体

@cards{cols="3"}
[地图](/experimental/fluidui/reference/components/map/)
![一幅标有伦敦、巴黎和柏林三个标记的西欧地图，一个角落有缩放按钮，底部有署名行；地图下方一行提示读者拖动、滚动并单击标记](/assets/fluidui/reference/map-dark.webp?theme=dark)
![一幅标有伦敦、巴黎和柏林三个标记的西欧地图，一个角落有缩放按钮，底部有署名行；地图下方一行提示读者拖动、滚动并单击标记](/assets/fluidui/reference/map-light.webp?theme=light)
---
[PDF 查看器](/experimental/fluidui/reference/components/pdf-viewer/)
![一个 PDF 查看器，工具栏中有翻页箭头、页码框和缩放按钮，左侧有一列页面缩略图，旁边显示宣传册 This is Wales 的封面，画面是一座教堂尖塔下、房屋色彩缤纷的港口小镇](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![一个 PDF 查看器，工具栏中有翻页箭头、页码框和缩放按钮，左侧有一列页面缩略图，旁边显示宣传册 This is Wales 的封面，画面是一座教堂尖塔下、房屋色彩缤纷的港口小镇](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[图像对比](/experimental/fluidui/reference/components/image-comparison/)
![同一幅风景图绘制了两次，垂直分隔线左侧采用冷色调，右侧采用暖色调，两个角落分别有“原图”和“调色后”标签，分隔线上有一个圆形手柄](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![同一幅风景图绘制了两次，垂直分隔线左侧采用冷色调，右侧采用暖色调，两个角落分别有“原图”和“调色后”标签，分隔线上有一个圆形手柄](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[视频](/experimental/fluidui/reference/components/video/)
![正在播放 Casi 的音乐视频 Lion，下方一排控件依次为暂停、时间轴、时间、静音、音量和全屏](/assets/fluidui/reference/video-dark.webp?theme=dark)
![正在播放 Casi 的音乐视频 Lion，下方一排控件依次为暂停、时间轴、时间、静音、音量和全屏](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## 对话

@cards{cols="3"}
[对话](/experimental/fluidui/reference/components/conversation/)
![用户与助手之间的聊天：两条用户消息和一条助手回复，其中“读取 config.go”行标记为已完成，“运行 go test”行标记为正在运行](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![用户与助手之间的聊天：两条用户消息和一条助手回复，其中“读取 config.go”行标记为已完成，“运行 go test”行标记为正在运行](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[消息滚动区](/experimental/fluidui/reference/components/message-scroller/)
![一段可滚动的历史记录，以“今天”标记开头，后面是用户与 CI 交替发送的消息，右侧有滚动条](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![一段可滚动的历史记录，以“今天”标记开头，后面是用户与 CI 交替发送的消息，右侧有滚动条](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[消息](/experimental/fluidui/reference/components/message/)
![三条消息：右侧是一条用户消息，左侧是一条 Riley 发来的消息，带有“已读”状态以及“回复”和“复制”操作，另有一条 Riley 已加入的系统通知](/assets/fluidui/reference/message-dark.webp?theme=dark)
![三条消息：右侧是一条用户消息，左侧是一条 Riley 发来的消息，带有“已读”状态以及“回复”和“复制”操作，另有一条 Riley 已加入的系统通知](/assets/fluidui/reference/message-light.webp?theme=light)
---
[气泡](/experimental/fluidui/reference/components/bubble/)
![一个内容为“中午吃午饭”的接收气泡，以及右侧一个带“赞”回应并显示数量的发送气泡2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![一个内容为“中午吃午饭”的接收气泡，以及右侧一个带“赞”回应并显示数量的发送气泡2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[消息编辑器](/experimental/fluidui/reference/components/composer/)
![一个占位文本为“撰写回复”的消息框，带有关于 Enter 和 Shift+Enter 的提示以及“发送”按钮，下方还有一行状态信息](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![一个占位文本为“撰写回复”的消息框，带有关于 Enter 和 Shift+Enter 的提示以及“发送”按钮，下方还有一行状态信息](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[提示词输入框](/experimental/fluidui/reference/components/prompt-input/)
![一个多行提示词输入框，占位文本为“让助手更改某些内容”，底部有提示和“发送”按钮，下方还有一行状态信息](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![一个多行提示词输入框，占位文本为“让助手更改某些内容”，底部有提示和“发送”按钮，下方还有一行状态信息](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[附件](/experimental/fluidui/reference/components/attachment/)
![三个文件标签：report.pdf 已完成并带有移除按钮；design-assets.zip 正在上传，进度为60%；contract.docx 处于错误状态](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![三个文件标签：report.pdf 已完成并带有移除按钮；design-assets.zip 正在上传，进度为60%；contract.docx 处于错误状态](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[标记](/experimental/fluidui/reference/components/marker/)
![一条消息上方有“今天”标记，下方有“未读消息”标记，并附有“新活动从此处开始”的说明](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![一条消息上方有“今天”标记，下方有“未读消息”标记，并附有“新活动从此处开始”的说明](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[推理](/experimental/fluidui/reference/components/reasoning/)
![两行推理内容：一个展开的“思考”行，其中包含两段 Markdown；以及一个仍在运行的“思考中”行](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![两行推理内容：一个展开的“思考”行，其中包含两段 Markdown；以及一个仍在运行的“思考中”行](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[工具调用](/experimental/fluidui/reference/components/tool-call/)
![四个工具调用行：已完成的 Read、已展开并显示彩色差异的 Edit、正在运行的 Bash，以及失败的 Bash](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![四个工具调用行：已完成的 Read、已展开并显示彩色差异的 Edit、正在运行的 Bash，以及失败的 Bash](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[工作组](/experimental/fluidui/reference/components/work-group/)
![一个折叠的工作组，显示已运行2条命令并读取2个文件；其下方是一个已展开且正在运行的工作组，其中显示已完成的 Read 和正在运行的 go test](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![一个折叠的工作组，显示已运行2条命令并读取2个文件；其下方是一个已展开且正在运行的工作组，其中显示已完成的 Read 和正在运行的 go test](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[任务列表](/experimental/fluidui/reference/components/task-list/)
![包含四个步骤的列表：第一个已勾选，第二个标记为正在运行，另有两个正在等待](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![包含四个步骤的列表：第一个已勾选，第二个标记为正在运行，另有两个正在等待](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[计划卡片](/experimental/fluidui/reference/components/plan-card/)
![一个计划卡片，包含标题、三个编号步骤、标题栏中的菜单按钮、“继续规划”和“实施计划”按钮，下方还有一行状态信息](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![一个计划卡片，包含标题、三个编号步骤、标题栏中的菜单按钮、“继续规划”和“实施计划”按钮，下方还有一行状态信息](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[批准请求](/experimental/fluidui/reference/components/approval-request/)
![一个命令批准卡片，以等宽字体显示 go test 命令及其原因，并显示“等待批准”行，其中包含“拒绝”和“批准”按钮以及“更多”菜单，下方还有一行状态信息](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![一个命令批准卡片，以等宽字体显示 go test 命令及其原因，并显示“等待批准”行，其中包含“拒绝”和“批准”按钮以及“更多”菜单，下方还有一行状态信息](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[问卷](/experimental/fluidui/reference/components/questionnaire/)
![一份停留在第一个问题“选择你的工作区”的问卷，提供“个人”和“团队”选项，并包含进度条、“返回”和“继续”按钮，下方还有一行状态信息](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![一份停留在第一个问题“选择你的工作区”的问卷，提供“个人”和“团队”选项，并包含进度条、“返回”和“继续”按钮，下方还有一行状态信息](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
