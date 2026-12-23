---
title: "Components"
description: "Every FluidUI component, with a picture, an example and its API."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

Every component is in package `github.com/wailsapp/wails/v3/pkg/fluidui`, and looks right in
every skin. Each page shows one running, the Go that made it, and its API. To see them
all at once, make the [component gallery](/experimental/fluidui/components/).

## Actions

@cards{cols="3"}
[Button](/experimental/fluidui/reference/components/button/)
![Seven buttons: Default, Secondary, Outline, Ghost, Destructive, a Link drawn as coloured text and a dimmed Disabled one, then a row of buttons with icons, and a line saying how many times one was pressed](/assets/fluidui/reference/button-dark.webp?theme=dark)
![Seven buttons: Default, Secondary, Outline, Ghost, Destructive, a Link drawn as coloured text and a dimmed Disabled one, then a row of buttons with icons, and a line saying how many times one was pressed](/assets/fluidui/reference/button-light.webp?theme=light)
---
[Button group](/experimental/fluidui/reference/components/button-group/)
![A joined row of three secondary buttons, List, Grid and Board, with thin separators, a second joined group holding the label Zoom and two icon-only buttons, and a line saying Choose a layout](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![A joined row of three secondary buttons, List, Grid and Board, with thin separators, a second joined group holding the label Zoom and two icon-only buttons, and a line saying Choose a layout](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[Toggle](/experimental/fluidui/reference/components/toggle/)
![Three outlined toggle buttons in a row, Bold, Italic (pressed) and an icon-only Underline, above a line saying Bold is off](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Three outlined toggle buttons in a row, Bold, Italic (pressed) and an icon-only Underline, above a line saying Bold is off](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[Toggle group](/experimental/fluidui/reference/components/toggle-group/)
![A joined row of three outlined toggles with icons, Left (pressed and tinted), Centre and Right, above the line Alignment: left, and a second row of Bold, Italic and Underline with Bold and Italic pressed](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![A joined row of three outlined toggles with icons, Left (pressed and tinted), Centre and Right, above the line Alignment: left, and a second row of Bold, Italic and Underline with Bold and Italic pressed](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[Hold to confirm](/experimental/fluidui/reference/components/hold-to-confirm/)
![A red Delete project button above a line saying Press and hold to delete](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![A red Delete project button above a line saying Press and hold to delete](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## Forms

@cards{cols="3"}
[Input](/experimental/fluidui/reference/components/input/)
![A text input labelled Your name with the placeholder Ada Lovelace, a greeting line under it, and a labelled Email input holding ada@example outlined in red as invalid](/assets/fluidui/reference/input-dark.webp?theme=dark)
![A text input labelled Your name with the placeholder Ada Lovelace, a greeting line under it, and a labelled Email input holding ada@example outlined in red as invalid](/assets/fluidui/reference/input-light.webp?theme=light)
---
[Label](/experimental/fluidui/reference/components/label/)
![The label Email address above an empty text input with the placeholder name@example.com](/assets/fluidui/reference/label-dark.webp?theme=dark)
![The label Email address above an empty text input with the placeholder name@example.com](/assets/fluidui/reference/label-light.webp?theme=light)
---
[Field](/experimental/fluidui/reference/components/field/)
![Three fields: Email with a required asterisk, an input and a description under it; Username with an input outlined in red and a red message under it; and Notifications with a switch beside its label](/assets/fluidui/reference/field-dark.webp?theme=dark)
![Three fields: Email with a required asterisk, an input and a description under it; Username with an input outlined in red and a red message under it; and Notifications with a switch beside its label](/assets/fluidui/reference/field-light.webp?theme=light)
---
[Textarea](/experimental/fluidui/reference/components/textarea/)
![A labelled Message textarea with placeholder text and a resize corner, and a line saying 0 characters under it](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![A labelled Message textarea with placeholder text and a resize corner, and a line saying 0 characters under it](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[Input group](/experimental/fluidui/reference/components/input-group/)
![One joined control with the text https:// on the left, an input with the placeholder example.com, and a Go button on the right, above the line Type an address](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![One joined control with the text https:// on the left, an input with the placeholder example.com, and a Go button on the right, above the line Type an address](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[Number input](/experimental/fluidui/reference/components/number-input/)
![Two number inputs, the first showing 240 with a px unit drop-down and the second showing 0.3 with an s suffix, above the line Width: 240px](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![Two number inputs, the first showing 240 with a px unit drop-down and the second showing 0.3 with an s suffix, above the line Width: 240px](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[Search field](/experimental/fluidui/reference/components/search-field/)
![A search field with a magnifier icon, the placeholder Find a file and previous and next chevrons at its right, above a status line reading 5 files](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![A search field with a magnifier icon, the placeholder Find a file and previous and next chevrons at its right, above a status line reading 5 files](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[Input OTP](/experimental/fluidui/reference/components/input-otp/)
![Six code cells in two groups of three, the first three holding 4, 2 and 8, above the line Enter the six-digit code](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![Six code cells in two groups of three, the first three holding 4, 2 and 8, above the line Enter the six-digit code](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[Tag input](/experimental/fluidui/reference/components/tag-input/)
![A Topics field with a description under its label and three tags, go, gpu and desktop, each with a remove button, followed by an empty box to add another](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![A Topics field with a description under its label and three tags, go, gpu and desktop, each with a remove button, followed by an empty box to add another](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[Checkbox](/experimental/fluidui/reference/components/checkbox/)
![Three labelled checkboxes: Accept the terms and conditions unchecked, Send me product news checked, and Select all with a dash for indeterminate, above a dimmed Continue button](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![Three labelled checkboxes: Accept the terms and conditions unchecked, Send me product news checked, and Select all with a dash for indeterminate, above a dimmed Continue button](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[Switch](/experimental/fluidui/reference/components/switch/)
![A switch labelled Airplane mode that is off, the line Airplane mode is off, and a second switch labelled Wi-Fi that is on](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![A switch labelled Airplane mode that is off, the line Airplane mode is off, and a second switch labelled Wi-Fi that is on](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[Radio group](/experimental/fluidui/reference/components/radio-group/)
![Four radio options, Starter (chosen), Pro, Team and a dimmed Enterprise, above the line Plan: Starter](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Four radio options, Starter (chosen), Pro, Team and a dimmed Enterprise, above the line Plan: Starter](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[Select](/experimental/fluidui/reference/components/select/)
![A select showing Banana with its popup open under it, listing Apple, Banana (ticked), Cherry and Grape](/assets/fluidui/reference/select-dark.webp?theme=dark)
![A select showing Banana with its popup open under it, listing Apple, Banana (ticked), Cherry and Grape](/assets/fluidui/reference/select-light.webp?theme=light)
---
[Native select](/experimental/fluidui/reference/components/native-select/)
![A drop-down box with the placeholder Choose a language and a chevron, above the line Pick a language](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![A drop-down box with the placeholder Choose a language and a chevron, above the line Pick a language](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[Combobox](/experimental/fluidui/reference/components/combobox/)
![A combobox with the placeholder Search a framework and its list open under it, showing Wails, Gio, Ebitengine and Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![A combobox with the placeholder Search a framework and its list open under it, showing Wails, Gio, Ebitengine and Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[Slider](/experimental/fluidui/reference/components/slider/)
![Two horizontal sliders, the first at 40 of 100 with the line Volume: 40 under it, the second a little under the first third of its track](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![Two horizontal sliders, the first at 40 of 100 with the line Volume: 40 under it, the second a little under the first third of its track](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[Dial](/experimental/fluidui/reference/components/dial/)
![A round dial set to the middle, next to the text Brush size: 50](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![A round dial set to the middle, next to the text Brush size: 50](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[Date picker](/experimental/fluidui/reference/components/date-picker/)
![A button reading Pick a due date with a calendar popup open under it, showing October 2026, above the line No date chosen](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![A button reading Pick a due date with a calendar popup open under it, showing October 2026, above the line No date chosen](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[Calendar](/experimental/fluidui/reference/components/calendar/)
![A calendar for October 2026 with month and year drop-downs and the days 12 to 16 highlighted as a range, above the line Pick a range](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![A calendar for October 2026 with month and year drop-downs and the days 12 to 16 highlighted as a range, above the line Pick a range](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[Time picker](/experimental/fluidui/reference/components/time-picker/)
![A time field showing 07:30, above the line Alarm at 07:30](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![A time field showing 07:30, above the line Alarm at 07:30](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[Colour picker](/experimental/fluidui/reference/components/color-picker/)
![A colour picker with a purple saturation square, a hue slider and a hex field showing 7C3AED, above the line Accent #7C3AED](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![A colour picker with a purple saturation square, a hue slider and a hex field showing 7C3AED, above the line Accent #7C3AED](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## Display

@cards{cols="3"}
[Text](/experimental/fluidui/reference/components/text/)
![Three lines of text: a plain sentence, a larger bold line, and a long line cut short with an ellipsis](/assets/fluidui/reference/text-dark.webp?theme=dark)
![Three lines of text: a plain sentence, a larger bold line, and a long line cut short with an ellipsis](/assets/fluidui/reference/text-light.webp?theme=light)
---
[Typography](/experimental/fluidui/reference/components/typography/)
![A large heading, a smaller section heading, a lead paragraph, body text, an indented quote and a muted note, from largest to smallest](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![A large heading, a smaller section heading, a lead paragraph, body text, an indented quote and a muted note, from largest to smallest](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[Badge](/experimental/fluidui/reference/components/badge/)
![A row of four badges, Default, Secondary, Outline and Destructive, over a row of three toned badges: Shipped in green, In review in amber and Beta in purple](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![A row of four badges, Default, Secondary, Outline and Destructive, over a row of three toned badges: Shipped in green, In review in amber and Beta in purple](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[Avatar](/experimental/fluidui/reference/components/avatar/)
![Three round avatars of growing size showing the initials MK, AL and JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![Three round avatars of growing size showing the initials MK, AL and JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[Avatar group](/experimental/fluidui/reference/components/avatar-group/)
![An overlapping stack of four circles, three with initials and a fourth reading +3, over a row of three separate larger avatars](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![An overlapping stack of four circles, three with initials and a fourth reading +3, over a row of three separate larger avatars](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[Keyboard key](/experimental/fluidui/reference/components/kbd/)
![Two lines of text each followed by key caps: Save with Ctrl and S, and Command palette with the command, shift and P keys](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![Two lines of text each followed by key caps: Save with Ctrl and S, and Command palette with the command, shift and P keys](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[Icon](/experimental/fluidui/reference/components/icon/)
![Four icons in a row: a magnifying glass, a red heart, a thin-stroked gear, and a larger star](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![Four icons in a row: a magnifying glass, a red heart, a thin-stroked gear, and a larger star](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[Image](/experimental/fluidui/reference/components/image/)
![A blue, purple and teal gradient picture drawn twice with rounded corners, once as a wide 16:9 rectangle and once as a square, both cropped to fill, and beside them an SVG of a purple circle holding a white tick](/assets/fluidui/reference/image-dark.webp?theme=dark)
![A blue, purple and teal gradient picture drawn twice with rounded corners, once as a wide 16:9 rectangle and once as a square, both cropped to fill, and beside them an SVG of a purple circle holding a white tick](/assets/fluidui/reference/image-light.webp?theme=light)
---
[Custom drawing](/experimental/fluidui/reference/components/custom/)
![Three labelled bars, Storage, 72% used, Memory, 35% used and Battery, 90% left, each a rounded grey track filled in the accent colour to that share](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![Three labelled bars, Storage, 72% used, Memory, 35% used and Battery, 90% left, each a rounded grey track filled in the accent colour to that share](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[Separator](/experimental/fluidui/reference/components/separator/)
![A heading and tagline, a horizontal line, and below it three links, Docs, Source and Blog, divided by short vertical lines](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![A heading and tagline, a horizontal line, and below it three links, Docs, Source and Blog, divided by short vertical lines](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[Skeleton](/experimental/fluidui/reference/components/skeleton/)
![A grey circle with two grey bars of different lengths beside it, the outline of an avatar with a title and subtitle](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![A grey circle with two grey bars of different lengths beside it, the outline of an avatar with a title and subtitle](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[Spinner](/experimental/fluidui/reference/components/spinner/)
![A small spinner beside the text Syncing your library](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![A small spinner beside the text Syncing your library](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[Progress](/experimental/fluidui/reference/components/progress/)
![Two progress bars with captions: Uploading photos at 60 percent, partly filled, and Backup complete, filled to the end](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![Two progress bars with captions: Uploading photos at 60 percent, partly filled, and Backup complete, filled to the end](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[Status dot](/experimental/fluidui/reference/components/status-dot/)
![Four rows, each a coloured dot and a label: an amber dot for Build running, green for Tests passed, red for Deploy failed and grey for Agent offline](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![Four rows, each a coloured dot and a label: an amber dot for Build running, green for Tests passed, red for Deploy failed and grey for Agent offline](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[Alert](/experimental/fluidui/reference/components/alert/)
![Two bordered banners: Changes saved with a description, and Could not connect in the red destructive style](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![Two bordered banners: Changes saved with a description, and Could not connect in the red destructive style](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[Notification](/experimental/fluidui/reference/components/notification/)
![Three stacked notification cards: Update ready as information, Upload finished as success and Storage almost full as a warning, each with a symbol and a dismiss button](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![Three stacked notification cards: Update ready as information, Upload finished as success and Storage almost full as a warning, each with a symbol and a dismiss button](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[Empty state](/experimental/fluidui/reference/components/empty/)
![A folder icon over the title No projects yet, a line of description and a Create project button, centred](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![A folder icon over the title No projects yet, a line of description and a Create project button, centred](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[Card](/experimental/fluidui/reference/components/card/)
![A card titled Team plan with a Popular badge at its right, a description, a price, a line about seats and a Choose plan button](/assets/fluidui/reference/card-dark.webp?theme=dark)
![A card titled Team plan with a Popular badge at its right, a description, a price, a line about seats and a Choose plan button](/assets/fluidui/reference/card-light.webp?theme=light)
---
[Item](/experimental/fluidui/reference/components/item/)
![Two list rows: Documentation with an icon and an outline, and Release notes with no icon and no outline](/assets/fluidui/reference/item-dark.webp?theme=dark)
![Two list rows: Documentation with an icon and an outline, and Release notes with no icon and no outline](/assets/fluidui/reference/item-light.webp?theme=light)
---
[Aspect ratio](/experimental/fluidui/reference/components/aspect-ratio/)
![A card with the text 16 : 9, wider than it is tall, in proportion 16 to 9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![A card with the text 16 : 9, wider than it is tall, in proportion 16 to 9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## Overlays and menus

@cards{cols="3"}
[Dialog](/experimental/fluidui/reference/components/dialog/)
![An open dialog titled Edit profile, with a description, a text input and a Done button, over a dimmed window with the Open dialog button that opened it](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![An open dialog titled Edit profile, with a description, a text input and a Done button, over a dimmed window with the Open dialog button that opened it](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[Alert dialog](/experimental/fluidui/reference/components/alert-dialog/)
![An open alert dialog asking Delete this project?, with a warning that it cannot be undone and Cancel and Delete buttons, over a dimmed window with a Delete project button](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![An open alert dialog asking Delete this project?, with a warning that it cannot be undone and Cancel and Delete buttons, over a dimmed window with a Delete project button](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[Sheet](/experimental/fluidui/reference/components/sheet/)
![An open sheet on the right edge titled Settings with a description, a display name input, an Email notifications switch that is on and a Save changes button, over a dimmed window](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![An open sheet on the right edge titled Settings with a description, a display name input, an Email notifications switch that is on and a Save changes button, over a dimmed window](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[Drawer](/experimental/fluidui/reference/components/drawer/)
![An open drawer at the bottom of the window with a drag handle, the title Daily move goal, a description, a slider and a Done button, over a dimmed window](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![An open drawer at the bottom of the window with a drag handle, the title Daily move goal, a description, a slider and a Done button, over a dimmed window](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[Popover](/experimental/fluidui/reference/components/popover/)
![An open popover under a Dimensions button, with the heading Dimensions, a muted hint and two inputs for width and height](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![An open popover under a Dimensions button, with the heading Dimensions, a muted hint and two inputs for width and height](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[Tooltip](/experimental/fluidui/reference/components/tooltip/)
![A Save button with a small hint below it, aligned to its left edge, reading Save the document (Ctrl+S), next to a Share button](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![A Save button with a small hint below it, aligned to its left edge, reading Save the document (Ctrl+S), next to a Share button](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[Hover card](/experimental/fluidui/reference/components/hover-card/)
![A line reading Released by and a link @wails, with an open card below the link titled The Wails team and a short description](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![A line reading Released by and a link @wails, with an open card below the link titled The Wails team and a short description](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[Toast](/experimental/fluidui/reference/components/toast/)
![A window with Save and Fail buttons and, in its bottom right corner, two toast cards: Changes saved with Undo and Dismiss buttons, and a red Could not save](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![A window with Save and Fail buttons and, in its bottom right corner, two toast cards: Changes saved with Undo and Dismiss buttons, and a red Could not save](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[Dropdown menu](/experimental/fluidui/reference/components/dropdown-menu/)
![An open menu under a My account button listing Profile with a shortcut, Billing, a separator, a checked Compact view, and Help with a submenu arrow](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![An open menu under a My account button listing Profile with a shortcut, Billing, a separator, a checked Compact view, and Help with a submenu arrow](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[Context menu](/experimental/fluidui/reference/components/context-menu/)
![A file row named Quarterly report.pdf with an open menu beside it listing Open, Rename, a separator and Move to trash in red](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![A file row named Quarterly report.pdf with an open menu beside it listing Open, Rename, a separator and Move to trash in red](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[Command](/experimental/fluidui/reference/components/command/)
![A command palette with a search box reading Type a command or search, and two groups of actions, File and View, each action with its keyboard shortcut](/assets/fluidui/reference/command-dark.webp?theme=dark)
![A command palette with a search box reading Type a command or search, and two groups of actions, File and View, each action with its keyboard shortcut](/assets/fluidui/reference/command-light.webp?theme=light)
---
[Menubar](/experimental/fluidui/reference/components/menubar/)
![A line reading Last action: none over a menubar with File, Edit and View, and the File menu open beneath it listing New window, Open, a separator and Quit, each with a shortcut](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![A line reading Last action: none over a menubar with File, Edit and View, and the File menu open beneath it listing New window, Open, a separator and Quit, each with a shortcut](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## Navigation

@cards{cols="3"}
[Tabs](/experimental/fluidui/reference/components/tabs/)
![A row of three tabs, Account, Password and a dimmed Billing, with the Account tab selected and its card, holding a display name field, below](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![A row of three tabs, Account, Password and a dimmed Billing, with the Account tab selected and its card, holding a display name field, below](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[Accordion](/experimental/fluidui/reference/components/accordion/)
![A list of three questions with disclosure chevrons; the first, about shipping, is open and shows its answer, and the other two are closed](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![A list of three questions with disclosure chevrons; the first, about shipping, is open and shows its answer, and the other two are closed](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[Collapsible](/experimental/fluidui/reference/components/collapsible/)
![An outlined button labelled Show changed files with an expand icon, and below it an open list of three file names](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![An outlined button labelled Show changed files with an expand icon, and below it an open list of three file names](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[Breadcrumb](/experimental/fluidui/reference/components/breadcrumb/)
![A trail reading Home, Components and Breadcrumb separated by chevrons, with the last one in strong text, above a line saying to click a crumb](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![A trail reading Home, Components and Breadcrumb separated by chevrons, with the last one in strong text, above a line saying to click a crumb](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[Path bar](/experimental/fluidui/reference/components/path-bar/)
![A trail of five steps, Home, Projects, website, assets and images, separated by chevrons with the last step highlighted, above a line saying to click a folder](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![A trail of five steps, Home, Projects, website, assets and images, separated by chevrons with the last step highlighted, above a line saying to click a folder](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[Pagination](/experimental/fluidui/reference/components/pagination/)
![A row of page numbers 1 to 12 with page 4 outlined as the current page, above a line reading Page 4 of 12](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![A row of page numbers 1 to 12 with page 4 outlined as the current page, above a line reading Page 4 of 12](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[Navigation menu](/experimental/fluidui/reference/components/navigation-menu/)
![A menu bar with Guides, Components and Changelog; the Guides popup is open under it with a heading, Learn the toolkit, and two ghost buttons, Installation and First app](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![A menu bar with Guides, Components and Changelog; the Guides popup is open under it with a heading, Learn the toolkit, and two ghost buttons, Installation and First app](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[Sidebar](/experimental/fluidui/reference/components/sidebar/)
![A tall sidebar headed Acme listing Inbox, Projects, Calendar and Settings with Inbox active and a footer reading Signed in as Alex, beside a line of text saying to pick a destination](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![A tall sidebar headed Acme listing Inbox, Projects, Calendar and Settings with Inbox active and a footer reading Signed in as Alex, beside a line of text saying to pick a destination](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[Source list](/experimental/fluidui/reference/components/source-list/)
![A tinted sidebar with a Favourites section holding Recents, Documents and Downloads and a Locations section holding Macintosh HD and Cloud, with Recents selected, beside the name of the selection](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![A tinted sidebar with a Favourites section holding Recents, Documents and Downloads and a Locations section holding Macintosh HD and Cloud, with Recents selected, beside the name of the selection](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[Carousel](/experimental/fluidui/reference/components/carousel/)
![A card titled Mountains, Photo 1 of 4, in a carousel, with a round previous and a round next arrow button on either side of it](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![A card titled Mountains, Photo 1 of 4, in a carousel, with a round previous and a round next arrow button on either side of it](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[Card stack](/experimental/fluidui/reference/components/card-stack/)
![A card titled Create an account, Step 1 of 3, with the edges of two more cards showing behind it, and a 1 / 3 counter with previous and next arrows at its bottom right](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![A card titled Create an account, Step 1 of 3, with the edges of two more cards showing behind it, and a 1 / 3 counter with previous and next arrows at its bottom right](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## Layout

@cards{cols="3"}
[Flex](/experimental/fluidui/reference/components/flex/)
![A release card: a row with the title Release 2.4 and Share and Publish buttons at the right, a wrapped row of tags, a rule, and a footer with a date at the left and a size at the right](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![A release card: a row with the title Release 2.4 and Share and Publish buttons at the right, a wrapped row of tags, a rule, and a footer with a date at the left and a size at the right](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[Grid](/experimental/fluidui/reference/components/grid/)
![Three equal cards in a row, Visitors, Orders and Revenue, each with a large number, and a fourth card, Summary with a line of text, spanning the full width beneath them](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![Three equal cards in a row, Visitors, Orders and Revenue, each with a large number, and a fourth card, Summary with a line of text, spanning the full width beneath them](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[Scroll area](/experimental/fluidui/reference/components/scroll-area/)
![An outlined box showing a list of versions from 2.30.0 downward, cut off at the bottom of the box with a scrollbar, above a line saying to scroll the list](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![An outlined box showing a list of versions from 2.30.0 downward, cut off at the bottom of the box with a scrollbar, above a line saying to scroll the list](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[Resizable](/experimental/fluidui/reference/components/resizable/)
![Two cards side by side, Folders at the left and Message at the right, with a divider with a grip handle between them](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![Two cards side by side, Folders at the left and Message at the right, with a divider with a grip handle between them](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[Dock workspace](/experimental/fluidui/reference/components/dock-workspace/)
![A workspace with a Files tab group at the left, a main.go and notes.md editor group at the top right and a Console group beneath it, each with a tab strip](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![A workspace with a Files tab group at the left, a main.go and notes.md editor group at the top right and a Console group beneath it, each with a tab strip](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[Direction](/experimental/fluidui/reference/components/direction/)
![A right-to-left form: an Arabic label for user name at the right, a text field with Arabic placeholder text, and two buttons, Save and Cancel in Arabic, starting at the right edge](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![A right-to-left form: an Arabic label for user name at the right, a text field with Arabic placeholder text, and two buttons, Save and Cancel in Arabic, starting at the right edge](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[Pan and zoom](/experimental/fluidui/reference/components/pan-zoom/)
![A dotted canvas holding a card titled Launch poster, with a line of text telling the reader to scroll to zoom and drag the background to pan](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![A dotted canvas holding a card titled Launch poster, with a line of text telling the reader to scroll to zoom and drag the background to pan](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## Data

@cards{cols="3"}
[Data grid](/experimental/fluidui/reference/components/data-grid/)
![A data grid of files with Name, Kind, Size and Modified columns, a header with sort and resize handles, and a footer with the row count, page size and page controls](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![A data grid of files with Name, Kind, Size and Modified columns, a header with sort and resize handles, and a footer with the row count, page size and page controls](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[Table](/experimental/fluidui/reference/components/table/)
![A table of four invoices with Invoice, Customer, Status and Amount columns, the amounts right-aligned](/assets/fluidui/reference/table-dark.webp?theme=dark)
![A table of four invoices with Invoice, Customer, Status and Amount columns, the amounts right-aligned](/assets/fluidui/reference/table-light.webp?theme=light)
---
[Data table](/experimental/fluidui/reference/components/data-table/)
![A data table of invoices with a search box, a Columns button, sortable column headers, a checkbox on each row, and a footer with the page controls and the selection count](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![A data table of invoices with a search box, a Columns button, sortable column headers, a checkbox on each row, and a footer with the page controls and the selection count](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[Tree view](/experimental/fluidui/reference/components/tree-view/)
![A tree of a Go project with the cmd and internal folders open, file icons, a file size after each name, and the server file selected](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![A tree of a Go project with the cmd and internal folders open, file icons, a file size after each name, and the server file selected](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[Virtual list](/experimental/fluidui/reference/components/virtual-list/)
![A scrolling list of numbered log lines in a monospaced face with a line below saying which one](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![A scrolling list of numbered log lines in a monospaced face with a line below saying which one](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[Virtual grid](/experimental/fluidui/reference/components/virtual-grid/)
![A grid of photo cards, each with a coloured preview and a file name, one card selected and a line below saying which](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![A grid of photo cards, each with a coloured preview and a file name, one card selected and a line below saying which](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[Chart](/experimental/fluidui/reference/components/chart/)
![A bar chart of monthly visits for six months, with a blue Web bar and a second Mobile bar for each month, a legend, and a line below it](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![A bar chart of monthly visits for six months, with a blue Web bar and a second Mobile bar for each month, a legend, and a line below it](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[Honeycomb](/experimental/fluidui/reference/components/honeycomb/)
![A titled grid of hexagonal tiles, one per city, each showing its number of orders and shaded from light to deep purple by that number, with a legend from 18 to 95 below](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![A titled grid of hexagonal tiles, one per city, each showing its number of orders and shaded from light to deep purple by that number, with a legend from 18 to 95 below](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[Inspector list](/experimental/fluidui/reference/components/inspector-list/)
![A list of CSS declarations for button.primary, each with a checkbox, a name, a value and a source line, one colour with a blue swatch and one declaration crossed out](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![A list of CSS declarations for button.primary, each with a checkbox, a name, a value and a source line, one colour with a blue swatch and one declaration crossed out](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[Outline view](/experimental/fluidui/reference/components/outline-view/)
![An outline of an HTML document with html, body and main open, each element drawn as a tag, and a line below saying which element is selected](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![An outline of an HTML document with html, body and main open, each element drawn as a tag, and a line below saying which element is selected](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[Box model](/experimental/fluidui/reference/components/box-model/)
![Nested boxes labelled margin, border and padding around a content box of 320 by 96](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![Nested boxes labelled margin, border and padding around a content box of 320 by 96](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[Pixel grid](/experimental/fluidui/reference/components/pixel-grid/)
![A grid of cells in which red cells form a heart, with a line below saying which row and column is under the pointer](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![A grid of cells in which red cells form a heart, with a line below saying which row and column is under the pointer](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[Force graph](/experimental/fluidui/reference/components/force-graph/)
![A graph of seven Go packages as coloured circles joined by lines, with the server package selected and a line below naming it](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![A graph of seven Go packages as coloured circles joined by lines, with the server package selected and a line below naming it](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[Flow](/experimental/fluidui/reference/components/flow/)
![A workflow canvas on a dotted background with a Webhook node linked to Validate and Save nodes, which both link to a Notify node, with arrows and a label on one line](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![A workflow canvas on a dotted background with a Webhook node linked to Validate and Save nodes, which both link to a Notify node, with arrows and a label on one line](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## Documents

@cards{cols="3"}
[Markdown view](/experimental/fluidui/reference/components/markdown-view/)
![A Markdown document with a Getting started heading, a link, a two-column table of commands, a Go code block, and a line below for the last link](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![A Markdown document with a Getting started heading, a link, a two-column table of commands, a Go code block, and a line below for the last link](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[Text view](/experimental/fluidui/reference/components/text-view/)
![A Go source file with line numbers and syntax-coloured keywords, strings and function calls](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![A Go source file with line numbers and syntax-coloured keywords, strings and function calls](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[Rich text editor](/experimental/fluidui/reference/components/rich-text-editor/)
![An editor holding release notes with a heading, a paragraph with bold and italic words, and a bulleted list, with a character count below](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![An editor holding release notes with a heading, a paragraph with bold and italic words, and a bulleted list, with a character count below](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Diff view](/experimental/fluidui/reference/components/diff-view/)
![A unified diff of a Go function where one line is removed in red and two lines are added in green, with line numbers on the left](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![A unified diff of a Go function where one line is removed in red and two lines are added in green, with line numbers on the left](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[Terminal](/experimental/fluidui/reference/components/terminal/)
![A Run tests button above a terminal with a green prompt, the command go test, one passing package line and one line with FAIL in red, and a new prompt](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![A Run tests button above a terminal with a green prompt, the command go test, one passing package line and one line with FAIL in red, and a new prompt](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## Media

@cards{cols="3"}
[Map](/experimental/fluidui/reference/components/map/)
![A map of Western Europe with three markers, London, Paris and Berlin, zoom buttons at one corner and an attribution line at the bottom, above a line telling the reader to drag, scroll and click a marker](/assets/fluidui/reference/map-dark.webp?theme=dark)
![A map of Western Europe with three markers, London, Paris and Berlin, zoom buttons at one corner and an attribution line at the bottom, above a line telling the reader to drag, scroll and click a marker](/assets/fluidui/reference/map-light.webp?theme=light)
---
[PDF viewer](/experimental/fluidui/reference/components/pdf-viewer/)
![A PDF viewer with a toolbar of page arrows, a page box and zoom buttons, a column of page thumbnails at the left, and the cover of the brochure This is Wales beside it, a harbour town of coloured houses under a church spire](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![A PDF viewer with a toolbar of page arrows, a page box and zoom buttons, a column of page thumbnails at the left, and the cover of the brochure This is Wales beside it, a harbour town of coloured houses under a church spire](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[Image comparison](/experimental/fluidui/reference/components/image-comparison/)
![A landscape drawn twice, in cool colours at the left of a vertical divider and in warm colours at the right, with Original and Graded labels in the corners and a round handle on the divider](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![A landscape drawn twice, in cool colours at the left of a vertical divider and in warm colours at the right, with Original and Graded labels in the corners and a round handle on the divider](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[Video](/experimental/fluidui/reference/components/video/)
![The music video Lion by Casi playing, with a row of controls under it: pause, a timeline, the time, mute, volume and full screen](/assets/fluidui/reference/video-dark.webp?theme=dark)
![The music video Lion by Casi playing, with a row of controls under it: pause, a timeline, the time, mute, volume and full screen](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## Conversation

@cards{cols="3"}
[Conversation](/experimental/fluidui/reference/components/conversation/)
![A chat between a user and an assistant: two user messages and an assistant reply with a Read config.go row marked done and a Run go test row marked running](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![A chat between a user and an assistant: two user messages and an assistant reply with a Read config.go row marked done and a Run go test row marked running](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[Message scroller](/experimental/fluidui/reference/components/message-scroller/)
![A scrolling history with a Today marker followed by alternating messages from a user and from CI, with a scroll bar at the right](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![A scrolling history with a Today marker followed by alternating messages from a user and from CI, with a scroll bar at the right](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[Message](/experimental/fluidui/reference/components/message/)
![Three messages: a user message on the right, a message from Riley on the left with a Seen status and Reply and Copy actions, and a system notice that Riley joined](/assets/fluidui/reference/message-dark.webp?theme=dark)
![Three messages: a user message on the right, a message from Riley on the left with a Seen status and Reply and Copy actions, and a system notice that Riley joined](/assets/fluidui/reference/message-light.webp?theme=light)
---
[Bubble](/experimental/fluidui/reference/components/bubble/)
![A received bubble saying Lunch at noon, and a sent bubble on the right with a Like reaction showing the count 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![A received bubble saying Lunch at noon, and a sent bubble on the right with a Like reaction showing the count 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[Composer](/experimental/fluidui/reference/components/composer/)
![A message box with the placeholder Write a reply, a hint about Enter and Shift+Enter, and a Send button, with a status line below](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![A message box with the placeholder Write a reply, a hint about Enter and Shift+Enter, and a Send button, with a status line below](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[Prompt input](/experimental/fluidui/reference/components/prompt-input/)
![A multi-line prompt box with the placeholder Ask the assistant to change something, a hint at the foot and a Send button, with a status line below](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![A multi-line prompt box with the placeholder Ask the assistant to change something, a hint at the foot and a Send button, with a status line below](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[Attachment](/experimental/fluidui/reference/components/attachment/)
![Three file chips: report.pdf done with a remove button, design-assets.zip uploading at 60 percent, and contract.docx in an error state](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![Three file chips: report.pdf done with a remove button, design-assets.zip uploading at 60 percent, and contract.docx in an error state](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[Marker](/experimental/fluidui/reference/components/marker/)
![A Today marker above a message, and below it an Unread messages marker with a note that new activity starts here](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![A Today marker above a message, and below it an Unread messages marker with a note that new activity starts here](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[Reasoning](/experimental/fluidui/reference/components/reasoning/)
![Two reasoning rows: an open Thought row with two paragraphs of Markdown, and a Thinking row that is still running](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![Two reasoning rows: an open Thought row with two paragraphs of Markdown, and a Thinking row that is still running](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[Tool call](/experimental/fluidui/reference/components/tool-call/)
![Four tool call rows: a finished Read, an open Edit with a coloured diff, a running Bash row and a failed Bash row](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![Four tool call rows: a finished Read, an open Edit with a coloured diff, a running Bash row and a failed Bash row](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[Work group](/experimental/fluidui/reference/components/work-group/)
![A folded work group reading Ran 2 commands and read 2 files, above an open running group that shows a finished Read and a running go test](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![A folded work group reading Ran 2 commands and read 2 files, above an open running group that shows a finished Read and a running go test](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[Task list](/experimental/fluidui/reference/components/task-list/)
![A list of four steps: the first checked, the second marked running, and two waiting](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![A list of four steps: the first checked, the second marked running, and two waiting](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[Plan card](/experimental/fluidui/reference/components/plan-card/)
![A plan card with a heading, three numbered steps, a menu button in the header, and Keep planning and Implement plan buttons, with a status line below](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![A plan card with a heading, three numbered steps, a menu button in the header, and Keep planning and Implement plan buttons, with a status line below](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[Approval request](/experimental/fluidui/reference/components/approval-request/)
![An approval card for a command, showing the go test command in monospace, the reason, and a Waiting for approval line with Decline and Approve buttons and a More menu, with a status line below](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![An approval card for a command, showing the go test command in monospace, the reason, and a Waiting for approval line with Decline and Approve buttons and a More menu, with a status line below](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[Questionnaire](/experimental/fluidui/reference/components/questionnaire/)
![A questionnaire on its first question, Choose your workspace, with Personal and Team choices, a progress bar, Back and Continue buttons, and a status line below](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![A questionnaire on its first question, Choose your workspace, with Personal and Team choices, a progress bar, Back and Continue buttons, and a status line below](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
