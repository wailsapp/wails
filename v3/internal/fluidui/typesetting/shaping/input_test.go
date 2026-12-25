package shaping

import (
	"os"
	"reflect"
	"testing"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/di"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/language"
	tu "github.com/wailsapp/wails/v3/internal/fluidui/typesetting/testutils"
)

func Test_ignoreFaceChange(t *testing.T) {
	tests := []struct {
		args rune
		want bool
	}{
		{' ', true},
		{'a', false},
		{'\n', true},
		{'\r', true},
		{'\f', true},
		{'\ufe01', true},
		{'\ufe02', true},
		{'\U000E0100', true},
		{'\u06DD', false},
		{'\u200f', true},
	}
	for _, tt := range tests {
		if got := ignoreFaceChange(tt.args); got != tt.want {
			t.Errorf("ignoreFaceChange() = %v, want %v", got, tt.want)
		}
	}
}

// support any rune
type universalCmap struct{ font.Cmap }

func (universalCmap) Lookup(rune) (font.GID, bool) { return 0, true }

type upperCmap struct{ font.Cmap }

func (upperCmap) Lookup(r rune) (font.GID, bool) {
	return 0, unicode.IsUpper(r)
}

type lowerCmap struct{ font.Cmap }

func (lowerCmap) Lookup(r rune) (font.GID, bool) {
	return 0, unicode.IsLower(r)
}

func loadOpentypeFont(t testing.TB, filename string) *font.Face {
	file, err := os.Open(filename)
	if err != nil {
		t.Fatalf("opening font file: %s", err)
	}
	face, err := font.ParseTTF(file)
	if err != nil {
		t.Fatalf("parsing font file %s: %s", filename, err)
	}
	return face
}

func TestSplitByFontGlyphs(t *testing.T) {
	type args struct {
		input          Input
		availableFaces []*font.Face
	}

	universalFont := font.NewFace(&font.Font{Cmap: universalCmap{}})
	lowerFont := font.NewFace(&font.Font{Cmap: lowerCmap{}})
	upperFont := font.NewFace(&font.Font{Cmap: upperCmap{}})

	latinFont := loadOpentypeFont(t, "../font/testdata/Roboto-Regular.ttf")
	arabicFont := loadOpentypeFont(t, "../font/testdata/Amiri-Regular.ttf")
	englishArabic := []rune("Hello " + "تثذرزسشص" + "world" + "لمنهويء")

	tests := []struct {
		name string
		args args
		want []Input
	}{
		{
			"no font change",
			args{
				input: Input{
					Text:     []rune("a simple text"),
					RunStart: 0, RunEnd: len("a simple text"),
				},
				availableFaces: []*font.Face{universalFont},
			},
			[]Input{
				{
					Text:     []rune("a simple text"),
					RunStart: 0, RunEnd: len("a simple text"),
					Face: universalFont,
				},
			},
		},
		{
			"one change no spaces",
			args{
				input: Input{
					Text:     []rune("aaaAAA"),
					RunStart: 0, RunEnd: len("aaaAAA"),
				},
				availableFaces: []*font.Face{lowerFont, upperFont},
			},
			[]Input{
				{
					Text:     []rune("aaaAAA"),
					RunStart: 0, RunEnd: 3,
					Face: lowerFont,
				},
				{
					Text:     []rune("aaaAAA"),
					RunStart: 3, RunEnd: 6,
					Face: upperFont,
				},
			},
		},
		{
			"one change with spaces",
			args{
				input: Input{
					Text:     []rune("aaa AAA "),
					RunStart: 0, RunEnd: len("aaa AAA "),
				},
				availableFaces: []*font.Face{lowerFont, upperFont},
			},
			[]Input{
				{
					Text:     []rune("aaa AAA "),
					RunStart: 0, RunEnd: 4,
					Face: lowerFont,
				},
				{
					Text:     []rune("aaa AAA "),
					RunStart: 4, RunEnd: 8,
					Face: upperFont,
				},
			},
		},
		{
			"no font matched 1",
			args{
				input: Input{
					Text:     []rune("__"),
					RunStart: 0, RunEnd: len("__"),
				},
				availableFaces: []*font.Face{lowerFont, upperFont},
			},
			[]Input{
				{
					Text:     []rune("__"),
					RunStart: 0, RunEnd: 2,
					Face: lowerFont,
				},
			},
		},
		{
			"no font matched 2",
			args{
				input: Input{
					Text:     []rune("__"),
					RunStart: 0, RunEnd: len("__"),
				},
				availableFaces: []*font.Face{upperFont, lowerFont},
			},
			[]Input{
				{
					Text:     []rune("__"),
					RunStart: 0, RunEnd: 2,
					Face: upperFont,
				},
			},
		},
		{
			"mixed english arabic",
			args{
				input: Input{
					Text:     englishArabic,
					RunStart: 0, RunEnd: len(englishArabic),
				},
				availableFaces: []*font.Face{latinFont, arabicFont},
			},
			[]Input{
				{
					Text:     englishArabic,
					RunStart: 0, RunEnd: 6,
					Face: latinFont,
				},
				{
					Text:     englishArabic,
					RunStart: 6, RunEnd: 14,
					Face: arabicFont,
				},
				{
					Text:     englishArabic,
					RunStart: 14, RunEnd: 19,
					Face: latinFont,
				},
				{
					Text:     englishArabic,
					RunStart: 19, RunEnd: 26,
					Face: arabicFont,
				},
			},
		},
		{
			"no change on starting space",
			args{
				input: Input{
					Text:     []rune(" غير الأحلام"),
					RunStart: 0, RunEnd: len([]rune(" غير الأحلام")),
				},
				availableFaces: []*font.Face{latinFont, arabicFont},
			},
			[]Input{
				{
					Text:     []rune(" غير الأحلام"),
					RunStart: 0, RunEnd: len([]rune(" غير الأحلام")),
					Face: arabicFont,
				},
			},
		},
		{
			"entirely whitespace",
			args{
				input: Input{
					Text:     []rune("   "),
					RunStart: 0, RunEnd: 3,
				},
				availableFaces: []*font.Face{latinFont, arabicFont},
			},
			[]Input{
				{
					Text:     []rune("   "),
					RunStart: 0, RunEnd: 3,
					Face: latinFont,
				},
			},
		},
		{
			"no change on ending space",
			args{
				input: Input{
					Text:     []rune(" غير الأحلام "),
					RunStart: 0, RunEnd: len([]rune(" غير الأحلام ")),
				},
				availableFaces: []*font.Face{latinFont, arabicFont},
			},
			[]Input{
				{
					Text:     []rune(" غير الأحلام "),
					RunStart: 0, RunEnd: len([]rune(" غير الأحلام ")),
					Face: arabicFont,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SplitByFontGlyphs(tt.args.input, tt.args.availableFaces); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitByFontGlyphs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSplitBidi(t *testing.T) {
	ltrSource := []rune("The quick brown fox jumps over the lazy dog.")
	rtlSource := []rune("الحب سماء لا تمط غير الأحلام")
	bidiSource := []rune("The quick سماء שלום لا fox تمط שלום غير the lazy dog.")
	bidi2Source := []rune("الحب سماء brown привет fox تمط jumps привет over غير الأحلام")
	type run struct {
		start, end int
		dir        di.Direction
	}
	for _, test := range []struct {
		text             []rune
		defaultDirection di.Direction
		expectedRuns     []run
	}{
		{
			text:             ltrSource,
			defaultDirection: di.DirectionLTR,
			expectedRuns: []run{
				{0, len(ltrSource), di.DirectionLTR},
			},
		},
		{
			text:             ltrSource,
			defaultDirection: di.DirectionTTB,
			expectedRuns: []run{
				{0, len(ltrSource), di.DirectionTTB},
			},
		},
		{
			text:             ltrSource,
			defaultDirection: di.DirectionRTL,
			expectedRuns: []run{
				{0, len(ltrSource) - 1, di.DirectionLTR},
				{len(ltrSource) - 1, len(ltrSource), di.DirectionRTL},
			},
		},
		{
			text:             ltrSource,
			defaultDirection: di.DirectionBTT,
			expectedRuns: []run{
				{0, len(ltrSource) - 1, di.DirectionTTB},
				{len(ltrSource) - 1, len(ltrSource), di.DirectionBTT},
			},
		},
		{
			text:             rtlSource,
			defaultDirection: di.DirectionRTL,
			expectedRuns: []run{
				{0, len(rtlSource), di.DirectionRTL},
			},
		},
		{
			text:             rtlSource,
			defaultDirection: di.DirectionBTT,
			expectedRuns: []run{
				{0, len(rtlSource), di.DirectionBTT},
			},
		},
		{
			text:             bidiSource,
			defaultDirection: di.DirectionLTR,
			expectedRuns: []run{
				// spaces are assigned to LTR runs
				{0, 10, di.DirectionLTR},
				{10, 22, di.DirectionRTL},
				{22, 27, di.DirectionLTR},
				{27, 39, di.DirectionRTL},
				{39, 53, di.DirectionLTR},
			},
		},
		{
			text:             bidi2Source,
			defaultDirection: di.DirectionLTR,
			// spaces are assigned to LTR runs
			expectedRuns: []run{
				{0, 9, di.DirectionRTL},
				{9, 27, di.DirectionLTR},
				{27, 30, di.DirectionRTL},
				{30, 49, di.DirectionLTR},
				{49, 60, di.DirectionRTL},
			},
		},
		// spaces create a new run
		{
			text:             []rune("ااب   "),
			defaultDirection: di.DirectionLTR,
			expectedRuns: []run{
				{0, 3, di.DirectionRTL},
				{3, 6, di.DirectionLTR},
			},
		},
	} {
		var seg Segmenter
		seg.splitByBidi(Input{Text: test.text, RunEnd: len(test.text), Direction: test.defaultDirection})
		tu.AssertC(t, len(seg.output) == len(test.expectedRuns), string(test.text))
		for i, run := range test.expectedRuns {
			got := seg.output[i]
			tu.Assert(t, got.RunStart == run.start)
			tu.Assert(t, got.RunEnd == run.end)
			tu.Assert(t, got.Direction == run.dir)
		}
	}
}

func TestSplitScript(t *testing.T) {
	ltrSource := []rune("The quick brown fox jumps over the lazy dog.")
	rtlSource := []rune("الحب سماء لا تمط غير الأحلام")
	mixedLTRSource := []rune("The quick привет")
	mixedRTLSource := []rune("تمط שלום غي")
	commonSource := []rune("()[](][ gamma") // Common at first
	commonSource2 := []rune("gamma (Γ) est une lettre")
	commonSource3 := []rune("gamma (Γ [п] Γ) est une lettre") // nested delimiters
	withInherited := []rune("لمّا")
	type run struct {
		start, end int
		script     language.Script
	}
	for _, test := range []struct {
		text         []rune
		expectedRuns []run
	}{
		{ltrSource, []run{
			{0, len(ltrSource), language.Latin},
		}},
		{rtlSource, []run{
			{0, len(rtlSource), language.Arabic},
		}},
		{mixedLTRSource, []run{
			{0, 10, language.Latin},
			{10, 16, language.Cyrillic},
		}},
		{mixedRTLSource, []run{
			{0, 4, language.Arabic},
			{4, 9, language.Hebrew},
			{9, 11, language.Arabic},
		}},
		{commonSource, []run{
			{0, 13, language.Latin},
		}},
		{commonSource2, []run{
			{0, 7, language.Latin},
			{7, 8, language.Greek},
			{8, 24, language.Latin},
		}},
		{commonSource3, []run{
			{0, 7, language.Latin},
			{7, 10, language.Greek},
			{10, 11, language.Cyrillic},
			{11, 14, language.Greek},
			{14, 30, language.Latin},
		}},
		{withInherited, []run{
			{0, 4, language.Arabic},
		}},
	} {
		var seg Segmenter
		seg.splitByBidi(Input{Text: test.text, RunEnd: len(test.text), Direction: di.DirectionLTR})
		tu.Assert(t, len(seg.output) == 1)
		seg.input, seg.output = seg.output, seg.input

		seg.splitByScript()
		tu.Assert(t, len(seg.output) == len(test.expectedRuns))
		for i, run := range test.expectedRuns {
			got := seg.output[i]
			tu.Assert(t, got.RunStart == run.start)
			tu.Assert(t, got.RunEnd == run.end)
			tu.Assert(t, got.Script == run.script)
		}
	}

	// Verifies that Arabic diacritics (which usually have
	// script 'Inherited') are correctly clustered with their base Arabic letters,
	// rather than being split into a separate shaping run.
	for _, test := range []struct {
		text         []rune
		expectedRuns []run
	}{
		{
			// Arabic Letter + Diacritic
			// \u0628 => BEH
			// \u0650 => KASRA (Diacritic)
			[]rune{'\u0628', '\u0650'},
			[]run{{0, 2, language.Arabic}},
		},
		{
			// Arabic Word with Multiple Diacritics
			[]rune{
				'\u0628', // BEH
				'\u0650', // KASRA
				'\u0633', // SEEN
				'\u0652', // SUKUN
				'\u0645', // MEEM
				'\u0650', // KASRA
			},
			[]run{{0, 6, language.Arabic}},
		},
		{
			// Mixed Script (CONTROL Case) #1
			// Arabic Letter + Latin Letter
			// THESE MUST SPLIT TO 2.
			[]rune{'\u0628', 'A'},
			[]run{
				{0, 1, language.Arabic},
				{1, 2, language.Latin},
			},
		},
		{
			// Mixed Script (CONTROL Case) #2
			// Arabic Letter + Diacritic + Diacritic + Latin Letter + Arabic Letter + Diacritic
			// THESE MUST SPLIT TO 3.
			[]rune{'\u0628', '\u0651', '\u0650', 'A', '\u0628', '\u0650'},
			[]run{
				{0, 3, language.Arabic},
				{3, 4, language.Latin},
				{4, 6, language.Arabic},
			},
		},
		{
			// Mixed Script (A little 'stress' test)
			// Latin 's' + Arabic Kasra + Latin 'r' + Arabic Fatha
			// this is technically valid unicode!
			// the diacritics should inherit "Latin"
			[]rune{'s', '\u0651', '\u0650', 'r', '\u064E'},
			[]run{{0, 5, language.Latin}},
		},
	} {
		var seg Segmenter
		seg.splitByBidi(Input{Text: test.text, RunEnd: len(test.text), Direction: di.DirectionLTR})
		seg.input, seg.output = seg.output, seg.input

		seg.splitByScript()
		tu.Assert(t, len(seg.output) == len(test.expectedRuns))
		for i, run := range test.expectedRuns {
			got := seg.output[i]
			tu.Assert(t, got.RunStart == run.start)
			tu.Assert(t, got.RunEnd == run.end)
			tu.Assert(t, got.Script == run.script)
		}
	}
}

func TestSplitVertOrientation(t *testing.T) {
	type run struct {
		start, end int
		sideways   bool
	}
	for _, test := range []struct {
		text         []rune
		expectedRuns []run
	}{
		{
			[]rune("A regular latin sentence."),
			[]run{
				{0, 25, true},
			},
		},
		{
			[]rune("ごさざしじすずせぜそぞただちぢっつづてでとどなにぬねのはばぱひびぴふぶぷへべぺほぼぽまみ"),
			[]run{
				{0, 44, false}, // Hiragana is upright
			},
		},
		{
			[]rune("ごさざ.しじす;ずせ"),
			[]run{
				{0, 10, false}, // Hiragana is upright
			},
		},
		{
			[]rune("もつ青いそら…"),
			[]run{
				{0, 2, false}, // Hiragana is upright
				{2, 3, false},
				{3, 7, false}, // Hiragana is upright
			},
		},
	} {
		var seg Segmenter
		seg.input = []Input{{Text: test.text, RunEnd: len(test.text), Direction: di.DirectionTTB}}

		seg.splitByScript()
		seg.input, seg.output = seg.output, seg.input
		seg.output = seg.output[:0]
		seg.splitByVertOrientation()
		tu.Assert(t, len(seg.output) == len(test.expectedRuns))
		for i, run := range test.expectedRuns {
			got := seg.output[i]
			tu.Assert(t, got.RunStart == run.start)
			tu.Assert(t, got.RunEnd == run.end)
			tu.Assert(t, got.Direction.HasVerticalOrientation())
			tu.Assert(t, got.Direction.IsSideways() == run.sideways)
		}
	}
}

func TestSplit(t *testing.T) {
	latinFont := loadOpentypeFont(t, "../font/testdata/Roboto-Regular.ttf")
	arabicFont := loadOpentypeFont(t, "../font/testdata/Amiri-Regular.ttf")
	fm := fixedFontmap{latinFont, arabicFont}

	sideways, upright := di.DirectionTTB, di.DirectionTTB
	sideways.SetSideways(true)
	upright.SetSideways(false)

	var seg Segmenter

	type run struct {
		start, end int
		dir        di.Direction
		script     language.Script
		lang       language.Language
		face       *font.Face
	}
	for _, test := range []struct {
		text         string
		dir          di.Direction
		expectedRuns []run
	}{
		{
			"",
			di.DirectionLTR,
			[]run{{0, 0, di.DirectionLTR, language.Common, "fr", nil}},
		},
		{ // make sure we dont crash
			"\n",
			di.DirectionLTR,
			[]run{{0, 1, di.DirectionLTR, language.Common, "fr", latinFont}},
		},
		{
			"The quick brown fox jumps over the lazy dog.",
			di.DirectionLTR,
			[]run{{0, 44, di.DirectionLTR, language.Latin, "fr", latinFont}},
		},
		{
			"الحب سماء لا تمط غير الأحلام",
			di.DirectionLTR,
			[]run{{0, 28, di.DirectionRTL, language.Arabic, "ar", arabicFont}},
		},
		{
			"The quick سماء שלום لا fox تمط שלום غير the lazy dog.",
			di.DirectionLTR,
			[]run{
				{0, 10, di.DirectionLTR, language.Latin, "fr", latinFont},
				{10, 15, di.DirectionRTL, language.Arabic, "ar", arabicFont},
				{15, 20, di.DirectionRTL, language.Hebrew, "he", latinFont},
				{20, 22, di.DirectionRTL, language.Arabic, "ar", arabicFont},
				{22, 27, di.DirectionLTR, language.Latin, "fr", latinFont},
				{27, 31, di.DirectionRTL, language.Arabic, "ar", arabicFont},
				{31, 36, di.DirectionRTL, language.Hebrew, "he", latinFont},
				{36, 39, di.DirectionRTL, language.Arabic, "ar", arabicFont},
				{39, 53, di.DirectionLTR, language.Latin, "fr", latinFont},
			},
		},
		{
			"الحب سماء brown привет fox تمط jumps привет over غير الأحلام",
			di.DirectionLTR,
			[]run{
				{0, 9, di.DirectionRTL, language.Arabic, "ar", arabicFont},
				{9, 16, di.DirectionLTR, language.Latin, "fr", latinFont},
				{16, 23, di.DirectionLTR, language.Cyrillic, "ru", latinFont},
				{23, 27, di.DirectionLTR, language.Latin, "fr", latinFont},
				{27, 30, di.DirectionRTL, language.Arabic, "ar", arabicFont},
				{30, 37, di.DirectionLTR, language.Latin, "fr", latinFont},
				{37, 44, di.DirectionLTR, language.Cyrillic, "ru", latinFont},
				{44, 49, di.DirectionLTR, language.Latin, "fr", latinFont},
				{49, 60, di.DirectionRTL, language.Arabic, "ar", arabicFont},
			},
		},
		// vertical text
		{
			"A french word",
			di.DirectionTTB,
			[]run{
				{0, 13, sideways, language.Latin, "fr", latinFont},
			},
		},
		{
			"A french word",
			upright,
			[]run{
				{0, 13, upright, language.Latin, "fr", latinFont},
			},
		},
		{
			"with upright \uff21\uff22\uff23",
			di.DirectionTTB,
			[]run{
				{0, 13, sideways, language.Latin, "fr", latinFont},
				{13, 16, upright, language.Latin, "fr", latinFont},
			},
		},
		{
			"ᠬᠦᠮᠦᠨ ᠪᠦ",
			di.DirectionTTB,
			[]run{
				{0, 8, sideways, language.Mongolian, "mn", latinFont},
			},
		},
		{
			"\u200fabc", // the mark should not trigger a face change, even "across" different directions/scripts
			di.DirectionLTR,
			[]run{
				{0, 1, di.DirectionRTL, language.Common, "fr", latinFont},
				{1, 4, di.DirectionLTR, language.Latin, "fr", latinFont},
			},
		},
		{
			"a\u200fabc", // the mark should not trigger a face change, even "across" different directions/scripts
			di.DirectionLTR,
			[]run{
				{0, 1, di.DirectionLTR, language.Latin, "fr", latinFont},
				{1, 2, di.DirectionRTL, language.Common, "fr", latinFont},
				{2, 5, di.DirectionLTR, language.Latin, "fr", latinFont},
			},
		},
	} {
		runs := seg.Split(Input{
			Text:      []rune(test.text),
			RunEnd:    len([]rune(test.text)),
			Direction: test.dir,

			Size:     10,
			Language: "fr",
		}, fm)
		tu.Assert(t, len(runs) == len(test.expectedRuns))
		for i, run := range test.expectedRuns {
			got := runs[i]
			tu.Assert(t, got.RunStart == run.start)
			tu.Assert(t, got.RunEnd == run.end)
			tu.Assert(t, got.Direction == run.dir)
			tu.Assert(t, got.Script == run.script)
			tu.Assert(t, got.Face == run.face)
			tu.Assert(t, got.Language == run.lang)
			// check that input properties are properly copied
			tu.Assert(t, got.Size == 10)
		}

		// check that spliting a "middle" text slice is supported
		runs = seg.Split(Input{
			Text:      []rune("DUMMY" + test.text + "DUMMY"),
			RunStart:  5,
			RunEnd:    5 + len([]rune(test.text)),
			Direction: test.dir,
		}, fm)
		tu.Assert(t, len(runs) == len(test.expectedRuns))
		for i, run := range test.expectedRuns {
			got := runs[i]
			tu.Assert(t, got.RunStart == 5+run.start)
			tu.Assert(t, got.RunEnd == 5+run.end)
			tu.Assert(t, got.Direction == run.dir)
			tu.Assert(t, got.Script == run.script)
			tu.Assert(t, got.Face == run.face)
		}
	}

	// unknown language are preserved
	inputs := seg.Split(Input{
		Text:     []rune("abc"),
		RunEnd:   len([]rune("abc")),
		Language: "xxxx", // unknown
	}, fm)
	tu.Assert(t, len(inputs) == 1)
	tu.Assert(t, inputs[0].Language == "xxxx")

	// empty language are resolved
	inputs = seg.Split(Input{
		Text:     []rune("سماء"),
		RunEnd:   len([]rune("سماء")),
		Language: "", // empty
	}, fm)
	tu.Assert(t, len(inputs) == 1)
	tu.Assert(t, inputs[0].Language == "ar")
}

func TestIssue127(t *testing.T) {
	// regression test for https://github.com/wailsapp/wails/v3/internal/fluidui/typesetting/issues/127
	str := []rune("لمّا")
	input := Input{
		Text:      str,
		RunStart:  0,
		RunEnd:    len(str),
		Direction: di.DirectionRTL,
		Language:  language.NewLanguage("ar"),
	}

	inputs := (&Segmenter{}).Split(input, fixedFontmap{benchArFace})
	// make sure Inherited script does no create a new run
	tu.Assert(t, len(inputs) == 1)
}

func Test_enforceLang(t *testing.T) {
	tests := []struct {
		lang language.LangID
		s    language.Script
		want language.LangID
	}{
		{language.LangFr, language.Latin, language.LangFr},
		{language.LangFr, language.Hangul, language.LangKo},
		{language.LangKo, language.Hangul, language.LangKo},
		{language.LangJa, language.Hiragana, language.LangJa},
		{language.LangEn, language.Arabic, language.LangAr},
		{language.LangEn, language.Bopomofo, language.LangEn},
	}
	for _, tt := range tests {
		if got := enforceLang(tt.lang, tt.s); got != tt.want {
			t.Errorf("enforceLang() = %v, want %v", got, tt.want)
		}
	}
}

func TestSimpleLTRScriptMatchesSegmentation(t *testing.T) {
	var seg Segmenter
	check := func(label string) {
		t.Helper()
		// Keep other scripts outside the selected range.
		runes := []rune("م" + label + "水")
		in := Input{Text: runes, RunStart: 1, RunEnd: len(runes) - 1, Direction: di.DirectionLTR}
		script, ok := simpleLTRScript(in)
		seg.reset()
		seg.splitByBidi(in)
		seg.input, seg.output = seg.output, seg.input
		seg.splitByScript()
		if !ok || len(seg.output) != 1 || seg.output[0].Direction != in.Direction || seg.output[0].Script != script {
			t.Fatalf("inconsistent script for %q: %v, %v", label, script, seg.output)
		}
	}
	for r := ' '; r <= '~'; r++ {
		check(string(r))
		check("123 (" + string(r) + ")…")
		check("A" + string(r) + "z")
	}
	for _, label := range []string{"", "A\nB", "A\u0301", "1\u202e2", "A ال", "😀"} {
		runes := []rune(label)
		if _, ok := simpleLTRScript(Input{Text: runes, RunEnd: len(runes), Direction: di.DirectionLTR}); ok {
			t.Errorf("skipped segmentation for %q", label)
		}
	}
	for _, d := range []di.Direction{di.DirectionRTL, di.DirectionTTB} {
		if _, ok := simpleLTRScript(Input{Text: []rune("a"), RunEnd: 1, Direction: d}); ok {
			t.Errorf("skipped segmentation for direction %v", d)
		}
	}
}
