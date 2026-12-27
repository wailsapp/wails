---
title: "A notes app from a data file"
description: "Build a notes application from views and a data file, with no Go of your own."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

Everything so far began with Go. This one does not. Four commands make a notes app that
stores what you write:

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="The Notes example in Constructor: the list, the editor and the status bar on the canvas, each wired to its property or action" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## What you get

You get a list of notes beside a form, with New, Save and Delete. Notes go in `data.db` in
the application's folder under `os.UserConfigDir()`, and are there when it next starts.
The first object runs `go mod tidy`, because it is what brings the database into the
project. A project with no data file has no SQLite in it.

## Make the data object

`wails3 edit data new` wrote `views/data/note.data.json`, which is the source of truth for a note.
It is plain JSON, one object in a file, always in the same order:

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

In Constructor, the Data tab's **New object** line makes one too. Type only a name, such as
`members` or `bookings`, and it shows the fields an object of that name usually has, shaped
by the objects already there: a booking beside members and classes holds a member and a
class, with a status of Booked, Waitlisted or Cancelled. **Make … with these fields** makes
it in one step, its member and class as references to those objects, or type your own fields
after a colon. Under an object's computed values, the tab also lists the ones its fields
suggest, such as the total of a quantity and a price, the days until a due date, whether it
is overdue, or an age from a birth date, and the totals of the records that refer to it, such
as a class's bookings counted. Choosing one
adds it with a name, and you can change its expression afterwards. `wails3 edit data
suggest` prints the same suggestions.

## Generate the Go struct

From that, `wails3 edit sync` writes `views/note_gen.go`, a struct like one you would
write, and that struct is what ships:

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## Scaffold the view

`wails3 edit data scaffold` wrote an ordinary view, so change it as you would any other. A
`data-source` node, like Delphi's `TDataSource`, is what connects it. It draws nothing:

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

Its form edits each field with the control for its type: a line of text in an input, a
`text` field in a text area that keeps its `required` and `maxLength`, a yes or no in a tick
box, a whole number or an amount typed, a number between two bounds on a slider, a time of
day typed as `09:30`, and a date picked. A field with `choices` is a select of them, a
reference a select of the records it can point at, and each link a choice of many, as
**References between objects** shows. A time stamped when a record is made or changed, and a
date or count the object's rules set, are left out: they fill themselves. A required date
starts empty on a new record, and the form says it is required when you save.

### Names the data source gives

A list and a form bind what it gives, with the names a model of your own would have:

| Name | What it is |
| --- | --- |
| `notes.rows` | A list's `rows` |
| `notes.current` | A list's `selected`, and the note a form edits |
| `notes.current.title` | One of its fields |
| `notes.new` | Starts a new note, and clears what the forms that save notes said of the last one |
| `notes.save` | Saves `notes.current`. Give it to a form's `submit` or a button's `click` |
| `notes.delete` | Deletes `notes.current` |
| `notes.remove` | Deletes the row it is used in |
| `notes.choices.mood` | A field's `choices`, for a select's `items` |
| `lines.options.order` | The records a reference can point at, for a select's `items`, each as its key and what it shows |
| `lines.waiting` | For a data-source that follows another, "Choose an order" while nothing is chosen there, and empty once something is |
| `students.picks.enrolment` | The records the one being edited picks through a link, with `students.picks.enrolment.options` for the records it can pick |
| `notes.exportCSV`, `notes.importCSV` | Write the rows to a CSV file, or add rows from one. See **Import and export CSV** below |

A form in a `dialog` or `sheet` that submits to `notes.save` closes it once the save stores
the note. A save that refuses a value keeps it open, with the reason by the field. Set the
form's `"closeDialogOnSubmit": false` to keep it open for the next note. This is so in the
application and under `wails3 dev`; Constructor's Preview leaves the dialog open for now.

Add `"order": "-title"` to sort, with commas between fields, and `"limit": 50` for the
first fifty. Two views with the same node share the rows.

`"order"` can also name a computed value, and `"where": "value > 100"` shows only the rows
that make it true, reading fields and computed values. The database cannot do either,
because it stores no computed values. So the data source reads every row of the object
and works each row's values out in Go, once each time the rows change. For a few
thousand rows that takes milliseconds. For much larger tables, sort and filter by stored
fields, or write the query in Go.

The examples from here on come from the Expenses example, `wails3 init -n expenses -t
demo-expenses`, whose data-source is `expenses`.

**Import and export CSV.** Each data-source has two actions for a button: `expenses.exportCSV` writes the rows to a
CSV file, and `expenses.importCSV` adds rows from one.

```json
{ "id": "export", "type": "button", "props": { "label": "Export CSV" }, "events": { "click": "expenses.exportCSV" } }
{ "id": "import", "type": "button", "props": { "label": "Import CSV" }, "events": { "click": "expenses.importCSV" } }
```

An export asks where to save. When the rows are shown in one table in the view, it writes
what that table shows: its columns under its headings, and the rows its `where`, filter and
search keep, in its order. Each cell is written as the table shows it, Yes and No, dates
and numbers included, so the file imports back as it was. A file is replaced only when you
choose it in the dialog, which asks first. With no dialog to ask, as in Preview, it writes a
new file in Downloads, `Expenses (2).csv` if the name is taken, and never replaces one.

An import asks for a file and matches its columns to fields by name or label. It reads
commas, semicolons or tabs. Each row is saved as a form would save it: the defaults fill
what it leaves out, the create rules run, and the checks judge it. The rows are saved in
order, in one transaction, so the rules of a row read the rows before it and the records
their rules created. A row the checks refuse
is skipped, and the toast says which and why: "4 imported, 2 skipped: row 3 Name is
required; row 5 Visits must be 0 or more". A value another record or an earlier row
already holds, in a unique field, refuses the whole file, and nothing is imported. Preview
shows no dialog, so an import there says it runs in the built application. From a
terminal, `wails3 edit data export-csv` and `import-csv` do the same on the development
database, or on the samples while there is none, and so do the agents' `wails_data_export_csv`
and `wails_data_import_csv`.

**Move a record through its stages.** A field whose `choices` are stages, such as Submitted, Approved, Paid and Rejected, can
drive a table's row buttons. A row button that writes `@next` moves the row to the field's
next stage, and a button labelled `@next` names that stage on each row, such as
"Approved →". It is hidden on a row at the last stage or at an outcome, such as Rejected,
Won or Lost:

```json
{ "id": "claims", "type": "table",
  "props": { "columns": ["Description", "Status"],
             "rowActions": ["next = @next"], "rowActionsSet": { "next": { "status": "@next" } } },
  "bindings": { "rows": { "source": "expenses.rows", "mode": "oneWay" } } }
```

In Constructor, with the table selected, the command palette (Ctrl+K, or Cmd+K on a Mac)
offers **Add a button per status to claims**, one button for each choice, hidden on the
rows already at it, with outcomes last, and **Add a Next stage button for status to
claims**. In the Data tab, a field with choices can be set to **Only moves forward through
its choices**, which writes a rule refusing a move back, so a form shows the refusal by the
field. Clearing the field after its first choice counts as a move back.

For a table or list bound to rows, the palette also offers each time field's periods:
Today, This week, This month, This quarter, Last 30 days and Overdue. Each sets the node's
`where`, such as "Show claims's rows with Date this week". Overdue leaves out finished rows:
a Done, Paid or Returned yes or no that is ticked, or a status at one of its final choices.
For each yes or no field it offers **Show claims's rows that are Reimbursed** and **Show
claims's rows that are not Reimbursed**, and for a table **Highlight claims's rows that are
Reimbursed**. An expression reads `now`, this moment, which compares with a date and time
field as `starts_at <= now`, and `now.weekStart` and `now.weekEnd`, `now.monthStart` and
`now.monthEnd`, `now.quarterStart` and `now.quarterEnd`, and `now.yearStart` and
`now.yearEnd`. A week starts on a Monday, in a view and in a data file alike.

**Headings that say what a view keeps.** A heading directly before a bound table or list, in
the same parent, says what it keeps: Expenses, Travel expenses, This week's travel expenses,
This quarter's expenses or Expenses not reimbursed. When you change the view's rows, `where`
or filter, a heading that read as the view did, or says nothing, changes with it, and one
Undo takes back both. A heading you typed over is yours and stays as you wrote it, and one
you took away stays away. With the view selected, the palette's **Head claims with “…”**
puts the heading there, or a new one at the level after its section's.

**Show totals and charts.** A stat, a chart, or a list with no row of its own can bind `rows` to a data-source's rows,
as a table does, and shows what they add up to:

```json
{ "id": "owed", "type": "stat",
  "props": { "label": "Owed to you", "aggregate": "sum", "column": "amount",
             "where": "paidWith != 'Company card' and not reimbursed" },
  "bindings": { "rows": { "source": "expenses.rows", "mode": "oneWay" } } }
{ "id": "by-category", "type": "chart",
  "props": { "chartType": "bar", "x": "category",
             "series": [{ "label": "Spent", "aggregate": "sum", "column": "amount" }] },
  "bindings": { "rows": { "source": "expenses.rows", "mode": "oneWay" } } }
```

A stat's `aggregate` is `count`, `sum`, `avg`, `min` or `max`, over a `column` or an
`expression` worked out for each row, of the rows its `where` or filter keeps, shown with
its `format`. With no rows, a sum or count shows 0 and the others show —. A chart puts one
bar for each value of `x`, or with `bucket` for each `day`, `week`, `month` or `quarter`,
and each of its `series` is worked out as a stat is. With no series it counts the rows.
`sort`, `limit` and `showTable`, a table of the values under the chart, are optional. A list
with `itemColumn` shows that field of each row. A stat's `aggregate` can also be `streak`,
over a column of dates: how many days in a row have a record, up to today, or up to
yesterday while today has none yet.

**Group rows.** A table or list bound to rows takes `groupBy`, a field, and shows its rows
under a heading for each value, with how many it holds, such as "Open · 3 expenses".
`groupTotal` adds the total of a number field, in that field's format: "· 3 expenses ·
£390.50". A date field groups by `groupByPeriod`: `day`, the default, `week`, from Monday,
`month` or `quarter`, with headings such as Today, Last week, January 2027 and Q1 2027. The
groups follow the view's order, a search or filter leaves each group only the rows it keeps,
and rows with nothing in the field come last. `rowActionIcons` gives a row button an icon
before its label, by the button's ID, such as `{ "next": "arrow-right" }`. For a selected
table, the palette's **Highlight claims's overdue rows by Date** puts an Overdue highlight
first, marking the rows that are past and not finished in the danger tone. A row button can add a
record to another object through a rule on the row's update: the press and the record it
adds land together. The canvas, Preview and the application
show the same figures, and a running view follows as the rows change. A grouped, sorted or
filtered table, a stat and a chart also follow the records their rows read: a line deleted
changes its order's total and the sum of every order's total, and a customer moved to another
tier moves their orders to that tier's group. The arrow keys, Home, End and Tab pass over a
group's heading, which cannot be chosen.

## Say what a field may hold

A field can say what its values may be, and `notes.save` checks every note against it,
whether a form or your own Go calls it. Each key is optional:

| Key | On | What it does |
| --- | --- | --- |
| `choices` | string, text | The values it may hold. A select binds them as `notes.choices.mood` |
| `default` | any but the key and `[]string` | What a new note starts with: `today`, `now`, or a value of the field's type |
| `onUpdate` | time, string, text | `now` stamps the field each time a note is saved again |
| `unique` | any but bool and `[]string` | No two notes may hold the same value |
| `min`, `max` | int, float64, money | The lowest and highest it may be |
| `exclusiveMin`, `exclusiveMax` | int, float64, money | What it must be more or less than |
| `maxLength` | string, text | The most characters it may hold |

```json
{ "id": "mood", "name": "Mood", "type": "string", "choices": ["Calm", "Busy", "Away"], "default": "Calm" }
```

```json
{ "id": "mood", "type": "select", "props": { "label": "Mood" },
  "bindings": { "items": { "source": "notes.choices.mood", "mode": "oneWay" },
                "value": { "source": "notes.current.mood", "mode": "twoWay" } } }
```

`notes.new` starts from the defaults, and a sample that leaves a field out shows its
default on the canvas. A create fills in the defaults of the text and times it leaves
empty; a number left at 0 cannot be told from one chosen, so it keeps its 0. A save that
breaks a rule is refused with what a form shows by the field it names, such as "Email
must be unique; that value is already in use" or "Visits must be 0 or more". The
canvas and Preview show the choices in a select bound to them. These keys need no
`wails3 edit sync`, because the struct does not change, and `wails3 edit check` reports a
default or a choice that no note could hold, and bounds on a field that is not a number.

In Constructor, a field's page in the Data tab sets the same keys: the choices as a list
with commas, the bounds and the most characters, whether two records may share a value,
and what a new record starts with, typed or chosen from now, today, the field's choices, or
yes and no.

An int field takes whole numbers, and a time field takes a day, as `2026-12-24`, or a day
and a minute, as `2026-12-24 09:30`. A form shows a 0 as `0`.

**Money and times of day.** Two more types need no Go of their own. A `money` field is a `float64` in the struct, with a
`currency`, an ISO code such as `GBP`, `EUR` or `JPY`. It is kept to its currency's smallest
unit when it is saved, so £10.4567 is stored as £10.46, and tables, stats, charts and forms
show it as money, with its symbol and decimals, unless the view gives a format of its own. A
`timeOfDay` field is a `string` written `09:30`. A form, a sample or an agent may type it
as `0930`, `9.30 PM` or `9:30pm`, and it is stored as `HH:MM`. `"default": "now"` starts it
at the time a record is made.

```json
{ "id": "amount", "name": "Amount", "type": "money", "currency": "EUR", "exclusiveMin": 0 }
{ "id": "starts", "name": "Starts", "type": "timeOfDay", "default": "now" }
```

`wails3 edit data set-field --type money --currency EUR expense amount` makes a field money,
and a field that becomes money without a currency takes the one the project's money is
already in, or GBP. A code that is not a currency is refused with the nearest one: "GPB"
is not a currency code; did you mean GBP?

The object's `locale`, such as `"locale": "de-DE"`, writes its numbers and money with that
locale's separators, 1.234,50 € rather than €1,234.50, and a form reads a number typed with
its decimal comma. With no locale, numbers use English separators and the symbol comes
first. The Data tab sets it, and so do `wails3 edit data set-object --locale de-DE <object>`
and the `wails_data_set_object` tool.

**References between objects.** A field can hold another object's record, by its key.
`references` names the object by its file, and `display` names, by ID, the field that shows
for the record, or else the first string field after its key that is not a reference. The field's type is the type of
that object's key, and the struct does not change. A required reference must name a record:
a save that leaves it empty is refused, with "Customer is required" under its select, which
still says "Choose customer". One that is not required may be left empty, and shows as
nothing:

```json
{ "id": "order", "name": "Order", "type": "string", "references": "order", "display": "number" }
```

A table's column for the field shows the record's `display`, and a form edits it with a
select whose `items` bind `lines.options.order` and whose `value` binds
`lines.current.order`. A computed value reads through a reference, as `customer.tier` or on
through another, `order.customer.tier`, and adds up the records that refer to this one,
named by their file or table, with or without an `s`: `count(lines)`, `sum(lines.amount)`, `avg`, `min` and `max`,
and `sum(lines.qty * lines.price where qty > 1)` for a filtered total. When two of an
object's fields reference this one, `count(tasks via owner)` says which. A total of money is
money, a data-source's `order` and `where` can read a total, and a table that shows one
follows as the records it adds up are saved and deleted. `wails3 edit check` reports a
reference to an object with no data file, a field whose type is not its target's key type,
and a total that could mean either of two references, and refuses to remove a field another
object reads through a reference. Deleting a record that others refer to is not refused,
and leaves them naming one that is gone. To refuse it, give the object a computed value such
as `has_tasks`, `count(tasks) > 0`, and a rule `on` `delete` whose condition is `truthy`
`${event.has_tasks}` and whose action is `record.refuse`, with a message such as "Move its
tasks first". `wails3 edit data set-field --references customer
--display name order customer` sets both, as the Data tab's **Holds a record of** and
**Shows** do, and taking a reference away is refused while a computed value or a rule reads
through it, naming the one that does. `wails3 edit check` reports a rule that reads through a
field that is not a reference, as `${event.customer.tier}` on a customer that is a value of
its own. In Go, `data.Follow` reads the record a reference points at, and `Store.Referring` the
records that refer to one.

**Show the records of the one chosen.** A data-source with `follows`, the name of another
data-source in its window, holds only the records whose reference points at the record
chosen there, such as the lines of the order chosen in a table of orders. The orders table
chooses by binding `selected`, with a `rowKey`, grouped or not:

```json
{ "id": "orders", "type": "data-source", "props": { "object": "order", "name": "orders" } }
{ "id": "order_lines", "type": "data-source",
  "props": { "object": "line", "name": "orderLines", "order": "product", "follows": "orders" } }
{ "id": "orders_table", "type": "table",
  "props": { "columns": ["Number", "Customer", "Total"], "rowKey": "id" },
  "bindings": { "rows": { "source": "orders.rows", "mode": "oneWay" },
                "selected": { "source": "orders.current", "mode": "twoWay" } } }
{ "id": "lines_table", "type": "table",
  "props": { "columns": ["Product", "Qty", "Amount"], "rowKey": "id" },
  "bindings": { "rows": { "source": "orderLines.rows", "mode": "oneWay" } } }
```

Until an order is chosen, the lines table says "Choose an order" where it would say it has
no rows, a stat of the lines shows — with the same words beneath it, and a chart says it in
place of its empty text. A new order that has not been saved is not chosen. When the line
object has two fields that reference orders, `followsBy` names the one to follow. The canvas
chooses nothing, so it shows the prompt, and Preview chooses a row you press, as the
application does. `wails3 edit sync` refuses a `follows` that names no other data-source of
the window, two data-sources that follow each other, and an object with no field that
references the other's object.

**Pick many through a link.** A student who takes many courses, each with many students,
picks them through a link object: an ordinary data object with a reference to each, such as
an enrolment with a student and a course. `wails3 edit data link --name enrolment student
course` makes one, with both references required, and so does **Link to…** on an object's
page in the Data tab. Add what the link says of itself, such as a grade, as a field. A
data-source of students then gives `students.picks.enrolment`, the courses the student being
edited picks, and `students.picks.enrolment.options`, the courses there are, for a
`toggle-group` with `multiple` in the form that saves the student:

```json
{ "id": "courses", "type": "toggle-group", "props": { "label": "Courses", "multiple": true },
  "bindings": { "items": { "source": "students.picks.enrolment.options", "mode": "oneWay" },
                "value": { "source": "students.picks.enrolment", "mode": "twoWay" } } }
```

Saving the student keeps one enrolment for each course ticked and deletes the rest, in the
same transaction, through the enrolment's own defaults, checks and rules. An enrolment they
refuse keeps the student out too, and says which course: "Music could not be linked: Music
is full." A form that leaves the courses out leaves the enrolments alone. Preview picks and
saves the same way, on the samples. `wails3 edit data scaffold` writes the toggle-group for
each link, and the Inspector's **Form** tab adds one to a form that has none.

**Computed values.** A computed value is worked out from a record's fields each time it is shown, and never
stored. It goes in the data file's `computed`, and reads fields by their IDs:

```json
"computed": [
  { "id": "vat", "name": "VAT", "expr": "round(amount / 6, 2)" }
]
```

A table names it as a column, `"VAT"`, as it names a field, and a data-source's `order` and
`where` can read it. `wails3 edit data computed expense VAT 'round(amount / 6, 2)'` adds one or
changes its expression, and the expression is checked by the code the application runs
first: if it does not compile, nothing is written, and the error says which names it may
read. `wails3 edit data preview expense` prints the samples with their values worked out,
and `--name` with `--expr` tries one without writing it.

In Constructor, the Data tab lists an object's computed values, and under them the ones its
fields suggest: the total of a quantity and a price, the days until a due date, whether it is
overdue, an age from a birth date, or the days since a start. Choosing one adds it, named and
labelled, and you can change it afterwards.

**Sample records.** The data file's `samples` are records the canvas and Preview show, so you can see a view
with data before the application has any. With `"seed": true`, the application also puts
them in its table when it first makes the table. `wails3 edit data samples expense '[…]'`
replaces them, and `wails3 edit data samples --suggest 5 expense` adds five records made to
fit the object, with believable names, dates and amounts, none of which its checks or rules
would refuse. A reference holds the key of one of its object's samples, money is in the
project's currency, and a time of day is a time. **Suggest samples** in the Data tab does the
same.

## Change the object while it runs

Change the object while the application runs:

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

The field appears in the running window in under a second, with nothing compiled, and
`wails3 dev` rebuilds behind it. Until that finishes, the window runs on a type made from
the file and the log says so. Each command prints whether a running application can show
the change, and why, as `rebuild` and `why`. The first object says it needs a build,
because there was no database in the application yet.

### Rename a field

To rename a field:

```sh
wails3 edit data rename-field note title heading
```

The ID stays, so the column and its values stay, and the data file remembers the old name.
The views that use it change to match, but only where they name the field: a control's
label, such as **Title** above the input, is text you can change to suit. A view with lists of something else as well as
notes is left for you, because `{row.title}` does not say which list it means, and the
command says so.

The rename follows into every place a view names the field: bindings, `{row.…}` text, a
table's columns, sorting, filters, formats, highlights and row buttons, stats, charts, a
data-source's `order` and `where`, the expressions that read it, and the rules, in this
object and in any object whose rules create its records. A computed value is renamed the
same way, with `wails3 edit data rename-computed expense VAT Tax`, and keeps its ID.

`wails3 edit sync` reads your Go for the field names in `data.Where`, `data.OrderBy`,
`data.Condition` and `data.Query`, and an old name stops the build with what it is called
now. It can only be sure of a query it can tie to a store: one made somewhere else is
reported only if no struct has that name.

### Remove a field

`wails3 edit data remove-field` refuses a field that anything names, and lists every place
that does, or one that records hold a value in:

```text
Tax is still used by expenses.view.json (spending, columnFormats), expenses.view.json (spending, columns), so it was not removed. Take it out of those first, or pass --force
```

With `--force`, the field leaves the struct, and its column and values stay in the
database. Force passes only what a view shows, which then shows nothing: a data-source's
`order`, a computed value, a rule or a schedule that reads the field still refuses it.
`add-field` with the same name and type brings it back, values and all.
`wails3 edit data remove-computed` takes a computed value out the same way. In the Data
tab, a field's **Used by** line lists the same places, and Remove is off while there are any.

## Add a hook

For what no-code cannot do, add a hook. It is a method on the generated struct, in a file
of your own beside it:

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

A hook is Go, so this one does need a build. `BeforeSave` can change the note or return an
error to stop the save, and `BeforeDelete` is its counterpart for deleting. A type made from a file has no
methods, so while the file is ahead of the build a hook does not run, and the log and the
command both say so.

## Add a rule

A rule does some of the same with no code. It goes in the data file's `rules`, and the
application reads it from the file as it runs, so under `wails3 dev` a changed rule takes
effect with nothing compiled. A shipped application runs the rules its build embedded:

```json
"rules": [
  {
    "id": "finish", "name": "Finish a task", "on": ["update"],
    "conditions": [{ "type": "equals", "left": "${event.done}", "right": "true" }],
    "actions": [
      { "type": "record.set", "params": { "field": "stage", "value": "Done" } },
      { "type": "record.set", "params": { "field": "finished", "expr": "now.date" } },
      { "type": "record.create", "params": { "object": "history", "values": { "task": "${event.id}" } } },
      { "type": "notification.send", "params": { "title": "Task done", "body": "${event.title}" } }
    ]
  }
]
```

A rule runs `on` a `create`, an `update` or a `delete`, when its conditions match the
record. `${event.title}` reads the record, and on an update or a delete
`${event.before.title}` reads it as it was. These are the actions:

| Action | What it does |
| --- | --- |
| `record.set` | Before the save, sets `field` to `value`, or to what `expr` works out. It is stored with the save. |
| `record.refuse` | Before the save, stops it, and the person sees `message`: by `field`, when it names one, as a field's own checks are shown, or else as the save's error. |
| `record.create` | After the save, creates a record of `object` with `values`. That record's own rules run too. |
| `notification.send` | After the save, shows a toast with `title` and `body`. |
| `log` | After the save, writes `message` to the application's log. |

Rules run in the order the file lists them, and each sees what the earlier ones set. A
rule that creates records whose rules create more stops eight records deep and says so.
A save and the records its rules create land together, or not at all: if a record a rule
creates is refused, by its own object's checks or rules, a value another record already
holds included, nothing is saved, the person reads "Nothing was saved, because …", and no
notification or log the rules would have made is made. A record a rule creates starts
from its object's defaults and is checked as one a person saves. The rules before a save
run inside its transaction too, and read the other records as it has them, so two saves at
the same moment take turns: a rule that refuses a booking into a full class refuses the
second of two made at once, in its own words, and the class never has more bookings than
places. `wails3 edit check` reports an action it does not know, a field
the object does not have, and a record of an object there is no data file for. It also
reports a `record.set` whose `value`, read from nothing, is one its field cannot hold, such
as text for a number. On a rule with no conditions, which follows every save, a value the
field's checks refuse is reported too, such as a choice the field does not have, unless
the action is off.

**What a rule can read.** `${event.<field>}` reads the record, by the field's ID, and `${event.before.<field>}` reads it
as it was. `${now}` is the moment of the write, the same for every action it runs:

| Reads | As |
| --- | --- |
| `${now}`, `${now.datetime}` | The day and time, to the second |
| `${now.date}` | Today |
| `${now.time}` | The time of day |
| `${now.monthStart}`, `${now.quarterStart}`, `${now.yearStart}` | The first day of this month, this quarter or this year |
| `${now.year}` | The year |

A reference that reads nothing is refused when the file is read, by `wails3 edit check`,
by Constructor and by the application as it loads, with what it most likely meant:

```text
rule r2, action 1 (notification.send): ${event.values.description} reads nothing: did you mean ${event.description}?
```

The same goes for a field's name where its ID belongs, the nearest field to a misspelling,
a computed value named where its ID belongs, and `${event.before…}` on a create. A condition
in a shape it does not have, such as one written with `params` as an action is, is refused
with how to write it.

A rule also reads a computed value by its ID, `${event.total}`, and through a reference the
record it points at, and on through that one's references, as `${event.customer.tier}`. A
`record.set` expr reads the same without `${event.}`: `customer.rate` or `sum(lines.amount)`.
It reads the other records as the write leaves them, the record being saved counted once.
So a check that reads other records is a computed value and a rule. To refuse a booking
into a full class, give the class `booked`, `count(bookings)`, and `over`, `booked > places`,
and give the booking this rule:

```json
{ "id": "full", "on": ["create", "update"],
  "conditions": [{ "type": "truthy", "left": "${event.class.over}" }],
  "actions": [{ "type": "record.refuse", "params": { "field": "class", "message": "${event.class} is full" } }] }
```

A notification's title and body, and a refusal's message, show numbers as a view shows them:
money in its currency and the object's locale, at most two decimals with no trailing
zeros, whole numbers grouped as 1,000,000, and a yes or no as Yes or No. A key, a year, and a
field named as an ID, code, postcode, phone number or reference are not grouped. A log, and
the values a rule sets or creates, keep their values as they are. An empty yes or no reads
as No.

**Advice on a create.** A `record.create` that leaves out a field its object requires would make every write the
rule follows fail, so `wails3 edit check` warns of it, as `data.rule-create-leaves-out`:

```text
Rule Follow up creates a Followup without Title, which it requires, so every write the rule follows would be undone. Give it a value, or a default in followup.data.json.
```

A field with a default, or one the created record's own rules set, is not mentioned. In
Constructor, the Rules tab shows the same advice under the rule, with a button that gives
the field a value the record already has, such as a field of the same name, `${now.date}`
for a time, or the first choice.

**Rules in Constructor.** The **Rules** tab, beside **Data** in the Inspector, writes the same `rules`. Each rule reads
as a sentence, such as "When a Product is created → show “Product created” · set Qty to 1",
and under it are the controls in the project's views whose writes set it off, such as a
form's Save or a table's row button. Open a rule to choose the writes it follows, its
conditions, under **Only when**, and its actions, under **Then**: set a field, refuse the
write, show a notification, write to the log, or create a record. A change the application
would refuse is not written, and says why. In the Data tab, a field's **Used by** line has a
**Go to rule** button for each rule that uses it, which opens that rule on the Rules tab.

**Run something on a schedule.** A schedule does something at a time of day while the application is open, with no Go. It
goes in the data file's `schedules`, and runs alike in Constructor's Preview, under
`wails3 dev` and in the built application:

```json
"schedules": [
  {
    "id": "owed", "name": "Say what is owed", "at": "09:00", "every": "week", "on": "monday",
    "catchUp": "week",
    "where": "paidWith = 'Own card' and reimbursed = false", "order": ["date"],
    "show": "description, amount",
    "actions": [
      { "type": "notification.send", "params": { "title": "Owed to you", "body": "${event.counted}: ${event.list}" } }
    ]
  }
]
```

| Key | What it does |
| --- | --- |
| `at` | A 24-hour time, `"08:00"`, or a list of them. `8am` is refused with `use "08:00"` |
| `every` | `day`, the default, `week` or `month` |
| `on` | A weekly schedule's weekday, such as `monday`, or a monthly one's day, 1 to 31 or `"last"`. A day the month lacks runs on its last day |
| `catchUp` | `"week"` runs a weekly time that was missed on the next launch that week, once. A monthly schedule always catches up within its month |
| `where` | Run only when this finds records, and then for those records |
| `order`, `show` | The order the records are listed in, and what each shows in the list |
| `each` | `true` runs the actions once for each record found |
| `actions` | `notification.send`, `log` and `record.create`, as a rule's |

A launch after a time runs it that day, once, and a restart does not run it again. The
actions read `${event.date}` and `${event.at}`, the day and time the run is for, and
`${now}`. With a `where`, they also read `${event.count}`, `${event.counted}`, such as
"2 expenses", `${event.list}`, the records listed as `show` says, and `${event.ids}`. With
`each`, they read each record's fields instead, as a rule does. A run lands whole or not at all: if one record cannot be created, none is kept,
and nothing is said but why. With a `where` that finds nothing, it does nothing.

`wails3 edit data schedule expense '{…}'` adds one or replaces the one with its `id`, checked
as a rule is, and `wails3 edit data remove-schedule expense owed` takes it out. The Data tab
shows each schedule as a sentence, such as "Every Monday at 09:00, or later that week if
missed", with its times, how often, its day and the catch-up switch. **Add a schedule**
takes what it is for, such as Remind the day before, and adds a daily notification at
08:00 to change from there. The application keeps what ran in `schedules.json`
beside its database. One that opens a database of its own keeps it in memory, so a daily
time runs again on each launch after it.

### Try a rule before you build

**Preview** in Constructor runs the view's data through its rules. It starts from the
samples, and its forms, buttons and row buttons save and delete records as the
application's do: a refusal shows by its field, a notification shows as a toast, and the
tables show what the rules set and created. Nothing is written to a data file or the
database, though a CSV export writes a new file in Downloads, and leaving
Preview starts the next one from the samples again. A write in Preview is judged as the
application judges a save, its defaults, rules, checks and unique values included, and Undo
names the records its rules created. A dialog or sheet the view opens stays over the window
Preview shows. Preview runs on a clock of its own, which an agent can stand at another day
with `editor_preview_clock`, so a `where`, a highlight or a computed value that reads `now`,
and its schedules, show that day. While Preview runs, **Undo** and
**Redo** step through what you did in it, not the design, and the menu calls them **Undo in
Preview** and **Redo in Preview**. A button that runs your Go says it runs in the built app.

From a terminal, or for an agent, `wails3 edit data simulate` tries one write on the
samples and prints what it would do, without writing anything:

```sh
wails3 edit data simulate --write update --values '{"id": 1, "done": true}' task
```

It prints the record before and after, with its computed values, what the rules `set`, the
`rules` that ran, their `notices` and `logs`, the records they `created`, or `refused` with
the field and the message. `--write` is `create`, `update`, `save` or `delete`, and an
update names the key and only what changes. `--now 2027-01-15` runs the write on that day,
so a default of `today` and anything that reads `now` see it.

## Leave no-code

To leave no-code altogether, write a model with the same names. A type `Notes` beside
`note_gen.go` with `Rows` and `Current` properties and `New`, `Save`, `Delete` and `Remove`
takes the data-source over, and the view does not change. One action in Go replaces just
that action. `datasource.New` and `datasource.Bind` in `pkg/fluidui/view/datasource` give you a
`data-source` in plain Go, and `fluidui.List` and `fluidui.FormOf` take its parts as they are.

## When a build does not match its files

A `production` build with no `note_gen.go` for a data file does not compile, because
nothing defines what the views use. One whose `note_gen.go` is older than the data file
refuses to start and says why. `wails3 build` generates them first, so you only see this
from a bare `go build` that did not.
Sync refuses two objects with one name, two fields with one ID, a struct you also wrote
by hand, and a field that left a data file without `remove-field`.

The same app written in Go is [Write a notes app](/experimental/fluidui/notes-app/), in one
file, and [Notes in Go with FluidUI](/tutorials/05-notes-fluidui/), step by step.

Next: [Components and themes](/experimental/constructor/components-themes/).
