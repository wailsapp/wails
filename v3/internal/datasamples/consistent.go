package datasamples

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/language"
)

const

// sampleRegionOption is the SampleColumnOptions key that carries the
// region (ISO 3166, "GB") a project's addresses and phones are in.
sampleRegionOption = "\x00region"

const

// defaultRegion is the region of a project with neither a locale nor
// a currency.
defaultRegion = "GB"

type

// leasePlace is a country's sample addresses and phone numbers.
leasePlace struct {
	country string
	cities  []string
	streets []string
	// phone is the n-th (from 1) phone number, in the country's own
	// format, in a range set aside for fiction where the country has one.
	phone func(n int) string
}

// areaPhone is a phone in a North American area code from areas:
// (212) 555-0101, the 555-01xx numbers kept for fiction.
func areaPhone(areas ...string) func(int) string {
	return func(n int) string { return fmt.Sprintf("(%s) 555-01%02d", areas[n%len(areas)], n%100) }
}

// leaseFormat is a phone that numbers format with its last two digits.
func leaseFormat(format string) func(int) string {
	return func(n int) string { return fmt.Sprintf(format, n%100) }
}

var

// leasePlaces are the countries of localeChoices (currency_locales.go).
leasePlaces = map[string]leasePlace{
	"GB": {"United Kingdom", []string{"London", "Manchester", "Bristol", "Leeds", "Edinburgh", "Brighton", "York"}, sampleStreets,
		func(n int) string { return fmt.Sprintf("07700 900%03d", n%1000) }}, // Ofcom's drama numbers: two lines in a narrow column, where 020 7946 0001 takes three
	"US": {"United States", []string{"New York", "Chicago", "Boston", "Seattle", "Denver", "Austin", "Portland"},
		[]string{"12 Main Street", "4 Oak Avenue", "88 Park Avenue", "7 Maple Drive", "31 Church Street"}, areaPhone("212", "312", "617", "206", "303", "512", "503")},
	"CA": {"Canada", []string{"Toronto", "Vancouver", "Montreal", "Calgary", "Ottawa", "Halifax", "Winnipeg"},
		[]string{"12 King Street", "4 Queen Street", "88 Maple Avenue", "7 Elm Drive", "31 Church Street"}, areaPhone("416", "604", "514", "403", "613", "902", "204")},
	"IE": {"Ireland", []string{"Dublin", "Cork", "Galway", "Limerick", "Waterford", "Kilkenny", "Sligo"},
		[]string{"12 Main Street", "4 Church Road", "88 Strand Road", "7 Mill Lane", "31 Bridge Street"}, leaseFormat("01 555 01%02d")},
	"AU": {"Australia", []string{"Sydney", "Melbourne", "Brisbane", "Perth", "Adelaide", "Hobart", "Canberra"},
		[]string{"12 George Street", "4 Pitt Street", "88 Collins Street", "7 Beach Road", "31 Church Street"}, leaseFormat("(02) 5550 01%02d")}, // ACMA's fiction range
	"NZ": {"New Zealand", []string{"Auckland", "Wellington", "Christchurch", "Hamilton", "Dunedin", "Tauranga", "Nelson"},
		[]string{"12 Queen Street", "4 Lambton Quay", "88 Ponsonby Road", "7 Beach Road", "31 Victoria Street"}, leaseFormat("09 555 01%02d")},
	"IN": {"India", []string{"Mumbai", "Delhi", "Bengaluru", "Chennai", "Pune", "Hyderabad", "Kolkata"},
		[]string{"12 MG Road", "4 Park Street", "88 Brigade Road", "7 Linking Road", "31 Church Street"}, leaseFormat("011 5550 01%02d")},
	"DE": {"Deutschland", []string{"Berlin", "Hamburg", "München", "Köln", "Frankfurt", "Leipzig", "Dresden"},
		[]string{"Hauptstraße 12", "Bahnhofstraße 4", "Gartenweg 88", "Schillerstraße 7", "Kirchplatz 31"}, leaseFormat("030 555 01%02d")},
	"AT": {"Österreich", []string{"Wien", "Graz", "Linz", "Salzburg", "Innsbruck", "Klagenfurt", "Villach"},
		[]string{"Hauptstraße 12", "Bahnhofstraße 4", "Ringstraße 88", "Mozartgasse 7", "Kirchengasse 31"}, leaseFormat("01 555 01%02d")},
	"CH": {"Schweiz", []string{"Zürich", "Genf", "Basel", "Bern", "Lausanne", "Luzern", "Lugano"},
		[]string{"Bahnhofstrasse 12", "Hauptstrasse 4", "Seestrasse 88", "Kirchgasse 7", "Dorfstrasse 31"}, leaseFormat("044 555 01 %02d")},
	"FR": {"France", []string{"Paris", "Lyon", "Marseille", "Toulouse", "Bordeaux", "Lille", "Nantes"},
		[]string{"12 rue de la Paix", "4 avenue Victor Hugo", "88 boulevard Voltaire", "7 rue du Moulin", "31 place de l'Église"}, leaseFormat("01 99 00 01 %02d")},
	"BE": {"Belgique", []string{"Bruxelles", "Antwerpen", "Gent", "Liège", "Brugge", "Namur", "Leuven"},
		[]string{"Rue Neuve 12", "Avenue Louise 4", "Grote Markt 88", "Kerkstraat 7", "Rue du Moulin 31"}, leaseFormat("02 555 01 %02d")},
	"ES": {"España", []string{"Madrid", "Barcelona", "Valencia", "Sevilla", "Bilbao", "Málaga", "Zaragoza"},
		[]string{"Calle Mayor 12", "Avenida de la Paz 4", "Calle del Sol 88", "Plaza de España 7", "Calle Real 31"}, leaseFormat("910 555 0%02d")},
	"MX": {"México", []string{"Ciudad de México", "Guadalajara", "Monterrey", "Puebla", "Mérida", "Querétaro", "Oaxaca"},
		[]string{"Avenida Reforma 12", "Calle Juárez 4", "Avenida Hidalgo 88", "Calle Morelos 7", "Calle Madero 31"}, leaseFormat("55 5550 01%02d")},
	"IT": {"Italia", []string{"Roma", "Milano", "Napoli", "Torino", "Firenze", "Bologna", "Venezia"},
		[]string{"Via Roma 12", "Corso Italia 4", "Via Garibaldi 88", "Piazza del Duomo 7", "Via Verdi 31"}, leaseFormat("02 5550 01%02d")},
	"NL": {"Nederland", []string{"Amsterdam", "Rotterdam", "Utrecht", "Den Haag", "Eindhoven", "Groningen", "Leiden"},
		[]string{"Kerkstraat 12", "Dorpsstraat 4", "Stationsweg 88", "Molenweg 7", "Marktplein 31"}, leaseFormat("020 555 01%02d")},
	"PT": {"Portugal", []string{"Lisboa", "Porto", "Braga", "Coimbra", "Faro", "Aveiro", "Évora"},
		[]string{"Rua Augusta 12", "Avenida da Liberdade 4", "Rua do Carmo 88", "Praça do Comércio 7", "Rua das Flores 31"}, leaseFormat("21 555 01%02d")},
	"BR": {"Brasil", []string{"São Paulo", "Rio de Janeiro", "Belo Horizonte", "Curitiba", "Salvador", "Recife", "Porto Alegre"},
		[]string{"Rua das Flores 12", "Avenida Paulista 4", "Rua Augusta 88", "Avenida Atlântica 7", "Rua XV de Novembro 31"}, leaseFormat("(11) 5550-01%02d")},
	"SE": {"Sverige", []string{"Stockholm", "Göteborg", "Malmö", "Uppsala", "Lund", "Umeå", "Västerås"},
		[]string{"Storgatan 12", "Drottninggatan 4", "Kungsgatan 88", "Skolgatan 7", "Kyrkogatan 31"}, leaseFormat("08-555 01%02d")},
	"DK": {"Danmark", []string{"København", "Aarhus", "Odense", "Aalborg", "Esbjerg", "Roskilde", "Vejle"},
		[]string{"Strøget 12", "Nørregade 4", "Vestergade 88", "Algade 7", "Kirkevej 31"}, leaseFormat("55 50 01 %02d")},
	"NO": {"Norge", []string{"Oslo", "Bergen", "Trondheim", "Stavanger", "Tromsø", "Drammen", "Bodø"},
		[]string{"Storgata 12", "Kirkegata 4", "Karl Johans gate 88", "Skolegata 7", "Torggata 31"}, leaseFormat("22 55 01 %02d")},
	"FI": {"Suomi", []string{"Helsinki", "Espoo", "Tampere", "Turku", "Oulu", "Jyväskylä", "Lahti"},
		[]string{"Mannerheimintie 12", "Aleksanterinkatu 4", "Hämeenkatu 88", "Koulukatu 7", "Kirkkokatu 31"}, leaseFormat("09 555 01%02d")},
	"PL": {"Polska", []string{"Warszawa", "Kraków", "Gdańsk", "Wrocław", "Poznań", "Łódź", "Lublin"},
		[]string{"ul. Marszałkowska 12", "ul. Długa 4", "ul. Kościuszki 88", "ul. Polna 7", "ul. Mickiewicza 31"}, leaseFormat("22 555 01 %02d")},
	"JP": {"Japan", []string{"Tokyo", "Osaka", "Kyoto", "Yokohama", "Nagoya", "Sapporo", "Fukuoka"},
		[]string{"1-2-3 Ginza", "4-5-6 Shibuya", "2-8-1 Umeda", "7-1-2 Sakae", "3-3-1 Tenjin"}, leaseFormat("03-5550-01%02d")},
}

var

// languageRegions are the country a locale without a region means:
// de is Germany's German.
languageRegions = map[string]string{
	"en": "GB", "de": "DE", "fr": "FR", "es": "ES", "it": "IT", "nl": "NL", "pt": "PT",
	"sv": "SE", "da": "DK", "nb": "NO", "no": "NO", "nn": "NO", "fi": "FI", "pl": "PL", "ja": "JP",
}

// leaseRegion is the region a project with locale (canonical, or "") and
// currency (an ISO 4217 code, or "") keeps its addresses in.
func leaseRegion(locale, currency string) string {
	if locale == "" {
		locale = currencyLocales[strings.ToUpper(strings.TrimSpace(currency))] // currency_locales.go
	}
	if locale == "" {
		return defaultRegion
	}
	tag, err := language.Parse(locale)
	if err != nil {
		return defaultRegion
	}
	if region, confidence := tag.Region(); confidence == language.Exact {
		if _, ok := leasePlaces[region.String()]; ok {
			return region.String()
		}
	}
	base, _ := tag.Base()
	if region, ok := languageRegions[base.String()]; ok {
		return region
	}
	return defaultRegion
}

// regionOptions adds schema's region to table's options
// (SampleColumnOptions), so every path that generates rows for a project
// reads it; the default region needs no entry.
func regionOptions(schema DatabaseSchema, options map[string][]string) map[string][]string {
	region := leaseRegion(schema.locale, schema.currency)
	if region == defaultRegion {
		return options
	}
	if options == nil {
		options = map[string][]string{}
	}
	options[sampleRegionOption] = []string{region}
	return options
}

// leaseRead reads the region options carry onto row.
func leaseRead(row sampleRow, options map[string][]string) sampleRow {
	if region := options[sampleRegionOption]; len(region) > 0 {
		row.region = region[0]
	}
	return row
}

// place is the country row's addresses and phones are in.
func (s sampleRow) place() leasePlace {
	if place, ok := leasePlaces[s.region]; ok {
		return place
	}
	return leasePlaces[defaultRegion]
}

// leaseStreet is row index's street address from streets, as samplePick
// picks it; past the list's end the house number moves on ("22 High
// Street"), where samplePick would write "12 High Street 2".
func leaseStreet(streets []string, column string, index int) string {
	value := samplePick(streets, column, index)
	if index < len(streets) {
		return value
	}
	value = value[:strings.LastIndex(value, " ")]
	start := strings.IndexFunc(value, func(r rune) bool { return r >= '0' && r <= '9' })
	if start < 0 {
		return value
	}
	end := start
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	number, _ := strconv.Atoi(value[start:end])
	return value[:start] + strconv.Itoa(number+10*(index/len(streets))) + value[end:]
}

var

// openedWords name the day a row was reported, created, opened or
// issued: a due date doesn't come before it.
openedWords = []string{"reported", "created", "opened", "issued", "logged", "raised", "submitted", "requested"}

var

// openedGaps are how many days before its due date each row of a
// cycle is reported, when it was reported after it.
openedGaps = []int{2, 4, 1, 6, 3}

// settleDueAfterOpened moves each row's reported (created, opened,
// issued) date to before its due date when it fell after it, keeping its
// time of day: the due date stays, so an overdue row stays overdue.
func settleDueAfterOpened(sense *sampleSense, table *DatabaseTable, rows []map[string]any, start int) {
	if sense == nil || len(sense.due) == 0 || table == nil {
		return
	}
	var opened []*DatabaseColumn
	for _, c := range table.Columns {
		if c == nil || slices.Contains(sense.due, c) {
			continue
		}
		kind := NormalizeDatabaseType(c.Type)
		if (kind == "date" || kind == "datetime") && sampleNameHas(sampleSnake(c.Name), openedWords...) {
			opened = append(opened, c)
		}
	}
	for position, row := range rows {
		for _, due := range sense.due {
			text, _ := row[due.Name].(string)
			dueAt, ok := sampleParseDate(text)
			if !ok {
				continue
			}
			for _, c := range opened {
				text, _ := row[c.Name].(string)
				at, ok := sampleParseDate(text)
				if !ok || !linkedDay(at).After(linkedDay(dueAt)) {
					continue
				}
				gap := openedGaps[(start+position)%len(openedGaps)]
				day := linkedDay(dueAt).AddDate(0, 0, -gap)
				if NormalizeDatabaseType(c.Type) == "datetime" {
					row[c.Name] = StoredDateTime(time.Date(day.Year(), day.Month(), day.Day(), at.Hour(), at.Minute(), at.Second(), 0, at.Location()))
				} else {
					row[c.Name] = day.Format(time.DateOnly)
				}
			}
		}
	}
}

var

// unitWords name the place a tenancy is of: a unit, a flat, or a
// property let whole.
unitWords = []string{"unit", "flat", "apartment", "suite", "property", "building", "house", "home", "dwelling"}

type

// leaseLease is one row's lease: its unit and its dates; open is true when
// it has no end.
leaseLease struct {
	unit     string
	from, to time.Time
	open     bool
}

// overlaps reports whether two leases of the same unit share a day.
func (a leaseLease) overlaps(b leaseLease) bool {
	if a.unit != b.unit {
		return false
	}
	return (b.open || !a.from.After(b.to)) && (a.open || !b.from.After(a.to))
}

// settleOccupancy keeps one tenant in each unit at a time: a row of a
// tenancy table (plan.leaseStart and leaseEnd) whose lease overlaps
// another's in the same unit, among before's and the rows before it,
// moves to the first unit options offer that is free for its lease; when
// none is, its lease ends the day before the unit's earliest lease starts,
// and runs as many months as it did.
func (p *propertyPlan) settleOccupancy(rows, before []map[string]any, options map[string][]string) {
	if p == nil || p.leaseStart == nil || p.leaseEnd == nil || p.table == nil {
		return
	}
	var unit *DatabaseColumn
	for _, c := range p.table.Columns {
		if c != nil && c.IsReference() && sampleNameHas(sampleSnake(c.Name), unitWords...) {
			unit = c
			break
		}
	}
	if unit == nil {
		return
	}
	ids := options[unit.Name]
	if declared := unit.ChoiceList(); len(declared) > 0 {
		ids = declared
	}
	if len(ids) == 0 {
		return // no units to spread over (their table has no rows yet)
	}
	lease := func(row map[string]any) (leaseLease, bool) {
		from, ok := sampleParseDate(fmt.Sprint(row[p.leaseStart.Name]))
		if !ok || row[unit.Name] == nil {
			return leaseLease{}, false
		}
		out := leaseLease{unit: fmt.Sprint(NormalizeSampleValue(row[unit.Name])), from: linkedDay(from)}
		if to, ok := sampleParseDate(fmt.Sprint(row[p.leaseEnd.Name])); ok {
			out.to = linkedDay(to)
		} else {
			out.open = true
		}
		return out, true
	}
	var placed []leaseLease
	for _, row := range before {
		if l, ok := lease(row); ok {
			placed = append(placed, l)
		}
	}
	free := func(l leaseLease) bool {
		return !slices.ContainsFunc(placed, l.overlaps)
	}
	for _, row := range rows {
		l, ok := lease(row)
		if !ok {
			continue
		}
		if !free(l) {
			at := slices.IndexFunc(ids, func(id string) bool { return fmt.Sprint(NormalizeSampleValue(ParseSampleInput(unit, id))) == l.unit })
			for k := 1; k <= len(ids); k++ {
				id := ids[(at+k+len(ids))%len(ids)]
				moved := l
				moved.unit = fmt.Sprint(NormalizeSampleValue(ParseSampleInput(unit, id)))
				if free(moved) {
					row[unit.Name], l = ParseSampleInput(unit, id), moved
					break
				}
			}
		}
		if !free(l) {
			earliest := time.Time{}
			for _, other := range placed {
				if other.unit == l.unit && (earliest.IsZero() || other.from.Before(earliest)) {
					earliest = other.from
				}
			}
			months := 12
			if !l.open {
				months = max(6, int(math.Round(l.to.Sub(l.from).Hours()/24/30.4)))
			}
			l.to, l.open = earliest.AddDate(0, 0, -1), false
			l.from = l.to.AddDate(0, -months, 1)
			propertySetDate(row, p.leaseStart, l.from)
			propertySetDate(row, p.leaseEnd, l.to)
		}
		placed = append(placed, l)
	}
}

// leaseWeightShares are the shares, adding up to 100, of a course with n
// assignments: weightShares up to five, then fives (or whole numbers
// past twenty assignments) with the later assignments weighing more.
func leaseWeightShares(n int) []float64 {
	if n <= 0 {
		return nil
	}
	if n <= len(weightShares) {
		return weightShares[n-1]
	}
	unit, total := 5, 20
	if n > total {
		unit, total = 1, 100
	}
	shares := make([]float64, n)
	each, extra := total/n, total%n
	for i := range shares {
		share := each
		if i >= n-extra {
			share++ // the last assignments (the exam) weigh more
		}
		shares[i] = float64(share * unit)
	}
	return shares
}

// settleOccupancyAfter keeps rows appended after existing to one
// tenant in a unit at a time, existing's tenants included.
func settleOccupancyAfter(table *DatabaseTable, existing, rows []map[string]any, options map[string][]string) {
	if len(existing) == 0 || len(rows) == 0 {
		return
	}
	newPropertyPlan(newSampleRowIn(table, options), table, newSampleSense(table, options)).settleOccupancy(rows, existing, options)
}
