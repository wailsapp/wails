//go:build !wails_no_reflect

package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/internal/hash"
)

func getRegisteredBindingMethodID(method reflect.Method) (uint32, bool) {
	id, ok := registeredBindingMethodIDs.Load(method.Func.Pointer())
	if !ok {
		return 0, false
	}
	return id.(uint32), true
}

// internalServiceMethods is a set of methods
// that are handled specially by the binding engine
// and must not be exposed to the frontend.
//
// For simplicity we exclude these by name
// without checking their signatures,
// and so does the binding generator.
var internalServiceMethods = map[string]bool{
	"ServiceName":     true,
	"ServiceStartup":  true,
	"ServiceShutdown": true,
	"ServeHTTP":       true,
	"WailsMethods":    true,
}

var ctxType = reflect.TypeFor[context.Context]()
var errorType = reflect.TypeFor[error]()

// getMethods returns the list of BoundMethod descriptors for the methods of the named pointer type provided by value.
//
// It returns an error if value is not a pointer to a named type, if a function value is supplied (binding functions is deprecated), or if a generic type is supplied.
// The returned BoundMethod slice includes only exported methods that are not listed in internalServiceMethods. Each BoundMethod has its FQN, ID (computed from the FQN), Method reflect.Value, Inputs and Outputs populated, isVariadic cached from the method signature, and needsContext set when the first parameter is context.Context.
func getMethods(value any) ([]*BoundMethod, error) {
	// Create result placeholder
	var result []*BoundMethod

	// Check type
	if !isNamed(value) {
		if isFunction(value) {
			name := runtime.FuncForPC(reflect.ValueOf(value).Pointer()).Name()
			return nil, fmt.Errorf("%s is a function, not a pointer to named type. Wails v2 has deprecated the binding of functions. Please define your functions as methods on a struct and bind a pointer to that struct", name)
		}

		return nil, fmt.Errorf("%s is not a pointer to named type", reflect.ValueOf(value).Type().String())
	} else if !isPtr(value) {
		return nil, fmt.Errorf("%s is a named type, not a pointer to named type", reflect.ValueOf(value).Type().String())
	}

	// Process Named Type
	namedValue := reflect.ValueOf(value)
	ptrType := namedValue.Type()
	namedType := ptrType.Elem()
	typeName := namedType.Name()
	packagePath := namedType.PkgPath()

	if strings.Contains(namedType.String(), "[") {
		return nil, fmt.Errorf("%s.%s is a generic type. Generic bound types are not supported", packagePath, namedType.String())
	}

	// Process Methods
	for i := range ptrType.NumMethod() {
		methodDef := ptrType.Method(i)
		methodName := methodDef.Name
		method := namedValue.Method(i)

		if internalServiceMethods[methodName] {
			continue
		}

		fqn := fmt.Sprintf("%s.%s.%s", packagePath, typeName, methodName)

		// Iterate inputs
		methodType := method.Type()

		// Create new method with cached flags
		methodID := hash.Fnv(fqn)
		if registeredID, ok := getRegisteredBindingMethodID(methodDef); ok {
			methodID = registeredID
		}

		boundMethod := &BoundMethod{
			ID:         methodID,
			FQN:        fqn,
			Name:       methodName,
			Inputs:     nil,
			Outputs:    nil,
			Comments:   "",
			Method:     method,
			isVariadic: methodType.IsVariadic(), // cache to avoid reflect call per invocation
		}
		inputParamCount := methodType.NumIn()
		var inputs []*Parameter
		for inputIndex := 0; inputIndex < inputParamCount; inputIndex++ {
			input := methodType.In(inputIndex)
			if inputIndex == 0 && input.AssignableTo(ctxType) {
				boundMethod.needsContext = true
			}
			thisParam := newParameter("", input)
			inputs = append(inputs, thisParam)
		}

		boundMethod.Inputs = inputs

		outputParamCount := methodType.NumOut()
		var outputs []*Parameter
		for outputIndex := 0; outputIndex < outputParamCount; outputIndex++ {
			output := methodType.Out(outputIndex)
			thisParam := newParameter("", output)
			outputs = append(outputs, thisParam)
		}
		boundMethod.Outputs = outputs

		// Save method in result
		result = append(result, boundMethod)
	}

	return result, nil
}

func (b *BoundMethod) callReflect(ctx context.Context, args []json.RawMessage) (result any, err error) {
	argCount := len(args)
	if b.needsContext {
		argCount++
	}

	if argCount != len(b.Inputs) {
		err = &CallError{
			Message: fmt.Sprintf("%s expects %d arguments, got %d", b.FQN, len(b.Inputs), argCount),
			Kind:    TypeError,
		}
		return
	}

	// Use stack-allocated buffer for common case (<=8 args), heap for larger
	var argBuffer [8]reflect.Value
	var callArgs []reflect.Value
	if argCount <= len(argBuffer) {
		callArgs = argBuffer[:argCount]
	} else {
		callArgs = make([]reflect.Value, argCount)
	}
	base := 0

	if b.needsContext {
		callArgs[0] = reflect.ValueOf(ctx)
		base++
	}

	// Iterate over given arguments
	for index, arg := range args {
		value := reflect.New(b.Inputs[base+index].ReflectType)
		err = json.Unmarshal(arg, value.Interface())
		if err != nil {
			err = &CallError{
				Message: fmt.Sprintf("could not parse argument #%d: %s", index, err),
				Cause:   json.RawMessage(b.marshalError(err)),
				Kind:    TypeError,
			}
			return
		}
		callArgs[base+index] = value.Elem()
	}

	// Do the call using cached isVariadic flag
	var callResults []reflect.Value
	if b.isVariadic {
		callResults = b.Method.CallSlice(callArgs)
	} else {
		callResults = b.Method.Call(callArgs)
	}

	// Process results - optimized for common case of 0-2 return values
	// to avoid slice allocation
	var firstResult any
	var hasFirstResult bool
	var nonErrorOutputs []any // only allocated if >1 non-error results
	var errorOutputs []error

	for _, field := range callResults {
		if field.Type() == errorType {
			if field.IsNil() {
				continue
			}
			if errorOutputs == nil {
				errorOutputs = make([]error, 0, len(callResults))
			}
			errorOutputs = append(errorOutputs, field.Interface().(error))
		} else if errorOutputs == nil {
			// Only collect non-error outputs if no errors yet
			val := field.Interface()
			if !hasFirstResult {
				firstResult = val
				hasFirstResult = true
			} else if nonErrorOutputs == nil {
				// Second result - need to allocate slice
				nonErrorOutputs = make([]any, 0, len(callResults))
				nonErrorOutputs = append(nonErrorOutputs, firstResult, val)
			} else {
				nonErrorOutputs = append(nonErrorOutputs, val)
			}
		}
	}

	if len(errorOutputs) > 0 {
		info := make([]json.RawMessage, len(errorOutputs))
		for i, err := range errorOutputs {
			info[i] = b.marshalError(err)
		}

		cerr := &CallError{
			Message: errors.Join(errorOutputs...).Error(),
			Cause:   info,
			Kind:    RuntimeError,
		}
		if len(info) == 1 {
			cerr.Cause = info[0]
		}

		err = cerr
	} else if nonErrorOutputs != nil {
		result = nonErrorOutputs
	} else if hasFirstResult {
		result = firstResult
	}

	return
}

// isPtr returns true if the value given is a pointer.
func isPtr(value interface{}) bool {
	return reflect.ValueOf(value).Kind() == reflect.Ptr
}

// isFunction returns true if the given value is a function
func isFunction(value interface{}) bool {
	return reflect.ValueOf(value).Kind() == reflect.Func
}

// isNamed returns true if the given value is of named type
// or pointer to named type.
func isNamed(value interface{}) bool {
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}

	return rv.Type().Name() != ""
}
