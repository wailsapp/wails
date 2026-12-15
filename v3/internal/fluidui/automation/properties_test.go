package automation

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/internal/devstate"
)

type fakeLive struct{ values map[string]json.RawMessage }

func (f *fakeLive) Properties() []devstate.Property {
	return []devstate.Property{{Name: "count", Type: "int", Value: f.values["count"]}}
}

func (f *fakeLive) SetProperty(name string, value json.RawMessage) error {
	if name != "count" {
		return errors.New("no property is named " + name)
	}
	f.values[name] = value
	return nil
}

func TestPropertyTools(t *testing.T) {
	live := &fakeLive{values: map[string]json.RawMessage{"count": json.RawMessage(`1`)}}
	devstate.SetLive(live)
	t.Cleanup(func() { devstate.SetLive(nil) })

	reply, err := propertyTool("list_properties", nil)
	if err != nil {
		t.Fatal(err)
	}
	if list := reply.Data.(map[string]any)["properties"].([]devstate.Property); len(list) != 1 || list[0].Name != "count" {
		t.Fatalf("listed %+v", reply.Data)
	}
	reply, err = propertyTool("set_property", json.RawMessage(`{"name":"count","value":7}`))
	if err != nil || string(reply.Data.(devstate.Property).Value) != "7" {
		t.Fatalf("set replied %+v, %v", reply.Data, err)
	}
	if _, err := propertyTool("get_property", json.RawMessage(`{"name":"missing"}`)); err == nil {
		t.Fatal("an unknown name was found")
	}
	if _, err := propertyTool("set_property", json.RawMessage(`{"name":"count"}`)); err == nil {
		t.Fatal("a set without a value was accepted")
	}
	devstate.SetLive(nil)
	if _, err := propertyTool("list_properties", nil); !errors.Is(err, devstate.ErrNoProperties) {
		t.Fatalf("a build with no registry said %v", err)
	}
}
