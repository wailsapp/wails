package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// propertyServer answers as an app's automation does for the property tools.
func propertyServer(t *testing.T) string {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "app", Version: "1"}, nil)
	type property struct {
		Name   string `json:"name"`
		Type   string `json:"type"`
		Value  any    `json:"value,omitempty"`
		Secret bool   `json:"secret,omitempty"`
	}
	list := []property{{Name: "count", Type: "int", Value: 3}, {Name: "token", Type: "string", Secret: true}}
	mcp.AddTool(server, &mcp.Tool{Name: "list_properties"}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, map[string]any, error) {
		return nil, map[string]any{"properties": list}, nil
	})
	type set struct {
		Name  string `json:"name"`
		Value any    `json:"value"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "set_property"}, func(ctx context.Context, req *mcp.CallToolRequest, args set) (*mcp.CallToolResult, property, error) {
		if args.Name != "count" {
			return nil, property{}, errors.New("no property is named " + args.Name)
		}
		n, ok := args.Value.(float64)
		if !ok {
			return nil, property{}, errors.New("count is an int")
		}
		list[0].Value = n
		return nil, list[0], nil
	})
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil))
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return strings.TrimPrefix(s.URL, "http://")
}

func TestStateListsAndSetsThroughTheAppsTools(t *testing.T) {
	state, err := connectState(propertyServer(t))
	if err != nil {
		t.Fatal(err)
	}
	defer state.Close()
	list, err := state.Properties()
	if err != nil {
		t.Fatal(err)
	}
	want := []constructor.AppProperty{{Name: "count", Type: "int", Value: "3"}, {Name: "token", Type: "string", Secret: true}}
	if len(list) != 2 || list[0] != want[0] || list[1] != want[1] {
		t.Fatalf("listed %+v", list)
	}
	got, err := state.SetProperty("count", "7")
	if err != nil || got.Value != "7" {
		t.Fatalf("set gave %+v, %v", got, err)
	}
	// The app's own words come back as a refusal, which is not the app being gone.
	for name, value := range map[string]string{"count": `"x"`, "nothing": "1"} {
		_, err = state.SetProperty(name, value)
		var refusal constructor.StateRefusal
		if !errors.As(err, &refusal) || refusal == "" {
			t.Fatalf("setting %s to %s: %v", name, value, err)
		}
	}
	// The same session still works after a refusal.
	if list, err = state.Properties(); err != nil || list[0].Value != "7" {
		t.Fatalf("after the refusals: %+v, %v", list, err)
	}
}

func TestStateNotReachableIsAnError(t *testing.T) {
	if _, err := connectState("127.0.0.1:1"); err == nil {
		t.Fatal("connected to nothing")
	}
}
