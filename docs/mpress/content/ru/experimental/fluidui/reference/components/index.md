---
title: "Компоненты"
description: "Все компоненты FluidUI с изображениями, примерами и описанием API."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

Все компоненты находятся в пакете `github.com/wailsapp/wails/v3/pkg/fluidui` и корректно выглядят
во всех темах оформления. На каждой странице показаны работающий компонент, создавший его код Go и его API. Чтобы увидеть
все компоненты сразу, соберите [галерею компонентов](/experimental/fluidui/components/).

## Действия

@cards{cols="3"}
[Кнопка](/experimental/fluidui/reference/components/button/)
![Семь кнопок: «По умолчанию», «Вторичная», «Контурная», «Прозрачная», «Удалить», ссылка в виде цветного текста и затенённая отключённая кнопка; затем ряд кнопок со значками и строка с количеством нажатий одной из кнопок](/assets/fluidui/reference/button-dark.webp?theme=dark)
![Семь кнопок: «По умолчанию», «Вторичная», «Контурная», «Прозрачная», «Удалить», ссылка в виде цветного текста и затенённая отключённая кнопка; затем ряд кнопок со значками и строка с количеством нажатий одной из кнопок](/assets/fluidui/reference/button-light.webp?theme=light)
---
[Группа кнопок](/experimental/fluidui/reference/components/button-group/)
![Объединённый ряд из трёх вторичных кнопок «Список», «Сетка» и «Доска» с тонкими разделителями; вторая объединённая группа с подписью «Масштаб» и двумя кнопками только со значками; строка «Выберите макет»](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![Объединённый ряд из трёх вторичных кнопок «Список», «Сетка» и «Доска» с тонкими разделителями; вторая объединённая группа с подписью «Масштаб» и двумя кнопками только со значками; строка «Выберите макет»](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[Кнопка-переключатель](/experimental/fluidui/reference/components/toggle/)
![Три контурные кнопки-переключателя в ряд: «Полужирный», нажатая «Курсив» и «Подчёркивание» только со значком; под ними строка «Полужирный выключен»](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Три контурные кнопки-переключателя в ряд: «Полужирный», нажатая «Курсив» и «Подчёркивание» только со значком; под ними строка «Полужирный выключен»](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[Группа кнопок-переключателей](/experimental/fluidui/reference/components/toggle-group/)
![Объединённый ряд из трёх контурных кнопок-переключателей со значками: нажатая и подсвеченная «По левому краю», «По центру» и «По правому краю»; под ним строка «Выравнивание: по левому краю» и второй ряд из кнопок «Полужирный», «Курсив» и «Подчёркивание», где первые две нажаты](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![Объединённый ряд из трёх контурных кнопок-переключателей со значками: нажатая и подсвеченная «По левому краю», «По центру» и «По правому краю»; под ним строка «Выравнивание: по левому краю» и второй ряд из кнопок «Полужирный», «Курсив» и «Подчёркивание», где первые две нажаты](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[Удержание для подтверждения](/experimental/fluidui/reference/components/hold-to-confirm/)
![Красная кнопка «Удалить проект», под которой находится строка «Нажмите и удерживайте, чтобы удалить»](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![Красная кнопка «Удалить проект», под которой находится строка «Нажмите и удерживайте, чтобы удалить»](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## Формы

@cards{cols="3"}
[Поле ввода](/experimental/fluidui/reference/components/input/)
![Текстовое поле с подписью «Ваше имя» и заполнителем Ada Lovelace, строка приветствия под ним и поле с подписью «Электронная почта», содержащее ada@example и выделенное красной рамкой как недопустимое](/assets/fluidui/reference/input-dark.webp?theme=dark)
![Текстовое поле с подписью «Ваше имя» и заполнителем Ada Lovelace, строка приветствия под ним и поле с подписью «Электронная почта», содержащее ada@example и выделенное красной рамкой как недопустимое](/assets/fluidui/reference/input-light.webp?theme=light)
---
[Метка](/experimental/fluidui/reference/components/label/)
![Метка «Адрес электронной почты» над пустым текстовым полем с заполнителем name@example.com](/assets/fluidui/reference/label-dark.webp?theme=dark)
![Метка «Адрес электронной почты» над пустым текстовым полем с заполнителем name@example.com](/assets/fluidui/reference/label-light.webp?theme=light)
---
[Поле формы](/experimental/fluidui/reference/components/field/)
![Три поля: «Электронная почта» со звёздочкой обязательного поля, полем ввода и описанием под ним; «Имя пользователя» с полем ввода в красной рамке и красным сообщением под ним; «Уведомления» с переключателем рядом с меткой](/assets/fluidui/reference/field-dark.webp?theme=dark)
![Три поля: «Электронная почта» со звёздочкой обязательного поля, полем ввода и описанием под ним; «Имя пользователя» с полем ввода в красной рамке и красным сообщением под ним; «Уведомления» с переключателем рядом с меткой](/assets/fluidui/reference/field-light.webp?theme=light)
---
[Многострочное поле ввода](/experimental/fluidui/reference/components/textarea/)
![Многострочное поле с меткой «Сообщение», текстом-заполнителем и маркером изменения размера; под ним строка с количеством символов: 0](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![Многострочное поле с меткой «Сообщение», текстом-заполнителем и маркером изменения размера; под ним строка с количеством символов: 0](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[Группа ввода](/experimental/fluidui/reference/components/input-group/)
![Единый составной элемент управления с текстом https:// слева, полем ввода с заполнителем example.com и кнопкой «Перейти» справа; под ним строка «Введите адрес»](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![Единый составной элемент управления с текстом https:// слева, полем ввода с заполнителем example.com и кнопкой «Перейти» справа; под ним строка «Введите адрес»](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[Числовое поле ввода](/experimental/fluidui/reference/components/number-input/)
![Два числовых поля ввода: первое показывает 240 и содержит раскрывающийся список единиц px, второе показывает 0.3 и содержит суффикс s; под ними строка «Ширина: 240px»](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![Два числовых поля ввода: первое показывает 240 и содержит раскрывающийся список единиц px, второе показывает 0.3 и содержит суффикс s; под ними строка «Ширина: 240px»](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[Поле поиска](/experimental/fluidui/reference/components/search-field/)
![Поле поиска со значком лупы, заполнителем «Найти файл» и стрелками перехода к предыдущему и следующему элементам справа; под ним строка состояния «Файлов: 5»](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![Поле поиска со значком лупы, заполнителем «Найти файл» и стрелками перехода к предыдущему и следующему элементам справа; под ним строка состояния «Файлов: 5»](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[Поле одноразового кода](/experimental/fluidui/reference/components/input-otp/)
![Шесть ячеек кода в двух группах по три; первые три содержат 4, 2 и 8; под ними строка «Введите шестизначный код»](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![Шесть ячеек кода в двух группах по три; первые три содержат 4, 2 и 8; под ними строка «Введите шестизначный код»](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[Поле ввода тегов](/experimental/fluidui/reference/components/tag-input/)
![Поле «Темы» с описанием под меткой и тремя тегами — go, gpu и desktop; у каждого тега есть кнопка удаления, а после них расположено пустое поле для добавления ещё одного тега](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![Поле «Темы» с описанием под меткой и тремя тегами — go, gpu и desktop; у каждого тега есть кнопка удаления, а после них расположено пустое поле для добавления ещё одного тега](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[Флажок](/experimental/fluidui/reference/components/checkbox/)
![Три флажка с подписями: снятый «Принять условия», установленный «Присылать мне новости о продукте» и «Выбрать всё» с чёрточкой, обозначающей неопределённое состояние; под ними затенённая кнопка «Продолжить»](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![Три флажка с подписями: снятый «Принять условия», установленный «Присылать мне новости о продукте» и «Выбрать всё» с чёрточкой, обозначающей неопределённое состояние; под ними затенённая кнопка «Продолжить»](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[Переключатель](/experimental/fluidui/reference/components/switch/)
![Выключенный переключатель с подписью «Режим полёта», строка «Режим полёта выключен» и второй, включённый переключатель с подписью «Wi-Fi»](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![Выключенный переключатель с подписью «Режим полёта», строка «Режим полёта выключен» и второй, включённый переключатель с подписью «Wi-Fi»](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[Группа переключателей](/experimental/fluidui/reference/components/radio-group/)
![Четыре варианта выбора: Starter (выбран), Pro, Team и затенённый Enterprise; под ними строка «Тариф: Starter»](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Четыре варианта выбора: Starter (выбран), Pro, Team и затенённый Enterprise; под ними строка «Тариф: Starter»](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[Раскрывающийся список](/experimental/fluidui/reference/components/select/)
![Раскрывающийся список, в котором выбрано «Банан»; под ним открыто всплывающее меню с пунктами «Яблоко», «Банан» (отмечен), «Вишня» и «Виноград»](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Раскрывающийся список, в котором выбрано «Банан»; под ним открыто всплывающее меню с пунктами «Яблоко», «Банан» (отмечен), «Вишня» и «Виноград»](/assets/fluidui/reference/select-light.webp?theme=light)
---
[Нативный раскрывающийся список](/experimental/fluidui/reference/components/native-select/)
![Раскрывающийся список с заполнителем «Выберите язык» и стрелкой; под ним строка «Выберите язык»](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![Раскрывающийся список с заполнителем «Выберите язык» и стрелкой; под ним строка «Выберите язык»](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[Комбинированный список](/experimental/fluidui/reference/components/combobox/)
![Комбинированный список с заполнителем «Найти фреймворк» и открытым под ним списком, содержащим Wails, Gio, Ebitengine и Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![Комбинированный список с заполнителем «Найти фреймворк» и открытым под ним списком, содержащим Wails, Gio, Ebitengine и Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[Ползунок](/experimental/fluidui/reference/components/slider/)
![Два горизонтальных ползунка: первый установлен на 40 из 100, под ним строка «Громкость: 40»; второй установлен чуть ниже первой трети шкалы](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![Два горизонтальных ползунка: первый установлен на 40 из 100, под ним строка «Громкость: 40»; второй установлен чуть ниже первой трети шкалы](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[Регулятор](/experimental/fluidui/reference/components/dial/)
![Круглый регулятор, установленный в среднее положение, рядом с текстом «Размер кисти: 50»](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![Круглый регулятор, установленный в среднее положение, рядом с текстом «Размер кисти: 50»](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[Выбор даты](/experimental/fluidui/reference/components/date-picker/)
![Кнопка «Выбрать срок», под которой открыто всплывающее окно календаря за октябрь 2026 года; ниже находится строка «Дата не выбрана»](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![Кнопка «Выбрать срок», под которой открыто всплывающее окно календаря за октябрь 2026 года; ниже находится строка «Дата не выбрана»](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[Календарь](/experimental/fluidui/reference/components/calendar/)
![Календарь за октябрь 2026 года с раскрывающимися списками месяца и года, в котором дни с 12 по 16 выделены как диапазон; ниже находится строка «Выберите диапазон»](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![Календарь за октябрь 2026 года с раскрывающимися списками месяца и года, в котором дни с 12 по 16 выделены как диапазон; ниже находится строка «Выберите диапазон»](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[Выбор времени](/experimental/fluidui/reference/components/time-picker/)
![Поле времени со значением 07:30, расположенное над строкой «Будильник на 07:30»](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![Поле времени со значением 07:30, расположенное над строкой «Будильник на 07:30»](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[Выбор цвета](/experimental/fluidui/reference/components/color-picker/)
![Элемент выбора цвета с фиолетовым полем насыщенности, ползунком оттенка и полем шестнадцатеричного значения 7C3AED; ниже находится строка «Акцентный цвет #7C3AED»](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![Элемент выбора цвета с фиолетовым полем насыщенности, ползунком оттенка и полем шестнадцатеричного значения 7C3AED; ниже находится строка «Акцентный цвет #7C3AED»](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## Отображение

@cards{cols="3"}
[Текст](/experimental/fluidui/reference/components/text/)
![Три строки текста: обычное предложение, более крупная полужирная строка и длинная строка, сокращённая многоточием](/assets/fluidui/reference/text-dark.webp?theme=dark)
![Три строки текста: обычное предложение, более крупная полужирная строка и длинная строка, сокращённая многоточием](/assets/fluidui/reference/text-light.webp?theme=light)
---
[Типографика](/experimental/fluidui/reference/components/typography/)
![От крупнейшего к мельчайшему: крупный заголовок, меньший заголовок раздела, вводный абзац, основной текст, цитата с отступом и приглушённое примечание](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![От крупнейшего к мельчайшему: крупный заголовок, меньший заголовок раздела, вводный абзац, основной текст, цитата с отступом и приглушённое примечание](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[Метка](/experimental/fluidui/reference/components/badge/)
![Ряд из четырёх меток: «По умолчанию», «Вторичная», «Контурная» и «Опасная»; под ним ряд из трёх цветных меток: зелёная «Отправлено», янтарная «На проверке» и фиолетовая «Бета»](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![Ряд из четырёх меток: «По умолчанию», «Вторичная», «Контурная» и «Опасная»; под ним ряд из трёх цветных меток: зелёная «Отправлено», янтарная «На проверке» и фиолетовая «Бета»](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[Аватар](/experimental/fluidui/reference/components/avatar/)
![Три круглых аватара увеличивающегося размера с инициалами MK, AL и JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![Три круглых аватара увеличивающегося размера с инициалами MK, AL и JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[Группа аватаров](/experimental/fluidui/reference/components/avatar-group/)
![Стопка из четырёх перекрывающихся кругов: три с инициалами и четвёртый с надписью «+3»; под ней ряд из трёх отдельных аватаров большего размера](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![Стопка из четырёх перекрывающихся кругов: три с инициалами и четвёртый с надписью «+3»; под ней ряд из трёх отдельных аватаров большего размера](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[Клавиша клавиатуры](/experimental/fluidui/reference/components/kbd/)
![Две строки текста, за каждой из которых показаны клавиши: «Сохранить» с клавишами Ctrl и S и «Палитра команд» с клавишами Command, Shift и P](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![Две строки текста, за каждой из которых показаны клавиши: «Сохранить» с клавишами Ctrl и S и «Палитра команд» с клавишами Command, Shift и P](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[Значок](/experimental/fluidui/reference/components/icon/)
![Четыре значка в ряд: лупа, красное сердце, шестерёнка с тонким контуром и звезда большего размера](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![Четыре значка в ряд: лупа, красное сердце, шестерёнка с тонким контуром и звезда большего размера](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[Изображение](/experimental/fluidui/reference/components/image/)
![Изображение с сине-фиолетово-бирюзовым градиентом, дважды показанное со скруглёнными углами: как широкий прямоугольник 16:9 и как квадрат; оба варианта обрезаны с заполнением области. Рядом находится SVG с фиолетовым кругом и белой галочкой внутри](/assets/fluidui/reference/image-dark.webp?theme=dark)
![Изображение с сине-фиолетово-бирюзовым градиентом, дважды показанное со скруглёнными углами: как широкий прямоугольник 16:9 и как квадрат; оба варианта обрезаны с заполнением области. Рядом находится SVG с фиолетовым кругом и белой галочкой внутри](/assets/fluidui/reference/image-light.webp?theme=light)
---
[Пользовательская отрисовка](/experimental/fluidui/reference/components/custom/)
![Три полосы с подписями: «Хранилище», использовано 72 %, «Память», использовано 35 %, и «Батарея», осталось 90 %; каждая представляет собой закруглённую серую дорожку, заполненную акцентным цветом в соответствующей пропорции](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![Три полосы с подписями: «Хранилище», использовано 72 %, «Память», использовано 35 %, и «Батарея», осталось 90 %; каждая представляет собой закруглённую серую дорожку, заполненную акцентным цветом в соответствующей пропорции](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[Разделитель](/experimental/fluidui/reference/components/separator/)
![Заголовок и слоган, горизонтальная линия, а под ней три ссылки — «Документация», «Исходный код» и «Блог», разделённые короткими вертикальными линиями](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![Заголовок и слоган, горизонтальная линия, а под ней три ссылки — «Документация», «Исходный код» и «Блог», разделённые короткими вертикальными линиями](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[Каркас загрузки](/experimental/fluidui/reference/components/skeleton/)
![Серый круг и две серые полосы разной длины рядом с ним — каркас аватара с заголовком и подзаголовком](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![Серый круг и две серые полосы разной длины рядом с ним — каркас аватара с заголовком и подзаголовком](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[Индикатор загрузки](/experimental/fluidui/reference/components/spinner/)
![Небольшой индикатор загрузки рядом с текстом «Синхронизация библиотеки»](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![Небольшой индикатор загрузки рядом с текстом «Синхронизация библиотеки»](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[Ход выполнения](/experimental/fluidui/reference/components/progress/)
![Два индикатора выполнения с подписями: частично заполненный «Загрузка фотографий: 60 процентов» и полностью заполненный «Резервное копирование завершено»](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![Два индикатора выполнения с подписями: частично заполненный «Загрузка фотографий: 60 процентов» и полностью заполненный «Резервное копирование завершено»](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[Индикатор состояния](/experimental/fluidui/reference/components/status-dot/)
![Четыре строки, каждая с цветной точкой и подписью: янтарная — «Выполняется сборка», зелёная — «Тесты пройдены», красная — «Развёртывание завершилось с ошибкой», серая — «Агент не в сети»](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![Четыре строки, каждая с цветной точкой и подписью: янтарная — «Выполняется сборка», зелёная — «Тесты пройдены», красная — «Развёртывание завершилось с ошибкой», серая — «Агент не в сети»](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[Предупреждение](/experimental/fluidui/reference/components/alert/)
![Два баннера с рамкой: «Изменения сохранены» с описанием и «Не удалось подключиться» в красном стиле для критических сообщений](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![Два баннера с рамкой: «Изменения сохранены» с описанием и «Не удалось подключиться» в красном стиле для критических сообщений](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[Уведомление](/experimental/fluidui/reference/components/notification/)
![Три расположенные стопкой карточки уведомлений: информационная «Обновление готово», успешная «Загрузка завершена» и предупреждающая «Хранилище почти заполнено»; каждая содержит символ и кнопку закрытия](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![Три расположенные стопкой карточки уведомлений: информационная «Обновление готово», успешная «Загрузка завершена» и предупреждающая «Хранилище почти заполнено»; каждая содержит символ и кнопку закрытия](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[Пустое состояние](/experimental/fluidui/reference/components/empty/)
![Значок папки над заголовком «Проектов пока нет», строкой описания и кнопкой «Создать проект»; всё выровнено по центру](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![Значок папки над заголовком «Проектов пока нет», строкой описания и кнопкой «Создать проект»; всё выровнено по центру](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[Карточка](/experimental/fluidui/reference/components/card/)
![Карточка с заголовком «Командный план» и меткой «Популярный» справа от него, а также описанием, ценой, строкой о количестве мест и кнопкой «Выбрать план»](/assets/fluidui/reference/card-dark.webp?theme=dark)
![Карточка с заголовком «Командный план» и меткой «Популярный» справа от него, а также описанием, ценой, строкой о количестве мест и кнопкой «Выбрать план»](/assets/fluidui/reference/card-light.webp?theme=light)
---
[Элемент](/experimental/fluidui/reference/components/item/)
![Две строки списка: «Документация» со значком и контуром и «Примечания к выпуску» без значка и контура](/assets/fluidui/reference/item-dark.webp?theme=dark)
![Две строки списка: «Документация» со значком и контуром и «Примечания к выпуску» без значка и контура](/assets/fluidui/reference/item-light.webp?theme=light)
---
[Соотношение сторон](/experimental/fluidui/reference/components/aspect-ratio/)
![Карточка с текстом 16 : 9, ширина которой больше высоты, с соотношением сторон 16 к 9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![Карточка с текстом 16 : 9, ширина которой больше высоты, с соотношением сторон 16 к 9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## Наложения и меню

@cards{cols="3"}
[Диалоговое окно](/experimental/fluidui/reference/components/dialog/)
![Открытое диалоговое окно «Редактирование профиля» с описанием, текстовым полем и кнопкой «Готово» поверх затемнённого окна с открывшей его кнопкой «Открыть диалоговое окно»](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![Открытое диалоговое окно «Редактирование профиля» с описанием, текстовым полем и кнопкой «Готово» поверх затемнённого окна с открывшей его кнопкой «Открыть диалоговое окно»](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[Диалоговое окно предупреждения](/experimental/fluidui/reference/components/alert-dialog/)
![Открытое диалоговое окно предупреждения с вопросом «Удалить этот проект?», сообщением о невозможности отмены и кнопками «Отмена» и «Удалить» поверх затемнённого окна с кнопкой «Удалить проект»](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![Открытое диалоговое окно предупреждения с вопросом «Удалить этот проект?», сообщением о невозможности отмены и кнопками «Отмена» и «Удалить» поверх затемнённого окна с кнопкой «Удалить проект»](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[Боковая панель](/experimental/fluidui/reference/components/sheet/)
![Открытая у правого края панель «Настройки» с описанием, полем отображаемого имени, включённым переключателем «Уведомления по электронной почте» и кнопкой «Сохранить изменения» поверх затемнённого окна](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![Открытая у правого края панель «Настройки» с описанием, полем отображаемого имени, включённым переключателем «Уведомления по электронной почте» и кнопкой «Сохранить изменения» поверх затемнённого окна](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[Выдвижная панель](/experimental/fluidui/reference/components/drawer/)
![Открытая панель в нижней части окна с маркером перетаскивания, заголовком «Ежедневная цель активности», описанием, ползунком и кнопкой «Готово» поверх затемнённого окна](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![Открытая панель в нижней части окна с маркером перетаскивания, заголовком «Ежедневная цель активности», описанием, ползунком и кнопкой «Готово» поверх затемнённого окна](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[Всплывающая панель](/experimental/fluidui/reference/components/popover/)
![Открытая под кнопкой «Размеры» всплывающая панель с заголовком «Размеры», приглушённой подсказкой и двумя полями для ширины и высоты](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![Открытая под кнопкой «Размеры» всплывающая панель с заголовком «Размеры», приглушённой подсказкой и двумя полями для ширины и высоты](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[Всплывающая подсказка](/experimental/fluidui/reference/components/tooltip/)
![Кнопка «Сохранить» рядом с кнопкой «Поделиться»; под ней по левому краю расположена небольшая подсказка «Сохранить документ (Ctrl+S)»](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![Кнопка «Сохранить» рядом с кнопкой «Поделиться»; под ней по левому краю расположена небольшая подсказка «Сохранить документ (Ctrl+S)»](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[Карточка при наведении](/experimental/fluidui/reference/components/hover-card/)
![Строка «Выпущено» со ссылкой @wails; под ссылкой открыта карточка с заголовком «Команда Wails» и кратким описанием](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![Строка «Выпущено» со ссылкой @wails; под ссылкой открыта карточка с заголовком «Команда Wails» и кратким описанием](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[Всплывающее уведомление](/experimental/fluidui/reference/components/toast/)
![Окно с кнопками «Сохранить» и «Вызвать ошибку» и двумя карточками всплывающих уведомлений в правом нижнем углу: «Изменения сохранены» с кнопками «Отменить» и «Закрыть» и красное уведомление «Не удалось сохранить»](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![Окно с кнопками «Сохранить» и «Вызвать ошибку» и двумя карточками всплывающих уведомлений в правом нижнем углу: «Изменения сохранены» с кнопками «Отменить» и «Закрыть» и красное уведомление «Не удалось сохранить»](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[Раскрывающееся меню](/experimental/fluidui/reference/components/dropdown-menu/)
![Открытое под кнопкой «Моя учётная запись» меню с пунктами «Профиль» с сочетанием клавиш, «Оплата», разделителем, отмеченным пунктом «Компактный вид» и пунктом «Справка» со стрелкой подменю](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![Открытое под кнопкой «Моя учётная запись» меню с пунктами «Профиль» с сочетанием клавиш, «Оплата», разделителем, отмеченным пунктом «Компактный вид» и пунктом «Справка» со стрелкой подменю](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[Контекстное меню](/experimental/fluidui/reference/components/context-menu/)
![Строка файла Quarterly report.pdf с открытым рядом меню, содержащим пункты «Открыть», «Переименовать», разделитель и выделенный красным пункт «Переместить в корзину»](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Строка файла Quarterly report.pdf с открытым рядом меню, содержащим пункты «Открыть», «Переименовать», разделитель и выделенный красным пункт «Переместить в корзину»](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[Палитра команд](/experimental/fluidui/reference/components/command/)
![Палитра команд с полем поиска «Введите команду или поисковый запрос» и двумя группами действий — «Файл» и «Вид»; для каждого действия указано сочетание клавиш](/assets/fluidui/reference/command-dark.webp?theme=dark)
![Палитра команд с полем поиска «Введите команду или поисковый запрос» и двумя группами действий — «Файл» и «Вид»; для каждого действия указано сочетание клавиш](/assets/fluidui/reference/command-light.webp?theme=light)
---
[Строка меню](/experimental/fluidui/reference/components/menubar/)
![Строка «Последнее действие: нет» над строкой меню с пунктами «Файл», «Правка» и «Вид»; под ней открыто меню «Файл» с пунктами «Новое окно», «Открыть», разделителем и пунктом «Выход», для каждого из которых указано сочетание клавиш](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![Строка «Последнее действие: нет» над строкой меню с пунктами «Файл», «Правка» и «Вид»; под ней открыто меню «Файл» с пунктами «Новое окно», «Открыть», разделителем и пунктом «Выход», для каждого из которых указано сочетание клавиш](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## Навигация

@cards{cols="3"}
[Вкладки](/experimental/fluidui/reference/components/tabs/)
![Ряд из трёх вкладок: «Учётная запись», «Пароль» и приглушённая «Оплата»; выбрана вкладка «Учётная запись», а под ней расположена карточка с полем отображаемого имени](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![Ряд из трёх вкладок: «Учётная запись», «Пароль» и приглушённая «Оплата»; выбрана вкладка «Учётная запись», а под ней расположена карточка с полем отображаемого имени](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[Аккордеон](/experimental/fluidui/reference/components/accordion/)
![Список из трёх вопросов со стрелками раскрытия; первый вопрос о доставке раскрыт и показывает ответ, а два остальных свёрнуты](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![Список из трёх вопросов со стрелками раскрытия; первый вопрос о доставке раскрыт и показывает ответ, а два остальных свёрнуты](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[Сворачиваемый блок](/experimental/fluidui/reference/components/collapsible/)
![Контурная кнопка «Показать изменённые файлы» со значком раскрытия, под которой расположен открытый список из трёх имён файлов](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![Контурная кнопка «Показать изменённые файлы» со значком раскрытия, под которой расположен открытый список из трёх имён файлов](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[Навигационная цепочка](/experimental/fluidui/reference/components/breadcrumb/)
![Навигационная цепочка «Главная», «Компоненты» и «Навигационная цепочка», элементы которой разделены стрелками, а последний выделен полужирным; ниже расположена строка с предложением выбрать элемент цепочки](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![Навигационная цепочка «Главная», «Компоненты» и «Навигационная цепочка», элементы которой разделены стрелками, а последний выделен полужирным; ниже расположена строка с предложением выбрать элемент цепочки](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[Панель пути](/experimental/fluidui/reference/components/path-bar/)
![Путь из пяти элементов — Home, Projects, website, assets и images, — разделённых стрелками; последний элемент выделен, а ниже расположена строка с предложением выбрать папку](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![Путь из пяти элементов — Home, Projects, website, assets и images, — разделённых стрелками; последний элемент выделен, а ниже расположена строка с предложением выбрать папку](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[Постраничная навигация](/experimental/fluidui/reference/components/pagination/)
![Ряд номеров страниц от 1 до 12, где текущая страница 4 выделена контуром; выше расположена строка «Страница 4 из 12»](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![Ряд номеров страниц от 1 до 12, где текущая страница 4 выделена контуром; выше расположена строка «Страница 4 из 12»](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[Навигационное меню](/experimental/fluidui/reference/components/navigation-menu/)
![Строка меню с пунктами «Руководства», «Компоненты» и «Журнал изменений»; под ней открыто всплывающее меню «Руководства» с заголовком «Изучите инструментарий» и двумя прозрачными кнопками «Установка» и «Первое приложение»](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![Строка меню с пунктами «Руководства», «Компоненты» и «Журнал изменений»; под ней открыто всплывающее меню «Руководства» с заголовком «Изучите инструментарий» и двумя прозрачными кнопками «Установка» и «Первое приложение»](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[Боковая панель](/experimental/fluidui/reference/components/sidebar/)
![Высокая боковая панель с заголовком Acme и пунктами «Входящие», «Проекты», «Календарь» и «Настройки»; активен пункт «Входящие», в нижней части указано «Вы вошли как Алекс», а рядом находится строка с предложением выбрать раздел](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![Высокая боковая панель с заголовком Acme и пунктами «Входящие», «Проекты», «Календарь» и «Настройки»; активен пункт «Входящие», в нижней части указано «Вы вошли как Алекс», а рядом находится строка с предложением выбрать раздел](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[Список источников](/experimental/fluidui/reference/components/source-list/)
![Тонированная боковая панель с разделом «Избранное», содержащим пункты «Недавние», «Документы» и «Загрузки», и разделом «Расположения», содержащим пункты Macintosh HD и Cloud; выбран пункт «Недавние», а рядом указано название выбранного пункта](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Тонированная боковая панель с разделом «Избранное», содержащим пункты «Недавние», «Документы» и «Загрузки», и разделом «Расположения», содержащим пункты Macintosh HD и Cloud; выбран пункт «Недавние», а рядом указано название выбранного пункта](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[Карусель](/experimental/fluidui/reference/components/carousel/)
![Карточка с заголовком «Горы» и надписью «Фото 1 из 4» в карусели; по обеим сторонам от неё расположены круглые кнопки со стрелками перехода назад и вперёд](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![Карточка с заголовком «Горы» и надписью «Фото 1 из 4» в карусели; по обеим сторонам от неё расположены круглые кнопки со стрелками перехода назад и вперёд](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[Стопка карточек](/experimental/fluidui/reference/components/card-stack/)
![Карточка с заголовком «Создание учётной записи» и надписью «Шаг 1 из 3»; за ней видны края ещё двух карточек, а в правом нижнем углу находится счётчик 1 / 3 со стрелками перехода назад и вперёд](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Карточка с заголовком «Создание учётной записи» и надписью «Шаг 1 из 3»; за ней видны края ещё двух карточек, а в правом нижнем углу находится счётчик 1 / 3 со стрелками перехода назад и вперёд](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## Компоновка

@cards{cols="3"}
[Flex-контейнер](/experimental/fluidui/reference/components/flex/)
![Карточка выпуска: строка с заголовком «Выпуск 2.4» и кнопками «Поделиться» и «Опубликовать» справа, строка тегов с переносом, разделительная линия и нижняя часть с датой слева и размером справа](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![Карточка выпуска: строка с заголовком «Выпуск 2.4» и кнопками «Поделиться» и «Опубликовать» справа, строка тегов с переносом, разделительная линия и нижняя часть с датой слева и размером справа](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[Сетка](/experimental/fluidui/reference/components/grid/)
![Три одинаковые карточки в ряд — «Посетители», «Заказы» и «Выручка», каждая с крупным числом, а под ними — четвёртая карточка «Сводка» со строкой текста, занимающая всю ширину](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![Три одинаковые карточки в ряд — «Посетители», «Заказы» и «Выручка», каждая с крупным числом, а под ними — четвёртая карточка «Сводка» со строкой текста, занимающая всю ширину](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[Область прокрутки](/experimental/fluidui/reference/components/scroll-area/)
![Очерченная рамкой область со списком версий, начинающимся с 2.30.0 и идущим по убыванию; список обрезан у нижнего края области и снабжён полосой прокрутки, а ниже расположена строка с предложением прокрутить список](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![Очерченная рамкой область со списком версий, начинающимся с 2.30.0 и идущим по убыванию; список обрезан у нижнего края области и снабжён полосой прокрутки, а ниже расположена строка с предложением прокрутить список](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[Изменяемый размер](/experimental/fluidui/reference/components/resizable/)
![Две карточки рядом: «Папки» слева и «Сообщение» справа, между ними — разделитель с маркером для перетаскивания](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![Две карточки рядом: «Папки» слева и «Сообщение» справа, между ними — разделитель с маркером для перетаскивания](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[Док-панели рабочей области](/experimental/fluidui/reference/components/dock-workspace/)
![Рабочая область с группой вкладок «Файлы» слева, группой редакторов main.go и notes.md справа вверху и группой «Консоль» под ней; у каждой группы есть панель вкладок](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![Рабочая область с группой вкладок «Файлы» слева, группой редакторов main.go и notes.md справа вверху и группой «Консоль» под ней; у каждой группы есть панель вкладок](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[Направление](/experimental/fluidui/reference/components/direction/)
![Форма с направлением справа налево: справа находится подпись имени пользователя на арабском языке, далее — текстовое поле с арабским текстом-заполнителем и две кнопки «Сохранить» и «Отмена» на арабском языке, расположенные от правого края](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![Форма с направлением справа налево: справа находится подпись имени пользователя на арабском языке, далее — текстовое поле с арабским текстом-заполнителем и две кнопки «Сохранить» и «Отмена» на арабском языке, расположенные от правого края](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[Панорамирование и масштабирование](/experimental/fluidui/reference/components/pan-zoom/)
![Холст с точечной сеткой и карточкой «Плакат к запуску», а также строкой текста с указанием прокручивать для масштабирования и перетаскивать фон для панорамирования](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Холст с точечной сеткой и карточкой «Плакат к запуску», а также строкой текста с указанием прокручивать для масштабирования и перетаскивать фон для панорамирования](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## Данные

@cards{cols="3"}
[Таблица данных](/experimental/fluidui/reference/components/data-grid/)
![Таблица файлов со столбцами «Имя», «Тип», «Размер» и «Изменён»; в заголовке находятся элементы управления сортировкой и изменением ширины, а в нижней части — число строк, размер страницы и элементы постраничной навигации](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Таблица файлов со столбцами «Имя», «Тип», «Размер» и «Изменён»; в заголовке находятся элементы управления сортировкой и изменением ширины, а в нижней части — число строк, размер страницы и элементы постраничной навигации](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[Таблица](/experimental/fluidui/reference/components/table/)
![Таблица из четырёх счетов со столбцами «Счёт», «Клиент», «Статус» и «Сумма»; суммы выровнены по правому краю](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Таблица из четырёх счетов со столбцами «Счёт», «Клиент», «Статус» и «Сумма»; суммы выровнены по правому краю](/assets/fluidui/reference/table-light.webp?theme=light)
---
[Интерактивная таблица данных](/experimental/fluidui/reference/components/data-table/)
![Таблица счетов с полем поиска, кнопкой «Столбцы», сортируемыми заголовками столбцов и флажком в каждой строке; в нижней части находятся элементы постраничной навигации и число выбранных строк](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![Таблица счетов с полем поиска, кнопкой «Столбцы», сортируемыми заголовками столбцов и флажком в каждой строке; в нижней части находятся элементы постраничной навигации и число выбранных строк](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[Древовидное представление](/experimental/fluidui/reference/components/tree-view/)
![Дерево проекта Go с раскрытыми папками cmd и internal, значками файлов и размером после каждого имени; выбран файл server](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![Дерево проекта Go с раскрытыми папками cmd и internal, значками файлов и размером после каждого имени; выбран файл server](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[Виртуальный список](/experimental/fluidui/reference/components/virtual-list/)
![Прокручиваемый список пронумерованных строк журнала, набранных моноширинным шрифтом, и строка под ним с указанием выбранной строки](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![Прокручиваемый список пронумерованных строк журнала, набранных моноширинным шрифтом, и строка под ним с указанием выбранной строки](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[Виртуальная сетка](/experimental/fluidui/reference/components/virtual-grid/)
![Сетка карточек фотографий, каждая с цветным предварительным просмотром и именем файла; одна карточка выбрана, а в строке ниже указано, какая именно](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![Сетка карточек фотографий, каждая с цветным предварительным просмотром и именем файла; одна карточка выбрана, а в строке ниже указано, какая именно](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[Диаграмма](/experimental/fluidui/reference/components/chart/)
![Столбчатая диаграмма посещений по месяцам за шесть месяцев: для каждого месяца показаны синий столбец «Веб» и второй столбец «Мобильные устройства»; также присутствуют легенда и строка под диаграммой](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![Столбчатая диаграмма посещений по месяцам за шесть месяцев: для каждого месяца показаны синий столбец «Веб» и второй столбец «Мобильные устройства»; также присутствуют легенда и строка под диаграммой](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[Сотовая диаграмма](/experimental/fluidui/reference/components/honeycomb/)
![Озаглавленная сетка шестиугольных ячеек — по одной на каждый город; в каждой указано количество заказов, а её оттенок меняется от светло- до тёмно-фиолетового в зависимости от этого количества; ниже расположена легенда от 18 до 95](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![Озаглавленная сетка шестиугольных ячеек — по одной на каждый город; в каждой указано количество заказов, а её оттенок меняется от светло- до тёмно-фиолетового в зависимости от этого количества; ниже расположена легенда от 18 до 95](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[Список инспектора](/experimental/fluidui/reference/components/inspector-list/)
![Список объявлений CSS для button.primary, каждое с флажком, именем, значением и строкой исходного кода; рядом с одним цветом показан синий образец, а одно объявление зачёркнуто](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![Список объявлений CSS для button.primary, каждое с флажком, именем, значением и строкой исходного кода; рядом с одним цветом показан синий образец, а одно объявление зачёркнуто](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[Структурное представление](/experimental/fluidui/reference/components/outline-view/)
![Структура HTML-документа с раскрытыми элементами html, body и main, каждый элемент изображён как тег, а в строке ниже указано, какой элемент выбран](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![Структура HTML-документа с раскрытыми элементами html, body и main, каждый элемент изображён как тег, а в строке ниже указано, какой элемент выбран](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[Блочная модель](/experimental/fluidui/reference/components/box-model/)
![Вложенные области с подписями margin, border и padding вокруг области содержимого размером 320 на 96](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![Вложенные области с подписями margin, border и padding вокруг области содержимого размером 320 на 96](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[Пиксельная сетка](/experimental/fluidui/reference/components/pixel-grid/)
![Сетка ячеек, в которой красные ячейки образуют сердце; строка под сеткой указывает, над какими строкой и столбцом находится указатель](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![Сетка ячеек, в которой красные ячейки образуют сердце; строка под сеткой указывает, над какими строкой и столбцом находится указатель](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[Силовой граф](/experimental/fluidui/reference/components/force-graph/)
![Граф семи пакетов Go в виде соединённых линиями цветных кругов; выбран пакет server, а его имя указано в строке под графом](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![Граф семи пакетов Go в виде соединённых линиями цветных кругов; выбран пакет server, а его имя указано в строке под графом](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[Поток](/experimental/fluidui/reference/components/flow/)
![Полотно рабочего процесса на точечном фоне с узлом Webhook, связанным с узлами Validate и Save, каждый из которых связан с узлом Notify; также показаны стрелки и подпись в одну строку](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![Полотно рабочего процесса на точечном фоне с узлом Webhook, связанным с узлами Validate и Save, каждый из которых связан с узлом Notify; также показаны стрелки и подпись в одну строку](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## Документы

@cards{cols="3"}
[Просмотр Markdown](/experimental/fluidui/reference/components/markdown-view/)
![Документ Markdown с заголовком «Начало работы», ссылкой, таблицей команд из двух столбцов, блоком кода Go и строкой внизу для последней ссылки](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Документ Markdown с заголовком «Начало работы», ссылкой, таблицей команд из двух столбцов, блоком кода Go и строкой внизу для последней ссылки](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[Просмотр текста](/experimental/fluidui/reference/components/text-view/)
![Файл исходного кода Go с номерами строк и синтаксической подсветкой ключевых слов, строк и вызовов функций](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![Файл исходного кода Go с номерами строк и синтаксической подсветкой ключевых слов, строк и вызовов функций](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[Редактор форматированного текста](/experimental/fluidui/reference/components/rich-text-editor/)
![Редактор с примечаниями к выпуску: заголовком, абзацем с полужирными и курсивными словами и маркированным списком; ниже показано количество символов](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![Редактор с примечаниями к выпуску: заголовком, абзацем с полужирными и курсивными словами и маркированным списком; ниже показано количество символов](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Просмотр различий](/experimental/fluidui/reference/components/diff-view/)
![Унифицированное представление различий функции Go: одна удалённая строка выделена красным, две добавленные — зелёным, а слева показаны номера строк](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Унифицированное представление различий функции Go: одна удалённая строка выделена красным, две добавленные — зелёным, а слева показаны номера строк](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[Терминал](/experimental/fluidui/reference/components/terminal/)
![Кнопка «Запустить тесты» над терминалом, где показаны зелёное приглашение, команда go test, строка одного успешно прошедшего проверку пакета, строка с красной надписью FAIL и новое приглашение](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![Кнопка «Запустить тесты» над терминалом, где показаны зелёное приглашение, команда go test, строка одного успешно прошедшего проверку пакета, строка с красной надписью FAIL и новое приглашение](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## Медиа

@cards{cols="3"}
[Карта](/experimental/fluidui/reference/components/map/)
![Карта Западной Европы с тремя маркерами — Лондоном, Парижем и Берлином, кнопками масштаба в одном из углов и строкой атрибуции внизу; над строкой с предложением перетаскивать и прокручивать карту и нажать маркер](/assets/fluidui/reference/map-dark.webp?theme=dark)
![Карта Западной Европы с тремя маркерами — Лондоном, Парижем и Берлином, кнопками масштаба в одном из углов и строкой атрибуции внизу; над строкой с предложением перетаскивать и прокручивать карту и нажать маркер](/assets/fluidui/reference/map-light.webp?theme=light)
---
[Средство просмотра PDF](/experimental/fluidui/reference/components/pdf-viewer/)
![Средство просмотра PDF с панелью инструментов, содержащей стрелки перехода между страницами, поле номера страницы и кнопки масштаба; слева расположен столбец миниатюр страниц, а рядом — обложка брошюры This is Wales с портовым городом, где цветные дома стоят под церковным шпилем](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![Средство просмотра PDF с панелью инструментов, содержащей стрелки перехода между страницами, поле номера страницы и кнопки масштаба; слева расположен столбец миниатюр страниц, а рядом — обложка брошюры This is Wales с портовым городом, где цветные дома стоят под церковным шпилем](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[Сравнение изображений](/experimental/fluidui/reference/components/image-comparison/)
![Пейзаж, изображённый дважды: слева от вертикального разделителя — в холодных тонах, справа — в тёплых; в углах находятся подписи «Оригинал» и «После цветокоррекции», а на разделителе — круглый ползунок](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![Пейзаж, изображённый дважды: слева от вертикального разделителя — в холодных тонах, справа — в тёплых; в углах находятся подписи «Оригинал» и «После цветокоррекции», а на разделителе — круглый ползунок](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[Видео](/experimental/fluidui/reference/components/video/)
![Воспроизводится музыкальный клип Lion исполнителя Casi; под ним расположен ряд элементов управления: пауза, шкала времени, время, отключение звука, громкость и полноэкранный режим](/assets/fluidui/reference/video-dark.webp?theme=dark)
![Воспроизводится музыкальный клип Lion исполнителя Casi; под ним расположен ряд элементов управления: пауза, шкала времени, время, отключение звука, громкость и полноэкранный режим](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## Диалог

@cards{cols="3"}
[Общение](/experimental/fluidui/reference/components/conversation/)
![Диалог между пользователем и ассистентом: два сообщения пользователя и ответ ассистента со строкой Read config.go, помеченной как завершённая, и строкой Run go test, помеченной как выполняющаяся](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![Диалог между пользователем и ассистентом: два сообщения пользователя и ответ ассистента со строкой Read config.go, помеченной как завершённая, и строкой Run go test, помеченной как выполняющаяся](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[Прокручиваемая лента сообщений](/experimental/fluidui/reference/components/message-scroller/)
![Прокручиваемая история с маркером «Сегодня», за которым чередуются сообщения пользователя и CI; справа расположена полоса прокрутки](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Прокручиваемая история с маркером «Сегодня», за которым чередуются сообщения пользователя и CI; справа расположена полоса прокрутки](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[Сообщение](/experimental/fluidui/reference/components/message/)
![Три сообщения: сообщение пользователя справа, сообщение от Riley слева со статусом «Просмотрено» и действиями «Ответить» и «Копировать», а также системное уведомление о том, что Riley присоединился](/assets/fluidui/reference/message-dark.webp?theme=dark)
![Три сообщения: сообщение пользователя справа, сообщение от Riley слева со статусом «Просмотрено» и действиями «Ответить» и «Копировать», а также системное уведомление о том, что Riley присоединился](/assets/fluidui/reference/message-light.webp?theme=light)
---
[Пузырь сообщения](/experimental/fluidui/reference/components/bubble/)
![Пузырь полученного сообщения «Обед в полдень» и пузырь отправленного сообщения справа с реакцией «Нравится» и счётчиком 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Пузырь полученного сообщения «Обед в полдень» и пузырь отправленного сообщения справа с реакцией «Нравится» и счётчиком 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[Редактор сообщения](/experimental/fluidui/reference/components/composer/)
![Поле сообщения с заполнителем «Напишите ответ», подсказкой о Enter и Shift+Enter и кнопкой «Отправить»; ниже расположена строка состояния](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Поле сообщения с заполнителем «Напишите ответ», подсказкой о Enter и Shift+Enter и кнопкой «Отправить»; ниже расположена строка состояния](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[Поле запроса](/experimental/fluidui/reference/components/prompt-input/)
![Многострочное поле запроса с заполнителем «Попросите ассистента что-нибудь изменить», подсказкой внизу и кнопкой «Отправить»; ниже расположена строка состояния](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Многострочное поле запроса с заполнителем «Попросите ассистента что-нибудь изменить», подсказкой внизу и кнопкой «Отправить»; ниже расположена строка состояния](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[Вложение](/experimental/fluidui/reference/components/attachment/)
![Три элемента файлов: загрузка report.pdf завершена, рядом есть кнопка удаления; design-assets.zip загружен на 60 процентов; contract.docx находится в состоянии ошибки](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![Три элемента файлов: загрузка report.pdf завершена, рядом есть кнопка удаления; design-assets.zip загружен на 60 процентов; contract.docx находится в состоянии ошибки](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[Маркер](/experimental/fluidui/reference/components/marker/)
![Маркер «Сегодня» над сообщением, а под ним — маркер «Непрочитанные сообщения» с примечанием о том, что здесь начинается новая активность](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![Маркер «Сегодня» над сообщением, а под ним — маркер «Непрочитанные сообщения» с примечанием о том, что здесь начинается новая активность](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[Рассуждение](/experimental/fluidui/reference/components/reasoning/)
![Две строки рассуждений: раскрытая строка «Мысль» с двумя абзацами Markdown и всё ещё выполняющаяся строка «Обдумывание»](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![Две строки рассуждений: раскрытая строка «Мысль» с двумя абзацами Markdown и всё ещё выполняющаяся строка «Обдумывание»](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[Вызов инструмента](/experimental/fluidui/reference/components/tool-call/)
![Четыре строки вызовов инструментов: завершённое чтение, открытое редактирование с цветовым выделением различий, выполняющаяся команда Bash и завершившаяся ошибкой команда Bash](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![Четыре строки вызовов инструментов: завершённое чтение, открытое редактирование с цветовым выделением различий, выполняющаяся команда Bash и завершившаяся ошибкой команда Bash](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[Рабочая группа](/experimental/fluidui/reference/components/work-group/)
![Свёрнутая рабочая группа с текстом «Выполнено команд: 2; прочитано файлов: 2», над открытой выполняющейся группой, в которой показаны завершённое чтение и выполняющаяся команда go test](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![Свёрнутая рабочая группа с текстом «Выполнено команд: 2; прочитано файлов: 2», над открытой выполняющейся группой, в которой показаны завершённое чтение и выполняющаяся команда go test](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[Список задач](/experimental/fluidui/reference/components/task-list/)
![Список из четырёх этапов: первый отмечен как завершённый, второй — как выполняющийся, ещё два ожидают выполнения](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![Список из четырёх этапов: первый отмечен как завершённый, второй — как выполняющийся, ещё два ожидают выполнения](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[Карточка плана](/experimental/fluidui/reference/components/plan-card/)
![Карточка плана с заголовком, тремя пронумерованными этапами, кнопкой меню в заголовке и кнопками «Продолжить планирование» и «Реализовать план»; ниже расположена строка состояния](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![Карточка плана с заголовком, тремя пронумерованными этапами, кнопкой меню в заголовке и кнопками «Продолжить планирование» и «Реализовать план»; ниже расположена строка состояния](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[Запрос подтверждения](/experimental/fluidui/reference/components/approval-request/)
![Карточка запроса подтверждения команды: команда go test набрана моноширинным шрифтом, указана причина, а в строке «Ожидание подтверждения» расположены кнопки «Отклонить» и «Подтвердить» и меню «Ещё»; ниже находится строка состояния](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![Карточка запроса подтверждения команды: команда go test набрана моноширинным шрифтом, указана причина, а в строке «Ожидание подтверждения» расположены кнопки «Отклонить» и «Подтвердить» и меню «Ещё»; ниже находится строка состояния](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[Опросник](/experimental/fluidui/reference/components/questionnaire/)
![Опросник с первым вопросом «Выберите рабочее пространство», вариантами «Личное» и «Командное», индикатором выполнения, кнопками «Назад» и «Продолжить» и строкой состояния ниже](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![Опросник с первым вопросом «Выберите рабочее пространство», вариантами «Личное» и «Командное», индикатором выполнения, кнопками «Назад» и «Продолжить» и строкой состояния ниже](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
