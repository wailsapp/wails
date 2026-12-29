package viewimport

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const page = `
import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardHeader,
  CardTitle,
  CardContent,
} from "@/components/ui/card"
import { Calendar } from "@/components/ui/calendar"
import { Mail, Plus as Add } from "lucide-react"
import { StatTile } from "./stat-tile"
import { cn } from "@/lib/utils"

export function Page({ user }) {
  const [count, setCount] = useState(0)
  useEffect(() => { fetch("/api/count") }, [])
  return (
    <div className="flex flex-col gap-4 p-6 hover:bg-accent">
      <Card className={cn("w-full", "mt-2")}>
        <CardHeader><CardTitle>Hello</CardTitle></CardHeader>
        <CardContent>
          <Button variant="outline" size="sm" onClick={() => setCount(count + 1)}>
            <Mail /> Send
          </Button>
          <Calendar mode="single" />
          <StatTile value={count} />
          <span className="text-muted-foreground bg-primary">{user}</span>
        </CardContent>
      </Card>
    </div>
  )
}
`

func frontend(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range map[string]string{
		"src/page.tsx":                 page,
		"src/components/ui/button.tsx": `<Button>skip me</Button>`,
		"node_modules/x/index.tsx":     `<Skip />`,
		"src/page.test.tsx":            `<Skip />`,
		"src/index.css":                `:root { --primary: #000; }`,
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func usage(t *testing.T, usages []Usage, name string) Usage {
	t.Helper()
	for _, candidate := range usages {
		if candidate.Name == name {
			return candidate
		}
	}
	t.Fatalf("%s is missing from %+v", name, usages)
	return Usage{}
}

func TestScanListsTheWork(t *testing.T) {
	report, err := ScanFrontend(frontend(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Files) != 1 || report.Files[0] != "src/page.tsx" || report.Stylesheet != "src/index.css" {
		t.Fatalf("files %v stylesheet %q", report.Files, report.Stylesheet)
	}
	button := usage(t, report.Components, "Button")
	if button.Target != "button" || button.Count != 1 || strings.Join(button.Props, ",") != "onClick,size,variant" {
		t.Fatalf("button %+v", button)
	}
	if card := usage(t, report.Components, "Card"); card.Target != "card" || card.Count != 4 {
		t.Fatalf("compound parts should count towards the card: %+v", card)
	}
	if calendar := usage(t, report.Components, "Calendar"); calendar.Target != "calendar" {
		t.Fatalf("calendar %+v", calendar)
	}
	if usage(t, report.Local, "StatTile").Count != 1 {
		t.Fatal("a local component should be listed")
	}
	if usage(t, report.Icons, "Mail").Target != "icon" {
		t.Fatal("an icon should be listed")
	}
	if usage(t, report.Elements, "div").Target != "column" {
		t.Fatal("div should map to column")
	}
	if !strings.Contains(usage(t, report.Logic, "useState").Note, "fluidui.Property") {
		t.Fatal("useState should say what it becomes")
	}
	if !strings.Contains(usage(t, report.Logic, "onClick").Note, "action") {
		t.Fatal("onClick should say what it becomes")
	}
	usage(t, report.Logic, "fetch")
	classes := map[string]string{}
	for _, class := range report.Classes {
		classes[class.Class] = class.Use
	}
	for class, want := range map[string]string{"gap-4": "16px", "w-full": "100%", "mt-2": "8px", "text-muted-foreground": "muted", "bg-primary": "primary role"} {
		if !strings.Contains(classes[class], want) {
			t.Errorf("%s = %q, want %q", class, classes[class], want)
		}
	}
	if use, seen := classes["hover:bg-accent"]; !seen || use != "" {
		t.Fatalf("a variant should need judgement: %q %v", use, seen)
	}
	if data, err := report.JSON(); err != nil || !json.Valid(data) {
		t.Fatalf("%v", err)
	}
}

func TestTailwindGradientsSayWhereTheyGo(t *testing.T) {
	for class, want := range map[string]string{
		"bg-gradient-to-r":  "linear-gradient(to right,",
		"bg-gradient-to-tl": "linear-gradient(to top left,",
		"bg-linear-to-b":    "linear-gradient(to bottom,",
		"from-blue-500":     "a stop of the style background",
		"via-white":         "a stop of the style background",
		"to-primary/50":     "a stop of the style background",
	} {
		if rule := TailwindRule(class); !strings.Contains(rule, want) {
			t.Errorf("%s: %q", class, rule)
		}
	}
	if rule := TailwindRule("hover:bg-gradient-to-r"); rule != "" {
		t.Errorf("a variant needs judgement: %q", rule)
	}
}

func TestScanRejectsAnEmptyFolder(t *testing.T) {
	if _, err := ScanFrontend(t.TempDir()); err == nil || !strings.Contains(err.Error(), "no .tsx") {
		t.Fatalf("err = %v", err)
	}
}
