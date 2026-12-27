package viewgen

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// objectWith makes an object from fields as wails3 edit data new would, and gives it
// the suggestion's settings.
func objectWith(t *testing.T, file string, fields []SuggestedField) *dataobject.Object {
	t.Helper()
	object := dataobject.New(file)
	for _, spec := range SuggestedSpecs(fields) {
		if _, _, err := object.AddField(spec.Name, spec.Type); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if spec.Required {
			added, _ := object.Field(spec.Name)
			added.Required = true
		}
	}
	if err := ApplySuggested(object, fields); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return object
}

func names(fields []SuggestedField) []string {
	var out []string
	for _, field := range fields {
		out = append(out, field.Spec.Name)
	}
	return out
}

func TestANameSuggestsTheFieldsItsObjectUsuallyHas(t *testing.T) {
	for name, want := range map[string]string{
		"member":            "Name:string!, Email:string, JoinedOn:time",
		"Members":           "Name:string!, Email:string, JoinedOn:time",
		"maintenance_tasks": "Title:string!, DueOn:time, Done:bool",
		"Ingredients":       "Name:string!, Unit:string",
		"classes":           "Title:string!, StartsAt:time, Capacity:int",
		"people":            "Name:string!, Email:string, JoinedOn:time",
	} {
		if got := SuggestedLine(SuggestFields(name, nil)); got != want {
			t.Errorf("%s suggests %q, want %q", name, got, want)
		}
	}
	if got := SuggestFields("zebra", nil); got != nil {
		t.Errorf("a noun the vocabulary does not know suggests %v", got)
	}
}

// A name an object already has suggests nothing: it is not a new object.
func TestATakenNameSuggestsNothing(t *testing.T) {
	members := objectWith(t, "member", SuggestFields("member", nil))
	if got := SuggestFields("members", []*dataobject.Object{members}); got != nil {
		t.Fatalf("a taken name suggests %v", got)
	}
}

// A suggestion carries what its fields may be: choices and what a new record starts
// as, and bounds.
func TestASuggestionCarriesItsFieldsSettings(t *testing.T) {
	booking := SuggestFields("bookings", nil)
	at := slices.IndexFunc(booking, func(f SuggestedField) bool { return f.Spec.Name == "Status" })
	if at < 0 {
		t.Fatalf("a booking has no status: %v", names(booking))
	}
	status := booking[at].Settings
	if status.Choices == nil || !slices.Equal(*status.Choices, []string{"Booked", "Waitlisted", "Cancelled"}) || status.Default == nil || *status.Default != "Booked" {
		t.Fatalf("a booking's status: %+v", status)
	}
	review := SuggestFields("review", nil)
	rating := review[slices.IndexFunc(review, func(f SuggestedField) bool { return f.Spec.Name == "Rating" })].Settings
	if rating.Min == nil || *rating.Min != 1 || rating.Max == nil || *rating.Max != 5 {
		t.Fatalf("a review's rating: %+v", rating)
	}
	if words := SuggestedWords(booking); !strings.Contains(words, "Status (Booked, Waitlisted, Cancelled; starts as Booked)") {
		t.Fatalf("a booking reads %q", words)
	}
}

// The objects there decide what a new one holds: a booking beside members and classes
// holds one of each, a plan beside recipes is a meal plan, and an object named after
// two others holds one of each.
func TestTheProjectsObjectsShapeASuggestion(t *testing.T) {
	member := objectWith(t, "member", SuggestFields("member", nil))
	class := objectWith(t, "class", SuggestFields("class", nil))
	recipe := objectWith(t, "recipe", SuggestFields("recipe", nil))
	ingredient := objectWith(t, "ingredient", SuggestFields("ingredient", nil))
	objects := []*dataobject.Object{member, class}

	booking := SuggestFields("bookings", objects)
	if got := names(booking); !slices.Equal(got[:2], []string{"Member", "Class"}) {
		t.Fatalf("a booking beside members and classes holds %v", got)
	}
	if booking[0].Link != "member" || booking[0].Spec.Type != member.Key().Type {
		t.Fatalf("a booking's member: %+v", booking[0])
	}
	if got := SuggestFields("plan", nil); got != nil {
		t.Fatalf("a plan with nothing to plan suggests %v", names(got))
	}
	plan := SuggestFields("plan", []*dataobject.Object{recipe})
	if got := names(plan); !slices.Equal(got, []string{"Date", "Meal", "Recipe"}) {
		t.Fatalf("a plan beside recipes holds %v", got)
	}
	if got := names(SuggestFields("recipe_ingredients", []*dataobject.Object{recipe, ingredient})); !slices.Equal(got, []string{"Recipe", "Ingredient"}) {
		t.Fatalf("an object named after two holds %v", got)
	}
	// An object that holds others' records is not offered as a link.
	bookingObject := objectWith(t, "booking", booking)
	if got := names(SuggestFields("review", append(objects, bookingObject))); slices.Contains(got, "Booking") {
		t.Fatalf("a review links to the bookings that hold members and classes: %v", got)
	}
}

// Every suggestion makes an object that is valid, and valid beside the project's
// others: no setting it carries is one the data file refuses.
func TestEverySuggestionMakesAValidObject(t *testing.T) {
	member := objectWith(t, "member", SuggestFields("member", nil))
	for _, entry := range suggestedVocabulary {
		for _, noun := range entry.nouns {
			fields := SuggestFields(noun, []*dataobject.Object{member})
			if noun == "member" {
				continue
			}
			if len(fields) == 0 {
				t.Errorf("%s suggests nothing", noun)
				continue
			}
			object := objectWith(t, strings.ReplaceAll(noun, "_", "-"), fields)
			if err := object.Validate(); err != nil {
				t.Errorf("%s: %v", noun, err)
			}
			if err := dataobject.Check([]*dataobject.Object{member, object}); err != nil {
				t.Errorf("%s beside members: %v", noun, err)
			}
		}
	}
}

// A field named and given no type is guessed the type its name says: a deal's value
// and a monthly price are money, an expected close and a lease's start are dates, an
// opening time is a time of day, a party's size and a day of the month are counts, and
// a donation's gift aid eligibility and whether it was thanked are yes or no.
func TestAFieldsNameSaysItsType(t *testing.T) {
	for name, want := range map[string]string{
		"value": "money", "monthly_price": "money", "hourly_rate": "money", "opening_balance": "money", "rent": "money", "deposit": "money",
		"expected_close": "time", "lease_start": "time", "last_done": "time", "expires": "time", "due_by": "time", "stage_since": "time", "created": "time",
		"works_from": "timeOfDay", "opens": "timeOfDay", "start_time": "timeOfDay",
		"party_size": "int", "day_of_month": "int", "every_months": "int", "sla_hours": "int", "reopened_count": "int", "bedrooms": "int",
		"score": "float64", "weight": "float64", "interest_rate": "float64",
		"gift_aid_eligible": "bool", "thanked": "bool", "is_member": "bool", "deposit_returned": "bool",
		"booked_by": "string", "phone_number": "string", "name": "string", "description": "text",
	} {
		if got := GuessedType(name); got != want {
			t.Errorf("%s is guessed %s, want %s", name, got, want)
		}
	}
}

// The nouns of a charity, a household's money, a rota, lending, a pipeline, a school,
// property, a clinic, a trade's quotes and hiring suggest their usual fields too, and
// a plan beside members is a membership tier with its monthly price.
func TestTheNounsOfCommonAppsSuggestTheirFields(t *testing.T) {
	for name, want := range map[string]string{
		"campaigns":     "Name:string!, Target:money, EndsOn:time",
		"donors":        "Name:string!, Email:string, Address:string, GiftAidDeclared:bool",
		"accounts":      "Name:string!, Kind:string, OpeningBalance:money",
		"leave_request": "StartsOn:time, EndsOn:time, Type:string, Status:string, Note:string",
		"tenants":       "Name:string!, Email:string, Phone:string, LeaseStart:time, LeaseEnd:time, Rent:money, RentDay:int",
		"practitioners": "Name:string!, Specialty:string, WorksFrom:timeOfDay, WorksUntil:timeOfDay",
		"quote_items":   "Description:text!, Quantity:int, UnitPrice:money",
		"applications":  "Stage:string, AppliedOn:time, StageSince:time",
		"clients":       "Name:string!, Email:string, Phone:string, PaymentDays:int",
		"renewals":      "StartsOn:time, EndsOn:time",
		"companies":     "Name:string!, Industry:string, Website:string",
		"courses":       "Title:string!, Teacher:string",
		"contractors":   "Name:string!, Trade:string, HourlyRate:money, Phone:string",
	} {
		if got := SuggestedLine(SuggestFields(name, nil)); got != want {
			t.Errorf("%s suggests %q, want %q", name, got, want)
		}
	}
	member := objectWith(t, "member", SuggestFields("member", nil))
	if got := SuggestedLine(SuggestFields("plan", []*dataobject.Object{member})); got != "Name:string!, MonthlyPrice:money" {
		t.Errorf("a plan beside members suggests %q", got)
	}
}

// An object named after two others links to both, though one's name is two words: a
// bank account's tags hold a bank account and a tag.
func TestAnObjectNamedAfterTwoOfManyWordsLinksBoth(t *testing.T) {
	account := objectWith(t, "bank-account", []SuggestedField{{Spec: FieldSpec{Name: "Name", Type: "string"}}})
	tag := objectWith(t, "tag", []SuggestedField{{Spec: FieldSpec{Name: "Name", Type: "string"}}})
	got := SuggestFields("bank_account_tag", []*dataobject.Object{account, tag})
	if names := names(got); !slices.Equal(names, []string{"BankAccount", "Tag"}) || got[0].Link != "bank-account" || got[1].Link != "tag" {
		t.Fatalf("a bank account's tag holds %v: %+v", names, got)
	}
}
