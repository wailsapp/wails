package application

import (
	"errors"
	"sync"
)

var mainThreadFunctionStore = make(map[uint]func())
var mainThreadFunctionStoreLock sync.RWMutex

func generateFunctionStoreID() uint {
	startID := 0
	for {
		if _, ok := mainThreadFunctionStore[uint(startID)]; !ok {
			return uint(startID)
		}
		startID++
		if startID == 0 {
			Fatal("Too many functions have been dispatched to the main thread")
		}
	}
}

// Exactly one of run or cancel completes a synchronous caller.
type mainThreadCall struct{ run, cancel func() }

var errDispatchStopped = errors.New("main thread dispatch unavailable")

func invokeSync(fn func()) bool {
	var wg sync.WaitGroup
	wg.Add(1)
	ran := false
	globalApplication.dispatchMainThreadCall(mainThreadCall{
		run: func() {
			defer wg.Done()
			defer handlePanic()
			ran = true
			fn()
		},
		cancel: wg.Done,
	})
	wg.Wait()
	return ran
}

func InvokeSync(fn func()) { invokeSync(fn) }

func InvokeSyncWithResult[T any](fn func() T) (res T) {
	InvokeSync(func() { res = fn() })
	return
}

func InvokeSyncWithError(fn func() error) (err error) {
	if !invokeSync(func() { err = fn() }) {
		err = errDispatchStopped
	}
	return
}

func InvokeSyncWithResultAndError[T any](fn func() (T, error)) (res T, err error) {
	if !invokeSync(func() { res, err = fn() }) {
		err = errDispatchStopped
	}
	return
}

func InvokeSyncWithResultAndOther[T any, U any](fn func() (T, U)) (res T, other U) {
	InvokeSync(func() { res, other = fn() })
	return
}

func InvokeAsync(fn func()) {
	globalApplication.dispatchOnMainThread(func() {
		defer handlePanic()
		fn()
	})
}
