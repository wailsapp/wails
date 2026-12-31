package datasamples

import (
	"fmt"
	"strconv"
	"strings"
)

type

// sampleKind is what a table's rows are, read from its name.
sampleKind string

const (
	sampleKindGeneric sampleKind = ""
	sampleKindPerson  sampleKind = "person"
	sampleKindProduct sampleKind = "product"
	sampleKindBook    sampleKind = "book"
	sampleKindTask    sampleKind = "task"
	sampleKindExpense sampleKind = "expense"
	sampleKindHabit   sampleKind = "habit"
	sampleKindProject sampleKind = "project"
	sampleKindEvent   sampleKind = "event"
	sampleKindRecipe  sampleKind = "recipe"
	sampleKindNote    sampleKind = "note"
	sampleKindOrder   sampleKind = "order"
)

var

// sampleKindWords are the table-name words each kind is read from, singular;
// a plural or snake_cased name (reading_list, todo_items) is matched word by
// word.
sampleKindWords = []struct {
	kind  sampleKind
	words []string
}{
	{sampleKindPerson, []string{"person", "people", "contact", "user", "customer", "client", "employee", "staff", "member", "author", "student", "friend", "guest", "patient", "lead", "attendee", "player", "teacher", "volunteer", "agent", "rep", "representative", "technician", "assignee", "owner", "coach", "trainer", "instructor", "driver", "doctor", "nurse", "tenant", "resident", "participant", "speaker", "candidate", "applicant", "subscriber", "reviewer", "borrower", "lender", "renter", "hirer", "landlord", "contractor", "freelancer", "donor", "mentor", "mentee"}},
	{sampleKindProduct, []string{"product", "item", "inventory", "stock", "good", "part", "catalog", "catalogue", "merchandise", "article", "supply", "supplies", "equipment", "asset"}},
	{sampleKindBook, []string{"book", "reading", "library", "novel"}},
	{sampleKindTask, []string{"task", "todo", "chore"}},
	{sampleKindTicket, []string{"ticket", "issue", "request", "incident", "bug", "complaint", "enquiry", "inquiry", "support", "helpdesk"}},
	{sampleKindRoom, []string{"room", "space", "venue", "resource", "facility", "studio", "hall", "court"}},
	{sampleKindInvoice, []string{"invoice", "quote", "estimate"}},
	{sampleKindExpense, []string{"expense", "transaction", "payment", "purchase", "bill", "receipt", "spending", "budget"}},
	{sampleKindHabit, []string{"habit", "routine", "checkin", "check_in", "goal"}},
	{sampleKindProject, []string{"project"}},
	{sampleKindEvent, []string{"event", "meeting", "appointment", "booking", "session", "reservation"}},
	{sampleKindRecipe, []string{"recipe", "meal", "dish"}},
	{sampleKindNote, []string{"note", "idea", "journal", "entry", "entries", "post", "bookmark"}},
	{sampleKindOrder, []string{"order", "sale", "shipment"}},
}

// sampleSingular turns an English plural into its singular, well enough for
// table names: products, categories, boxes, people.
func sampleSingular(word string) string {
	switch {
	case word == "people":
		return "person"
	case word == "entries":
		return "entry"
	case word == "supplies":
		return "supply"
	case strings.HasSuffix(word, "ies") && len(word) > 4:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "sses"), strings.HasSuffix(word, "xes"), strings.HasSuffix(word, "ches"), strings.HasSuffix(word, "shes"):
		return word[:len(word)-2]
	case strings.HasSuffix(word, "ss"), strings.HasSuffix(word, "us"):
		return word
	case strings.HasSuffix(word, "s") && len(word) > 3:
		return word[:len(word)-1]
	}
	return word
}

// sampleWords splits a name into lower-case words: unit_cost, unitCost and
// "Unit cost" all give unit, cost.
func sampleWords(name string) []string {
	return strings.Fields(strings.ToLower(HumanizeColumnName(name)))
}

// sampleSnake is name as snake_case words, so sampleNameHas matches camelCase
// names too (unitCost is unit_cost).
func sampleSnake(name string) string {
	return strings.Join(sampleWords(name), "_")
}

// sampleTableKind reads what table holds from its ID and display name. The
// last word that names a kind wins, so product_categories reads as
// categories' table of products… and order_items as items.
func sampleTableKind(table *DatabaseTable) sampleKind {
	if table == nil {
		return sampleKindGeneric
	}
	for _, name := range []string{table.Key(), table.Name} {
		if kind, ok := samplePhraseKind(name); ok {
			return kind // help_desk, customer_service (terms.go)
		}
		words := sampleWords(name)
		for i := len(words) - 1; i >= 0; i-- {
			word := sampleSingular(words[i])
			for _, entry := range sampleKindWords {
				for _, candidate := range entry.words {
					if word == candidate || words[i] == candidate {
						return entry.kind
					}
				}
			}
		}
	}
	return sampleKindGeneric
}

// sampleTableNoun is one row of table in words, for made-up names: "Asset".
func sampleTableNoun(table *DatabaseTable) string {
	if table == nil {
		return "Item"
	}
	words := sampleWords(firstNonEmpty(table.Name, table.Key()))
	if len(words) == 0 {
		return "Item"
	}
	noun := sampleSingular(words[len(words)-1])
	return strings.ToUpper(noun[:1]) + noun[1:]
}

// The first five products and books repeat a few categories and
// genres, two, two and one, so a chart by them has bars of several rows
// .
var (

	// The first five products and books repeat a few categories and
	// genres, two, two and one, so a chart by them has bars of several rows
	//.
	sampleProductNames = []string{"Wireless mouse", "USB-C cable", "HDMI cable", "Mechanical keyboard", "Monitor stand", "External SSD", "Webcam", "Laptop sleeve", "Notebook pack", "Noise-cancelling headphones", "Desk lamp", "Office chair"}
)

var (
	sampleProductKinds = []string{"Peripherals", "Cables", "Cables", "Peripherals", "Furniture", "Storage", "Peripherals", "Accessories", "Stationery", "Audio", "Lighting", "Furniture"}
)

var (
	sampleBookTitles = []string{"Pride and Prejudice", "Moby-Dick", "Emma", "Treasure Island", "Frankenstein", "Jane Eyre", "The Odyssey", "Middlemarch", "Dracula", "Great Expectations", "The Time Machine", "Little Women"}
)

var (
	sampleBookAuthors = []string{"Jane Austen", "Herman Melville", "Jane Austen", "Robert Louis Stevenson", "Mary Shelley", "Charlotte Brontë", "Homer", "George Eliot", "Bram Stoker", "Charles Dickens", "H. G. Wells", "Louisa May Alcott"}
)

var (
	sampleBookGenres = []string{"Romance", "Adventure", "Romance", "Adventure", "Science fiction", "Classics", "Poetry", "Classics", "Horror", "Classics", "Science fiction", "Classics"}
)

var (
	sampleBookStatuses = []string{"To read", "Reading", "Finished"}
)

// The first expenses repeat a few kinds, so a chart by kind has bars
// of several rows.
var (

	// The first expenses repeat a few kinds, so a chart by kind has bars
	// of several rows.
	sampleExpenseNames = []string{"Team lunch", "Train ticket", "Coffee with client", "Taxi to airport", "Printer paper", "Hotel night", "Software licence", "Desk plant", "Conference pass", "Phone bill"}
)

var (
	sampleExpenseKinds = []string{"Meals", "Travel", "Meals", "Travel", "Office", "Travel", "Software", "Office", "Events", "Utilities"}
)

var (
	sampleHabitNames = []string{"Drink water", "Read 20 pages", "Morning walk", "Meditate", "Stretch", "Write a journal entry", "No phone after 10", "Practise guitar"}
)

var (
	sampleProjectNames = []string{"Website refresh", "Mobile app", "Q3 launch", "Office move", "Customer portal", "Data migration", "Brand guide", "Hiring plan"}
)

var (
	sampleEventNames = []string{"Team stand-up", "Design review", "Quarterly planning", "Client call", "Workshop", "Product demo", "One-to-one", "All-hands"}
)

var (
	sampleEventKinds = []string{"Meeting", "Review", "Planning", "Call", "Workshop", "Demo", "Meeting", "Meeting"}
)

var (
	sampleRecipeNames = []string{"Tomato soup", "Pancakes", "Chicken curry", "Caesar salad", "Banana bread", "Vegetable stir-fry", "Lentil stew", "Lemon tart"}
)

var (
	sampleRecipeKinds = []string{"Lunch", "Breakfast", "Dinner", "Lunch", "Baking", "Dinner", "Dinner", "Dessert"}
)

var (
	sampleNoteTitles = []string{"Ideas for the offsite", "Book recommendations", "Gift ideas", "Questions for the vet", "Garden plans", "Weekend trip", "Things to try", "Meeting notes"}
)

var (
	sampleOrderStatuses = []string{"Pending", "Paid", "Shipped", "Delivered", "Cancelled"}
)

var (
	sampleStockStatuses = []string{"In stock", "Low stock", "On order"}
)

// sampleKindTitles is the row-naming list of each kind: what a name or title
// column holds, and the category list beside it.
func sampleKindTitles(kind sampleKind) (titles, categories []string) {
	switch kind {
	case sampleKindProduct:
		return sampleProductNames, sampleProductKinds
	case sampleKindBook:
		return sampleBookTitles, sampleBookGenres
	case sampleKindExpense:
		return sampleExpenseNames, sampleExpenseKinds
	case sampleKindHabit:
		return sampleHabitNames, nil
	case sampleKindProject:
		return sampleProjectNames, nil
	case sampleKindEvent:
		return sampleEventNames, sampleEventKinds
	case sampleKindRecipe:
		return sampleRecipeNames, sampleRecipeKinds
	case sampleKindNote:
		return sampleNoteTitles, nil
	case sampleKindTask:
		return sampleTitles, sampleCategories
	case sampleKindTicket:
		return sampleTicketTitles, sampleTicketKinds // fit.go
	case sampleKindRoom:
		return sampleRoomNames, nil
	}
	return sampleRound6Titles(kind) // classes, ingredients (everyday.go)
}

type

// sampleRow is the table a generated value belongs to.
sampleRow struct {
	kind sampleKind
	noun string // a generic table's row, "Asset"
	// pool is the samplePeoplePools entry a person table's names come
	// from, -1 for everyone else's (everyday.go).
	pool int
	// domain is what the project is about and words the table's name
	// (household.go).
	domain string
	words  []string
	// seed and rotations start each category-like column at its own
	// rotation (seed.go).
	seed      int
	rotations map[string]int
	// maintenance and unitNoun are a property project's repairs and its
	// units' noun (property.go).
	maintenance bool
	unitNoun    string
	// region is the country (ISO 3166, "GB") the project's addresses
	// and phones are in (consistent.go).
	region string
}

func newSampleRow(table *DatabaseTable) sampleRow {
	row := sampleRow{kind: sampleTableKind(table), noun: sampleTableNoun(table), pool: sampleTablePool(table)}
	if table != nil {
		row.seed, row.rotations = sampleTableSeed(table), map[string]int{}
	}
	return row
}

// sampleIndexed is list[index], numbered past the list's end, so unique
// columns stay unique: "Webcam", …, "Webcam 2".
func sampleIndexed(list []string, index int) string {
	value := list[index%len(list)]
	if index >= len(list) {
		value += " " + strconv.Itoa(index/len(list)+1)
	}
	return value
}

// sampleCode is a product's SKU from its name's initials: "WM-1001".
func sampleCode(name string, index int) string {
	var initials strings.Builder
	for _, word := range strings.Fields(strings.ReplaceAll(name, "-", " ")) {
		r := []rune(word)
		if len(r) > 0 && (r[0] >= 'A' && r[0] <= 'Z' || r[0] >= 'a' && r[0] <= 'z') {
			initials.WriteString(strings.ToUpper(string(r[0])))
		}
		if initials.Len() == 3 {
			break
		}
	}
	return fmt.Sprintf("%s-%d", firstNonEmpty(initials.String(), "SKU"), 1001+index)
}

// kindTextValue is a text value that depends on what the row is; ok is false
// when the column means the same in any table (email, phone, city) and
// sampleTextValue's name rules decide.
func (s sampleRow) kindTextValue(name string, index int) (string, bool) {
	if value, ok := s.textValue(name, index); ok {
		return value, true // repairs, units, specialties (property.go)
	}
	if value, ok := s.round7TextValue(name, index); ok {
		return value, true // household.go
	}
	if value, ok := s.fitTextValue(name, index); ok {
		return value, true // fit.go
	}
	if value, ok := s.round6TextValue(name, index); ok {
		return value, true // everyday.go
	}
	titles, categories := sampleKindTitles(s.kind)
	isTitle := sampleNameHas(name, "name", "title", "label", "product", "item", "summary", "subject", "heading") && !sampleNameHas(name, "first", "last", "user", "customer", "author", "owner", "contact", "person", "email")
	switch s.kind {
	case sampleKindPerson:
		return "", false
	case sampleKindProduct:
		switch {
		case sampleNameHas(name, "sku", "code", "ref", "reference", "barcode", "part", "model"):
			return sampleCode(sampleIndexed(titles, index), index), true
		case sampleNameHas(name, "status", "state", "availability"):
			return sampleStockStatuses[index%len(sampleStockStatuses)], true
		case sampleNameHas(name, "supplier", "vendor", "brand", "manufacturer", "maker"):
			return samplePick(sampleCompanies, name, index), true
		case sampleNameHas(name, "location", "shelf", "bin", "warehouse", "aisle"):
			return fmt.Sprintf("Shelf %c%d", 'A'+rune(index%4), 1+index%6), true
		}
	case sampleKindBook:
		switch {
		case sampleNameHas(name, "author", "writer"):
			return sampleBookAuthors[index%len(sampleBookAuthors)], true
		case sampleNameHas(name, "status", "state", "progress"):
			return sampleBookStatuses[index%len(sampleBookStatuses)], true
		case sampleNameHas(name, "isbn"):
			return fmt.Sprintf("978-0-%02d-%06d-%d", 10+index%80, 100000+index*7919%900000, index%10), true
		}
	case sampleKindExpense:
		if sampleNameHas(name, "description", "memo", "note", "notes", "details", "merchant", "payee", "what") {
			return sampleIndexed(titles, index), true
		}
	case sampleKindOrder:
		switch {
		case sampleNameHas(name, "status", "state"):
			return sampleOrderStatuses[s.repeatIndex(name, index, len(sampleOrderStatuses))], true
		case sampleNameHas(name, "number", "ref", "reference", "code", "name", "title"):
			return fmt.Sprintf("ORD-%d", 1001+index), true
		}
	}
	if isTitle && len(titles) > 0 {
		return sampleIndexed(titles, index), true
	}
	if sampleNameHas(name, "category", "genre", "type", "kind", "group", "department", "section") && len(categories) > 0 {
		if s.kind == sampleKindTask {
			// A task's category isn't tied to its title: repeat a few
			// (realistic.go).
			return categories[s.repeatIndex(name, index, len(categories))], true
		}
		return categories[index%len(categories)], true
	}
	if isTitle && s.kind == sampleKindGeneric && sampleNameHas(name, "name", "title", "label") {
		if title, ok := s.dealTitle(index); ok {
			return title, true // a deal's, not a company's
		}
		if title, ok := s.schoolTitle(index); ok {
			return title, true // Homework 1, Midterm (school.go)
		}
		// A table that isn't about people gives its rows names of their
		// own, not "Thing 1" (everyday.go).
		return sampleGenericName(index), true
	}
	return "", false
}

// kindNumberValue is a number that depends on the column's meaning beyond
// sampleNumberValue's money and quantity rules; ok false leaves it to them.
func (s sampleRow) kindNumberValue(name string, integer bool, index int) (float64, bool) {
	if value, ok := s.fitNumberValue(name, index); ok {
		return value, true // fit.go
	}
	switch {
	case sampleNameHas(name, "reorder", "threshold", "minimum", "min_stock", "safety", "par") || strings.HasSuffix(name, "_level") || name == "level":
		return float64(3 + (index*2)%6), true
	case s.kind == sampleKindProduct && sampleNameHas(name, "price", "cost", "amount", "value"):
		prices := []float64{24.99, 12.5, 39.0, 89.0, 45.0, 129.0, 59.99, 19.99, 8.5, 199.0, 9.99, 249.0}
		price := prices[index%len(prices)]
		if integer {
			return float64(int(price + 0.5)), true
		}
		return price, true
	case s.kind == sampleKindProduct && sampleNameHas(name, "quantity", "qty", "stock", "count", "units", "on_hand"):
		return float64([]int{14, 3, 22, 7, 0, 11, 5, 18, 2, 9, 30, 6}[index%12]), true
	case s.kind == sampleKindBook && sampleNameHas(name, "pages", "page_count", "length"):
		return float64(180 + (index*97)%520), true
	case s.kind == sampleKindBook && sampleNameHas(name, "year", "published"):
		return float64([]int{1813, 1851, 1818, 1847, 1614, 1871, 1897, 1861, 1815, 1895, 1868, 1883}[index%12]), true
	case s.kind == sampleKindHabit && sampleNameHas(name, "target", "goal", "per_week", "times"):
		return float64(3 + index%5), true
	case s.kind == sampleKindHabit && sampleNameHas(name, "streak", "days"):
		return float64((index * 5) % 21), true
	case sampleNameHas(name, "minutes", "duration", "mins"):
		return float64(15 + (index*15)%90), true
	}
	return 0, false
}
