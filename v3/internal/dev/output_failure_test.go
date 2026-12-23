package dev

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/report"
)

func TestStepFailedWithoutCommandPrintsNoDollarLine(t *testing.T) {
	var buf bytes.Buffer
	r := NewOutput(&buf, report.Normal).BuildReporter()
	id := r.StepStart("target:linux/amd64:compile", "Compile")
	r.StepFailed(id, report.Failure{Err: errors.New("exit status 1"), Output: "# hello\n./main.go:18:42: syntax error"})
	got := buf.String()
	if strings.Contains(got, "$") {
		t.Fatalf("failure printed a command line it does not have:\n%s", got)
	}
	if !strings.Contains(got, "./main.go:18:42: syntax error") {
		t.Fatalf("failure lost the compiler output:\n%s", got)
	}
}

func TestStepFailedWithCommandPrintsIt(t *testing.T) {
	var buf bytes.Buffer
	r := NewOutput(&buf, report.Normal).BuildReporter()
	id := r.StepStart("x", "X")
	r.StepFailed(id, report.Failure{Err: errors.New("exit status 1"), Command: "go build", Output: "boom"})
	if !strings.Contains(buf.String(), "$ go build\n") {
		t.Fatalf("command line missing:\n%s", buf.String())
	}
}
