package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// stateWait bounds one question to the running app. A stopped window thread answers
// nothing, and the State panel does not ask then, but a rebuilding app can be slow.
const stateWait = 4 * time.Second

// mcpState is the State panel's session with the app's automation. It stays open for
// as long as the run does: the panel asks twice a second.
type mcpState struct {
	session *mcp.ClientSession
}

// connectState opens a session with the application at address.
func connectState(address string) (constructor.AppState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), stateWait)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "constructor", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://" + address + "/mcp"}, nil)
	if err != nil {
		return nil, err
	}
	return &mcpState{session: session}, nil
}

func (m *mcpState) Properties() ([]constructor.AppProperty, error) {
	var reply struct {
		Properties []wireProperty `json:"properties"`
	}
	if err := m.call("list_properties", map[string]any{}, &reply); err != nil {
		var refusal constructor.StateRefusal
		if errors.As(err, &refusal) {
			return nil, errors.New(string(refusal)) // listing is not refused a value, it failed
		}
		return nil, err
	}
	list := make([]constructor.AppProperty, len(reply.Properties))
	for i, p := range reply.Properties {
		list[i] = p.property()
	}
	return list, nil
}

func (m *mcpState) SetProperty(name, value string) (constructor.AppProperty, error) {
	var p wireProperty
	err := m.call("set_property", map[string]any{"name": name, "value": json.RawMessage(value)}, &p)
	return p.property(), err
}

func (m *mcpState) Close() { _ = m.session.Close() }

// wireProperty is a property as the app's tools send it.
type wireProperty struct {
	Name   string          `json:"name"`
	Type   string          `json:"type"`
	Value  json.RawMessage `json:"value"`
	Secret bool            `json:"secret"`
	Note   string          `json:"note"`
}

func (p wireProperty) property() constructor.AppProperty {
	return constructor.AppProperty{Name: p.Name, Type: p.Type, Value: string(p.Value), Secret: p.Secret, Note: p.Note}
}

// call runs a tool and reads its structured answer into out. The tool refusing is a
// StateRefusal with its words, and anything else is the app not answering.
func (m *mcpState) call(tool string, arguments map[string]any, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), stateWait)
	defer cancel()
	result, err := m.session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: arguments})
	if err != nil {
		return err
	}
	if result.IsError {
		var words []string
		for _, content := range result.Content {
			if text, ok := content.(*mcp.TextContent); ok {
				words = append(words, text.Text)
			}
		}
		return constructor.StateRefusal(strings.Join(words, " "))
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil || result.StructuredContent == nil {
		for _, content := range result.Content {
			if text, ok := content.(*mcp.TextContent); ok {
				data, err = []byte(text.Text), nil
				break
			}
		}
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("the app's answer to %s: %w", tool, err)
	}
	return nil
}
