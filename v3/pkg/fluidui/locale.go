package fluidui

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// LocaleObserver lets composite controllers refresh their generated labels.
// The callback runs on the UI goroutine after the locale is installed.
type LocaleObserver interface{ LocaleChanged(Locale) }

// Locale supplies built-in wording and regional formats. Application labels are
// never translated implicitly. Unsupported languages use English wording while
// preserving the requested regional date and number formats.
type Locale struct {
	Tag          string
	FirstWeekday time.Weekday
	Hour24       bool
	tag          language.Tag
	lang, region string
	translations map[string]string
}

func NewLocale(name string) (Locale, error) {
	baseName, keywords, _ := strings.Cut(name, "@")
	tag, err := language.Parse(strings.ReplaceAll(baseName, "_", "-"))
	if err != nil {
		return Locale{}, err
	}
	for _, part := range strings.Split(keywords, ";") {
		key, value, ok := strings.Cut(part, "=")
		if ok && key == "rg" {
			var e error
			tag, e = tag.SetTypeForKey("rg", strings.ToLower(value))
			if e != nil {
				return Locale{}, e
			}
		}
	}
	base, _ := tag.Base()
	region, _ := tag.Region()
	if override := tag.TypeForKey("rg"); strings.HasSuffix(override, "zzzz") {
		if parsed, e := language.ParseRegion(strings.TrimSuffix(override, "zzzz")); e == nil {
			region = parsed
		}
	}
	l := Locale{Tag: tag.String(), tag: tag, lang: base.String(), region: region.String(), FirstWeekday: time.Monday, Hour24: true}
	switch l.region {
	case "US", "CA", "JP", "PH":
		l.FirstWeekday = time.Sunday
	}
	switch l.region {
	case "US", "PH", "AU", "NZ":
		l.Hour24 = false
	}
	return l, nil
}

// WithTranslations returns an independent catalogue override. Keys are stable
// message identifiers such as "previous-month", "next-month", "pick-date",
// "dates-selected", "no-results", "search-command", "command-search-label", "close", "loading", "chart", "chart-no-data" and "chart-series-summary".
func (l Locale) WithTranslations(values map[string]string) Locale {
	merged := make(map[string]string, len(l.translations)+len(values))
	for key, value := range l.translations {
		merged[key] = value
	}
	for key, value := range values {
		merged[key] = value
	}
	l.translations = merged
	return l
}
func (l Locale) Text(key string) string {
	if text, ok := l.translations[key]; ok {
		return text
	}
	if text, ok := localeMessages[l.lang][key]; ok {
		return text
	}
	if text, ok := localeMessages["en"][key]; ok {
		return text
	}
	return key
}
func (l Locale) Number(value any) string { return message.NewPrinter(l.tag).Sprint(value) }
func (l Locale) Date(value time.Time) string {
	switch l.region {
	case "US", "PH":
		return value.Format("01/02/2006")
	case "JP", "CN", "KR":
		return value.Format("2006/01/02")
	case "CA":
		return value.Format("2006-01-02")
	}
	if l.lang == "de" {
		return value.Format("02.01.2006")
	}
	return value.Format("02/01/2006")
}
func (l Locale) month(value time.Time) string {
	if l.lang == "ja" {
		return fmt.Sprintf("%d年%d月", value.Year(), value.Month())
	}
	names := localeMonths[l.lang]
	if names == nil {
		names = localeMonths["en"]
	}
	return fmt.Sprintf("%s %d", names[value.Month()-1], value.Year())
}
func (l Locale) weekday(value time.Weekday) string {
	names := localeWeekdays[l.lang]
	if names == nil {
		names = localeWeekdays["en"]
	}
	return names[value]
}

var defaultLocale, _ = NewLocale("en-US")

func (ui *UI) Locale() Locale {
	if ui.locale == nil {
		return defaultLocale
	}
	return *ui.locale
}

// SetLocale refreshes default calendar, date/time and search-control labels.
// Explicit formatter callbacks and custom labels keep their original behaviour.
func (ui *UI) SetLocale(locale Locale) {
	old := ui.Locale()
	ui.locale = &locale
	for _, w := range ui.widgets {
		ui.localizeWidget(w, old)
	}
}
func (ui *UI) localizeWidget(w *Widget, old Locale) {
	if ui.locale == nil {
		return
	}
	l := ui.Locale()
	if observer, ok := w.StateProvider.(LocaleObserver); ok {
		observer.LocaleChanged(l)
	}
	if w.Calendar != nil {
		w.Calendar.locale = &l
	}
	if w.DatePicker != nil {
		w.DatePicker.Calendar.locale = &l
	}
	if w.TimePicker != nil && !w.TimePicker.HourCycleExplicit && !w.TimePicker.Hour12 {
		w.TimePicker.locale = &l
		// Do not replace an in-progress draft when the preference changes.
		if ui.focused != w.ID {
			w.Text = ui.timePickerText(w.TimePicker)
		}
	}
	replace := func(value *string, key string) {
		if *value == "" || *value == old.Text(key) {
			*value = l.Text(key)
		}
	}
	if w.Command != nil {
		if w.Command.searchLabel == old.Text("command-search-label") {
			w.Command.searchLabel = l.Text("command-search-label")
		}
		replace(&w.Command.EmptyText, "no-results")
		replace(&w.Command.Placeholder, "search-command")
		if input := ui.byID[w.ID+"::input"]; input != nil {
			input.Placeholder = w.Command.Placeholder
		}
	}
	if w.Combobox != nil {
		replace(&w.Combobox.EmptyText, "no-results")
	}
	if parent := ui.byID[w.Parent]; parent != nil && parent.Kind == CarouselKind {
		if strings.HasSuffix(w.ID, "::previous") {
			replace(&w.Text, "previous-slide")
		}
		if strings.HasSuffix(w.ID, "::next") {
			replace(&w.Text, "next-slide")
		}
	}
	if strings.HasSuffix(w.ID, "::previous") && ui.byID[w.Parent] != nil && ui.byID[w.Parent].Calendar != nil {
		replace(&w.Text, "previous-month")
	}
	if strings.HasSuffix(w.ID, "::next") && ui.byID[w.Parent] != nil && ui.byID[w.Parent].Calendar != nil {
		replace(&w.Text, "next-month")
	}
}

var localeMessages = map[string]map[string]string{
	"en": {"command-search-label": "Search commands", "resize-panels": "Resize panels %s", "no-rows": "No rows", "no-matching-rows": "No match in %s rows", "rows-range": "%s–%s of %s", "matching-range": "%s–%s of %s matching (%s)", "rows-per-page": "%s / page", "previous-page": "Previous page", "next-page": "Next page", "previous-items": "Previous items", "next-items": "Next items", "previous-slide": "Previous slide", "next-slide": "Next slide", "previous-month": "Previous month", "next-month": "Next month", "pick-date": "Pick a date", "dates-selected": "%s dates selected", "no-results": "No results found.", "search-command": "Type a command or search...", "close": "Close", "loading": "Loading", "chart": "Chart", "chart-no-data": "No data", "chart-series-summary": "%s values from %s to %s", "terminal": "Terminal"},
	"fr": {"command-search-label": "Rechercher des commandes", "no-rows": "Aucune ligne", "no-matching-rows": "Aucun résultat sur %s lignes", "rows-range": "%s–%s sur %s", "matching-range": "%s–%s sur %s correspondances (%s)", "rows-per-page": "%s / page", "previous-page": "Page précédente", "next-page": "Page suivante", "previous-items": "Éléments précédents", "next-items": "Éléments suivants", "previous-slide": "Diapositive précédente", "next-slide": "Diapositive suivante", "previous-month": "Mois précédent", "next-month": "Mois suivant", "pick-date": "Choisir une date", "dates-selected": "%s dates sélectionnées", "no-results": "Aucun résultat.", "search-command": "Saisir une commande ou rechercher…", "close": "Fermer", "loading": "Chargement", "chart": "Graphique", "chart-no-data": "Aucune donnée", "chart-series-summary": "%s valeurs de %s à %s", "terminal": "Terminal"},
	"de": {"command-search-label": "Befehle suchen", "no-rows": "Keine Zeilen", "no-matching-rows": "Kein Treffer in %s Zeilen", "rows-range": "%s–%s von %s", "matching-range": "%s–%s von %s Treffern (%s)", "rows-per-page": "%s / Seite", "previous-page": "Vorherige Seite", "next-page": "Nächste Seite", "previous-items": "Vorherige Einträge", "next-items": "Nächste Einträge", "previous-slide": "Vorherige Folie", "next-slide": "Nächste Folie", "previous-month": "Vorheriger Monat", "next-month": "Nächster Monat", "pick-date": "Datum wählen", "dates-selected": "%s Daten ausgewählt", "no-results": "Keine Ergebnisse.", "search-command": "Befehl eingeben oder suchen…", "close": "Schließen", "loading": "Wird geladen", "chart": "Diagramm", "chart-no-data": "Keine Daten", "chart-series-summary": "%s Werte von %s bis %s", "terminal": "Terminal"},
	"es": {"command-search-label": "Buscar comandos", "no-rows": "Sin filas", "no-matching-rows": "Sin coincidencias en %s filas", "rows-range": "%s–%s de %s", "matching-range": "%s–%s de %s coincidencias (%s)", "rows-per-page": "%s / página", "previous-page": "Página anterior", "next-page": "Página siguiente", "previous-items": "Elementos anteriores", "next-items": "Elementos siguientes", "previous-slide": "Diapositiva anterior", "next-slide": "Diapositiva siguiente", "previous-month": "Mes anterior", "next-month": "Mes siguiente", "pick-date": "Elegir fecha", "dates-selected": "%s fechas seleccionadas", "no-results": "No se encontraron resultados.", "search-command": "Escribir un comando o buscar…", "close": "Cerrar", "loading": "Cargando", "chart": "Gráfico", "chart-no-data": "Sin datos", "chart-series-summary": "%s valores de %s a %s", "terminal": "Terminal"},
	"ja": {"command-search-label": "コマンドを検索", "no-rows": "行がありません", "no-matching-rows": "%s行に一致する結果はありません", "rows-range": "%s–%s / %s", "matching-range": "%s–%s / 一致%s件 (%s)", "rows-per-page": "%s / ページ", "previous-page": "前のページ", "next-page": "次のページ", "previous-items": "前の項目", "next-items": "次の項目", "previous-slide": "前のスライド", "next-slide": "次のスライド", "previous-month": "前の月", "next-month": "次の月", "pick-date": "日付を選択", "dates-selected": "%s件の日付を選択", "no-results": "結果が見つかりません。", "search-command": "コマンドを入力または検索…", "close": "閉じる", "loading": "読み込み中", "chart": "グラフ", "chart-no-data": "データがありません", "chart-series-summary": "%s件の値（%s〜%s）", "terminal": "ターミナル"},
}
var localeMonths = map[string][]string{
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	"de": {"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
	"es": {"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
}
var localeWeekdays = map[string][]string{
	"en": {"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}, "fr": {"di", "lu", "ma", "me", "je", "ve", "sa"}, "de": {"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}, "es": {"do", "lu", "ma", "mi", "ju", "vi", "sá"}, "ja": {"日", "月", "火", "水", "木", "金", "土"},
}
