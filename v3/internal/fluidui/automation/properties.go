package automation

import (
	"encoding/json"
	"fmt"

	"github.com/wailsapp/wails/v3/internal/devstate"
)

// propertyTool lists, reads and changes the app's named properties: what
// Constructor's State panel shows, and what an agent reads and sets.
func propertyTool(method string, raw json.RawMessage) (Reply, error) {
	switch method {
	case "list_properties":
		if err := decode(raw, &struct{}{}); err != nil {
			return Reply{}, err
		}
		list, err := devstate.Properties()
		if err != nil {
			return Reply{}, err
		}
		return Reply{Data: map[string]any{"properties": list}}, nil
	case "get_property":
		var args struct {
			Name string `json:"name"`
		}
		if err := decode(raw, &args); err != nil {
			return Reply{}, err
		}
		p, err := findProperty(args.Name)
		return Reply{Data: p}, err
	case "set_property":
		var args struct {
			Name  string          `json:"name"`
			Value json.RawMessage `json:"value"`
		}
		if err := decode(raw, &args); err != nil {
			return Reply{}, err
		}
		if len(args.Value) == 0 {
			return Reply{}, fmt.Errorf("set_property needs a value")
		}
		if err := devstate.SetProperty(args.Name, args.Value); err != nil {
			return Reply{}, err
		}
		p, err := findProperty(args.Name)
		return Reply{Data: p}, err
	}
	return Reply{}, fmt.Errorf("unknown property tool %q", method)
}

func findProperty(name string) (devstate.Property, error) {
	list, err := devstate.Properties()
	if err != nil {
		return devstate.Property{}, err
	}
	for _, p := range list {
		if p.Name == name {
			return p, nil
		}
	}
	return devstate.Property{}, fmt.Errorf("no property is named %s", name)
}
