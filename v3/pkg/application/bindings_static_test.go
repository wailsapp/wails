package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type staticTestService struct{}

func (s *staticTestService) Greet(name string) string {
	return "hello " + name
}

func (s *staticTestService) WailsMethods() []*BoundMethod {
	return []*BoundMethod{
		NewStaticBoundMethod("test/pkg.staticTestService.Greet", "Greet", 0, func(_ context.Context, args []json.RawMessage) (any, error) {
			if len(args) != 1 {
				return nil, &CallError{Message: "expected 1 arg", Kind: TypeError}
			}
			var name string
			if err := json.Unmarshal(args[0], &name); err != nil {
				return nil, &CallError{Message: err.Error(), Kind: TypeError}
			}
			return s.Greet(name), nil
		}),
		NewStaticBoundMethod("test/pkg.staticTestService.Fail", "Fail", 42, func(_ context.Context, _ []json.RawMessage) (any, error) {
			return nil, errors.New("boom")
		}),
		NewStaticBoundMethod("test/pkg.staticTestService.Boom", "Boom", 43, func(_ context.Context, _ []json.RawMessage) (any, error) {
			panic("kaboom")
		}),
	}
}

func TestStaticBoundService(t *testing.T) {
	b := NewBindings(nil, nil)
	if err := b.Add(NewService(&staticTestService{})); err != nil {
		t.Fatalf("Add static service: %v", err)
	}

	m := b.Get(&CallOptions{MethodName: "test/pkg.staticTestService.Greet"})
	if m == nil {
		t.Fatal("expected Greet method by FQN")
	}
	res, err := m.Call(context.Background(), []json.RawMessage{json.RawMessage(`"wails"`)})
	if err != nil {
		t.Fatalf("Greet call failed: %v", err)
	}
	if res != "hello wails" {
		t.Fatalf("Greet = %v, want %q", res, "hello wails")
	}

	// Custom *CallError passthrough
	_, err = m.Call(context.Background(), nil)
	var ce *CallError
	if !errors.As(err, &ce) || ce.Kind != TypeError {
		t.Fatalf("expected TypeError CallError, got %T %v", err, err)
	}

	// Regular error wrapped into RuntimeError CallError
	failM := b.GetByID(42)
	if failM == nil {
		t.Fatal("expected Fail method by explicit ID 42")
	}
	_, err = failM.Call(context.Background(), nil)
	if !errors.As(err, &ce) || ce.Kind != RuntimeError || ce.Message != "boom" {
		t.Fatalf("expected RuntimeError 'boom', got %v", err)
	}

	// Panic converted into RuntimeError CallError
	panicM := b.GetByID(43)
	_, err = panicM.Call(context.Background(), nil)
	if !errors.As(err, &ce) || ce.Kind != RuntimeError || !strings.Contains(ce.Message, "kaboom") {
		t.Fatalf("expected panic CallError containing 'kaboom', got %v", err)
	}
}
