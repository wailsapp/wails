package application

import (
	"encoding/json"
	"fmt"
)

// marshalJSON is json.Marshal for values supplied by the application. Encoding
// one can panic, for example when another goroutine changes it at the same time
// or its MarshalJSON method has a bug. That must not end the application, so the
// panic is reported and returned as an error (#6587).
//
// It cannot help with a map that is written to while it is being encoded: the
// Go runtime may stop the process for that, and it cannot be recovered.
func marshalJSON(value any) (data []byte, err error) {
	defer func() {
		if e := recover(); e != nil {
			reportRecoveredPanic("encoding JSON", e)
			data, err = nil, fmt.Errorf("panic while encoding %T as JSON: %v", value, e)
		}
	}()
	return json.Marshal(value)
}
