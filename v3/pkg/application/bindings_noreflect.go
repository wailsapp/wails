//go:build wails_no_reflect

package application

import (
	"context"
	"encoding/json"
	"fmt"
)

func getMethods(value any) ([]*BoundMethod, error) {
	return nil, fmt.Errorf("service %T does not implement StaticBoundService; builds with -tags wails_no_reflect require static method bindings", value)
}

func (b *BoundMethod) callReflect(_ context.Context, _ []json.RawMessage) (any, error) {
	return nil, &CallError{
		Message: fmt.Sprintf("%s: reflection call disabled by -tags wails_no_reflect", b.FQN),
		Kind:    RuntimeError,
	}
}
