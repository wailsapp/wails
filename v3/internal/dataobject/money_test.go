package dataobject

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMoneyIsWrittenInItsCurrencyAndLocale(t *testing.T) {
	cases := []struct {
		amount           float64
		currency, locale string
		want             string
	}{
		{82.6, "", "", "£82.60"},
		{2175.4, "GBP", "", "£2,175.40"},
		{-5, "GBP", "", "-£5.00"},
		{0, "GBP", "", "£0.00"},
		{1234.5, "JPY", "", "¥1,235"},
		{1234.5, "EUR", "", "€1,234.50"},
		{1234.5, "EUR", "de-DE", "1.234,50 €"},
		{1234.5, "EUR", "fr-FR", "1 234,50 €"},
		{1234.5, "EUR", "nl-NL", "€ 1.234,50"},
		{1234.5, "EUR", "de-AT", "€ 1 234,50"},
		{1234.5, "CHF", "de-CH", "CHF 1'234.50"},
		{1234567, "INR", "en-IN", "₹12,34,567.00"},
		{1234, "EUR", "es-ES", "1234,00 €"},
		{12345, "EUR", "es-ES", "12.345,00 €"},
		{1234.5, "SEK", "sv-SE", "1 234,50 SEK"},
		{1234.5, "CHF", "", "CHF 1,234.50"},
		{-1234.5, "EUR", "de-DE", "-1.234,50 €"},
	}
	for _, c := range cases {
		if got := FormatMoney(c.amount, c.currency, "", c.locale); got != c.want {
			t.Errorf("FormatMoney(%v, %q, %q) = %q, want %q", c.amount, c.currency, c.locale, got, c.want)
		}
	}
	if got := FormatMoney(10, "GBP", "GBP ", ""); got != "GBP 10.00" {
		t.Errorf("a column's own symbol: %q", got)
	}
}

func TestMoneyRoundsHalvesAwayFromZeroToItsMinorUnit(t *testing.T) {
	cases := []struct {
		amount   float64
		currency string
		want     float64
	}{
		{2.675, "GBP", 2.68}, {-2.675, "GBP", -2.68}, {82.6, "GBP", 82.6}, {0.125, "", 0.13},
		{1234.5, "JPY", 1235}, {1.005, "EUR", 1.01}, {19.999, "USD", 20},
	}
	for _, c := range cases {
		if got := RoundMoney(c.amount, c.currency); got != c.want {
			t.Errorf("RoundMoney(%v, %q) = %v, want %v", c.amount, c.currency, got, c.want)
		}
	}
}

// A half is a half in the digits an amount has: 1.004999999 is not one, and a sum that
// carries binary noise, as 3 × 0.895 does, rounds as the sum people work out.
func TestMoneyRoundsTheHalfItIsGivenAndNoOther(t *testing.T) {
	cases := []struct {
		amount   float64
		currency string
		want     float64
	}{
		{1.004999999, "GBP", 1}, {-1.004999999, "GBP", -1}, {2.675, "GBP", 2.68}, {3 * 0.895, "GBP", 2.69},
		{0.335 * 3, "EUR", 1.01}, {1234.4999, "JPY", 1234},
		{10000000.00499996, "GBP", 10000000}, {10000000.005, "GBP", 10000000.01},
	}
	for _, c := range cases {
		if got := RoundMoney(c.amount, c.currency); got != c.want {
			t.Errorf("RoundMoney(%v, %q) = %v, want %v", c.amount, c.currency, got, c.want)
		}
	}
	// A total added up line by line carries the noise of each addition, and rounds as
	// the total people work out: n lines of 1.005 are n × 1005 thousandths.
	total := 0.0
	for n := 1; n <= 999; n++ {
		total += 1.005
		if got, want := RoundMoney(total, "GBP"), float64((n*1005+5)/10)/100; got != want {
			t.Fatalf("%d lines of 1.005 total %v, which rounds to %v, want %v", n, total, got, want)
		}
	}
	if got := FormatNumber(1.004999999, 2, false, ""); got != "1.00" {
		t.Errorf("FormatNumber(1.004999999, 2) = %q, want 1.00", got)
	}
	if got := FormatNumber(1.15*3, 1, false, ""); got != "3.5" {
		t.Errorf("FormatNumber(1.15 × 3, 1) = %q, want 3.5", got)
	}
}

func TestNumbersAreReadAsTheyAreTypedInALocale(t *testing.T) {
	cases := []struct {
		text, locale string
		want         float64
		ok           bool
	}{
		{"1,234.50", "", 1234.5, true},
		{"£82.60", "", 82.6, true},
		{"(5.00)", "", -5, true},
		{"-£5", "", -5, true},
		{"1.234,50", "de-DE", 1234.5, true},
		{"1234,5", "de-DE", 1234.5, true},
		{"12.5", "de-DE", 12.5, true},
		{"1.234", "de-DE", 1234, true},
		{"1'234.50", "de-CH", 1234.5, true},
		{"1 234,50 €", "fr-FR", 1234.5, true},
		{"1234.5", "fr-FR", 1234.5, true},
		{"12,5", "", 12.5, true},
		{"1,234,567", "", 1234567, true},
		{"soon", "", 0, false},
		{"", "", 0, false},
		{"1.2.3", "", 0, false},
	}
	for _, c := range cases {
		got, ok := ParseNumber(c.text, c.locale)
		if ok != c.ok || ok && got != c.want {
			t.Errorf("ParseNumber(%q, %q) = %v, %v; want %v, %v", c.text, c.locale, got, ok, c.want, c.ok)
		}
	}
}

// A currency symbol or code leads or trails a number, and letters between its digits
// make it no number: 1e3 is not 13, nor 1e-3 minus 13.
func TestANumberWithLettersBetweenItsDigitsIsRefused(t *testing.T) {
	for _, text := range []string{"1e3", "1e-3", "1.5E+06", "5€50"} {
		if got, ok := ParseNumber(text, ""); ok {
			t.Errorf("ParseNumber(%q) = %v, want it refused", text, got)
		}
	}
	cases := []struct {
		text, locale string
		want         float64
	}{
		{"CHF 1'234.50", "de-CH", 1234.5}, {"5,00 €", "de-DE", 5}, {"12.50 EUR", "", 12.5}, {"EUR 12.50", "", 12.5},
		{"(5.00)", "", -5}, {"-£5", "", -5}, {"£-5", "", -5}, {"1 234,50 €", "fr-FR", 1234.5}, {"US$5", "", 5},
	}
	for _, c := range cases {
		if got, ok := ParseNumber(c.text, c.locale); !ok || got != c.want {
			t.Errorf("ParseNumber(%q, %q) = %v, %v; want %v", c.text, c.locale, got, ok, c.want)
		}
	}
}

// A number is read back as its locale writes it: in en-IN the groups before the last
// three digits are two digits, 12,34,567, and three-digit groups still read.
func TestANumberReadsBackAsItsLocaleGroupsIt(t *testing.T) {
	written := FormatNumber(1234567, 0, false, "en-IN")
	if got, ok := ParseNumber(written, "en-IN"); !ok || got != 1234567 {
		t.Errorf("ParseNumber(%q, en-IN) = %v, %v; want 1234567", written, got, ok)
	}
	cases := []struct {
		text, locale string
		want         float64
	}{
		{"1,23,456", "en-IN", 123456}, {"₹1,23,456.50", "en-IN", 123456.5}, {"1,234,567", "en-IN", 1234567},
		{"12,5", "en-IN", 12.5}, {"1,234,567", "", 1234567},
	}
	for _, c := range cases {
		if got, ok := ParseNumber(c.text, c.locale); !ok || got != c.want {
			t.Errorf("ParseNumber(%q, %q) = %v, %v; want %v", c.text, c.locale, got, ok, c.want)
		}
	}
	if got, ok := ParseNumber("1,23,456", ""); ok {
		t.Errorf("ParseNumber(1,23,456) in English = %v, want it refused", got)
	}
}

func TestATimeOfDayIsReadHoweverItIsTypedAndWrittenHHMM(t *testing.T) {
	cases := map[string]string{
		"09:30": "09:30", "9:30": "09:30", "0930": "09:30", "930": "09:30", "9.30": "09:30",
		"9:30pm": "21:30", "9.30 PM": "21:30", "9 am": "09:00", "12am": "00:00", "12 pm": "12:00",
		"17:00": "17:00", "24:00": "00:00", "9": "09:00", "09:30:15": "09:30",
	}
	for typed, want := range cases {
		if got, ok := ParseTimeOfDay(typed); !ok || got != want {
			t.Errorf("ParseTimeOfDay(%q) = %q, %v; want %q", typed, got, ok, want)
		}
	}
	for _, typed := range []string{"25:00", "9:60", "13pm", "soon", "", "9:3", "123456"} {
		if got, ok := ParseTimeOfDay(typed); ok {
			t.Errorf("ParseTimeOfDay(%q) = %q, want it refused", typed, got)
		}
	}
}

// A time of day's seconds are read before they are dropped: 09:30:00 and 09:30:15.250
// are half past nine, and 09:30:99 or 09:30:garbage no time at all.
func TestATimeOfDaysSecondsMustBeSeconds(t *testing.T) {
	for typed, want := range map[string]string{"09:30:00": "09:30", "09:30:15": "09:30", "09:30:15.250": "09:30", "9:30:15pm": "21:30"} {
		if got, ok := ParseTimeOfDay(typed); !ok || got != want {
			t.Errorf("ParseTimeOfDay(%q) = %q, %v; want %q", typed, got, ok, want)
		}
	}
	for _, typed := range []string{"09:30:garbage", "09:30:99", "09:30:5", "09:30:", "09:30:00:00:00", "09:30:00.x"} {
		if got, ok := ParseTimeOfDay(typed); ok {
			t.Errorf("ParseTimeOfDay(%q) = %q, want it refused", typed, got)
		}
	}
}

func TestMoneyAndTimeOfDayChangeNoGo(t *testing.T) {
	object := New("shift")
	object.Fields = []Field{
		{ID: "id", Name: "ID", Type: "string", Key: true},
		{ID: "pay", Name: "Pay", Type: TypeMoney, Currency: "EUR"},
		{ID: "starts", Name: "Starts", Type: TypeTimeOfDay, Default: "9am"},
	}
	shape, err := object.StructType()
	if err != nil {
		t.Fatal(err)
	}
	if got := shape.Field(1).Type; got != reflect.TypeFor[float64]() {
		t.Errorf("money is %v in Go", got)
	}
	if got := shape.Field(2).Type; got != reflect.TypeFor[string]() {
		t.Errorf("a time of day is %v in Go", got)
	}
	// A float64 made money, and a string made a time of day, is the build it was.
	before := New("shift")
	before.Fields = []Field{{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "pay", Name: "Pay", Type: "float64"}, {ID: "starts", Name: "Starts", Type: "string"}}
	built, _ := before.StructType()
	if diff := object.Diff(built); len(diff) != 0 {
		t.Errorf("the build is stale after a type became money: %v", diff)
	}
	if value, ok := object.Fields[2].DefaultAt(time.Now()); !ok || value != "09:00" {
		t.Errorf("a time of day's default is %v, %v", value, ok)
	}
	if value, ok := object.Fields[2].StampAt(time.Date(2026, 12, 24, 17, 5, 30, 0, time.UTC)); ok {
		t.Errorf("a field without onUpdate stamps %v", value)
	}
	stamped := object.Fields[2]
	stamped.OnUpdate = OnUpdateNow
	if value, ok := stamped.StampAt(time.Date(2026, 12, 24, 17, 5, 30, 0, time.UTC)); !ok || value != "17:05" {
		t.Errorf("a time of day stamped now is %v, %v", value, ok)
	}
}

func TestAMoneyFieldsCurrencyAndAnObjectsLocaleAreChecked(t *testing.T) {
	valid := func(change func(*Object)) error {
		object := New("invoice")
		object.Fields = []Field{{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "total", Name: "Total", Type: TypeMoney}}
		change(object)
		return object.Validate()
	}
	if err := valid(func(*Object) {}); err != nil {
		t.Errorf("a money field without a currency: %v", err)
	}
	cases := []struct {
		change func(*Object)
		want   string
	}{
		{func(o *Object) { o.Fields[1].Currency = "GPB" }, "did you mean GBP?"},
		{func(o *Object) { o.Fields[1].Currency = "gbp" }, "did you mean GBP?"},
		{func(o *Object) { o.Fields[1].Currency = "£" }, "did you mean GBP?"},
		{func(o *Object) { o.Fields[1].Type, o.Fields[1].Currency = "float64", "GBP" }, "currency is for a money field"},
		{func(o *Object) { o.Locale = "de_de" }, `is written "de-DE"`},
		{func(o *Object) { o.Locale = "xx-YY" }, "not a locale"},
		{func(o *Object) { o.Fields[1].Default = "lots" }, "not an amount of money"},
		{func(o *Object) { o.Fields[1].Type, o.Fields[1].Default = TypeTimeOfDay, "25:00" }, "not now or a time of day"},
	}
	for _, c := range cases {
		err := valid(c.change)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("got %v, want an error with %q", err, c.want)
		}
	}
	for _, ok := range []func(*Object){
		func(o *Object) { o.Fields[1].Currency = "EUR"; o.Locale = "de-DE" },
		func(o *Object) { o.Fields[1].Min = new(float64) },
		func(o *Object) { o.Fields[1].Default = "9.99" },
	} {
		if err := valid(ok); err != nil {
			t.Errorf("refused: %v", err)
		}
	}
}

func TestATimeOfDayNotWrittenHHMMIsRefused(t *testing.T) {
	field := Field{ID: "opens", Name: "Opens", Type: TypeTimeOfDay}
	if problem, rule := field.Problem("09:30"); problem != "" {
		t.Errorf("09:30 is refused: %s (%s)", problem, rule)
	}
	if problem, rule := field.Problem("half nine"); problem == "" || rule != RuleTimeOfDay {
		t.Errorf("half nine is not refused: %q %q", problem, rule)
	}
}

func TestAProjectsCurrencyIsItsFirstMoneyFields(t *testing.T) {
	plain := &Object{Fields: []Field{{ID: "qty", Name: "Qty", Type: "int"}}}
	euros := &Object{Locale: "fr-FR", Fields: []Field{{ID: "total", Name: "Total", Type: TypeMoney, Currency: "EUR"}}}
	pounds := &Object{Fields: []Field{{ID: "fee", Name: "Fee", Type: TypeMoney, Currency: "GBP"}}}
	if got := ProjectCurrency([]*Object{plain}); got != "" {
		t.Errorf("a project with no money has currency %q", got)
	}
	if got := ProjectCurrency([]*Object{plain, euros, pounds}); got != "EUR" {
		t.Errorf("ProjectCurrency = %q", got)
	}
	if got := ProjectLocale([]*Object{plain, euros}); got != "fr-FR" {
		t.Errorf("ProjectLocale = %q", got)
	}
}
