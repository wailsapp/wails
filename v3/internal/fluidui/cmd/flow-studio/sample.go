package main

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// stepKind is one palette entry and the card defaults used when it is added.
type stepKind struct {
	Key, Name, Description, Badge, Icon, Accent string
}

var stepKinds = []stepKind{
	{Key: "trigger", Name: "Trigger", Description: "Incoming event", Badge: "EVENT", Icon: "zap", Accent: "Blue"},
	{Key: "http", Name: "HTTP", Description: "Call an endpoint", Badge: "HTTP", Icon: "code", Accent: "Teal"},
	{Key: "transform", Name: "Transform", Description: "Map the payload", Icon: "sparkles", Accent: "Violet"},
	{Key: "branch", Name: "Branch", Description: "Route by rules", Badge: "RULES", Icon: "workflow", Accent: "Amber"},
	{Key: "database", Name: "Database", Description: "Persist a record", Badge: "SQL", Icon: "database", Accent: "Green"},
	{Key: "notify", Name: "Notify", Description: "Send an alert", Icon: "bot", Accent: "Pink"},
	{Key: "human", Name: "Approval", Description: "Human review", Badge: "HUMAN", Icon: "user", Accent: "Orange"},
}

type accentChoice struct {
	Name  string
	Color color.NRGBA
}

var accentChoices = []accentChoice{
	{Name: "Blue", Color: color.NRGBA{R: 74, G: 93, B: 240, A: 255}},
	{Name: "Teal", Color: color.NRGBA{R: 34, G: 211, B: 238, A: 255}},
	{Name: "Violet", Color: color.NRGBA{R: 167, G: 139, B: 250, A: 255}},
	{Name: "Amber", Color: color.NRGBA{R: 251, G: 191, B: 36, A: 255}},
	{Name: "Green", Color: color.NRGBA{R: 52, G: 211, B: 153, A: 255}},
	{Name: "Pink", Color: color.NRGBA{R: 255, G: 92, B: 138, A: 255}},
	{Name: "Orange", Color: color.NRGBA{R: 251, G: 146, B: 60, A: 255}},
	{Name: "Slate", Color: color.NRGBA{R: 122, G: 142, B: 184, A: 255}},
}

func accentColor(name string) color.NRGBA {
	for _, choice := range accentChoices {
		if choice.Name == name {
			return choice.Color
		}
	}
	return accentChoices[0].Color
}

func stepKindByKey(key string) (stepKind, bool) {
	for _, kind := range stepKinds {
		if kind.Key == key {
			return kind, true
		}
	}
	return stepKind{}, false
}

func newStepNode(kind stepKind, id string, position flow.XYPosition) flow.Node {
	return flow.Node{
		ID: id, Type: kind.Key, Position: position,
		Width: 180, Height: 68,
		Data: flow.NodeData{
			Label: kind.Name, Description: kind.Description, Badge: kind.Badge,
			Icon: kind.Icon, Accent: accentColor(kind.Accent),
		},
	}
}

// sampleWorkflow is the editable starting pipeline. It exercises branches,
// labelled smooth-step edges, a marker on every edge, an animated dashed retry
// loop and a human-approval node.
func sampleWorkflow() ([]flow.Node, []flow.Edge) {
	byKey := func(key string) stepKind {
		kind, _ := stepKindByKey(key)
		return kind
	}
	nodes := []flow.Node{
		newStepNode(byKey("trigger"), "trigger", flow.XYPosition{X: 0, Y: 100}),
		newStepNode(byKey("http"), "validate", flow.XYPosition{X: 220, Y: 10}),
		newStepNode(byKey("transform"), "enrich", flow.XYPosition{X: 220, Y: 190}),
		newStepNode(byKey("branch"), "route", flow.XYPosition{X: 440, Y: 100}),
		newStepNode(byKey("database"), "postgres", flow.XYPosition{X: 660, Y: 10}),
		newStepNode(byKey("notify"), "slack", flow.XYPosition{X: 660, Y: 190}),
		newStepNode(byKey("human"), "review", flow.XYPosition{X: 440, Y: 310}),
	}
	nodes[4].Data = flow.NodeData{Label: "Postgres", Description: "orders.upsert", Badge: "SQL", Icon: "database", Accent: accentColor("Green")}
	nodes[5].Data = flow.NodeData{Label: "Notify", Description: "#ops-alerts", Icon: "bot", Accent: accentColor("Pink")}
	nodes[6].Data = flow.NodeData{Label: "Review", Description: "Human approval", Badge: "HUMAN", Icon: "user", Accent: accentColor("Orange")}
	pink := accentColor("Pink")
	edges := []flow.Edge{
		{ID: "trigger-validate", Source: "trigger", Target: "validate"},
		{ID: "trigger-enrich", Source: "trigger", Target: "enrich"},
		{ID: "validate-route", Source: "validate", Target: "route"},
		{ID: "enrich-route", Source: "enrich", Target: "route"},
		{ID: "route-postgres", Source: "route", Target: "postgres", Label: "write"},
		{ID: "route-slack", Source: "route", Target: "slack", Label: "notify"},
		{ID: "slack-review", Source: "slack", Target: "review", Label: "review"},
		{ID: "review-enrich", Source: "review", Target: "enrich", Label: "retry", Animated: true,
			MarkerEnd: flow.MarkerArrowClosed,
			Style:     flow.EdgeStyle{Dash: []float64{5, 4}, Color: pink}},
	}
	return nodes, edges
}
