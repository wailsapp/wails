package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"

	"github.com/wailsapp/wails/v3/internal/hash"
	"github.com/wailsapp/wails/v3/internal/sliceutil"
)

// StaticBoundService may be implemented by a service (or generated bindings)
// to supply its bound methods directly without runtime reflection discovery.
// When combined with `-tags wails_no_reflect`, this avoids reflect.Type.Method
// and reflect.Value.Method so the Go linker can dead-code-eliminate unused
// methods across the binary.
type StaticBoundService interface {
	WailsMethods() []*BoundMethod
}

// CallOptions defines the options for a method call.
// Field order is optimized to minimize struct padding.
type CallOptions struct {
	MethodName string            `json:"methodName"`
	Args       []json.RawMessage `json:"args"`
	MethodID   uint32            `json:"methodID"`
}

type ErrorKind string

const (
	ReferenceError ErrorKind = "ReferenceError"
	TypeError      ErrorKind = "TypeError"
	RuntimeError   ErrorKind = "RuntimeError"
)

// CallError represents an error that occurred during a method call.
// Field order is optimized to minimize struct padding.
type CallError struct {
	Message string    `json:"message"`
	Cause   any       `json:"cause,omitempty"`
	Kind    ErrorKind `json:"kind"`
}

func (e *CallError) Error() string {
	return e.Message
}

// Parameter defines a Go method parameter
type Parameter struct {
	Name        string `json:"name,omitempty"`
	TypeName    string `json:"type"`
	ReflectType reflect.Type
}

func newParameter(Name string, Type reflect.Type) *Parameter {
	return &Parameter{
		Name:        Name,
		TypeName:    Type.String(),
		ReflectType: Type,
	}
}

// IsType returns true if the given
func (p *Parameter) IsType(typename string) bool {
	return p.TypeName == typename
}

// IsError returns true if the parameter type is an error
func (p *Parameter) IsError() bool {
	return p.IsType("error")
}

// BoundMethod defines all the data related to a Go method that is
// bound to the Wails application.
// Field order is optimized to minimize struct padding.
type BoundMethod struct {
	Method       reflect.Value `json:"-"`
	callFunc     func(ctx context.Context, args []json.RawMessage) (any, error)
	Name         string       `json:"name"`
	FQN          string       `json:"-"`
	Comments     string       `json:"comments,omitempty"`
	Inputs       []*Parameter `json:"inputs,omitempty"`
	Outputs      []*Parameter `json:"outputs,omitempty"`
	marshalError func(error) []byte
	ID           uint32 `json:"id"`
	needsContext bool
	isVariadic   bool // cached at registration to avoid reflect call per invocation
}

// NewStaticBoundMethod creates a BoundMethod backed by a direct call function
// instead of reflection. If id is 0, it is computed from fqn using hash.Fnv.
func NewStaticBoundMethod(fqn, name string, id uint32, call func(ctx context.Context, args []json.RawMessage) (any, error)) *BoundMethod {
	if id == 0 {
		id = hash.Fnv(fqn)
	}
	return &BoundMethod{
		ID:       id,
		FQN:      fqn,
		Name:     name,
		callFunc: call,
	}
}

type Bindings struct {
	marshalError  func(error) []byte
	boundMethods  map[string]*BoundMethod
	boundByID     map[uint32]*BoundMethod
	methodAliases map[uint32]uint32
}

var registeredBindingMethodIDs sync.Map

// RegisterBindingMethodID registers a stable binding ID for a service method
// expression so the runtime can resolve it without relying on reflection-visible
// names (which may be obfuscated).
func RegisterBindingMethodID(method any, id uint32) {
	value := reflect.ValueOf(method)
	if value.Kind() != reflect.Func {
		panic(fmt.Sprintf("binding method ID registration expects a function, got %s", value.Kind()))
	}
	registeredBindingMethodIDs.Store(value.Pointer(), id)
}

// UnregisterBindingMethodID removes the stable binding ID for a service method.
// Intended for use in tests to restore global state after calling RegisterBindingMethodID.
func UnregisterBindingMethodID(method any) {
	value := reflect.ValueOf(method)
	if value.Kind() != reflect.Func {
		return
	}
	registeredBindingMethodIDs.Delete(value.Pointer())
}

func NewBindings(marshalError func(error) []byte, aliases map[uint32]uint32) *Bindings {
	return &Bindings{
		marshalError:  wrapErrorMarshaler(marshalError, defaultMarshalError),
		boundMethods:  make(map[string]*BoundMethod),
		boundByID:     make(map[uint32]*BoundMethod),
		methodAliases: aliases,
	}
}

// Add adds the given service to the bindings.
func (b *Bindings) Add(service Service) error {
	var methods []*BoundMethod
	var err error
	if staticSvc, ok := service.Instance().(StaticBoundService); ok {
		methods = staticSvc.WailsMethods()
	} else {
		methods, err = getMethods(service.Instance())
		if err != nil {
			return err
		}
	}

	marshalError := wrapErrorMarshaler(service.options.MarshalError, defaultMarshalError)

	// Validate and log methods (including duplicates within the same service).
	seenFQN := make(map[string]struct{}, len(methods))
	seenID := make(map[uint32]string, len(methods))
	for _, method := range methods {
		if method == nil {
			return errors.New("bound method descriptor must not be nil")
		}
		if _, ok := b.boundMethods[method.FQN]; ok {
			return fmt.Errorf("bound method '%s' is already registered. Please note that you can register at most one service of each type; additional instances must be wrapped in dedicated structs", method.FQN)
		}
		if _, dup := seenFQN[method.FQN]; dup {
			return fmt.Errorf("bound method '%s' is duplicated in service registration", method.FQN)
		}
		if boundMethod, ok := b.boundByID[method.ID]; ok {
			return fmt.Errorf("oh wow, we're sorry about this! Amazingly, a hash collision was detected for method '%s' (it generates the same hash as '%s'). To use this method, please rename it. Sorry :(", method.FQN, boundMethod.FQN)
		}
		if prevFQN, dup := seenID[method.ID]; dup {
			return fmt.Errorf("oh wow, we're sorry about this! Amazingly, a hash collision was detected for method '%s' (it generates the same hash as '%s'). To use this method, please rename it. Sorry :(", method.FQN, prevFQN)
		}
		seenFQN[method.FQN] = struct{}{}
		seenID[method.ID] = method.FQN

		// Log
		attrs := []any{"fqn", method.FQN, "id", method.ID}
		if alias, ok := sliceutil.FindMapKey(b.methodAliases, method.ID); ok {
			attrs = append(attrs, "alias", alias)
		}
		if globalApplication != nil {
			globalApplication.debug("Registering bound method:", attrs...)
		}
	}

	for _, method := range methods {
		// Store composite error marshaler
		method.marshalError = marshalError

		// Register method
		b.boundMethods[method.FQN] = method
		b.boundByID[method.ID] = method
	}

	return nil
}

// Get returns the bound method with the given name
func (b *Bindings) Get(options *CallOptions) *BoundMethod {
	return b.boundMethods[options.MethodName]
}

// GetByID returns the bound method with the given ID
func (b *Bindings) GetByID(id uint32) *BoundMethod {
	// Check method aliases
	if b.methodAliases != nil {
		if alias, ok := b.methodAliases[id]; ok {
			id = alias
		}
	}

	return b.boundByID[id]
}

func (b *BoundMethod) String() string {
	return b.FQN
}

// Call will attempt to call this bound method with the given args.
// If the call succeeds, result will be either a non-error return value (if there is only one)
// or a slice of non-error return values (if there are more than one).
//
// If the arguments are mistyped, the call returns one or more non-nil error values,
// or the method panics, result is nil and err is an instance of *[CallError].
func (b *BoundMethod) Call(ctx context.Context, args []json.RawMessage) (result any, err error) {
	// Convert panics raised by the bound method into a *CallError so the
	// frontend call rejects instead of the application dying: the default
	// panic handler is fatal, and a bug in one bound method must not take
	// down the whole application (#5037). A custom PanicHandler, when
	// registered, still observes the panic for logging/telemetry.
	defer func() {
		e := recover()
		if e == nil {
			return
		}
		recoveredErr, ok := e.(error)
		if !ok {
			recoveredErr = fmt.Errorf("%v", e)
		}
		// The stack trace is only used for logging or the PanicHandler, so
		// only compute it when there is a globalApplication to consume it
		// (the CallError below carries the message, not the trace).
		if globalApplication != nil {
			stackTrace := getStackTrace(3, 5)
			if handler := globalApplication.options.PanicHandler; handler != nil {
				handler(newPanicDetails(recoveredErr, stackTrace))
			} else {
				globalApplication.error("panic in bound method %s: %s\n%s", b.FQN, recoveredErr, stackTrace)
			}
		}
		result = nil
		err = &CallError{
			Message: fmt.Sprintf("%s: panic: %s", b.FQN, recoveredErr),
			Kind:    RuntimeError,
		}
	}()

	if b.callFunc != nil {
		res, callErr := b.callFunc(ctx, args)
		if callErr != nil {
			var ce *CallError
			if errors.As(callErr, &ce) {
				if ce == nil {
					return res, nil
				}
				return nil, ce
			}
			marshalErr := b.marshalError
			if marshalErr == nil {
				marshalErr = defaultMarshalError
			}
			return nil, &CallError{
				Message: callErr.Error(),
				Cause:   json.RawMessage(marshalErr(callErr)),
				Kind:    RuntimeError,
			}
		}
		return res, nil
	}

	return b.callReflect(ctx, args)
}

// wrapErrorMarshaler returns an error marshaling functions
// that calls the primary marshaler first,
// then falls back to the secondary one.
func wrapErrorMarshaler(primary func(error) []byte, secondary func(error) []byte) func(error) []byte {
	if primary == nil {
		return secondary
	}

	return func(err error) []byte {
		result := primary(err)
		if result == nil {
			result = secondary(err)
		}

		return result
	}
}

// defaultMarshalError implements the default error marshaling mechanism.
func defaultMarshalError(err error) []byte {
	result, jsonErr := json.Marshal(&err)
	if jsonErr != nil {
		return nil
	}
	return result
}
