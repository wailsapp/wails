package datasource_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// An enrolment whose rule notes each one made in an audit, an object nothing else
// names: neither the student's rules nor the view.
const (
	auditedEnrolment = `{"version": 1, "name": "Enrolment", "table": "enrolments", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "student", "name": "Student", "type": "int", "references": "student"},
	  {"id": "course", "name": "Course", "type": "int", "references": "course"},
	  {"id": "grade", "name": "Grade", "type": "string", "default": "Pass"}
	], "rules": [
	  {"id": "audit", "on": ["create"], "actions": [{"type": "record.create", "params": {"object": "audit", "values": {"what": "enrolled in ${event.course}"}}}]}
	]}`
	schoolAudit = `{"version": 1, "name": "Audit", "table": "audit", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "what", "name": "What", "type": "string"}
	]}`
)

// A save writes its links in its own transaction, and what the link records' rules
// create lands in it too: the stores of what they create are made ready with the
// link objects', so a student saved with a course is enrolled and audited.
func TestWhatALinkRecordsRulesCreateLandsWithTheSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "school.db")
	b := view.NewBindings()
	datasource.Open(b, "school", database(t, path))
	files := viewFiles(schoolView, map[string]string{"student": schoolStudent, "course": schoolCourse, "enrolment": auditedEnrolment, "audit": schoolAudit})
	v, err := view.LoadView(files, "app.view.json", b)
	must(t, err)
	w := show(t, v)
	option := func(i int) string { return viewdoc.WidgetID("courses") + "::option" + string(rune('0'+i)) }
	w.until("the courses to pick from", func() bool { _, found := w.host.Lookup(option(2)); return found })
	w.typeInto("name", "Lin")
	w.reveal(option(0))
	must(t, w.app.Press(context.Background(), option(0))) // Art
	w.settle()
	w.press("save")
	w.until("Lin's enrolment", func() bool { return len(enrolments(t, path)) == 1 })
	if len(w.actionErrors()) > 0 {
		t.Fatalf("the save says %v", w.actionErrors())
	}
	pool, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer pool.Close()
	rows, err := pool.Query(`SELECT what FROM audit ORDER BY id`)
	must(t, err)
	defer rows.Close()
	var audited []string
	for rows.Next() {
		var what string
		must(t, rows.Scan(&what))
		audited = append(audited, what)
	}
	if !slices.Equal(audited, []string{"enrolled in 2"}) {
		t.Fatalf("the audit holds %v", audited)
	}
}
