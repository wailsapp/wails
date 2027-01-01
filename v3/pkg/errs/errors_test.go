package errs

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type family struct {
	errorType ErrorType
	new       func(string, ...any) error
	wrap      func(error, string, ...any) error
	is, has   func(error) bool
}

var families = []family{
	{InvalidWindowCallError, NewInvalidWindowCallErrorf, WrapInvalidWindowCallErrorf, IsInvalidWindowCallError, HasInvalidWindowCallError},
	{InvalidApplicationCallError, NewInvalidApplicationCallErrorf, WrapInvalidApplicationCallErrorf, IsInvalidApplicationCallError, HasInvalidApplicationCallError},
	{InvalidBrowserCallError, NewInvalidBrowserCallErrorf, WrapInvalidBrowserCallErrorf, IsInvalidBrowserCallError, HasInvalidBrowserCallError},
	{InvalidSystemCallError, NewInvalidSystemCallErrorf, WrapInvalidSystemCallErrorf, IsInvalidSystemCallError, HasInvalidSystemCallError},
	{InvalidScreensCallError, NewInvalidScreensCallErrorf, WrapInvalidScreensCallErrorf, IsInvalidScreensCallError, HasInvalidScreensCallError},
	{InvalidDialogCallError, NewInvalidDialogCallErrorf, WrapInvalidDialogCallErrorf, IsInvalidDialogCallError, HasInvalidDialogCallError},
	{InvalidContextMenuCallError, NewInvalidContextMenuCallErrorf, WrapInvalidContextMenuCallErrorf, IsInvalidContextMenuCallError, HasInvalidContextMenuCallError},
	{InvalidClipboardCallError, NewInvalidClipboardCallErrorf, WrapInvalidClipboardCallErrorf, IsInvalidClipboardCallError, HasInvalidClipboardCallError},
	{InvalidBindingCallError, NewInvalidBindingCallErrorf, WrapInvalidBindingCallErrorf, IsInvalidBindingCallError, HasInvalidBindingCallError},
	{BindingCallFailedError, NewBindingCallFailedErrorf, WrapBindingCallFailedErrorf, IsBindingCallFailedError, HasBindingCallFailedError},
	{InvalidEventsCallError, NewInvalidEventsCallErrorf, WrapInvalidEventsCallErrorf, IsInvalidEventsCallError, HasInvalidEventsCallError},
	{InvalidRuntimeCallError, NewInvalidRuntimeCallErrorf, WrapInvalidRuntimeCallErrorf, IsInvalidRuntimeCallError, HasInvalidRuntimeCallError},
	{InvalidIOSCallError, NewInvalidIOSCallErrorf, WrapInvalidIOSCallErrorf, IsInvalidIOSCallError, HasInvalidIOSCallError},
	{InvalidAndroidCallError, NewInvalidAndroidCallErrorf, WrapInvalidAndroidCallErrorf, IsInvalidAndroidCallError, HasInvalidAndroidCallError},
}

func TestEveryErrorTypeHasAFamily(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "errors.go", nil, 0)
	require.NoError(t, err)
	declared := 0
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			declared += len(spec.Names)
		}
		return true
	})
	assert.Len(t, families, declared)
}

func TestErrorFamilies(t *testing.T) {
	root := errors.New("root")
	for _, f := range families {
		t.Run(string(f.errorType), func(t *testing.T) {
			created := f.new("n=%d", 1)
			assert.EqualError(t, created, string(f.errorType)+": n=1")
			wrapped := f.wrap(root, "w=%s", "x")
			assert.EqualError(t, wrapped, string(f.errorType)+": w=x: root")
			assert.NoError(t, f.wrap(nil, "ignored"))

			var we WailsError
			require.ErrorAs(t, wrapped, &we)
			assert.Equal(t, root, we.Cause())
			assert.Equal(t, "w=x", we.Msg())
			assert.Equal(t, f.errorType, we.ErrorType())
			assert.ErrorIs(t, wrapped, root)

			for _, other := range families {
				assert.Equal(t, other.errorType == f.errorType, other.is(created))
				assert.Equal(t, other.errorType == f.errorType, other.has(created))
			}
			assert.True(t, f.is(fmt.Errorf("outer: %w", created)))
		})
	}
}

func TestIsCauseHas(t *testing.T) {
	root := errors.New("root")
	inner := NewInvalidWindowCallErrorf("inner")
	outer := WrapBindingCallFailedErrorf(inner, "outer")

	assert.False(t, Is(nil, InvalidWindowCallError))
	assert.False(t, Is(root, InvalidWindowCallError))
	// Is stops at the first WailsError in the chain; Has walks the causes.
	assert.False(t, Is(outer, InvalidWindowCallError))
	assert.True(t, Has(outer, InvalidWindowCallError))
	assert.False(t, Has(nil, InvalidWindowCallError))
	assert.False(t, Has(root, InvalidWindowCallError))
	assert.False(t, Has(outer, InvalidDialogCallError))

	assert.NoError(t, Cause(nil))
	assert.Equal(t, root, Cause(root))
	assert.Equal(t, inner, Cause(outer))
	// Without a cause the error is its own cause.
	assert.Equal(t, inner, Cause(inner))
	assert.Equal(t, root, Cause(fmt.Errorf("x: %w", root)))
}
