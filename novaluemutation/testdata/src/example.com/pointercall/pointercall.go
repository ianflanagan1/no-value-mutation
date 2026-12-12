// Package pointercall calls functions whose results are pointers to values only once instantiated.
package pointercall

import (
	"sync/atomic"

	"example.com/model"
)

// Ptr returns a pointer to its argument.
func Ptr[T any](v T) *T { return &v }

// Pair returns a pointer and an error.
func Pair[T any](v T) (*T, error) { return &v, nil }

// Box holds a function that returns a pointer.
type Box[T any] struct {
	Get func() *T
}

// Server returns a pointer to a value, which is reported where its result is written.
func Server() *model.Server { // want `pointer to model.Server, `
	return nil
}

// Call calls them.
func Call(cfg model.Config, a *atomic.Pointer[model.Config], b Box[model.Port], n int) {
	_ = Ptr(cfg)           // want `call returns a \*model.Config, a pointer to a value: use one that returns it by value`
	_ = Ptr[model.Port](1) // want `call returns a \*model.Port, `
	_, _ = Pair(cfg)       // want `call returns a \*model.Config, `
	_ = a.Load()           // want `call returns a \*model.Config, `
	_ = b.Get()            // want `call returns a \*model.Port, `
	_ = Server()
	_ = Ptr(n)
}
